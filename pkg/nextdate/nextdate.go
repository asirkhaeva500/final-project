package nextdate

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat rule is empty")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	if strings.HasPrefix(repeat, "d ") {
		return handleDayRule(date, repeat)
	}
	if repeat == "y" {
		return handleYearRule(date)
	}
	if strings.HasPrefix(repeat, "w ") {
		return handleWeekRule(date, repeat)
	}
	if strings.HasPrefix(repeat, "m ") {
		return handleMonthRule(date, repeat)
	}
	return "", errors.New("unknown repeat rule")
}

func handleDayRule(date time.Time, repeat string) (string, error) {
	parts := strings.Split(repeat, " ")
	if len(parts) != 2 {
		return "", errors.New("invalid day rule")
	}
	ndays, err := strconv.Atoi(parts[1])
	if err != nil || ndays <= 0 {
		return "", errors.New("invalid day count")
	}
	return date.AddDate(0, 0, ndays).Format(dateFormat), nil
}

func handleYearRule(date time.Time) (string, error) {
	next := date.AddDate(1, 0, 0)
	return next.Format(dateFormat), nil
}

func handleWeekRule(date time.Time, repeat string) (string, error) {
	parts := strings.Split(repeat, " ")
	if len(parts) != 2 {
		return "", errors.New("invalid week rule")
	}
	weekdays := strings.Split(parts[1], ",")
	if len(weekdays) == 0 {
		return "", errors.New("no weekdays specified")
	}
	var days []int
	for _, wd := range weekdays {
		d, err := strconv.Atoi(wd)
		if err != nil || d < 1 || d > 7 {
			return "", errors.New("invalid weekday")
		}
		days = append(days, d)
	}

	next := date
	for i := 1; i <= 7; i++ {
		next = next.AddDate(0, 0, 1)
		wday := int(next.Weekday())
		if wday == 0 {
			wday = 7
		}
		for _, d := range days {
			if wday == d {
				return next.Format(dateFormat), nil
			}
		}
	}
	return "", errors.New("no matching weekday found")
}

func handleMonthRule(date time.Time, repeat string) (string, error) {
	parts := strings.Split(repeat, " ")
	if len(parts) < 2 {
		return "", errors.New("invalid month rule")
	}
	monthdays := strings.Split(parts[1], ",")
	if len(monthdays) == 0 {
		return "", errors.New("no monthdays specified")
	}
	var days []int
	for _, md := range monthdays {
		d, err := strconv.Atoi(md)
		if err != nil || d < 1 || d > 31 {
			return "", errors.New("invalid monthday")
		}
		days = append(days, d)
	}

	next := date.AddDate(0, 1, 0)
	for _, d := range days {
		if d <= daysInMonth(next.Year(), next.Month()) {
			return time.Date(next.Year(), next.Month(), d, 0, 0, 0, 0, time.UTC).Format(dateFormat), nil
		}
	}
	return "", errors.New("no valid monthday found")
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
