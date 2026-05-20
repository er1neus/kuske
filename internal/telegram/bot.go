package telegram

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"kuske/internal/domain"
	"kuske/internal/handler/middleware"
	"kuske/internal/port"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const maxTaskButtons = 20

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
	api         *tgbotapi.BotAPI
	tasks       port.TaskRepository
	svc         port.TaskService
	settingsSvc port.AppSettingsService
	userRepo    port.UserRepository
	adminChatID string
	pending     map[int64]*pendingTask
	lastCmdMsg  map[int64]int
}

func NewBot(token string, userRepo port.UserRepository, tasks port.TaskRepository, svc port.TaskService, settingsSvc port.AppSettingsService, adminChatID string) (*Bot, error) {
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

	for {
		select {
		case <-ctx.Done():
			return
		case upd := <-updates:
			if upd.CallbackQuery != nil {
				chatID := upd.CallbackQuery.Message.Chat.ID
				if b.isAdmin(chatID) && strings.HasPrefix(upd.CallbackQuery.Data, "admin:") {
					b.handleAdminCallback(ctx, upd.CallbackQuery, chatID)
					continue
				}

				user, err := b.userRepo.GetByTelegramChatID(ctx, chatID)
				if err != nil {
					b.api.Request(tgbotapi.NewCallback(upd.CallbackQuery.ID, ""))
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
				b.sendToChat(chatID, "👋 Привет!\n\nЧтобы использовать бота, подключи свой аккаунт KuSke:\n\n"+
					"1. Зайди на сайт\n2. Открой <b>Настройки</b>\n3. Нажми <b>Подключить Telegram</b>")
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
		b.sendToChat(chatID, "👋 Привет!\n\nЧтобы подключить аккаунт KuSke:\n\n"+
			"1. Зайди на сайт\n2. Открой <b>Настройки</b>\n3. Нажми <b>Подключить Telegram</b>")
		return
	}

	token := strings.TrimSpace(parts[1])
	user, err := b.userRepo.GetByTelegramToken(ctx, token)
	if err != nil || user == nil {
		b.sendToChat(chatID, "❌ Ссылка недействительна или устарела.\n\nСгенерируй новую в настройках сайта.")
		return
	}

	if user.TelegramTokenExp != nil && user.TelegramTokenExp.Before(time.Now()) {
		b.sendToChat(chatID, "❌ Ссылка устарела (действует 10 минут).\n\nСгенерируй новую в настройках сайта.")
		return
	}

	if err := b.userRepo.SaveTelegramChatID(ctx, user.ID, chatID); err != nil {
		b.sendToChat(chatID, "❌ Ошибка привязки аккаунта. Попробуй ещё раз.")
		return
	}

	if err := b.userRepo.SaveTelegramChatID(ctx, user.ID, chatID); err != nil {
		if strings.Contains(err.Error(), "telegram_chat_id_already_used") {
			b.sendToChat(chatID, "❌ Этот Telegram-аккаунт уже привязан к другому аккаунту KuSke.\n\n"+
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
		user.Username,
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
		b.startAdd(userID, chatID)
	case "/done":
		b.sendTaskPicker(ctx, userID, chatID, "done")
	case "/delete":
		b.sendTaskPicker(ctx, userID, chatID, "delete")
	default:
		b.sendToChat(chatID, "👋 Привет!\n\n/schedule — расписание\n/add — добавить задачу\n/done — отметить выполненной\n/delete — удалить задачу")
	}
}

func (b *Bot) handleCallback(ctx context.Context, q *tgbotapi.CallbackQuery, userID int64, chatID int64) {
	data := q.Data

	switch {
	case strings.HasPrefix(data, "week:"):
		dateStr := strings.TrimPrefix(data, "week:")
		t, _ := time.Parse("2006-01-02", dateStr)
		b.editToWeek(ctx, q, userID, mondayOf(t))

	case data == "view:week":
		b.editToWeek(ctx, q, userID, mondayOf(time.Now()))

	case strings.HasPrefix(data, "view:day:"):
		date := strings.TrimPrefix(data, "view:day:")
		t, _ := time.Parse("2006-01-02", date)
		b.editToDay(ctx, q, userID, t)

	case strings.HasPrefix(data, "nav:day:"):
		date := strings.TrimPrefix(data, "nav:day:")
		t, _ := time.Parse("2006-01-02", date)
		b.editToDay(ctx, q, userID, t)

	case strings.HasPrefix(data, "done:"):
		id := parseID(data)
		b.markDone(ctx, userID, id)
		b.answer(q, "✅ Выполнено")
		b.deleteCmdMsg(chatID)
		b.api.Request(tgbotapi.NewDeleteMessage(chatID, q.Message.MessageID))

	case strings.HasPrefix(data, "delete:"):
		id := parseID(data)
		b.deleteTask(ctx, userID, id)
		b.answer(q, "🗑 Удалено")
		b.deleteCmdMsg(chatID)
		b.api.Request(tgbotapi.NewDeleteMessage(chatID, q.Message.MessageID))

	case data == "cancel":
		delete(b.pending, chatID)
		b.deleteCmdMsg(chatID)
		b.api.Request(tgbotapi.NewDeleteMessage(chatID, q.Message.MessageID))
	}

	b.api.Request(tgbotapi.NewCallback(q.ID, ""))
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
		b.api.Send(edit)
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
	b.api.Send(msg)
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

	text := "<b>KuSke admin</b>\n\nRegistration: <b>" + status + "</b>"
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

func (b *Bot) startAdd(userID int64, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "➕ <b>Новая задача</b>\n\nВведите название:")
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = cancelKB()
	sent, _ := b.api.Send(msg)
	b.pending[chatID] = &pendingTask{
		state:     stateTitle,
		messageID: sent.MessageID,
	}
}

func (b *Bot) handleAddInput(ctx context.Context, msg *tgbotapi.Message, userID int64, chatID int64, p *pendingTask) {
	b.api.Request(tgbotapi.NewDeleteMessage(chatID, msg.MessageID))
	text := msg.Text

	switch p.state {
	case stateTitle:
		p.title = text
		if len(p.title) < 3 || len(p.title) > 120 {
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
		if text != "нет" {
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
			task.Title, task.Urgency, task.Complexity, task.Motivation, deadline,
		), nil)
	}
}

func (b *Bot) sendWeek(ctx context.Context, userID int64, chatID int64, weekStart time.Time) {
	text, kb := b.renderWeek(ctx, userID, weekStart)
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = kb
	b.api.Send(msg)
}

func (b *Bot) editToWeek(ctx context.Context, q *tgbotapi.CallbackQuery, userID int64, weekStart time.Time) {
	text, kb := b.renderWeek(ctx, userID, weekStart)
	b.editTextMsg(q.Message.Chat.ID, q.Message.MessageID, text, &kb)
}

func (b *Bot) editToDay(ctx context.Context, q *tgbotapi.CallbackQuery, userID int64, date time.Time) {
	text, kb := b.renderDay(ctx, userID, date)
	b.editTextMsg(q.Message.Chat.ID, q.Message.MessageID, text, &kb)
}

func (b *Bot) renderWeek(ctx context.Context, userID int64, weekStart time.Time) (string, tgbotapi.InlineKeyboardMarkup) {
	tasks, _ := b.tasks.GetAllByUserID(ctx, userID)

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
			sb.WriteString("<blockquote>")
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

	return sb.String(), kb
}

func (b *Bot) renderDay(ctx context.Context, userID int64, date time.Time) (string, tgbotapi.InlineKeyboardMarkup) {
	tasks, _ := b.tasks.GetAllByUserID(ctx, userID)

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

	return sb.String(), kb
}

func (b *Bot) sendTaskPicker(ctx context.Context, userID int64, chatID int64, mode string) {
	tasks, _ := b.tasks.GetAllByUserID(ctx, userID)

	var available []domain.Task
	for _, t := range tasks {
		if mode == "done" && t.Status != domain.StatusDone {
			available = append(available, t)
		} else if mode == "delete" {
			available = append(available, t)
		}
	}

	if len(available) == 0 {
		if mode == "done" {
			b.sendToChat(chatID, "🎉 Нет активных задач — нечего отмечать!")
		} else {
			b.sendToChat(chatID, "📭 Задач нет — нечего удалять!")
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
		label := fmt.Sprintf("%s %s", urgencyIcon(t.Urgency), t.Title)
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
	b.api.Send(msg)
}

func (b *Bot) markDone(ctx context.Context, userID int64, id int64) {
	task, _ := b.tasks.GetByID(ctx, id, userID)
	task.Status = domain.StatusDone
	b.tasks.Update(ctx, task)
	middleware.GlobalBroadcaster.SendUpdate()
}

func (b *Bot) deleteTask(ctx context.Context, userID int64, id int64) {
	b.tasks.Delete(ctx, id, userID)
	middleware.GlobalBroadcaster.SendUpdate()
}

func (b *Bot) sendToChat(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	b.api.Send(msg)
}

func (b *Bot) editTextMsg(chatID int64, messageID int, text string, kb *tgbotapi.InlineKeyboardMarkup) {
	edit := tgbotapi.NewEditMessageText(chatID, messageID, text)
	edit.ParseMode = "HTML"
	edit.ReplyMarkup = kb
	b.api.Send(edit)
}

func (b *Bot) deleteCmdMsg(chatID int64) {
	if msgID, ok := b.lastCmdMsg[chatID]; ok {
		b.api.Request(tgbotapi.NewDeleteMessage(chatID, msgID))
		delete(b.lastCmdMsg, chatID)
	}
}

func (b *Bot) answer(q *tgbotapi.CallbackQuery, text string) {
	b.api.Request(tgbotapi.NewCallback(q.ID, text))
}

func parseID(data string) int64 {
	parts := strings.Split(data, ":")
	id, _ := strconv.ParseInt(parts[len(parts)-1], 10, 64)
	return id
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
	sb.WriteString(fmt.Sprintf("— %s <b>%s</b> %s\n", statusIcon(t), t.Title, urgencyIcon(t.Urgency)))
	sb.WriteString("<blockquote>")
	sb.WriteString(fmt.Sprintf("🧠 Сложность %d\n", t.Complexity))
	sb.WriteString(fmt.Sprintf("🔥 Мотивация %d\n", t.Motivation))
	if t.Deadline != nil {
		sb.WriteString(fmt.Sprintf("🚧 %s\n", t.Deadline.Format("02.01")))
	}
	if t.Description != "" {
		sb.WriteString("💬 " + t.Description + "\n")
	}
	sb.WriteString("</blockquote>\n\n")
	return sb.String()
}

func formatTasksShort(tasks []domain.Task) string {
	var sb strings.Builder
	for _, t := range tasks {
		sb.WriteString(fmt.Sprintf("— %s <b>%s</b> %s\n", statusIcon(t), t.Title, urgencyIcon(t.Urgency)))
		sb.WriteString(fmt.Sprintf("   🧠%d · 🔥%d\n\n", t.Complexity, t.Motivation))
	}
	return sb.String()
}

func statusIcon(t domain.Task) string {
	if t.Status == domain.StatusDone {
		return "🏁"
	}
	return "🚩"
}

func urgencyIcon(u int) string {
	switch {
	case u >= 5:
		return "🔴"
	case u >= 4:
		return "🟠"
	case u >= 3:
		return "🟡"
	default:
		return "🟢"
	}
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
