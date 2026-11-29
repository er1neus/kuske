package telegram

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"strconv"
	"strings"
	"time"

	"kuske/internal/domain"
	"kuske/internal/handler/middleware"
	"kuske/internal/port"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/rs/zerolog/log"
)

const maxTaskButtons = 20

type telegramAPI interface {
	GetUpdatesChan(config tgbotapi.UpdateConfig) tgbotapi.UpdatesChannel
	StopReceivingUpdates()
	Send(c tgbotapi.Chattable) (tgbotapi.Message, error)
	Request(c tgbotapi.Chattable) (*tgbotapi.APIResponse, error)
}

type userRepository interface {
	GetByTelegramToken(ctx context.Context, token string) (*domain.User, error)
	SaveTelegramChatID(ctx context.Context, userID int64, chatID int64) error
	GetByTelegramChatID(ctx context.Context, chatID int64) (*domain.User, error)
}

type taskRepository interface {
	GetAllByUserID(ctx context.Context, userID int64) ([]domain.Task, error)
	GetByID(ctx context.Context, id, userID int64) (*domain.Task, error)
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id, userID int64) error
}

type taskCreator interface {
	Create(ctx context.Context, userID int64, req port.CreateTaskRequest) (*domain.Task, error)
}

type registrationSettings interface {
	IsRegistrationEnabled(ctx context.Context) (bool, error)
	ToggleRegistrationEnabled(ctx context.Context) (bool, error)
}

type addState int

const (
	stateNone addState = iota
	stateTitle
	stateUrgency
	stateComplexity
	stateMotivation
	stateDeadline
)

type pendingTask struct {
	state      addState
	messageID  int
	title      string
	urgency    int
	complexity int
	motivation int
}

type Bot struct {
	api         telegramAPI
	tasks       taskRepository
	svc         taskCreator
	settingsSvc registrationSettings
	userRepo    userRepository
	adminChatID string
	pending     map[int64]*pendingTask
	lastCmdMsg  map[int64]int
}

func NewBot(token string, userRepo userRepository, tasks taskRepository, svc taskCreator, settingsSvc registrationSettings, adminChatID string) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	return &Bot{
		api:         api,
		tasks:       tasks,
		svc:         svc,
		settingsSvc: settingsSvc,
		userRepo:    userRepo,
		adminChatID: strings.TrimSpace(adminChatID),
		pending:     make(map[int64]*pendingTask),
		lastCmdMsg:  make(map[int64]int),
	}, nil
}

func (b *Bot) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.api.GetUpdatesChan(u)
	defer b.api.StopReceivingUpdates()

	for {
		select {
		case <-ctx.Done():
			return
		case upd, ok := <-updates:
			if !ok {
				return
			}
			if upd.CallbackQuery != nil {
				if upd.CallbackQuery.Message == nil {
					b.answer(upd.CallbackQuery, "Кнопка больше недоступна")
					continue
				}
				chatID := upd.CallbackQuery.Message.Chat.ID
				if b.isAdmin(chatID) && strings.HasPrefix(upd.CallbackQuery.Data, "admin:") {
					b.handleAdminCallback(ctx, upd.CallbackQuery, chatID)
					continue
				}

				user, err := b.userRepo.GetByTelegramChatID(ctx, chatID)
				if err != nil {
					if isNotFound(err) {
						b.answer(upd.CallbackQuery, "Сначала подключите аккаунт Kuske")
					} else {
						log.Error().Err(err).Msg("Telegram user lookup failed")
						b.answer(upd.CallbackQuery, "Kuske временно недоступен")
					}
					continue
				}
				b.handleCallback(ctx, upd.CallbackQuery, user.ID, chatID)
				continue
			}

			if upd.Message == nil {
				continue
			}

			chatID := upd.Message.Chat.ID
			text := strings.TrimSpace(upd.Message.Text)

			if strings.HasPrefix(text, "/start") {
				b.handleStart(ctx, upd.Message)
				continue
			}

			if text == "/admin" && b.isAdmin(chatID) {
				b.sendAdminPanel(ctx, chatID)
				continue
			}

			user, err := b.userRepo.GetByTelegramChatID(ctx, chatID)
			if err != nil {
				if isNotFound(err) {
					b.sendToChat(chatID, "👋 Привет!\n\nЧтобы использовать бота, подключи свой аккаунт Kuske:\n\n"+
						"1. Зайди на сайт\n2. Открой <b>Настройки</b>\n3. Нажми <b>Подключить Telegram</b>")
				} else {
					log.Error().Err(err).Msg("Telegram user lookup failed")
					b.sendToChat(chatID, "❌ Kuske временно недоступен. Попробуй позже.")
				}
				continue
			}

			b.handleMessage(ctx, upd.Message, user.ID, chatID)
		}
	}
}

