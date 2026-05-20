package domain

import "time"

type TaskStatus string

const (
	StatusPending TaskStatus = "pending"
	StatusDone    TaskStatus = "done"
	StatusSkipped TaskStatus = "skipped"
)

type Task struct {
	ID             int64      `json:"id"              db:"id"`
	UserID         int64      `json:"user_id"         db:"user_id"`
	Title          string     `json:"title"           db:"title"`
	Description    string     `json:"description"     db:"description"`
	Urgency        int        `json:"urgency"         db:"urgency"`
	Complexity     int        `json:"complexity"      db:"complexity"`
	Motivation     int        `json:"motivation"      db:"motivation"`
	Deadline       *time.Time `json:"deadline"        db:"deadline"`
	ScheduledDate  *time.Time `json:"scheduled_date"  db:"scheduled_date"`
	Status         TaskStatus `json:"status"          db:"status"`
	ManuallyPlaced bool       `json:"manually_placed" db:"manually_placed"`
	CreatedAt      time.Time  `json:"created_at"      db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"      db:"updated_at"`
}

func (t Task) Score(now time.Time) float64 {
	score := float64(t.Urgency) * 2.0
	score += float64(t.Complexity) * 0.5
	if t.Deadline != nil {
		daysLeft := t.Deadline.Sub(now).Hours() / 24
		if daysLeft > 0 {
			score += 14.0 - daysLeft
		} else {
			score += 20.0
		}
	}
	return score
}
