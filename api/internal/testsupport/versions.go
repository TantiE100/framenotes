package testsupport

import (
	"context"
	"errors"
	"slices"
	"sync"

	"framenotes/api/internal/domain"
)

var errDuplicateNumber = errors.New("duplicate version number in project")

type Versions struct {
	Failures
	mu     sync.Mutex
	nextID int64
	items  []domain.Version
}

func NewVersions() *Versions {
	return &Versions{}
}

func copyVersion(version domain.Version) domain.Version {
	version.Waveform = slices.Clone(version.Waveform)
	return version
}

func (v *Versions) Add(version domain.Version) domain.Version {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.nextID++
	version.ID = v.nextID
	if version.CreatedAt.IsZero() {
		version.CreatedAt = Now()
	}
	v.items = append(v.items, version)
	return copyVersion(version)
}

func (v *Versions) filter(keep func(domain.Version) bool) []domain.Version {
	v.mu.Lock()
	defer v.mu.Unlock()
	var matched []domain.Version
	for _, version := range v.items {
		if keep(version) {
			matched = append(matched, copyVersion(version))
		}
	}
	return matched
}

func (v *Versions) find(id int64) (domain.Version, error) {
	matched := v.filter(func(version domain.Version) bool { return version.ID == id })
	if len(matched) == 0 {
		return domain.Version{}, domain.ErrVersionNotFound
	}
	return matched[0], nil
}

func (v *Versions) Find(_ context.Context, id int64) (domain.Version, error) {
	if err := v.check("Find"); err != nil {
		return domain.Version{}, err
	}
	return v.find(id)
}

func (v *Versions) FindForUpdate(_ context.Context, id int64) (domain.Version, error) {
	if err := v.check("FindForUpdate"); err != nil {
		return domain.Version{}, err
	}
	return v.find(id)
}

func (v *Versions) FindByNumber(_ context.Context, projectID int64, number int) (domain.Version, error) {
	if err := v.check("FindByNumber"); err != nil {
		return domain.Version{}, err
	}
	matched := v.filter(func(version domain.Version) bool { return version.ProjectID == projectID && version.Number == number })
	if len(matched) == 0 {
		return domain.Version{}, domain.ErrVersionNotFound
	}
	slices.SortFunc(matched, func(a, b domain.Version) int {
		if (a.Status == domain.VersionStatusFailed) != (b.Status == domain.VersionStatusFailed) {
			if a.Status == domain.VersionStatusFailed {
				return 1
			}
			return -1
		}
		return int(b.ID - a.ID)
	})
	return matched[0], nil
}

func sortVersions(versions []domain.Version) []domain.Version {
	slices.SortFunc(versions, func(a, b domain.Version) int {
		if a.ProjectID != b.ProjectID {
			return int(a.ProjectID - b.ProjectID)
		}
		if a.Number != b.Number {
			return a.Number - b.Number
		}
		return int(a.ID - b.ID)
	})
	return versions
}

func (v *Versions) ListByProject(_ context.Context, projectID int64) ([]domain.Version, error) {
	if err := v.check("ListByProject"); err != nil {
		return nil, err
	}
	return sortVersions(v.filter(func(version domain.Version) bool { return version.ProjectID == projectID })), nil
}

func (v *Versions) ListByProjects(_ context.Context, projectIDs []int64) ([]domain.Version, error) {
	if err := v.check("ListByProjects"); err != nil {
		return nil, err
	}
	return sortVersions(v.filter(func(version domain.Version) bool { return slices.Contains(projectIDs, version.ProjectID) })), nil
}

func (v *Versions) ListByStatus(_ context.Context, status domain.VersionStatus) ([]domain.Version, error) {
	if err := v.check("ListByStatus"); err != nil {
		return nil, err
	}
	return v.filter(func(version domain.Version) bool { return version.Status == status }), nil
}

func (v *Versions) ListByTasksStatus(_ context.Context, status domain.TasksStatus) ([]domain.Version, error) {
	if err := v.check("ListByTasksStatus"); err != nil {
		return nil, err
	}
	return v.filter(func(version domain.Version) bool { return version.TasksStatus == status }), nil
}

func (v *Versions) Create(_ context.Context, projectID int64, number int) (domain.Version, error) {
	if err := v.check("Create"); err != nil {
		return domain.Version{}, err
	}
	v.mu.Lock()
	for _, existing := range v.items {
		if existing.ProjectID == projectID && existing.Number == number && existing.Status != domain.VersionStatusFailed {
			v.mu.Unlock()
			return domain.Version{}, errDuplicateNumber
		}
	}
	v.mu.Unlock()
	return v.Add(domain.Version{ProjectID: projectID, Number: number, Status: domain.VersionStatusProcessing}), nil
}

func (v *Versions) change(id int64, apply func(*domain.Version)) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := range v.items {
		if v.items[i].ID == id {
			apply(&v.items[i])
			return nil
		}
	}
	return domain.ErrVersionNotFound
}

func (v *Versions) MarkReady(_ context.Context, id int64, media domain.VersionMedia, waveform []float64) error {
	if err := v.check("MarkReady"); err != nil {
		return err
	}
	return v.change(id, func(version *domain.Version) {
		readyAt := Now()
		version.Status, version.Failure, version.Media, version.Waveform, version.ReadyAt = domain.VersionStatusReady, "", media, slices.Clone(waveform), &readyAt
	})
}

func (v *Versions) MarkFailed(_ context.Context, id int64, failure string) error {
	if err := v.check("MarkFailed"); err != nil {
		return err
	}
	return v.change(id, func(version *domain.Version) {
		version.Status, version.Failure = domain.VersionStatusFailed, failure
	})
}

func (v *Versions) Decide(_ context.Context, id int64, decision domain.Decision, by string) error {
	if err := v.check("Decide"); err != nil {
		return err
	}
	return v.change(id, func(version *domain.Version) {
		decidedAt := Now()
		version.Decision, version.DecidedBy, version.DecidedAt = decision, by, &decidedAt
	})
}

func (v *Versions) UpdateTasksStatus(_ context.Context, id int64, status domain.TasksStatus) error {
	if err := v.check("UpdateTasksStatus"); err != nil {
		return err
	}
	return v.change(id, func(version *domain.Version) { version.TasksStatus = status })
}
