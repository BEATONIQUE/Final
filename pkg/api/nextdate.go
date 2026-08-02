package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowRaw := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	now, err := time.Parse(dateFormat, nowRaw)
	if err != nil {
		http.Error(w, "некорректная дата", http.StatusBadRequest)
		return
	}
	nextDate, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write([]byte(nextDate))
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	startDate, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", errors.New("некорректная дата")
	}

	parts := strings.Split(repeat, " ")

	if len(parts) < 2 && parts[0] != "y" {
		return "", errors.New("интервал не указан")
	}

	nextDate := startDate

	switch parts[0] {
	case "d":

		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", err
		}

		if interval <= 0 {
			return "", errors.New("интервал должен быть больше нуля")
		}

		if interval > 400 {
			return "", errors.New("интервал не может быть более 400 дней")
		}

		for {
			nextDate = nextDate.AddDate(0, 0, interval)
			if afterNow(nextDate, now) {
				break
			}
		}

	case "w":

		weekDaysStr := strings.Split(parts[1], ",")
		weekDaysMap := make(map[int]bool)

		for _, v := range weekDaysStr {

			wd, err := strconv.Atoi(v)
			if err != nil {
				return "", err
			}

			if wd < 1 || wd > 7 {
				return "", errors.New("некорректный день недели")
			}
			weekDaysMap[wd] = true
		}

		for {
			nextDate = nextDate.AddDate(0, 0, 1)
			if !afterNow(nextDate, now) {
				continue
			}

			weekDay := int(nextDate.Weekday())
			if weekDay == 0 {
				weekDay = 7
			}
			if weekDaysMap[weekDay] {
				break
			}
		}

	case "m":

		var complex bool
		var daysMap map[int]bool
		var monthsMap map[int]bool

		if len(parts) > 2 {
			complex = true
		}

		daysStr := strings.Split(parts[1], ",")
		daysMap = make(map[int]bool)

		for _, v := range daysStr {

			day, err := strconv.Atoi(v)
			if err != nil {
				return "", err
			}

			if day == 0 || day < -2 || day > 31 {
				return "", errors.New("некорректный день")
			}

			daysMap[day] = true
		}

		if complex {

			monthsStr := strings.Split(parts[2], ",")
			monthsMap = make(map[int]bool)

			for _, v := range monthsStr {

				month, err := strconv.Atoi(v)
				if err != nil {
					return "", err
				}

				if month < 1 || month > 12 {
					return "", errors.New("некорректный месяц")
				}

				monthsMap[month] = true
			}
		}

		for {
			nextDate = nextDate.AddDate(0, 0, 1)
			if !afterNow(nextDate, now) {
				continue
			}

			year, month, day := nextDate.Date()
			dim := daysInMonth(year, month)

			if daysMap[-1] == true && day == dim {
				break
			}

			if daysMap[-2] == true && day == dim-1 {
				break
			}

			if !complex {
				if daysMap[day] {
					break
				}
			} else {
				if daysMap[day] && monthsMap[int(month)] {
					break
				}
			}
		}

	case "y":
		for {
			nextDate = nextDate.AddDate(1, 0, 0)
			if afterNow(nextDate, now) {
				break
			}
		}

	default:
		return "", errors.New("данный формат не поддерживается")

	}

	nextDateStr := nextDate.Format(dateFormat)
	return nextDateStr, nil
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
