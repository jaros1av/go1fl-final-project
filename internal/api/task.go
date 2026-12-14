package api

import (
	"fmt"
	"time"

	"github.com/jaros1av/final-project/internal/db"
)

func CheckDate(task *db.Task) error {
	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(DateFormat)
	}

	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("parse task date: %w", err)
	}

	var nextDate string
	if task.Repeat != "" {
		nextDate, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
	}

	if afterNow(now, t) {
		if task.Repeat != "" {
			task.Date = nextDate
		} else {
			task.Date = now.Format(DateFormat)
		}
	}

	return nil
}