func (b *Bot) isAdmin(chatID int64) bool {
	return b.adminChatID != "" && strconv.FormatInt(chatID, 10) == b.adminChatID
}

func (b *Bot) handleStart(ctx context.Context, msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	text := strings.TrimSpace(msg.Text)
	parts := strings.SplitN(text, " ", 2)

	if len(parts) < 2 || parts[1] == "" {
		b.sendToChat(chatID, "👋 Привет!\n\nЧтобы подключить аккаунт Kuske:\n\n"+
			"1. Зайди на сайт\n2. Открой <b>Настройки</b>\n3. Нажми <b>Подключить Telegram</b>")
		return
	}

	token := strings.TrimSpace(parts[1])
	user, err := b.userRepo.GetByTelegramToken(ctx, token)
	if err != nil && !isNotFound(err) {
		log.Error().Err(err).Msg("Telegram link lookup failed")
		b.sendToChat(chatID, "❌ Kuske временно недоступен. Попробуй позже.")
		return
	}
	if err != nil || user == nil {
		b.sendToChat(chatID, "❌ Ссылка недействительна или устарела.\n\nСгенерируй новую в настройках сайта.")
		return
	}

	if user.TelegramTokenExp != nil && user.TelegramTokenExp.Before(time.Now()) {
		b.sendToChat(chatID, "❌ Ссылка устарела (действует 10 минут).\n\nСгенерируй новую в настройках сайта.")
		return
	}

	if err := b.userRepo.SaveTelegramChatID(ctx, user.ID, chatID); err != nil {
		if errors.Is(err, port.ErrTelegramChatIDAlreadyInUse) {
			b.sendToChat(chatID, "❌ Этот Telegram-аккаунт уже привязан к другому аккаунту Kuske.\n\n"+
				"Если хочешь переподключить — сначала отключи его в старом аккаунте (Настройки → Отключить Telegram).")
			return
		}
		b.sendToChat(chatID, "❌ Ошибка привязки аккаунта. Попробуй ещё раз.")
		return
	}

	b.sendToChat(chatID, fmt.Sprintf(
		"✅ <b>Аккаунт привязан!</b>\n\nПривет, <b>%s</b>!\n\n"+
			"/schedule — расписание\n"+
			"/add — добавить задачу\n"+
			"/done — отметить выполненной\n"+
			"/delete — удалить задачу",
		html.EscapeString(user.Username),
	))
}

func (b *Bot) handleMessage(ctx context.Context, msg *tgbotapi.Message, userID int64, chatID int64) {
	text := strings.TrimSpace(msg.Text)

	if p, ok := b.pending[chatID]; ok && p.state != stateNone {
		b.handleAddInput(ctx, msg, userID, chatID, p)
		return
	}

	b.lastCmdMsg[chatID] = msg.MessageID

	switch text {
	case "/schedule":
		b.sendWeek(ctx, userID, chatID, mondayOf(time.Now()))
	case "/add":
		b.startAdd(chatID)
	case "/done":
		b.sendTaskPicker(ctx, userID, chatID, "done")
	case "/delete":
		b.sendTaskPicker(ctx, userID, chatID, "delete")
	default:
		b.sendToChat(chatID, "👋 Привет!\n\n/schedule — расписание\n/add — добавить задачу\n/done — отметить выполненной\n/delete — удалить задачу")
	}
}

