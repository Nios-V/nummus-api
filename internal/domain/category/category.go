// Package category models how the user groups expenses and income.
package category

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Nios-V/nummus-backend/internal/domain/transaction"
)

var (
	ErrMissingID   = errors.New("category id is required")
	ErrMissingUser = errors.New("category user is required")
	ErrMissingName = errors.New("category name is required")
	ErrInvalidType = errors.New("invalid category type")
)

// Params holds the data needed to build a Category.
type Params struct {
	ID        string
	UserID    string
	Name      string
	Icon      string // Optional
	Color     string // Optional
	Type      transaction.Type
	IsDefault bool // Copied from the predefined list when the account was created
}

// Category groups transactions of a single type.
type Category struct {
	params Params
}

// New trims the name, validates the rules and builds a Category.
func New(p Params) (Category, error) {
	if p.ID == "" {
		return Category{}, ErrMissingID
	}
	if p.UserID == "" {
		return Category{}, ErrMissingUser
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return Category{}, ErrMissingName
	}
	if p.Type != transaction.Expense && p.Type != transaction.Income {
		return Category{}, fmt.Errorf("%w: %q", ErrInvalidType, p.Type)
	}
	return Category{params: p}, nil
}

func (c Category) ID() string             { return c.params.ID }
func (c Category) UserID() string         { return c.params.UserID }
func (c Category) Name() string           { return c.params.Name }
func (c Category) Icon() string           { return c.params.Icon }
func (c Category) Color() string          { return c.params.Color }
func (c Category) Type() transaction.Type { return c.params.Type }
func (c Category) IsDefault() bool        { return c.params.IsDefault }
