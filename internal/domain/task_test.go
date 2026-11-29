package domain

import (
	"testing"
	"time"
)

func TestScoreGivesOverdueTaskAdditionalWeight(t *testing.T) {
	now := time.Date(2026, time.November, 29, 12, 0, 0, 0, time.UTC)
	deadline := now.Add(-24 * time.Hour)
	task := Task{
		Urgency:    3,
		Complexity: 3,
		Deadline:   &deadline,
	}

	const want = 27.5
	if got := task.Score(now); got != want {
		t.Fatalf("Score() = %v, want %v", got, want)
	}
}