func (b *Bot) handleCallback(ctx context.Context, q *tgbotapi.CallbackQuery, userID int64, chatID int64) {
	if q == nil || q.Message == nil {
		return
	}
	data := q.Data
	answerText := ""

	switch {
	case strings.HasPrefix(data, "week:"):
		t, err := parseCallbackDate(data, "week:")
		if err != nil {
			answerText = "Кнопка устарела"
			break
		}
		if err := b.editToWeek(ctx, q, userID, mondayOf(t)); err != nil {
			answerText = "Не удалось загрузить расписание"
		}

	case data == "view:week":
		if err := b.editToWeek(ctx, q, userID, mondayOf(time.Now())); err != nil {
			answerText = "Не удалось загрузить расписание"
		}

	case strings.HasPrefix(data, "view:day:"):
		t, err := parseCallbackDate(data, "view:day:")
		if err != nil {
			answerText = "Кнопка устарела"
			break
		}
		if err := b.editToDay(ctx, q, userID, t); err != nil {
			answerText = "Не удалось загрузить задачи"
		}

	case strings.HasPrefix(data, "nav:day:"):
		t, err := parseCallbackDate(data, "nav:day:")
		if err != nil {
			answerText = "Кнопка устарела"
			break
		}
		if err := b.editToDay(ctx, q, userID, t); err != nil {
			answerText = "Не удалось загрузить задачи"
		}

	case strings.HasPrefix(data, "done:"):
		id, err := parseCallbackID(data, "done:")
		if err != nil {
			answerText = "Кнопка устарела"
			break
		}
		changed, err := b.markDone(ctx, userID, id)
		if err != nil {
			answerText = "Не удалось обновить задачу"
			break
		}
		if changed {
			answerText = "✅ Выполнено"
		} else {
			answerText = "Задача уже выполнена"
		}
		b.deleteCmdMsg(chatID)
		b.deleteMessage(chatID, q.Message.MessageID)

	case strings.HasPrefix(data, "delete:"):
		id, err := parseCallbackID(data, "delete:")
		if err != nil {
			answerText = "Кнопка устарела"
			break
		}
		if err := b.deleteTask(ctx, userID, id); err != nil {
			answerText = "Не удалось удалить задачу"
			break
		}
		answerText = "🗑 Удалено"
		b.deleteCmdMsg(chatID)
		b.deleteMessage(chatID, q.Message.MessageID)

	case data == "cancel":
		delete(b.pending, chatID)
		b.deleteCmdMsg(chatID)
		b.deleteMessage(chatID, q.Message.MessageID)
		answerText = "Отменено"

	default:
		answerText = "Кнопка устарела"
	}

	b.answer(q, answerText)
}

func (b *Bot) handleAdminCallback(ctx context.Context, q *tgbotapi.CallbackQuery, chatID int64) {
	if b.settingsSvc == nil {
		b.answer(q, "Admin settings are unavailable")
		return
	}

	switch q.Data {
	case "admin:registration:toggle":
		enabled, err := b.settingsSvc.ToggleRegistrationEnabled(ctx)
		if err != nil {
			b.answer(q, "Failed to update registration")
			return
		}

		text, kb := b.renderAdminPanel(ctx)
		edit := tgbotapi.NewEditMessageText(chatID, q.Message.MessageID, text)
		edit.ParseMode = "HTML"
		edit.ReplyMarkup = &kb
		if _, err := b.api.Send(edit); err != nil {
			log.Error().Err(err).Msg("Telegram admin panel edit failed")
			b.answer(q, "Failed to refresh admin panel")
			return
		}
		b.answer(q, "Registration "+onOff(enabled))
	default:
		b.answer(q, "")
	}
}

func (b *Bot) sendAdminPanel(ctx context.Context, chatID int64) {
	text, kb := b.renderAdminPanel(ctx)
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = kb
	if _, err := b.api.Send(msg); err != nil {
		log.Error().Err(err).Msg("Telegram admin panel send failed")
	}
}

