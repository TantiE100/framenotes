package failure

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestTypeOfSurvivesWrapping(t *testing.T) {
	err := fmt.Errorf("update user: %w", Conflict("Debe quedar al menos un administrador."))
	if TypeOf(err) != TypeConflict {
		t.Fatalf("expected conflict, got %v", TypeOf(err))
	}
	if TypeOf(errors.New("plain")) != 0 {
		t.Fatal("plain errors have no type")
	}
}

func TestSentinelsCompareByIdentity(t *testing.T) {
	notFound := NotFound("El usuario no existe.")
	if !errors.Is(fmt.Errorf("wrapped: %w", notFound), notFound) {
		t.Fatal("wrapped sentinel should match")
	}
	if errors.Is(NotFound("El usuario no existe."), notFound) {
		t.Fatal("different failures with the same message must not match")
	}
}

func TestEveryErrorHasACode(t *testing.T) {
	if Invalid("x").Code != CodeInvalidData || TooManyRequests("x").Code != CodeTooManyRequests {
		t.Fatal("constructors must set the default code")
	}
	custom := Conflict("x").WithCode("tank_not_configured").WithRetryAfter(time.Minute)
	if custom.Code != "tank_not_configured" || custom.RetryAfter != time.Minute || custom.Type != TypeConflict {
		t.Fatalf("unexpected error: %+v", custom)
	}
}

func TestConstructorsSetTheirType(t *testing.T) {
	cases := map[Type]*Error{
		TypeUnauthorized: Unauthorized("x"),
		TypeForbidden:    Forbidden("x"),
		TypeUnavailable:  Unavailable("x"),
		TypeConflict:     Conflict("x"),
		TypeNotFound:     NotFound("x"),
		TypeInvalid:      Invalid("x"),
	}
	for want, err := range cases {
		if TypeOf(err) != want || err.Error() != "x" {
			t.Fatalf("expected type %v for %v", want, err)
		}
	}
}
