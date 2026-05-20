package service

import (
	"kuske/internal/domain"
	"time"
)

const (
	maxLoadPerDay = 15
	horizonDays   = 21
)

func SchedulerService(tasks []domain.Task, now time.Time) []domain.Task {
	nextMonday := nextWeekStart(now)

	var toSchedule []domain.Task
	result := make([]domain.Task, 0, len(tasks))

	for _, t := range tasks {
		if t.ManuallyPlaced || t.Status == domain.StatusDone {
			result = append(result, t)
		} else {
			toSchedule = append(toSchedule, t)
		}
	}

	for i := 1; i < len(toSchedule); i++ {
		for j := i; j > 0; j-- {
			if toSchedule[j].Score(now) > toSchedule[j-1].Score(now) {
				toSchedule[j], toSchedule[j-1] = toSchedule[j-1], toSchedule[j]
			}
		}
	}

	load := map[string]int{}

	for _, t := range result {
		if t.ScheduledDate != nil {
			key := t.ScheduledDate.Format("2006-01-02")
			load[key] += t.Complexity
		}
	}

	for i := range toSchedule {
		date := findBestDay(load, nextMonday, horizonDays)
		if date == nil {
			result = append(result, toSchedule[i])
			continue
		}
		toSchedule[i].ScheduledDate = date
		key := date.Format("2006-01-02")
		load[key] += toSchedule[i].Complexity
		result = append(result, toSchedule[i])
	}

	return result
}

func findBestDay(load map[string]int, start time.Time, horizon int) *time.Time {
	bestDay := (*time.Time)(nil)
	bestLoad := maxLoadPerDay + 1

	for i := 0; i < horizon; i++ {
		d := start.AddDate(0, 0, i)
		key := d.Format("2006-01-02")
		dayLoad := load[key]

		if dayLoad < bestLoad {
			bestLoad = dayLoad
			t := d
			bestDay = &t
		}
	}

	if bestLoad >= maxLoadPerDay {
		return nil
	}
	return bestDay
}

func nextWeekStart(now time.Time) time.Time {
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	daysUntilNextMonday := 8 - weekday
	next := now.AddDate(0, 0, daysUntilNextMonday)
	return time.Date(next.Year(), next.Month(), next.Day(), 0, 0, 0, 0, time.UTC)
}
