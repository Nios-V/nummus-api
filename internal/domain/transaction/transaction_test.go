package transaction

import (
	"errors"
	"testing"
	"time"

	"github.com/Nios-V/nummus-backend/internal/domain/money"
)

func pesos(t *testing.T, amount int64) money.Money {
	t.Helper()
	m, err := money.New(amount, money.CLP)
	if err != nil {
		t.Fatalf("money.New: %v", err)
	}
	return m
}

func validExpense(t *testing.T) Params {
	t.Helper()
	return Params{
		ID:         "tx-1",
		UserID:     "user-1",
		Type:       Expense,
		Kind:       Variable,
		Amount:     pesos(t, 4500),
		CategoryID: "food",
		OccurredAt: time.Date(2026, 12, 28, 13, 0, 0, 0, time.UTC),
		Source:     Manual,
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*Params)
		wantErr error
	}{
		{name: "valid expense", change: func(*Params) {}},
		{name: "valid income", change: func(p *Params) { p.Type, p.Kind = Income, "" }},
		{name: "category is optional", change: func(p *Params) { p.CategoryID = "" }},
		{name: "missing id", change: func(p *Params) { p.ID = "" }, wantErr: ErrMissingID},
		{name: "missing user", change: func(p *Params) { p.UserID = "" }, wantErr: ErrMissingUser},
		{name: "unknown type", change: func(p *Params) { p.Type = "gift" }, wantErr: ErrInvalidType},
		{name: "expense without kind", change: func(p *Params) { p.Kind = "" }, wantErr: ErrInvalidKind},
		{name: "income with kind", change: func(p *Params) { p.Type = Income }, wantErr: ErrInvalidKind},
		{name: "zero amount", change: func(p *Params) { p.Amount = pesos(t, 0) }, wantErr: ErrAmountNotPositive},
		{name: "negative amount", change: func(p *Params) { p.Amount = pesos(t, -1) }, wantErr: ErrAmountNotPositive},
		{name: "missing date", change: func(p *Params) { p.OccurredAt = time.Time{} }, wantErr: ErrMissingDate},
		{name: "unknown source", change: func(p *Params) { p.Source = "import" }, wantErr: ErrInvalidSource},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validExpense(t)
			tt.change(&p)

			if _, err := New(p); !errors.Is(err, tt.wantErr) {
				t.Errorf("New() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewStoresDateInUTC(t *testing.T) {
	p := validExpense(t)
	p.OccurredAt = time.Date(2026, 12, 28, 22, 0, 0, 0, time.FixedZone("Chile", -3*60*60))

	tx, err := New(p)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if want := time.Date(2026, 12, 29, 1, 0, 0, 0, time.UTC); tx.OccurredAt() != want {
		t.Errorf("OccurredAt() = %v, want %v", tx.OccurredAt(), want)
	}
}
