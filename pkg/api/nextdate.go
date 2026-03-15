package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func normalizeDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func afterNow(date, now time.Time) bool {
	return normalizeDate(date).After(normalizeDate(now))
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("empty repeat")
	}

	now = normalizeDate(now)

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}
	date = normalizeDate(date)

	parts := strings.Split(repeat, " ")
	if len(parts) == 0 {
		return "", errors.New("invalid repeat")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("invalid repeat format")
		}

		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", errors.New("invalid day interval")
		}
		if days < 1 || days > 400 {
			return "", errors.New("invalid day interval")
		}

		date = date.AddDate(0, 0, days)
		for !afterNow(date, now) {
			date = date.AddDate(0, 0, days)
		}

	case "y":
		if len(parts) != 1 {
			return "", errors.New("invalid repeat format")
		}

		date = date.AddDate(1, 0, 0)
		for !afterNow(date, now) {
			date = date.AddDate(1, 0, 0)
		}

	default:
		return "", errors.New("unsupported repeat format")
	}

	return date.Format(dateFormat), nil
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResp{Error: err.Error()})
			return
		}
	}

	next, err := NextDate(now, date, repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResp{Error: err.Error()})
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(next))
}
