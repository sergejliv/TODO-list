package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func afterNow(a, b time.Time) bool {
	yearA, monthA, dayA := a.Date()
	yearB, monthB, dayB := b.Date()

	dateA := time.Date(yearA, monthA, dayA, 0, 0, 0, 0, time.UTC)
	dateB := time.Date(yearB, monthB, dayB, 0, 0, 0, 0, time.UTC)

	return dateA.After(dateB)
}

func handleYearly(now time.Time, date time.Time) (string, error) {
	next := date
	next = next.AddDate(1, 0, 0)

	for !afterNow(next, now) {
		next = next.AddDate(1, 0, 0)
	}
	return next.Format("20060102"), nil
}

func handleDaily(now time.Time, date time.Time, intervalStr string) (string, error) {
	interval, err := strconv.Atoi(intervalStr)
	if err != nil {
		return "", fmt.Errorf("некорректный интервал: %w", err)
	}

	if interval <= 0 || interval > 400 {
		return "", fmt.Errorf("интервал должен быть от 1 до 400")
	}

	next := date
	next = next.AddDate(0, 0, interval)

	for !afterNow(next, now) {
		next = next.AddDate(0, 0, interval)
	}
	return next.Format("20060102"), nil
}

func NextDate(now time.Time, dateStr string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("пустое правило повторения")
	}

	date, err := time.Parse("20060102", dateStr)
	if err != nil {
		return "", fmt.Errorf("некорректный формат даты: %w", err)
	}

	parts := strings.Split(repeat, " ")
	if len(parts) == 0 {
		return "", fmt.Errorf("некорректный формат правила")
	}

	switch parts[0] {
	case "y":
		return handleYearly(now, date)
	case "d":
		if len(parts) < 2 {
			return "", fmt.Errorf("не указан интервал для d")
		}
		return handleDaily(now, date, parts[1])
	default:
		return "", fmt.Errorf("неподдерживаемый формат правила: %s", parts[0])
	}
}

func ValidateAndAdjustDate(now time.Time, dateStr string, repeat string) (string, error) {
	if dateStr == "" {
		dateStr = now.Format("20060102")
	}

	date, err := time.Parse("20060102", dateStr)
	if err != nil {
		return "", fmt.Errorf("некорректный формат даты")
	}

	if repeat != "" {
		_, err := NextDate(now, dateStr, repeat)
		if err != nil {
			return "", err
		}
	}

	if date.Before(now) && date.Format("20060102") != now.Format("20060102") {
		if repeat == "" {
			return now.Format("20060102"), nil
		} else {
			next, err := NextDate(now, dateStr, repeat)
			if err != nil {
				return "", err
			}
			return next, nil
		}
	}

	return dateStr, nil
}
