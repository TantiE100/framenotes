package domain

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestNormalizeEmailLowersAndTrims(t *testing.T) {
	if got := NormalizeEmail("  Editor@Framenotes.LOCAL "); got != "editor@framenotes.local" {
		t.Fatalf("got %q", got)
	}
}

func TestValidateEmail(t *testing.T) {
	long := strings.Repeat("a", EditorEmailMaxLength-len("@x.co")) + "@x.co"
	tooLong := strings.Repeat("a", EditorEmailMaxLength-len("@x.co")+1) + "@x.co"
	cases := []struct {
		name  string
		email string
		want  error
	}{
		{"valid", "editor@framenotes.local", nil},
		{"at the limit", long, nil},
		{"over the limit", tooLong, ErrEmailTooLong},
		{"empty", "   ", ErrEmailRequired},
		{"no at", "editor.framenotes.local", ErrEmailInvalid},
		{"no dot in domain", "editor@localhost", ErrEmailInvalid},
		{"display name", "Lucía <lucia@framenotes.local>", ErrEmailInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := ValidateEmail(c.email); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
}

func TestEditorProfileNormalize(t *testing.T) {
	cases := []struct {
		name    string
		profile EditorProfile
		want    error
	}{
		{"valid", EditorProfile{Name: " Lucía Rojas ", Email: "Lucia@Framenotes.local"}, nil},
		{"name at the limit", EditorProfile{Name: strings.Repeat("ñ", EditorNameMaxLength), Email: "a@b.co"}, nil},
		{"name over the limit", EditorProfile{Name: strings.Repeat("ñ", EditorNameMaxLength+1), Email: "a@b.co"}, ErrEditorNameTooLong},
		{"blank name", EditorProfile{Name: "  ", Email: "a@b.co"}, ErrEditorNameRequired},
		{"control in name", EditorProfile{Name: "Lu\x00cía", Email: "a@b.co"}, ErrEditorNameRequired},
		{"bad email", EditorProfile{Name: "Lucía", Email: "nope"}, ErrEmailInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.profile.Normalize()
			if !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
			if err == nil && (got.Name != cleanText(c.profile.Name) || got.Email != NormalizeEmail(c.profile.Email)) {
				t.Fatalf("not normalized: %+v", got)
			}
		})
	}
}

func TestValidateCredentials(t *testing.T) {
	cases := []struct {
		name            string
		email, password string
		want            error
	}{
		{"valid", "a@b.co", "secret", nil},
		{"password at the limit", "a@b.co", strings.Repeat("x", PasswordMaxBytes), nil},
		{"password over the limit", "a@b.co", strings.Repeat("x", PasswordMaxBytes+1), ErrPasswordTooLong},
		{"no email", " ", "secret", ErrEmailRequired},
		{"email over the limit", strings.Repeat("a", EditorEmailMaxLength+1), "secret", ErrEmailTooLong},
		{"no password", "a@b.co", "", ErrPasswordRequired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := ValidateCredentials(c.email, c.password); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
}

func TestInvalidCredentialsDoNotSayWhichFieldFailed(t *testing.T) {
	if ErrInvalidCredentials.Field != "" || ErrInvalidCredentials.Message != "El correo o la contraseña no son correctos." {
		t.Fatalf("unexpected error: %+v", ErrInvalidCredentials)
	}
}

func TestNewPasswordHasTheLengthAndOnlyTheAlphabet(t *testing.T) {
	password, err := NewPassword(bytes.NewReader(bytes.Repeat([]byte{0, 57, 200, 255, 100}, 40)))
	if err != nil {
		t.Fatal(err)
	}
	if len(password) != EditorPasswordLength {
		t.Fatalf("length %d", len(password))
	}
	for _, character := range password {
		if !strings.ContainsRune(passwordAlphabet, character) {
			t.Fatalf("%q is outside the alphabet", character)
		}
	}
}

func TestNewPasswordSkipsBiasedBytes(t *testing.T) {
	accepted := 256 - 256%len(passwordAlphabet)
	source := append(bytes.Repeat([]byte{byte(accepted)}, 5), bytes.Repeat([]byte{1}, EditorPasswordLength)...)
	password, err := NewPassword(bytes.NewReader(source))
	if err != nil || password != strings.Repeat(string(passwordAlphabet[1]), EditorPasswordLength) {
		t.Fatalf("bytes at or above the cut must be discarded: %q %v", password, err)
	}
}

func TestNewPasswordFailsWhenRandomRunsOut(t *testing.T) {
	if _, err := NewPassword(bytes.NewReader([]byte{1, 2})); err == nil {
		t.Fatal("a short random source is an error")
	}
}

func TestActorHelpersAndReviewerName(t *testing.T) {
	if !(Actor{Kind: ActorKindEditor}).IsEditor() || (Actor{Kind: ActorKindEditor}).IsReviewer() {
		t.Fatal("editor kind")
	}
	if !(Actor{Kind: ActorKindReviewer}).IsReviewer() {
		t.Fatal("reviewer kind")
	}
	cases := []struct {
		name string
		in   string
		want error
	}{
		{"valid", "  Lucía Rojas  ", nil},
		{"at the limit", strings.Repeat("a", ReviewerNameMaxLength), nil},
		{"over the limit", strings.Repeat("a", ReviewerNameMaxLength+1), ErrReviewerNameTooLong},
		{"blank", " \t ", ErrReviewerNameRequired},
		{"control", "a\x07b", ErrReviewerNameRequired},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := NormalizeReviewerName(c.in)
			if !errors.Is(err, c.want) || (err == nil && got != cleanText(c.in)) {
				t.Fatalf("got %q %v", got, err)
			}
		})
	}
}

func TestErrorsCarryTheirKindCodeAndField(t *testing.T) {
	if KindOf(ErrActionForbidden) != ErrorKindForbidden || KindOf(ErrProjectNotFound) != ErrorKindNotFound ||
		KindOf(ErrEmailTaken) != ErrorKindConflict || KindOf(ErrInvalidCredentials) != ErrorKindUnauthorized ||
		KindOf(ErrProcessingSave) != ErrorKindUnavailable || KindOf(ErrEmailInvalid) != ErrorKindInvalid || KindOf(errors.New("x")) != 0 {
		t.Fatal("kinds")
	}
	if ErrEmailInvalid.Field != "email" || ErrReviewLinkInvalid.Code != "review_link_invalid" {
		t.Fatal("field or code")
	}
	copied := ErrEmailInvalid.WithField("other").WithCode("x")
	if copied.Field != "other" || copied.Code != "x" || ErrEmailInvalid.Field != "email" || copied.Error() != ErrEmailInvalid.Error() {
		t.Fatal("With* must copy")
	}
}
