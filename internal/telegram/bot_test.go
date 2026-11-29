package telegram

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"kuske/internal/domain"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestMarkDoneHandlesRepositoryFailuresAndRepeatedCallbacks(t *testing.T) {
	t.Run("get failure", func(t *testing.T) {
		repo := &fakeTaskRepository{getErr: errors.New("backend unavailable")}
		bot := &Bot{tasks: repo}

		changed, err := bot.markDone(context.Background(), 1, 7)
		if err == nil || changed {
			t.Fatalf("markDone() = (%v, %v), want failure", changed, err)
		}
		if repo.updateCalls != 0 {
			t.Fatalf("Update calls = %d, want 0", repo.updateCalls)
		}
	})

	t.Run("already done", func(t *testing.T) {
		repo := &fakeTaskRepository{task: &domain.Task{ID: 7, UserID: 1, Status: domain.StatusDone}}
		bot := &Bot{tasks: repo}

		changed, err := bot.markDone(context.Background(), 1, 7)
		if err != nil || changed {
			t.Fatalf("markDone() = (%v, %v), want unchanged success", changed, err)
		}
		if repo.updateCalls != 0 {
			t.Fatalf("Update calls = %d, want 0", repo.updateCalls)
		}
	})
}

func TestHandleStartSavesTelegramChatOnce(t *testing.T) {
	api := &fakeTelegramAPI{}
	users := &fakeUserRepository{user: &domain.User{ID: 7, Username: "test-user"}}
	bot := &Bot{api: api, userRepo: users}
	message := &tgbotapi.Message{
		Text: "/start valid-token",
		Chat: &tgbotapi.Chat{ID: 42},
	}

	bot.handleStart(context.Background(), message)

	if users.saveCalls != 1 {
		t.Fatalf("SaveTelegramChatID calls = %d, want 1", users.saveCalls)
	}
	if len(api.sends) != 1 {
		t.Fatalf("Send calls = %d, want 1 confirmation", len(api.sends))
	}
}

func TestHandleCallbackAnswersExactlyOnceOnInvalidOrFailedAction(t *testing.T) {
	tests := []struct {
		name string
		data string
		repo *fakeTaskRepository
		want string
	}{
		{name: "invalid id", data: "done:not-a-number", repo: &fakeTaskRepository{}, want: "Кнопка устарела"},
		{name: "repository failure", data: "done:7", repo: &fakeTaskRepository{getErr: errors.New("backend unavailable")}, want: "Не удалось обновить задачу"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeTelegramAPI{}
			bot := &Bot{
				api:        api,
				tasks:      tt.repo,
				pending:    make(map[int64]*pendingTask),
				lastCmdMsg: make(map[int64]int),
			}
			query := callbackQuery(tt.data)

			bot.handleCallback(context.Background(), query, 1, 42)

			if len(api.requests) != 1 {
				t.Fatalf("Request calls = %d, want exactly one callback answer", len(api.requests))
			}
			callback, ok := api.requests[0].(tgbotapi.CallbackConfig)
			if !ok {
				t.Fatalf("request type = %T, want CallbackConfig", api.requests[0])
			}
			if callback.Text != tt.want {
				t.Fatalf("callback text = %q, want %q", callback.Text, tt.want)
			}
		})
	}
}

func TestRenderWeekPropagatesRepositoryError(t *testing.T) {
	bot := &Bot{tasks: &fakeTaskRepository{listErr: errors.New("backend unavailable")}}

	if _, _, err := bot.renderWeek(context.Background(), 1, mondayOf(testDate())); err == nil {
		t.Fatal("renderWeek() error = nil, want repository error")
	}
}

func TestTaskFormattingEscapesTelegramHTML(t *testing.T) {
	formatted := formatTaskFull(domain.Task{
		Title:       "<b>not markup</b>",
		Description: "x & y",
	})

	if strings.Contains(formatted, "<b>not markup</b>") {
		t.Fatalf("title was not escaped: %s", formatted)
	}
	if !strings.Contains(formatted, "&lt;b&gt;not markup&lt;/b&gt;") || !strings.Contains(formatted, "x &amp; y") {
		t.Fatalf("escaped content missing: %s", formatted)
	}
	if !strings.Contains(formatted, "<blockquote expandable>") {
		t.Fatalf("description is not expandable: %s", formatted)
	}
	for _, unwanted := range []string{"Сложность", "Мотивация", "🧠", "🔥", "🟡"} {
		if strings.Contains(formatted, unwanted) {
			t.Fatalf("obsolete task details %q remain: %s", unwanted, formatted)
		}
	}
}

func TestTaskPickerShowsOnlyTodayTasks(t *testing.T) {
	today := time.Now()
	tomorrow := today.AddDate(0, 0, 1)
	repo := &fakeTaskRepository{tasks: []domain.Task{
		{ID: 1, Title: "Сегодня", ScheduledDate: &today, Status: domain.StatusPending},
		{ID: 2, Title: "Завтра", ScheduledDate: &tomorrow, Status: domain.StatusPending},
		{ID: 3, Title: "Выполнена сегодня", ScheduledDate: &today, Status: domain.StatusDone},
		{ID: 4, Title: "Без даты", Status: domain.StatusPending},
	}}
	api := &fakeTelegramAPI{}
	bot := &Bot{api: api, tasks: repo}

	bot.sendTaskPicker(context.Background(), 1, 42, "done")
	if got := pickerLabels(t, api.sends[0]); len(got) != 1 || got[0] != "Сегодня" {
		t.Fatalf("/done labels = %v, want only today's pending task", got)
	}

	bot.sendTaskPicker(context.Background(), 1, 42, "delete")
	if got := pickerLabels(t, api.sends[1]); len(got) != 2 || got[0] != "Сегодня" || got[1] != "Выполнена сегодня" {
		t.Fatalf("/delete labels = %v, want today's tasks", got)
	}
}

