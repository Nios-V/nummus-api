// Package user models the owner of an account.
package user

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

// DefaultTimezone is used when the user does not choose one.
const DefaultTimezone = "America/Santiago"

var (
	ErrMissingID           = errors.New("user id is required")
	ErrInvalidEmail        = errors.New("invalid email")
	ErrMissingPasswordHash = errors.New("password hash is required")
	ErrInvalidTimezone     = errors.New("invalid timezone")
)

// Params holds the data needed to build a User.
type Params struct {
	ID           string
	Email        string
	PasswordHash string // Already hashed: the domain never sees the password
	Timezone     string // IANA name; empty means DefaultTimezone
}

// User is the owner of an account.
type User struct {
	id           string
	email        string
	passwordHash string
	location     *time.Location
}

// New normalizes the email, validates the rules and builds a User.
func New(p Params) (User, error) {
	if p.ID == "" {
		return User{}, ErrMissingID
	}
	email, err := normalizeEmail(p.Email)
	if err != nil {
		return User{}, err
	}
	if p.PasswordHash == "" {
		return User{}, ErrMissingPasswordHash
	}
	location, err := loadLocation(p.Timezone)
	if err != nil {
		return User{}, err
	}

	return User{
		id:           p.ID,
		email:        email,
		passwordHash: p.PasswordHash,
		location:     location,
	}, nil
}

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))

	// ParseAddress also accepts "Name <address>", so the result must match.
	// The error leaves the email out because it may end up in the logs.
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func loadLocation(name string) (*time.Location, error) {
	if name == "" {
		name = DefaultTimezone
	}
	// "Local" is the server's zone, not the user's.
	if name == "Local" {
		return nil, fmt.Errorf("%w: %q", ErrInvalidTimezone, name)
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", ErrInvalidTimezone, name)
	}
	return location, nil
}

func (u User) ID() string               { return u.id }
func (u User) Email() string            { return u.email }
func (u User) PasswordHash() string     { return u.passwordHash }
func (u User) Location() *time.Location { return u.location }
