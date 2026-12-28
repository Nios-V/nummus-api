// Package money represents amounts together with their currency.
package money

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidCurrency  = errors.New("invalid currency")
	ErrCurrencyMismatch = errors.New("currency mismatch")
)

// Currency is a three-letter ISO 4217 code.
type Currency string

const CLP Currency = "CLP"

// Money is an immutable amount in the minor unit of its currency (pesos for
// CLP). It can be negative: the amount available today may drop below zero.
type Money struct {
	amount   int64
	currency Currency
}

// New builds a Money and rejects malformed currency codes.
func New(amount int64, currency Currency) (Money, error) {
	if !currency.valid() {
		return Money{}, fmt.Errorf("%w: %q", ErrInvalidCurrency, currency)
	}
	return Money{amount: amount, currency: currency}, nil
}

func (m Money) Amount() int64      { return m.amount }
func (m Money) Currency() Currency { return m.currency }
func (m Money) IsPositive() bool   { return m.amount > 0 }

// Add returns a new Money with the sum. Both must share the same currency.
func (m Money) Add(other Money) (Money, error) {
	if err := m.requireSameCurrency(other); err != nil {
		return Money{}, err
	}
	return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

// Sub returns a new Money with the difference. Both must share the same currency.
func (m Money) Sub(other Money) (Money, error) {
	if err := m.requireSameCurrency(other); err != nil {
		return Money{}, err
	}
	return Money{amount: m.amount - other.amount, currency: m.currency}, nil
}

func (m Money) requireSameCurrency(other Money) error {
	if m.currency != other.currency {
		return fmt.Errorf("%w: %s and %s", ErrCurrencyMismatch, m.currency, other.currency)
	}
	return nil
}

func (c Currency) valid() bool {
	if len(c) != 3 {
		return false
	}
	for _, r := range c {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}