func (b *Bot) renderAdminPanel(ctx context.Context) (string, tgbotapi.InlineKeyboardMarkup) {
	status := "unknown"
	buttonText := "Toggle registration"

	if b.settingsSvc != nil {
		if enabled, err := b.settingsSvc.IsRegistrationEnabled(ctx); err == nil {
			status = onOff(enabled)
			buttonText = "Registration: " + status
		}
	}

	text := "<b>Kuske admin</b>\n\nRegistration: <b>" + status + "</b>"
	kb := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(buttonText, "admin:registration:toggle"),
		),
	)
	return text, kb
}

func onOff(enabled bool) string {
	if enabled {
		return "ON"
	}
	return "OFF"
}

func (b *Bot) startAdd(chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "➕ <b>Новая задача</b>\n\nВведите название:")
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = cancelKB()
	sent, err := b.api.Send(msg)
	if err != nil {
		log.Error().Err(err).Msg("Telegram add flow start failed")
		return
	}
	b.pending[chatID] = &pendingTask{
		state:     stateTitle,
		messageID: sent.MessageID,
	}
}

func (b *Bot) handleAddInput(ctx context.Context, msg *tgbotapi.Message, userID int64, chatID int64, p *pendingTask) {
	b.deleteMessage(chatID, msg.MessageID)
	text := strings.TrimSpace(msg.Text)

	switch p.state {
	case stateTitle:
		p.title = text
		if len([]rune(p.title)) < 3 || len([]rune(p.title)) > 120 {
			b.editTextMsg(chatID, p.messageID, "⚠️ Длина названия от 3 до 120 символов:", cancelKB())
			return
		}
		p.state = stateUrgency
		b.editTextMsg(chatID, p.messageID, "⚡ <b>Срочность</b> (1–5):\n\n1 — не горит · 3 — важно · 5 — критично", cancelKB())

	case stateUrgency:
		v, err := strconv.Atoi(text)
		if err != nil || v < 1 || v > 5 {
			b.editTextMsg(chatID, p.messageID, "⚠️ Введи число от 1 до 5:", cancelKB())
			return
		}
		p.urgency = v
		p.state = stateComplexity
		b.editTextMsg(chatID, p.messageID, "🧠 <b>Сложность</b> (1–5):\n\n1 — лёгкая · 3 — средняя · 5 — тяжёлая", cancelKB())

	case stateComplexity:
		v, err := strconv.Atoi(text)
		if err != nil || v < 1 || v > 5 {
			b.editTextMsg(chatID, p.messageID, "⚠️ Введи число от 1 до 5:", cancelKB())
			return
		}
		p.complexity = v
		p.state = stateMotivation
		b.editTextMsg(chatID, p.messageID, "🔥 <b>Мотивация</b> (1–5):\n\n1 — не хочется · 3 — нейтрально · 5 — хочется", cancelKB())

	case stateMotivation:
		v, err := strconv.Atoi(text)
		if err != nil || v < 1 || v > 5 {
			b.editTextMsg(chatID, p.messageID, "⚠️ Введи число от 1 до 5:", cancelKB())
			return
		}
		p.motivation = v
		p.state = stateDeadline
		b.editTextMsg(chatID, p.messageID, "📅 <b>Дедлайн</b> (dd.mm.yyyy или нет):", cancelKB())

	case stateDeadline:
		req := port.CreateTaskRequest{
			Title:      p.title,
			Urgency:    p.urgency,
			Complexity: p.complexity,
			Motivation: p.motivation,
		}
		if !strings.EqualFold(text, "нет") {
			t, err := time.Parse("02.01.2006", text)
			if err == nil {
				req.Deadline = &t
			} else {
				b.editTextMsg(chatID, p.messageID, "⚠️ Неверный формат. Используй <code>25.03.2026</code> или напиши <b>нет</b>:", cancelKB())
				return
			}
		}

		task, err := b.svc.Create(ctx, userID, req)
		if err != nil {
			b.editTextMsg(chatID, p.messageID, "❌ Ошибка создания задачи", nil)
			delete(b.pending, chatID)
			return
		}

		middleware.GlobalBroadcaster.SendUpdate()
		delete(b.pending, chatID)

		deadline := "нет"
		if task.Deadline != nil {
			deadline = task.Deadline.Format("02.01.2006")
		}

		b.editTextMsg(chatID, p.messageID, fmt.Sprintf(
			"✅ <b>Задача создана!</b>\n\n"+
				"📌 <b>%s</b>\n"+
				"<blockquote>⚡ Срочность: %d\n"+
				"🧠 Сложность: %d\n"+
				"🔥 Мотивация: %d\n"+
				"📅 Дедлайн: %s</blockquote>",
			html.EscapeString(task.Title), task.Urgency, task.Complexity, task.Motivation, deadline,
		), nil)
	}
}

