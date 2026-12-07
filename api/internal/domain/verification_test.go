package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestCheckVerifiableTime(t *testing.T) {
	before, after := readyVersion(1, 10000), readyVersion(2, 8000)
	cases := []struct {
		name string
		atMs int64
		skip bool
		who  string
	}{
		{"inside both", 5000, false, ""},
		{"first millisecond", 0, false, ""},
		{"last millisecond of the shorter", 7999, false, ""},
		{"at the end of the shorter", 8000, true, "v2"},
		{"past the shorter", 9000, true, "v2"},
		{"past the longer", 10000, true, "v1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, skip := CheckVerifiableTime(Task{AtMs: c.atMs}, before, after)
			if skip != c.skip {
				t.Fatalf("skip = %v", skip)
			}
			if skip && (result.Verdict != VerdictUnconfirmed || !strings.Contains(result.Explanation, c.who)) {
				t.Fatalf("an impossible time is unconfirmed and says which version: %+v", result)
			}
		})
	}
	shortBefore, longAfter := readyVersion(1, 4000), readyVersion(2, 10000)
	result, skip := CheckVerifiableTime(Task{AtMs: 5000}, shortBefore, longAfter)
	if !skip || !strings.Contains(result.Explanation, "v1") {
		t.Fatalf("the previous version can be the short one: %+v", result)
	}
}

func TestVerificationResultNormalize(t *testing.T) {
	cases := []struct {
		name   string
		result VerificationResult
		want   error
	}{
		{"resolved", VerificationResult{Verdict: VerdictResolved, Explanation: " Ya no está. "}, nil},
		{"unresolved", VerificationResult{Verdict: VerdictUnresolved, Explanation: "Sigue."}, nil},
		{"unconfirmed", VerificationResult{Verdict: VerdictUnconfirmed, Explanation: "No se escucha."}, nil},
		{"none", VerificationResult{Verdict: VerdictNone, Explanation: "x"}, ErrVerdictInvalid},
		{"unknown", VerificationResult{Verdict: "maybe", Explanation: "x"}, ErrVerdictInvalid},
		{"blank explanation", VerificationResult{Verdict: VerdictResolved, Explanation: "  "}, ErrExplanationInvalid},
		{"explanation at the limit", VerificationResult{Verdict: VerdictResolved, Explanation: strings.Repeat("a", VerificationExplanationMaxLength)}, nil},
		{"explanation over the limit", VerificationResult{Verdict: VerdictResolved, Explanation: strings.Repeat("a", VerificationExplanationMaxLength+1)}, ErrExplanationInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.result.Normalize()
			if !errors.Is(err, c.want) || (err == nil && got.Explanation != cleanText(c.result.Explanation)) {
				t.Fatalf("got %+v %v", got, err)
			}
		})
	}
}

func TestConfirmationAndRetryRules(t *testing.T) {
	if !ConfirmationClosed.Valid() || !ConfirmationReopened.Valid() || ConfirmationNone.Valid() || Confirmation("x").Valid() {
		t.Fatal("confirmations")
	}
	if !(Verification{Status: VerificationStatusFailed}).Retryable() || (Verification{Status: VerificationStatusPending}).Retryable() || (Verification{Status: VerificationStatusDone}).Retryable() {
		t.Fatal("only a failed verification is retried")
	}
}
