package domain

import (
	"fmt"
	"time"
)

const VerificationExplanationMaxLength = 600

var (
	ErrVerificationNotFound     = notFound("La tarea no tiene verificación en esta versión.").WithCode("verification_not_found")
	ErrVerificationNotRetryable = conflict("La verificación no falló, no hace falta reintentarla.").WithCode("verification_not_retryable")
	ErrVerificationFailed       = unavailable("La IA no pudo verificar esta tarea. Puedes reintentar.")
	ErrVerificationFrames       = unavailable("No se pudo extraer el cuadro del video para comparar. Puedes reintentar.")
	ErrVerdictInvalid           = invalid("La IA devolvió un veredicto que no existe.")
	ErrExplanationInvalid       = invalid("La IA devolvió una explicación vacía o demasiado larga.")
	ErrConfirmationInvalid      = invalid("La confirmación debe ser cerrar o reabrir la tarea.").WithField("confirmation")
	ErrFrameSideInvalid         = invalid("El cuadro pedido debe ser before o after.")
	ErrFrameMissing             = notFound("El cuadro de la verificación no está disponible.").WithCode("frame_missing")
)

type VerificationStatus string

const (
	VerificationStatusPending VerificationStatus = "pending"
	VerificationStatusDone    VerificationStatus = "done"
	VerificationStatusFailed  VerificationStatus = "failed"
)

type Verdict string

const (
	VerdictNone        Verdict = ""
	VerdictResolved    Verdict = "resolved"
	VerdictUnresolved  Verdict = "unresolved"
	VerdictUnconfirmed Verdict = "unconfirmed"
)

type Confirmation string

const (
	ConfirmationNone     Confirmation = ""
	ConfirmationClosed   Confirmation = "closed"
	ConfirmationReopened Confirmation = "reopened"
)

type Verification struct {
	ID           int64
	TaskID       int64
	VersionID    int64
	Status       VerificationStatus
	Verdict      Verdict
	Explanation  string
	Confirmation Confirmation
	ConfirmedBy  string
	ConfirmedAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type VerificationResult struct {
	Verdict     Verdict
	Explanation string
}

type VerificationInput struct {
	Task         Task
	Comments     []Comment
	BeforeNumber int
	AfterNumber  int
	BeforeImage  []byte
	AfterImage   []byte
	BeforeSpeech []TranscriptSegment
	AfterSpeech  []TranscriptSegment
}

func (c Confirmation) Valid() bool {
	return c == ConfirmationClosed || c == ConfirmationReopened
}

func (v Verification) Retryable() bool {
	return v.Status == VerificationStatusFailed
}

func (r VerificationResult) Normalize() (VerificationResult, error) {
	switch r.Verdict {
	case VerdictResolved, VerdictUnresolved, VerdictUnconfirmed:
	default:
		return VerificationResult{}, ErrVerdictInvalid
	}
	explanation := cleanText(r.Explanation)
	if explanation == "" || textLength(explanation) > VerificationExplanationMaxLength {
		return VerificationResult{}, ErrExplanationInvalid
	}
	return VerificationResult{Verdict: r.Verdict, Explanation: explanation}, nil
}

func CheckVerifiableTime(task Task, before, after Version) (VerificationResult, bool) {
	for _, version := range []Version{before, after} {
		if !version.ContainsMs(task.AtMs) {
			return VerificationResult{
				Verdict:     VerdictUnconfirmed,
				Explanation: fmt.Sprintf("El momento de la tarea no existe en la v%d, que dura menos: no hay un cuadro que comparar.", version.Number),
			}, true
		}
	}
	return VerificationResult{}, false
}