func (b *Bot) sendWeek(ctx context.Context, userID int64, chatID int64, weekStart time.Time) {
	text, kb, err := b.renderWeek(ctx, userID, weekStart)
	if err != nil {
		log.Error().Err(err).Msg("Telegram week load failed")
		b.sendToChat(chatID, "❌ Не удалось загрузить расписание. Попробуй позже.")
		return
	}
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = kb
	if _, err := b.api.Send(msg); err != nil {
		log.Error().Err(err).Msg("Telegram week send failed")
	}
}

func (b *Bot) editToWeek(ctx context.Context, q *tgbotapi.CallbackQuery, userID int64, weekStart time.Time) error {
	text, kb, err := b.renderWeek(ctx, userID, weekStart)
	if err != nil {
		return err
	}
	return b.editTextMsg(q.Message.Chat.ID, q.Message.MessageID, text, &kb)
}

func (b *Bot) editToDay(ctx context.Context, q *tgbotapi.CallbackQuery, userID int64, date time.Time) error {
	text, kb, err := b.renderDay(ctx, userID, date)
	if err != nil {
		return err
	}
	return b.editTextMsg(q.Message.Chat.ID, q.Message.MessageID, text, &kb)
}

func (b *Bot) renderWeek(ctx context.Context, userID int64, weekStart time.Time) (string, tgbotapi.InlineKeyboardMarkup, error) {
	tasks, err := b.tasks.GetAllByUserID(ctx, userID)
	if err != nil {
		return "", tgbotapi.InlineKeyboardMarkup{}, err
	}

	byDay := map[string][]domain.Task{}
	for _, t := range tasks {
		if t.ScheduledDate == nil {
			continue
		}
		key := t.ScheduledDate.Format("2006-01-02")
		byDay[key] = append(byDay[key], t)
	}

	weekEnd := weekStart.AddDate(0, 0, 6)
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📆 <b>Неделя %s — %s</b>\n\n",
		weekStart.Format("02.01"), weekEnd.Format("02.01"),
	))

	for i := 0; i < 7; i++ {
		day := weekStart.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		dayTasks := byDay[key]

		sb.WriteString(fmt.Sprintf("<b>%s (%s)</b>\n", ruWeekday(day.Weekday()), day.Format("02.01")))
		sb.WriteString("——————————\n")

		if len(dayTasks) == 0 {
			sb.WriteString("<i>Задач нет</i>\n\n")
		} else {
			sb.WriteString("<blockquote expandable>")
			sb.WriteString(formatTasksShort(dayTasks))
			sb.WriteString("</blockquote>\n")
		}
	}

	prevWeek := weekStart.AddDate(0, 0, -7).Format("2006-01-02")
	nextWeek := weekStart.AddDate(0, 0, 7).Format("2006-01-02")
	today := time.Now().Format("2006-01-02")

	kb := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️", "week:"+prevWeek),
			tgbotapi.NewInlineKeyboardButtonData("▶️", "week:"+nextWeek),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🔙 К дням", "view:day:"+today),
		),
	)

	return sb.String(), kb, nil
}

