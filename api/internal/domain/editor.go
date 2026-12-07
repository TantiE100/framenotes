package domain

import (
	"fmt"
	"io"
	"net/mail"
	"strings"
	"time"
)

const (
	EditorNameMaxLength  = 80
	EditorEmailMaxLength = 254
	EditorPasswordLength = 20
	PasswordMaxBytes     = 72
	passwordAlphabet     = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

var (
	ErrEditorNotFound     = notFound("El editor no existe.")
	ErrEmailRequired      = invalid("Escribe tu correo.").WithField("email")
	ErrEmailInvalid       = invalid("El correo no es válido.").WithField("email")
	ErrEmailTooLong       = invalid("El correo puede tener hasta 254 caracteres.").WithField("email")
	ErrEmailTaken         = conflict("Ya existe un editor con ese correo.").WithField("email")
	ErrEditorNameRequired = invalid("Escribe el nombre del editor.").WithField("name")
	ErrEditorNameTooLong  = invalid("El nombre puede tener hasta 80 caracteres.").WithField("name")
	ErrPasswordRequired   = invalid("Escribe tu contraseña.").WithField("password")
	ErrPasswordTooLong    = invalid("La contraseña es demasiado larga.").WithField("password")
	ErrInvalidCredentials = unauthorized("El correo o la contraseña no son correctos.").WithCode("invalid_credentials")
)

type Editor struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type EditorProfile struct {
	Name  string
	Email string
}

type EditorCredentials struct {
	ID           int64
	PasswordHash string
}

func NormalizeEmail(email string) string {
	return strings.ToLower(cleanText(email))
}

func ValidateEmail(email string) error {
	normalized := NormalizeEmail(email)
	switch {
	case normalized == "":
		return ErrEmailRequired
	case textLength(normalized) > EditorEmailMaxLength:
		return ErrEmailTooLong
	}
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized || !strings.Contains(normalized[strings.LastIndex(normalized, "@"):], ".") {
		return ErrEmailInvalid
	}
	return nil
}

func (p EditorProfile) Normalize() (EditorProfile, error) {
	name := cleanText(p.Name)
	switch {
	case name == "" || hasControl(name):
		return EditorProfile{}, ErrEditorNameRequired
	case textLength(name) > EditorNameMaxLength:
		return EditorProfile{}, ErrEditorNameTooLong
	}
	if err := ValidateEmail(p.Email); err != nil {
		return EditorProfile{}, err
	}
	return EditorProfile{Name: name, Email: NormalizeEmail(p.Email)}, nil
}

func ValidateCredentials(email, password string) error {
	if cleanText(email) == "" {
		return ErrEmailRequired
	}
	if textLength(cleanText(email)) > EditorEmailMaxLength {
		return ErrEmailTooLong
	}
	switch {
	case password == "":
		return ErrPasswordRequired
	case len(password) > PasswordMaxBytes:
		return ErrPasswordTooLong
	}
	return nil
}

func NewPassword(random io.Reader) (string, error) {
	size := len(passwordAlphabet)
	accepted := 256 - 256%size
	var password strings.Builder
	buffer := make([]byte, 1)
	for password.Len() < EditorPasswordLength {
		if _, err := io.ReadFull(random, buffer); err != nil {
			return "", fmt.Errorf("read random bytes: %w", err)
		}
		if int(buffer[0]) < accepted {
			password.WriteByte(passwordAlphabet[int(buffer[0])%size])
		}
	}
	return password.String(), nil
}
