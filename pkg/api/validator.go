package api

import (
	"errors"
	"fmt"
	"time"

	"final-project-tdp/pkg/db"
)

func validateTask(task *db.Task, isNew bool) error {

	if !isNew && task.ID == "" {
		return errors.New("отсутствует id")
	}

	if task.Title == "" {
		return errors.New("отсутствует заголовок")
	}

	now := time.Now()
	nowDate := now.Format(dateFormat)

	if task.Date == "" {
		task.Date = nowDate
	}

	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return errors.New("некорректная дата")
	}
	taskDate := t.Format(dateFormat)

	if task.Repeat == "" {
		task.Date = nowDate
	} else {
		if taskDate != nowDate {
			next, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return fmt.Errorf("ошибка расчета следующей даты: %w", err)
			}
			task.Date = next
		}
	}

	return nil
}