func (b *Bot) renderDay(ctx context.Context, userID int64, date time.Time) (string, tgbotapi.InlineKeyboardMarkup, error) {
	tasks, err := b.tasks.GetAllByUserID(ctx, userID)
	if err != nil {
		return "", tgbotapi.InlineKeyboardMarkup{}, err
	}

	ds := date.Format("2006-01-02")
	var filtered []domain.Task
	for _, t := range tasks {
		if t.ScheduledDate != nil && t.ScheduledDate.Format("2006-01-02") == ds {
			filtered = append(filtered, t)
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📅 <b>%s (%s)</b>\n\n",
		ruWeekday(date.Weekday()), date.Format("02.01"),
	))

	if len(filtered) == 0 {
		sb.WriteString("<i>На этот день задач нет 🎉</i>\n")
	} else {
		for _, t := range filtered {
			sb.WriteString(formatTaskFull(t))
		}
	}

	prev := date.AddDate(0, 0, -1).Format("2006-01-02")
	next := date.AddDate(0, 0, 1).Format("2006-01-02")
	weekStart := mondayOf(date).Format("2006-01-02")

	kb := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⬅️", "nav:day:"+prev),
			tgbotapi.NewInlineKeyboardButtonData("➡️", "nav:day:"+next),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🔙 Неделя", "week:"+weekStart),
		),
	)

	return sb.String(), kb, nil
}

func (b *Bot) sendTaskPicker(ctx context.Context, userID int64, chatID int64, mode string) {
	tasks, err := b.tasks.GetAllByUserID(ctx, userID)
	if err != nil {
		log.Error().Err(err).Msg("Telegram task picker load failed")
		b.sendToChat(chatID, "❌ Не удалось загрузить задачи. Попробуй позже.")
		return
	}

	var available []domain.Task
	today := time.Now().Format("2006-01-02")
	for _, t := range tasks {
		if t.ScheduledDate == nil || t.ScheduledDate.Format("2006-01-02") != today {
			continue
		}
		if mode == "done" && t.Status != domain.StatusDone {
			available = append(available, t)
		} else if mode == "delete" {
			available = append(available, t)
		}
	}

	if len(available) == 0 {
		if mode == "done" {
			b.sendToChat(chatID, "🎉 На сегодня нет активных задач — нечего отмечать!")
		} else {
			b.sendToChat(chatID, "📭 На сегодня задач нет — нечего удалять!")
		}
		return
	}

	var header string
	if mode == "done" {
		header = "✅ <b>Выберите задачу для отметки:</b>"
	} else {
		header = "🗑 <b>Выберите задачу для удаления:</b>"
	}

	limited := available
	suffix := ""
	if len(available) > maxTaskButtons {
		limited = available[:maxTaskButtons]
		suffix = fmt.Sprintf("\n\n<i>Показаны первые %d из %d задач</i>", maxTaskButtons, len(available))
	}

	var rows [][]tgbotapi.InlineKeyboardButton
	for _, t := range limited {
		label := t.Title
		if len([]rune(label)) > 40 {
			label = string([]rune(label)[:37]) + "..."
		}
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(label, fmt.Sprintf("%s:%d", mode, t.ID)),
		))
	}

	msg := tgbotapi.NewMessage(chatID, header+suffix)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	if _, err := b.api.Send(msg); err != nil {
		log.Error().Err(err).Msg("Telegram task picker send failed")
	}
}

func (b *Bot) markDone(ctx context.Context, userID int64, id int64) (bool, error) {
	task, err := b.tasks.GetByID(ctx, id, userID)
	if err != nil {
		return false, err
	}
	if task == nil {
		return false, fmt.Errorf("task %d was not returned", id)
	}
	if task.Status == domain.StatusDone {
		return false, nil
	}
	task.Status = domain.StatusDone
	if err := b.tasks.Update(ctx, task); err != nil {
		return false, err
	}
	middleware.GlobalBroadcaster.SendUpdate()
	return true, nil
}

