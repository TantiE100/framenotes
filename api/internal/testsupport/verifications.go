package testsupport

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"framenotes/api/internal/domain"
)

var errDuplicateVerification = errors.New("duplicate verification for task and version")

type Verifications struct {
	Failures
	tasks  *Tasks
	mu     sync.Mutex
	nextID int64
	items  []domain.Verification
}

func NewVerifications(tasks *Tasks) *Verifications {
	return &Verifications{tasks: tasks}
}

func (v *Verifications) Add(verification domain.Verification) domain.Verification {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.insert(verification)
}

func (v *Verifications) insert(verification domain.Verification) domain.Verification {
	v.nextID++
	verification.ID = v.nextID
	verification.CreatedAt = Now()
	verification.UpdatedAt = verification.CreatedAt
	v.items = append(v.items, verification)
	return verification
}

func (v *Verifications) pick(keep func(domain.Verification) bool) []domain.Verification {
	v.mu.Lock()
	defer v.mu.Unlock()
	var matched []domain.Verification
	for _, verification := range v.items {
		if keep(verification) {
			matched = append(matched, verification)
		}
	}
	return matched
}

func (v *Verifications) one(keep func(domain.Verification) bool) (domain.Verification, error) {
	matched := v.pick(keep)
	if len(matched) == 0 {
		return domain.Verification{}, domain.ErrVerificationNotFound
	}
	return matched[0], nil
}

func (v *Verifications) Find(_ context.Context, id int64) (domain.Verification, error) {
	if err := v.check("Find"); err != nil {
		return domain.Verification{}, err
	}
	return v.one(func(verification domain.Verification) bool { return verification.ID == id })
}

func (v *Verifications) FindForUpdate(_ context.Context, id int64) (domain.Verification, error) {
	if err := v.check("FindForUpdate"); err != nil {
		return domain.Verification{}, err
	}
	return v.one(func(verification domain.Verification) bool { return verification.ID == id })
}

func (v *Verifications) FindByTaskAndVersion(_ context.Context, taskID, versionID int64) (domain.Verification, error) {
	if err := v.check("FindByTaskAndVersion"); err != nil {
		return domain.Verification{}, err
	}
	return v.one(func(verification domain.Verification) bool {
		return verification.TaskID == taskID && verification.VersionID == versionID
	})
}

func (v *Verifications) ListByProject(ctx context.Context, projectID int64) ([]domain.Verification, error) {
	if err := v.check("ListByProject"); err != nil {
		return nil, err
	}
	tasks, err := v.tasks.ListByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	taskIDs := make([]int64, len(tasks))
	for i, task := range tasks {
		taskIDs[i] = task.ID
	}
	return v.pick(func(verification domain.Verification) bool { return slices.Contains(taskIDs, verification.TaskID) }), nil
}

func (v *Verifications) ListByStatus(_ context.Context, status domain.VerificationStatus) ([]domain.Verification, error) {
	if err := v.check("ListByStatus"); err != nil {
		return nil, err
	}
	return v.pick(func(verification domain.Verification) bool { return verification.Status == status }), nil
}

func (v *Verifications) Create(_ context.Context, taskID, versionID int64) (domain.Verification, error) {
	if err := v.check("Create"); err != nil {
		return domain.Verification{}, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, existing := range v.items {
		if existing.TaskID == taskID && existing.VersionID == versionID {
			return domain.Verification{}, errDuplicateVerification
		}
	}
	return v.insert(domain.Verification{TaskID: taskID, VersionID: versionID, Status: domain.VerificationStatusPending}), nil
}

func (v *Verifications) change(method string, id int64, apply func(*domain.Verification)) error {
	if err := v.check(method); err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := range v.items {
		if v.items[i].ID == id {
			apply(&v.items[i])
			v.items[i].UpdatedAt = Now()
			return nil
		}
	}
	return domain.ErrVerificationNotFound
}

func (v *Verifications) Complete(_ context.Context, id int64, result domain.VerificationResult) error {
	return v.change("Complete", id, func(verification *domain.Verification) {
		verification.Status, verification.Verdict, verification.Explanation = domain.VerificationStatusDone, result.Verdict, result.Explanation
	})
}

func (v *Verifications) MarkFailed(_ context.Context, id int64, reason string) error {
	return v.change("MarkFailed", id, func(verification *domain.Verification) {
		verification.Status, verification.Verdict, verification.Explanation = domain.VerificationStatusFailed, domain.VerdictNone, reason
	})
}

func (v *Verifications) MarkPending(_ context.Context, id int64) error {
	return v.change("MarkPending", id, func(verification *domain.Verification) {
		verification.Status, verification.Verdict, verification.Explanation = domain.VerificationStatusPending, domain.VerdictNone, ""
	})
}

func (v *Verifications) Confirm(_ context.Context, id int64, confirmation domain.Confirmation, by string) error {
	return v.change("Confirm", id, func(verification *domain.Verification) {
		confirmedAt := time.Now()
		verification.Confirmation, verification.ConfirmedBy, verification.ConfirmedAt = confirmation, by, &confirmedAt
	})
}
