package utils

import (
	"fmt"
	"strings"
	"time"
)

// JakartaLocation is the Asia/Jakarta time zone (UTC+7). It falls back to a
// fixed offset if the host time zone database is unavailable.
var JakartaLocation = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("Asia/Jakarta", 7*60*60)
	}
	return loc
}()

// ToJakarta converts an absolute instant to the Asia/Jakarta time zone. Use
// this for RFC3339 input or query parameters that encode an instant but should
// be viewed/stored as Jakarta wall-clock time.
func ToJakarta(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.In(JakartaLocation)
}

// JakartaWallClock treats the year/month/day/hour/minute/second of t as a
// wall-clock value in Asia/Jakarta. Use this for values read from TIMESTAMP
// (without time zone) columns, which the driver returns in UTC with the same
// wall-clock digits.
func JakartaWallClock(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), JakartaLocation)
}

// ParseMonthlyDateRange parses optional `from` and `to` query parameters (YYYY-MM-DD or RFC3339)
// in Asia/Jakarta time, defaulting to the current calendar month, and enforces a maximum span of 31 days.
func ParseMonthlyDateRange(fromStr, toStr string) (time.Time, time.Time, error) {
	now := time.Now().In(JakartaLocation)
	defaultFrom := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, JakartaLocation)
	defaultTo := defaultFrom.AddDate(0, 1, 0).Add(-time.Nanosecond)

	fromStr = strings.TrimSpace(fromStr)
	toStr = strings.TrimSpace(toStr)

	if fromStr == "" && toStr == "" {
		return defaultFrom, defaultTo, nil
	}

	var from, to time.Time
	var err error

	if fromStr != "" {
		from, err = parseDateBound(fromStr, false)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid 'from' date: %w", err)
		}
	}
	if toStr != "" {
		to, err = parseDateBound(toStr, true)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid 'to' date: %w", err)
		}
	}

	if fromStr == "" {
		from = time.Date(to.Year(), to.Month(), 1, 0, 0, 0, 0, JakartaLocation)
	}
	if toStr == "" {
		to = from.AddDate(0, 1, 0).Add(-time.Nanosecond)
	}

	if to.Before(from) {
		return time.Time{}, time.Time{}, fmt.Errorf("'to' date must be after 'from' date")
	}
	if to.Sub(from) > 32*24*time.Hour {
		return time.Time{}, time.Time{}, fmt.Errorf("date range cannot exceed 1 month (31 days)")
	}

	return from, to, nil
}

func parseDateBound(raw string, endOfDay bool) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.In(JakartaLocation), nil
	}
	if t, err := time.ParseInLocation("2006-01-02", raw, JakartaLocation); err == nil {
		if endOfDay {
			return t.Add(24*time.Hour - time.Nanosecond), nil
		}
		return t, nil
	}
	return time.Time{}, fmt.Errorf("expected YYYY-MM-DD or RFC3339")
}
