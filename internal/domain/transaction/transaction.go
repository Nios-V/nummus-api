// Package transaction models the user's expenses and income.
package transaction

import (
	"errors"
	"fmt"
	"time"

	"github.com/Nios-V/nummus-backend/internal/domain/money"
)

var (
	ErrMissingID         = errors.New("transaction id is required")
	ErrMissingUser       = errors.New("transaction user is required")
	ErrInvalidType       = errors.New("invalid transaction type")
	ErrInvalidKind       = errors.New("invalid transaction kind")
	ErrInvalidSource     = errors.New("invalid transaction source")
	ErrAmountNotPositive = errors.New("transaction amount must be greater than zero")
	ErrMissingDate       = errors.New("transaction date is required")
)

// Type tells whether the amount leaves or enters the user's pocket.
type Type string

const (
	Expense Type = "expense"
	Income  Type = "income"
)

// Kind classifies expenses. Income has no kind.
type Kind string

const (
	Variable Kind = "variable" // Day-to-day spending
	Fixed    Kind = "fixed"    // Rent, bills, subscriptions
	Planned  Kind = "planned"  // Known in advance, such as a trip
)

// Source tells how the transaction was recorded.
type Source string

const (
	Manual    Source = "manual"
	Recurring Source = "recurring"
)

// Params holds the data needed to build a Transaction.
type Params struct {
	ID         string
	UserID     string
	Type       Type
	Kind       Kind // Required for expenses, empty for income
	Amount     money.Money
	CategoryID string // Optional
	OccurredAt time.Time
	Note       string // Optional
	Source     Source
}

// Transaction is an expense or an income. Its fields are private so the only
// way to get a populated one is New, which enforces the rules.
type Transaction struct {
	params Params
}

// New validates the rules and builds a Transaction.
func New(p Params) (Transaction, error) {
	if p.ID == "" {
		return Transaction{}, ErrMissingID
	}
	if p.UserID == "" {
		return Transaction{}, ErrMissingUser
	}
	if err := validateKind(p.Type, p.Kind); err != nil {
		return Transaction{}, err
	}
	if !p.Amount.IsPositive() {
		return Transaction{}, ErrAmountNotPositive
	}
	if p.OccurredAt.IsZero() {
		return Transaction{}, ErrMissingDate
	}
	if p.Source != Manual && p.Source != Recurring {
		return Transaction{}, fmt.Errorf("%w: %q", ErrInvalidSource, p.Source)
	}

	p.OccurredAt = p.OccurredAt.UTC()
	return Transaction{params: p}, nil
}

func validateKind(t Type, k Kind) error {
	switch t {
	case Expense:
		if k != Variable && k != Fixed && k != Planned {
			return fmt.Errorf("%w for expense: %q", ErrInvalidKind, k)
		}
	case Income:
		if k != "" {
			return fmt.Errorf("%w: income has no kind, got %q", ErrInvalidKind, k)
		}
	default:
		return fmt.Errorf("%w: %q", ErrInvalidType, t)
	}
	return nil
}

func (t Transaction) ID() string            { return t.params.ID }
func (t Transaction) UserID() string        { return t.params.UserID }
func (t Transaction) Type() Type            { return t.params.Type }
func (t Transaction) Kind() Kind            { return t.params.Kind }
func (t Transaction) Amount() money.Money   { return t.params.Amount }
func (t Transaction) CategoryID() string    { return t.params.CategoryID }
func (t Transaction) OccurredAt() time.Time { return t.params.OccurredAt }
func (t Transaction) Note() string          { return t.params.Note }
func (t Transaction) Source() Source        { return t.params.Source }
