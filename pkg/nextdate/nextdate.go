package nextdate

import (
	"errors"
	"sort"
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
		return handleDayRule(now, date, repeat)
	}
	if repeat == "y" {
		return handleYearRule(now, date)
	}
	if strings.HasPrefix(repeat, "w ") {
		return handleWeekRule(now, date, repeat)
	}
	if strings.HasPrefix(repeat, "m ") {
		return handleMonthRule(now, date, repeat)
	}
	return "", errors.New("unknown repeat rule")
}

func handleDayRule(now, date time.Time, repeat string) (string, error) {
	parts := strings.Split(repeat, " ")
	if len(parts) != 2 {
		return "", errors.New("invalid day rule")
	}
	ndays, err := strconv.Atoi(parts[1])
	if err != nil || ndays <= 0 || ndays > 400 {
		return "", errors.New("invalid day count")
	}

	next := date.AddDate(0, 0, ndays)
	for !next.After(now) {
		next = next.AddDate(0, 0, ndays)
	}
	return next.Format(dateFormat), nil
}

func handleYearRule(now, date time.Time) (string, error) {
	next := date.AddDate(1, 0, 0)
	for !next.After(now) {
		next = next.AddDate(1, 0, 0)
	}
	return next.Format(dateFormat), nil
}

func handleWeekRule(now, date time.Time, repeat string) (string, error) {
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

	next := now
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

func handleMonthRule(now, date time.Time, repeat string) (string, error) {
	parts := strings.Split(repeat, " ")
	if len(parts) < 2 {
		return "", errors.New("invalid month rule")
	}

	dayStrs := strings.Split(parts[1], ",")
	if len(dayStrs) == 0 {
		return "", errors.New("no monthdays specified")
	}
	var days []int
	for _, md := range dayStrs {
		d, err := strconv.Atoi(md)
		if err != nil || d == 0 || d < -2 || d > 31 {
			return "", errors.New("invalid monthday")
		}
		days = append(days, d)
	}

	var months []int
	if len(parts) >= 3 {
		monthStrs := strings.Split(parts[2], ",")
		for _, ms := range monthStrs {
			m, err := strconv.Atoi(ms)
			if err != nil || m < 1 || m > 12 {
				return "", errors.New("invalid month")
			}
			months = append(months, m)
		}
	}

	startDate := date
	if !date.After(now) {
		startDate = now
	}

	endDate := now.AddDate(2, 0, 0)

	currentMonth := time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)

	for currentMonth.Before(endDate) || currentMonth.Equal(endDate) {
		year := currentMonth.Year()
		month := int(currentMonth.Month())

		if len(months) > 0 {
			monthValid := false
			for _, m := range months {
				if month == m {
					monthValid = true
					break
				}
			}
			if !monthValid {

				currentMonth = time.Date(year, time.Month(month+1), 1, 0, 0, 0, 0, time.UTC)
				continue
			}
		}

		daysThisMonth := daysInMonth(year, time.Month(month))
		actualDays := make([]int, 0)
		for _, d := range days {
			actual := d
			if d < 0 {
				actual = daysThisMonth + d + 1
			}
			if actual >= 1 && actual <= daysThisMonth {
				actualDays = append(actualDays, actual)
			}
		}

		if len(actualDays) == 0 {
			currentMonth = time.Date(year, time.Month(month+1), 1, 0, 0, 0, 0, time.UTC)
			continue
		}

		sort.Ints(actualDays)

		for _, day := range actualDays {
			candidate := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
			if candidate.After(now) && candidate.After(date) {
				return candidate.Format(dateFormat), nil
			}
		}

		currentMonth = time.Date(year, time.Month(month+1), 1, 0, 0, 0, 0, time.UTC)
	}

	return "", errors.New("no valid monthday found")
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
