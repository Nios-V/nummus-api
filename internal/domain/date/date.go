// Package date represents calendar days without time or time zone.
package date

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidDate = errors.New("invalid date")

// Date is an immutable calendar day, such as a payday.
type Date struct {
	year  int
	month time.Month
	day   int
}

// New builds a Date and rejects days that do not exist, such as February 30.
func New(year int, month time.Month, day int) (Date, error) {
	d := Date{year: year, month: month, day: day}

	// time.Date turns February 30 into March 2, so a day that changes is invalid.
	if dayOf(d.midnightUTC()) != d {
		return Date{}, fmt.Errorf("%w: %s", ErrInvalidDate, d)
	}
	return d, nil
}

// FromTime returns the day it was at that moment in the given time zone.
func FromTime(t time.Time, loc *time.Location) Date {
	return dayOf(t.In(loc))
}

// Before reports whether d is earlier than other.
func (d Date) Before(other Date) bool {
	return d.midnightUTC().Before(other.midnightUTC())
}

// DaysUntil counts the days from d to other. It is negative if other is earlier.
func (d Date) DaysUntil(other Date) int {
	// Every day lasts 24 hours in UTC, which has no daylight saving time.
	return int(other.midnightUTC().Sub(d.midnightUTC()) / (24 * time.Hour))
}

// IsZero reports whether the date was never set.
func (d Date) IsZero() bool { return d == Date{} }

// String formats the date as YYYY-MM-DD.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.year, int(d.month), d.day)
}

func (d Date) midnightUTC() time.Time {
	return time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC)
}

func dayOf(t time.Time) Date {
	year, month, day := t.Date()
	return Date{year: year, month: month, day: day}
}
