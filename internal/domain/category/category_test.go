package category

import (
	"errors"
	"testing"

	"github.com/Nios-V/nummus-backend/internal/domain/transaction"
)

func validParams() Params {
	return Params{ID: "cat-1", UserID: "user-1", Name: "Supermercado", Type: transaction.Expense}
}

func TestNewValidation(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*Params)
		wantErr error
	}{
		{name: "valid expense category", change: func(*Params) {}},
		{name: "valid income category", change: func(p *Params) { p.Type = transaction.Income }},
		{name: "missing id", change: func(p *Params) { p.ID = "" }, wantErr: ErrMissingID},
		{name: "missing user", change: func(p *Params) { p.UserID = "" }, wantErr: ErrMissingUser},
		{name: "blank name", change: func(p *Params) { p.Name = "   " }, wantErr: ErrMissingName},
		{name: "unknown type", change: func(p *Params) { p.Type = "saving" }, wantErr: ErrInvalidType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validParams()
			tt.change(&p)

			if _, err := New(p); !errors.Is(err, tt.wantErr) {
				t.Errorf("New() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewTrimsName(t *testing.T) {
	p := validParams()
	p.Name = "  Supermercado "

	c, err := New(p)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if got, want := c.Name(), "Supermercado"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
}