func (b *Bot) deleteTask(ctx context.Context, userID int64, id int64) error {
	if err := b.tasks.Delete(ctx, id, userID); err != nil {
		return err
	}
	middleware.GlobalBroadcaster.SendUpdate()
	return nil
}

func (b *Bot) sendToChat(chatID int64, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	if _, err := b.api.Send(msg); err != nil {
		log.Error().Err(err).Msg("Telegram message send failed")
		return err
	}
	return nil
}

func (b *Bot) editTextMsg(chatID int64, messageID int, text string, kb *tgbotapi.InlineKeyboardMarkup) error {
	edit := tgbotapi.NewEditMessageText(chatID, messageID, text)
	edit.ParseMode = "HTML"
	edit.ReplyMarkup = kb
	if _, err := b.api.Send(edit); err != nil {
		log.Error().Err(err).Msg("Telegram message edit failed")
		return err
	}
	return nil
}

func (b *Bot) deleteCmdMsg(chatID int64) {
	if msgID, ok := b.lastCmdMsg[chatID]; ok {
		b.deleteMessage(chatID, msgID)
		delete(b.lastCmdMsg, chatID)
	}
}

func (b *Bot) deleteMessage(chatID int64, messageID int) {
	if _, err := b.api.Request(tgbotapi.NewDeleteMessage(chatID, messageID)); err != nil {
		log.Warn().Err(err).Msg("Telegram message delete failed")
	}
}

func (b *Bot) answer(q *tgbotapi.CallbackQuery, text string) {
	if q == nil {
		return
	}
	if _, err := b.api.Request(tgbotapi.NewCallback(q.ID, text)); err != nil {
		log.Warn().Err(err).Msg("Telegram callback answer failed")
	}
}

func parseCallbackID(data, prefix string) (int64, error) {
	if !strings.HasPrefix(data, prefix) {
		return 0, fmt.Errorf("unexpected callback prefix")
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(data, prefix), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid callback task id")
	}
	return id, nil
}

func parseCallbackDate(data, prefix string) (time.Time, error) {
	if !strings.HasPrefix(data, prefix) {
		return time.Time{}, fmt.Errorf("unexpected callback prefix")
	}
	value, err := time.Parse("2006-01-02", strings.TrimPrefix(data, prefix))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid callback date: %w", err)
	}
	return value, nil
}

func isNotFound(err error) bool {
	return errors.Is(err, port.ErrNotFound) || errors.Is(err, sql.ErrNoRows)
}

func cancelKB() *tgbotapi.InlineKeyboardMarkup {
	kb := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⚠ Отмена", "cancel"),
		),
	)
	return &kb
}

func formatTaskFull(t domain.Task) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("— %s <b>%s</b>\n", statusIcon(t), html.EscapeString(t.Title)))
	if t.Description != "" {
		sb.WriteString("<blockquote expandable>💬 " + html.EscapeString(t.Description) + "</blockquote>\n")
	}
	sb.WriteString("\n")
	return sb.String()
}

func formatTasksShort(tasks []domain.Task) string {
	var sb strings.Builder
	for _, t := range tasks {
		sb.WriteString(fmt.Sprintf("— %s <b>%s</b>\n\n", statusIcon(t), html.EscapeString(t.Title)))
	}
	return sb.String()
}

func statusIcon(t domain.Task) string {
	if t.Status == domain.StatusDone {
		return "🏁"
	}
	return "🚩"
}

func ruWeekday(w time.Weekday) string {
	return map[time.Weekday]string{
		time.Monday:    "Понедельник",
		time.Tuesday:   "Вторник",
		time.Wednesday: "Среда",
		time.Thursday:  "Четверг",
		time.Friday:    "Пятница",
		time.Saturday:  "Суббота",
		time.Sunday:    "Воскресенье",
	}[w]
}

func mondayOf(t time.Time) time.Time {
	wd := int(t.Weekday())
	if wd == 0 {
		wd = 7
	}
	mon := t.AddDate(0, 0, -(wd - 1))
	return time.Date(mon.Year(), mon.Month(), mon.Day(), 0, 0, 0, 0, time.UTC)
}
