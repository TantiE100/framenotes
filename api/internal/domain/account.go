package domain

import (
	"net/mail"
	"strings"
	"time"
)

const (
	AccountNameMaxLength  = 80
	AccountEmailMaxLength = 254
	PasswordMinLength     = 8
	PasswordMaxBytes      = 72
)

var (
	ErrAccountNotFound     = notFound("La cuenta no existe.")
	ErrEmailRequired       = invalid("Escribe tu correo.").WithField("email")
	ErrEmailInvalid        = invalid("El correo no es válido.").WithField("email")
	ErrEmailTooLong        = invalid("El correo puede tener hasta 254 caracteres.").WithField("email")
	ErrEmailTaken          = conflict("Ya hay una cuenta con este correo.").WithCode("email_taken").WithField("email")
	ErrAccountNameRequired = invalid("Escribe tu nombre.").WithField("name")
	ErrAccountNameTooLong  = invalid("El nombre puede tener hasta 80 caracteres.").WithField("name")
	ErrPasswordRequired    = invalid("Escribe tu contraseña.").WithField("password")
	ErrPasswordTooShort    = invalid("La contraseña debe tener al menos 8 caracteres.").WithField("password")
	ErrPasswordTooLong     = invalid("La contraseña puede tener hasta 72 bytes.").WithField("password")
	ErrInvalidCredentials  = unauthorized("El correo o la contraseña no son correctos.").WithCode("invalid_credentials")
)

type Account struct {
	ID                 int64
	Name               string
	Email              string
	FavoriteTemplateID *int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type AccountProfile struct {
	Name  string
	Email string
}

type AccountCredentials struct {
	ID           int64
	PasswordHash string
}

type Signup struct {
	Name     string
	Email    string
	Password string
}

func NormalizeEmail(email string) string {
	return strings.ToLower(cleanText(email))
}

func ValidateEmail(email string) error {
	normalized := NormalizeEmail(email)
	switch {
	case normalized == "":
		return ErrEmailRequired
	case textLength(normalized) > AccountEmailMaxLength:
		return ErrEmailTooLong
	}
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized || !strings.Contains(normalized[strings.LastIndex(normalized, "@"):], ".") {
		return ErrEmailInvalid
	}
	return nil
}

func ValidatePassword(password string) error {
	switch {
	case password == "":
		return ErrPasswordRequired
	case len(password) > PasswordMaxBytes:
		return ErrPasswordTooLong
	}
	return nil
}

func (s Signup) Normalize() (AccountProfile, error) {
	name := cleanText(s.Name)
	switch {
	case name == "" || hasControl(name):
		return AccountProfile{}, ErrAccountNameRequired
	case textLength(name) > AccountNameMaxLength:
		return AccountProfile{}, ErrAccountNameTooLong
	}
	if err := ValidateEmail(s.Email); err != nil {
		return AccountProfile{}, err
	}
	if err := ValidatePassword(s.Password); err != nil {
		return AccountProfile{}, err
	}
	if textLength(s.Password) < PasswordMinLength {
		return AccountProfile{}, ErrPasswordTooShort
	}
	return AccountProfile{Name: name, Email: NormalizeEmail(s.Email)}, nil
}

func ValidateCredentials(email, password string) error {
	if cleanText(email) == "" {
		return ErrEmailRequired
	}
	if textLength(cleanText(email)) > AccountEmailMaxLength {
		return ErrEmailTooLong
	}
	return ValidatePassword(password)
}
