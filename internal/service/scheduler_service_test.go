package service

import (
	"testing"
	"time"

	"kuske/internal/domain"
)

func TestSchedulerServiceRespectsDailyLoadLimit(t *testing.T) {
	now := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	monday := time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC)

	tasks := []domain.Task{
		{ID: 1, Complexity: 13, ScheduledDate: &monday, ManuallyPlaced: true, Status: domain.StatusPending},
		{ID: 2, Urgency: 5, Complexity: 3, Motivation: 3, Status: domain.StatusPending},
	}

	result := SchedulerService(tasks, now)
	scheduled := findTask(t, result, 2)
	if scheduled.ScheduledDate == nil {
		t.Fatal("task was not scheduled")
	}
	want := monday.AddDate(0, 0, 1)
	if !scheduled.ScheduledDate.Equal(want) {
		t.Fatalf("scheduled date = %s, want %s", scheduled.ScheduledDate, want)
	}
}

func TestSchedulerServiceLeavesTaskUnscheduledWhenHorizonIsFull(t *testing.T) {
	now := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	monday := nextWeekStart(now)
	tasks := make([]domain.Task, 0, horizonDays+1)

	for i := 0; i < horizonDays; i++ {
		date := monday.AddDate(0, 0, i)
		tasks = append(tasks, domain.Task{
			ID:             int64(i + 1),
			Complexity:     maxLoadPerDay,
			ScheduledDate:  &date,
			ManuallyPlaced: true,
			Status:         domain.StatusPending,
		})
	}
	tasks = append(tasks, domain.Task{ID: 100, Urgency: 3, Complexity: 1, Motivation: 3, Status: domain.StatusPending})

	result := SchedulerService(tasks, now)
	if task := findTask(t, result, 100); task.ScheduledDate != nil {
		t.Fatalf("task scheduled outside available capacity: %s", task.ScheduledDate)
	}
}

func TestSchedulerServiceDoesNotRescheduleDoneTask(t *testing.T) {
	now := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	tasks := []domain.Task{{ID: 1, Complexity: 3, Status: domain.StatusDone}}

	result := SchedulerService(tasks, now)
	if task := findTask(t, result, 1); task.ScheduledDate != nil {
		t.Fatalf("done task was scheduled: %s", task.ScheduledDate)
	}
}

func TestNextWeekStartAlwaysReturnsFollowingMonday(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{
			name: "from Sunday",
			now:  time.Date(2026, time.November, 29, 18, 0, 0, 0, time.UTC),
			want: time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "from Monday",
			now:  time.Date(2026, time.November, 30, 8, 0, 0, 0, time.UTC),
			want: time.Date(2026, time.December, 7, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextWeekStart(tt.now); !got.Equal(tt.want) {
				t.Fatalf("nextWeekStart() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestOrderTasksForDisplayAlternatesMotivationWithinDay(t *testing.T) {
	monday := time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC)
	tuesday := monday.AddDate(0, 0, 1)
	tasks := []domain.Task{
		{ID: 1, Motivation: 4, ScheduledDate: &monday},
		{ID: 2, Motivation: 1, ScheduledDate: &monday},
		{ID: 3, Motivation: 5, ScheduledDate: &monday},
		{ID: 4, Motivation: 2, ScheduledDate: &monday},
		{ID: 5, Motivation: 3, ScheduledDate: &tuesday},
	}

	ordered := OrderTasksForDisplay(tasks)
	want := []int64{2, 3, 4, 1, 5}
	if len(ordered) != len(want) {
		t.Fatalf("ordered tasks length = %d, want %d", len(ordered), len(want))
	}
	for i, id := range want {
		if ordered[i].ID != id {
			t.Fatalf("ordered[%d].ID = %d, want %d", i, ordered[i].ID, id)
		}
	}
}

func findTask(t *testing.T, tasks []domain.Task, id int64) domain.Task {
	t.Helper()
	for _, task := range tasks {
		if task.ID == id {
			return task
		}
	}
	t.Fatalf("task %d not found", id)
	return domain.Task{}
}
