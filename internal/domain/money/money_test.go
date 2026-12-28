package money

import (
	"errors"
	"testing"
)

func mustNew(t *testing.T, amount int64, currency Currency) Money {
	t.Helper()
	m, err := New(amount, currency)
	if err != nil {
		t.Fatalf("New(%d, %q): %v", amount, currency, err)
	}
	return m
}

func TestNewCurrency(t *testing.T) {
	tests := []struct {
		name     string
		currency Currency
		wantErr  error
	}{
		{name: "pesos", currency: CLP},
		{name: "another currency", currency: "USD"},
		{name: "empty", currency: "", wantErr: ErrInvalidCurrency},
		{name: "lowercase", currency: "clp", wantErr: ErrInvalidCurrency},
		{name: "too long", currency: "PESO", wantErr: ErrInvalidCurrency},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(1000, tt.currency); !errors.Is(err, tt.wantErr) {
				t.Errorf("New() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	a := mustNew(t, 15000, CLP)

	got, err := a.Add(mustNew(t, 2500, CLP))
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if want := mustNew(t, 17500, CLP); got != want {
		t.Errorf("Add() = %v, want %v", got, want)
	}
	if a.Amount() != 15000 {
		t.Errorf("Add() changed the original amount to %d", a.Amount())
	}
}

func TestSubCanGoNegative(t *testing.T) {
	got, err := mustNew(t, 1000, CLP).Sub(mustNew(t, 1500, CLP))
	if err != nil {
		t.Fatalf("Sub() error = %v", err)
	}
	if want := mustNew(t, -500, CLP); got != want {
		t.Errorf("Sub() = %v, want %v", got, want)
	}
}

func TestOperationsRejectDifferentCurrencies(t *testing.T) {
	pesos, dollars := mustNew(t, 15000, CLP), mustNew(t, 20, "USD")

	if _, err := pesos.Add(dollars); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Add() error = %v, want %v", err, ErrCurrencyMismatch)
	}
	if _, err := pesos.Sub(dollars); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Sub() error = %v, want %v", err, ErrCurrencyMismatch)
	}
}
