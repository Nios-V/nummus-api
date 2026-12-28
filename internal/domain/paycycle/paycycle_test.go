package paycycle

import (
	"errors"
	"testing"
	"time"

	"github.com/Nios-V/nummus-backend/internal/domain/date"
	"github.com/Nios-V/nummus-backend/internal/domain/money"
)

func day(t *testing.T, year int, month time.Month, d int) date.Date {
	t.Helper()
	result, err := date.New(year, month, d)
	if err != nil {
		t.Fatalf("date.New: %v", err)
	}
	return result
}

func pesos(t *testing.T, amount int64) money.Money {
	t.Helper()
	m, err := money.New(amount, money.CLP)
	if err != nil {
		t.Fatalf("money.New: %v", err)
	}
	return m
}

// validParams describes a cycle from December 30 to January 28.
func validParams(t *testing.T) Params {
	t.Helper()
	return Params{
		ID:             "cycle-1",
		UserID:         "user-1",
		StartsOn:       day(t, 2026, 12, 30),
		EndsOn:         day(t, 2027, 1, 28),
		ExpectedIncome: pesos(t, 1_000_000),
	}
}

func TestNewValidation(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*Params)
		wantErr error
	}{
		{name: "valid cycle", change: func(*Params) {}},
		{name: "single day", change: func(p *Params) { p.EndsOn = p.StartsOn }},
		{name: "zero income", change: func(p *Params) { p.ExpectedIncome = pesos(t, 0) }},
		{name: "missing id", change: func(p *Params) { p.ID = "" }, wantErr: ErrMissingID},
		{name: "missing user", change: func(p *Params) { p.UserID = "" }, wantErr: ErrMissingUser},
		{name: "missing start", change: func(p *Params) { p.StartsOn = date.Date{} }, wantErr: ErrMissingDates},
		{name: "missing end", change: func(p *Params) { p.EndsOn = date.Date{} }, wantErr: ErrMissingDates},
		{name: "ends before start", change: func(p *Params) { p.EndsOn = day(t, 2026, 12, 29) }, wantErr: ErrEndsBeforeStart},
		{name: "negative income", change: func(p *Params) { p.ExpectedIncome = pesos(t, -1) }, wantErr: ErrInvalidIncome},
		{name: "unset income", change: func(p *Params) { p.ExpectedIncome = money.Money{} }, wantErr: ErrInvalidIncome},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validParams(t)
			tt.change(&p)

			if _, err := New(p); !errors.Is(err, tt.wantErr) {
				t.Errorf("New() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestContainsAndDaysLeft(t *testing.T) {
	cycle, err := New(validParams(t))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	tests := []struct {
		name     string
		today    date.Date
		wantDays int
		wantErr  error
	}{
		{name: "payday", today: day(t, 2026, 12, 30), wantDays: 30},
		{name: "after new year", today: day(t, 2027, 1, 1), wantDays: 28},
		{name: "last day", today: day(t, 2027, 1, 28), wantDays: 1},
		{name: "day before", today: day(t, 2026, 12, 29), wantErr: ErrDayOutsideCycle},
		{name: "day after", today: day(t, 2027, 1, 29), wantErr: ErrDayOutsideCycle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, want := cycle.Contains(tt.today), tt.wantErr == nil; got != want {
				t.Errorf("Contains() = %t, want %t", got, want)
			}
			got, err := cycle.DaysLeft(tt.today)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("DaysLeft() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.wantDays {
				t.Errorf("DaysLeft() = %d, want %d", got, tt.wantDays)
			}
		})
	}
}
