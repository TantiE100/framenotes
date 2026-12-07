package domain

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorHelpers(t *testing.T) {
	base := invalid("Mal.")
	coded := base.WithCode("bad").WithField("name")
	if base.Code != "" || base.Field != "" {
		t.Fatal("derived errors must not change the original")
	}
	if coded.Code != "bad" || coded.Field != "name" || coded.Error() != "Mal." {
		t.Fatalf("unexpected %+v", coded)
	}
	kinds := map[ErrorKind]error{
		ErrorKindInvalid: invalid("a"), ErrorKindNotFound: notFound("a"), ErrorKindConflict: conflict("a"),
		ErrorKindUnauthorized: unauthorized("a"), ErrorKindUnavailable: unavailable("a"),
	}
	for kind, err := range kinds {
		if KindOf(fmt.Errorf("wrapped: %w", err)) != kind {
			t.Errorf("kind %d not recovered", kind)
		}
	}
	if KindOf(errors.New("plain")) != 0 {
		t.Fatal("a plain error has no kind")
	}
}

func TestTextHelpers(t *testing.T) {
	if hasControl("hola\nmundo\t") || !hasControl("hola\x07") {
		t.Fatal("newline and tab are allowed, other controls are not")
	}
	if truncateRunes("ñandú", 3) != "ñan" || truncateRunes("ab", 3) != "ab" {
		t.Fatal("truncate counts runes")
	}
	if singleSpaced("  a \n b\t c ") != "a b c" {
		t.Fatal("single spacing")
	}
}

func TestShareToken(t *testing.T) {
	token, err := NewShareToken(zeroReader{})
	if err != nil || len(token) != 43 {
		t.Fatalf("token %q err %v", token, err)
	}
	if _, err := NewShareToken(failingReader{}); err == nil {
		t.Fatal("a failing random source must fail")
	}
	if ErrShareInvalid.Code != "share_link_invalid" {
		t.Fatal("share error code")
	}
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) { return len(p), nil }

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("no entropy") }
