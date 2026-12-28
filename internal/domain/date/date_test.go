package date

import (
	"errors"
	"testing"
	"time"
)

func mustNew(t *testing.T, year int, month time.Month, day int) Date {
	t.Helper()
	d, err := New(year, month, day)
	if err != nil {
		t.Fatalf("New(%d, %d, %d): %v", year, month, day, err)
	}
	return d
}

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		year    int
		month   time.Month
		day     int
		wantErr error
	}{
		{name: "regular day", year: 2026, month: 12, day: 30},
		{name: "leap day", year: 2028, month: 2, day: 29},
		{name: "February 29 in a common year", year: 2026, month: 2, day: 29, wantErr: ErrInvalidDate},
		{name: "February 30", year: 2026, month: 2, day: 30, wantErr: ErrInvalidDate},
		{name: "month 13", year: 2026, month: 13, day: 1, wantErr: ErrInvalidDate},
		{name: "day zero", year: 2026, month: 1, day: 0, wantErr: ErrInvalidDate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(tt.year, tt.month, tt.day); !errors.Is(err, tt.wantErr) {
				t.Errorf("New() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestFromTimeUsesTheZone(t *testing.T) {
	chile, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
	moment := time.Date(2026, 12, 29, 1, 0, 0, 0, time.UTC)

	if got, want := FromTime(moment, chile), mustNew(t, 2026, 12, 28); got != want {
		t.Errorf("FromTime(Chile) = %s, want %s", got, want)
	}
	if got, want := FromTime(moment, time.UTC), mustNew(t, 2026, 12, 29); got != want {
		t.Errorf("FromTime(UTC) = %s, want %s", got, want)
	}
}

func TestBefore(t *testing.T) {
	first, second := mustNew(t, 2026, 12, 31), mustNew(t, 2027, 1, 1)

	if !first.Before(second) {
		t.Errorf("%s should be before %s", first, second)
	}
	if second.Before(first) || first.Before(first) {
		t.Error("Before() must be false for later and equal days")
	}
}

func TestDaysUntil(t *testing.T) {
	tests := []struct {
		name     string
		from, to Date
		want     int
	}{
		{name: "same day", from: mustNew(t, 2026, 12, 28), to: mustNew(t, 2026, 12, 28), want: 0},
		{name: "across a year", from: mustNew(t, 2026, 12, 28), to: mustNew(t, 2027, 1, 2), want: 5},
		{name: "backwards", from: mustNew(t, 2026, 12, 28), to: mustNew(t, 2026, 12, 27), want: -1},
		{name: "across a clock change in Chile", from: mustNew(t, 2026, 9, 5), to: mustNew(t, 2026, 9, 7), want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.from.DaysUntil(tt.to); got != tt.want {
				t.Errorf("DaysUntil() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	if got, want := mustNew(t, 2027, 1, 5).String(), "2027-01-05"; got != want {
		t.Errorf("String() = %s, want %s", got, want)
	}
}
