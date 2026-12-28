package user

import (
	"errors"
	"testing"
)

func validParams() Params {
	return Params{ID: "user-1", Email: "nico@example.com", PasswordHash: "hash", Timezone: "America/Santiago"}
}

func TestNewValidation(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*Params)
		wantErr error
	}{
		{name: "valid user", change: func(*Params) {}},
		{name: "missing id", change: func(p *Params) { p.ID = "" }, wantErr: ErrMissingID},
		{name: "missing email", change: func(p *Params) { p.Email = "" }, wantErr: ErrInvalidEmail},
		{name: "email without at sign", change: func(p *Params) { p.Email = "nico.example.com" }, wantErr: ErrInvalidEmail},
		{name: "email with display name", change: func(p *Params) { p.Email = "Nico <nico@example.com>" }, wantErr: ErrInvalidEmail},
		{name: "missing password hash", change: func(p *Params) { p.PasswordHash = "" }, wantErr: ErrMissingPasswordHash},
		{name: "unknown timezone", change: func(p *Params) { p.Timezone = "Chile/Rancagua" }, wantErr: ErrInvalidTimezone},
		{name: "server timezone", change: func(p *Params) { p.Timezone = "Local" }, wantErr: ErrInvalidTimezone},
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

func TestNewNormalizesEmail(t *testing.T) {
	p := validParams()
	p.Email = "  Nico@Example.COM "

	u, err := New(p)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if got, want := u.Email(), "nico@example.com"; got != want {
		t.Errorf("Email() = %q, want %q", got, want)
	}
}

func TestNewUsesDefaultTimezone(t *testing.T) {
	p := validParams()
	p.Timezone = ""

	u, err := New(p)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if got := u.Location().String(); got != DefaultTimezone {
		t.Errorf("Location() = %s, want %s", got, DefaultTimezone)
	}
}
