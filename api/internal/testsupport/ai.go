package testsupport

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"framenotes/api/internal/domain"
)

type Writer struct {
	Failures
	mu     sync.Mutex
	Script func(input domain.TaskInput) (domain.TaskProposal, error)
	inputs []domain.TaskInput
}

func NewWriter() *Writer {
	return &Writer{}
}

func (w *Writer) Propose(_ context.Context, input domain.TaskInput) (domain.TaskProposal, error) {
	w.mu.Lock()
	w.inputs = append(w.inputs, input)
	custom := w.Script
	w.mu.Unlock()
	if err := w.check("Propose"); err != nil {
		return domain.TaskProposal{}, err
	}
	if custom != nil {
		return custom(input)
	}
	var proposal domain.TaskProposal
	for _, frame := range input.Comments {
		proposal.Tasks = append(proposal.Tasks, domain.ProposedTask{
			Title:      fmt.Sprintf("Atender: %s", frame.Comment.Body),
			CommentIDs: []int64{frame.Comment.ID},
		})
	}
	return proposal, nil
}

func (w *Writer) Inputs() []domain.TaskInput {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.inputs)
}

type Verifier struct {
	Failures
	mu     sync.Mutex
	Result domain.VerificationResult
	Script func(input domain.VerificationInput) (domain.VerificationResult, error)
	inputs []domain.VerificationInput
}

func NewVerifier() *Verifier {
	return &Verifier{Result: domain.VerificationResult{Verdict: domain.VerdictResolved, Explanation: "El cambio pedido se ve aplicado en la versión nueva."}}
}

func (v *Verifier) Verify(_ context.Context, input domain.VerificationInput) (domain.VerificationResult, error) {
	v.mu.Lock()
	v.inputs = append(v.inputs, input)
	custom, result := v.Script, v.Result
	v.mu.Unlock()
	if err := v.check("Verify"); err != nil {
		return domain.VerificationResult{}, err
	}
	if custom != nil {
		return custom(input)
	}
	return result, nil
}

func (v *Verifier) Inputs() []domain.VerificationInput {
	v.mu.Lock()
	defer v.mu.Unlock()
	return slices.Clone(v.inputs)
}

type Assistant struct {
	Failures
	mu            sync.Mutex
	Deltas        []string
	FailAfter     int
	digests       []domain.ProjectDigest
	conversations [][]domain.ChatMessage
}

func NewAssistant() *Assistant {
	return &Assistant{Deltas: []string{"El proyecto ", "está en revisión. ", "[v1 · 00:01]"}, FailAfter: -1}
}

func (a *Assistant) Answer(_ context.Context, digest domain.ProjectDigest, conversation []domain.ChatMessage, emit func(delta string) error) error {
	a.mu.Lock()
	a.digests = append(a.digests, digest)
	a.conversations = append(a.conversations, slices.Clone(conversation))
	deltas, failAfter := slices.Clone(a.Deltas), a.FailAfter
	a.mu.Unlock()
	if err := a.check("Answer"); err != nil {
		return err
	}
	for i, delta := range deltas {
		if i == failAfter {
			return fmt.Errorf("the model stopped after %d deltas", i)
		}
		if err := emit(delta); err != nil {
			return err
		}
	}
	return nil
}

func (a *Assistant) Digests() []domain.ProjectDigest {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.digests)
}

func (a *Assistant) Conversations() [][]domain.ChatMessage {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.conversations)
}
