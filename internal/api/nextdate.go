package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"
const YearsInOneYear = 1

func NextDate(now time.Time, dstart, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("param repeat must be set")
	}

	date, err := time.Parse(DateFormat, dstart)

	if err != nil {
		return "", fmt.Errorf("parse dstart: %w", err)
	}

	parts := strings.Split(repeat, " ")

	switch parts[0] {
	case "d":
		return nextDay(date, now, parts)
	case "y":
		return nextYear(date, now, parts)
	default:
		return "", fmt.Errorf("unsupport format repeat: %q", repeat)
	}
}

func afterNow(date, now time.Time) bool {
	return date.Format("20060102") > now.Format("20060102") // учитывеем только даты
}

func nextDay(date, now time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("incorrect days interval")
	}

	numberDays, err := strconv.Atoi(parts[1])

	if err != nil {
		return "", fmt.Errorf("failed conv days %q, %w", parts[1], err)
	}

	if numberDays < 1 || numberDays > 400 {
		return "", fmt.Errorf("incorrect days value %d(want range 1 to 400)", numberDays)
	}

	for {
		date = date.AddDate(0, 0, numberDays)
		if afterNow(date, now) {
			break
		}
	}

	return date.Format(DateFormat), nil
}

func nextYear(date, now time.Time, parts []string) (string, error) {
	if len(parts) != 1 {
		return "", errors.New("incorrect param y")
	}

	for {
		date = date.AddDate(YearsInOneYear, 0, 0)
		if afterNow(date, now) {
			break
		}
	}

	return date.Format(DateFormat), nil
}
