// Package paycycle models the period between one payday and the next.
package paycycle

import (
	"errors"
	"fmt"

	"github.com/Nios-V/nummus-backend/internal/domain/date"
	"github.com/Nios-V/nummus-backend/internal/domain/money"
)

var (
	ErrMissingID       = errors.New("pay cycle id is required")
	ErrMissingUser     = errors.New("pay cycle user is required")
	ErrMissingDates    = errors.New("pay cycle start and end are required")
	ErrEndsBeforeStart = errors.New("pay cycle ends before it starts")
	ErrInvalidIncome   = errors.New("invalid expected income")
	ErrDayOutsideCycle = errors.New("day is outside the pay cycle")
)

// Params holds the data needed to build a PayCycle.
type Params struct {
	ID             string
	UserID         string
	StartsOn       date.Date // Payday
	EndsOn         date.Date // Last day of the cycle, included
	ExpectedIncome money.Money
}

// PayCycle is the period the budget covers: from one payday until the day
// before the next one.
type PayCycle struct {
	params Params
}

// New validates the rules and builds a PayCycle.
func New(p Params) (PayCycle, error) {
	if p.ID == "" {
		return PayCycle{}, ErrMissingID
	}
	if p.UserID == "" {
		return PayCycle{}, ErrMissingUser
	}
	if p.StartsOn.IsZero() || p.EndsOn.IsZero() {
		return PayCycle{}, ErrMissingDates
	}
	if p.EndsOn.Before(p.StartsOn) {
		return PayCycle{}, fmt.Errorf("%w: %s to %s", ErrEndsBeforeStart, p.StartsOn, p.EndsOn)
	}
	// Zero is allowed, but an unset Money has no currency.
	if p.ExpectedIncome.Currency() == "" || p.ExpectedIncome.Amount() < 0 {
		return PayCycle{}, ErrInvalidIncome
	}
	return PayCycle{params: p}, nil
}

// Contains reports whether the day belongs to the cycle. Both ends count.
func (c PayCycle) Contains(day date.Date) bool {
	return !day.Before(c.params.StartsOn) && !c.params.EndsOn.Before(day)
}

// DaysLeft counts the days until the end of the cycle, including today. It is
// always at least 1, so it is safe to divide by it.
func (c PayCycle) DaysLeft(today date.Date) (int, error) {
	if !c.Contains(today) {
		return 0, fmt.Errorf("%w: %s", ErrDayOutsideCycle, today)
	}
	return today.DaysUntil(c.params.EndsOn) + 1, nil
}

func (c PayCycle) ID() string                  { return c.params.ID }
func (c PayCycle) UserID() string              { return c.params.UserID }
func (c PayCycle) StartsOn() date.Date         { return c.params.StartsOn }
func (c PayCycle) EndsOn() date.Date           { return c.params.EndsOn }
func (c PayCycle) ExpectedIncome() money.Money { return c.params.ExpectedIncome }