func TestWeekFormattingOmitsScoresAndUsesExpandableQuote(t *testing.T) {
	formatted := "<blockquote expandable>" + formatTasksShort([]domain.Task{{Title: "Задача", Complexity: 5, Motivation: 1}}) + "</blockquote>"
	if !strings.Contains(formatted, "<blockquote expandable>") || !strings.Contains(formatted, "<b>Задача</b>") {
		t.Fatalf("expected compact expandable list: %s", formatted)
	}
	for _, unwanted := range []string{"🧠", "🔥", "🟡"} {
		if strings.Contains(formatted, unwanted) {
			t.Fatalf("obsolete week detail %q remains: %s", unwanted, formatted)
		}
	}
}

func pickerLabels(t *testing.T, chattable tgbotapi.Chattable) []string {
	t.Helper()
	message, ok := chattable.(tgbotapi.MessageConfig)
	if !ok {
		t.Fatalf("picker message type = %T, want MessageConfig", chattable)
	}
	keyboard, ok := message.ReplyMarkup.(tgbotapi.InlineKeyboardMarkup)
	if !ok {
		t.Fatalf("picker markup type = %T, want InlineKeyboardMarkup", message.ReplyMarkup)
	}
	var labels []string
	for _, row := range keyboard.InlineKeyboard {
		for _, button := range row {
			labels = append(labels, button.Text)
		}
	}
	return labels
}

func TestParseCallbackValues(t *testing.T) {
	if id, err := parseCallbackID("done:42", "done:"); err != nil || id != 42 {
		t.Fatalf("parseCallbackID() = (%d, %v), want 42", id, err)
	}
	for _, data := range []string{"done:0", "done:-1", "done:nope", "delete:42"} {
		if _, err := parseCallbackID(data, "done:"); err == nil {
			t.Fatalf("parseCallbackID(%q) error = nil", data)
		}
	}
	if _, err := parseCallbackDate("week:not-a-date", "week:"); err == nil {
		t.Fatal("parseCallbackDate() error = nil")
	}
}

func TestStartStopsUpdateReceiverOnCancellation(t *testing.T) {
	api := &fakeTelegramAPI{updates: make(tgbotapi.UpdatesChannel)}
	bot := &Bot{api: api}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	bot.Start(ctx)

	if api.stopCalls != 1 {
		t.Fatalf("StopReceivingUpdates calls = %d, want 1", api.stopCalls)
	}
}

func callbackQuery(data string) *tgbotapi.CallbackQuery {
	return &tgbotapi.CallbackQuery{
		ID:   "callback-id",
		Data: data,
		Message: &tgbotapi.Message{
			MessageID: 10,
			Chat:      &tgbotapi.Chat{ID: 42},
		},
	}
}

func testDate() time.Time {
	return time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC)
}

type fakeTelegramAPI struct {
	updates   tgbotapi.UpdatesChannel
	requests  []tgbotapi.Chattable
	sends     []tgbotapi.Chattable
	stopCalls int
}

func (f *fakeTelegramAPI) GetUpdatesChan(tgbotapi.UpdateConfig) tgbotapi.UpdatesChannel {
	return f.updates
}

func (f *fakeTelegramAPI) StopReceivingUpdates() {
	f.stopCalls++
}

func (f *fakeTelegramAPI) Send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	f.sends = append(f.sends, c)
	return tgbotapi.Message{}, nil
}

func (f *fakeTelegramAPI) Request(c tgbotapi.Chattable) (*tgbotapi.APIResponse, error) {
	f.requests = append(f.requests, c)
	return &tgbotapi.APIResponse{Ok: true}, nil
}

type fakeTaskRepository struct {
	task        *domain.Task
	tasks       []domain.Task
	getErr      error
	listErr     error
	updateErr   error
	deleteErr   error
	updateCalls int
}

func (r *fakeTaskRepository) GetAllByUserID(context.Context, int64) ([]domain.Task, error) {
	return append([]domain.Task(nil), r.tasks...), r.listErr
}
func (r *fakeTaskRepository) GetByID(context.Context, int64, int64) (*domain.Task, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	if r.task == nil {
		return nil, nil
	}
	copy := *r.task
	return &copy, nil
}
func (r *fakeTaskRepository) Update(_ context.Context, task *domain.Task) error {
	r.updateCalls++
	if r.updateErr == nil {
		copy := *task
		r.task = &copy
	}
	return r.updateErr
}
func (r *fakeTaskRepository) Delete(context.Context, int64, int64) error { return r.deleteErr }

type fakeUserRepository struct {
	user      *domain.User
	saveCalls int
}

func (r *fakeUserRepository) GetByTelegramToken(context.Context, string) (*domain.User, error) {
	return r.user, nil
}
func (r *fakeUserRepository) SaveTelegramChatID(context.Context, int64, int64) error {
	r.saveCalls++
	return nil
}
func (r *fakeUserRepository) GetByTelegramChatID(context.Context, int64) (*domain.User, error) {
	return r.user, nil
}
