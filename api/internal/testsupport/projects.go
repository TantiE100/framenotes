package testsupport

import (
	"context"
	"slices"
	"sync"

	"framenotes/api/internal/domain"
)

type Projects struct {
	Failures
	mu      sync.Mutex
	nextID  int64
	items   []domain.Project
	touches map[int64]int
}

func NewProjects() *Projects {
	return &Projects{touches: map[int64]int{}}
}

func (p *Projects) Add(project domain.Project) domain.Project {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.insert(project)
}

func (p *Projects) insert(project domain.Project) domain.Project {
	p.nextID++
	project.ID = p.nextID
	project.CreatedAt = Now()
	project.UpdatedAt = project.CreatedAt
	p.items = append(p.items, project)
	return project
}

func (p *Projects) find(match func(domain.Project) bool, notFound error) (domain.Project, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, project := range p.items {
		if match(project) {
			return project, nil
		}
	}
	return domain.Project{}, notFound
}

func (p *Projects) Find(_ context.Context, id int64) (domain.Project, error) {
	if err := p.check("Find"); err != nil {
		return domain.Project{}, err
	}
	return p.find(func(project domain.Project) bool { return project.ID == id }, domain.ErrProjectNotFound)
}

func (p *Projects) FindForUpdate(_ context.Context, id int64) (domain.Project, error) {
	if err := p.check("FindForUpdate"); err != nil {
		return domain.Project{}, err
	}
	return p.find(func(project domain.Project) bool { return project.ID == id }, domain.ErrProjectNotFound)
}

func (p *Projects) FindByReviewToken(_ context.Context, token string) (domain.Project, error) {
	if err := p.check("FindByReviewToken"); err != nil {
		return domain.Project{}, err
	}
	return p.find(func(project domain.Project) bool { return project.ReviewToken == token }, domain.ErrReviewLinkInvalid)
}

func (p *Projects) List(_ context.Context) ([]domain.Project, error) {
	if err := p.check("List"); err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	listed := slices.Clone(p.items)
	slices.SortFunc(listed, func(a, b domain.Project) int {
		if !a.UpdatedAt.Equal(b.UpdatedAt) {
			return b.UpdatedAt.Compare(a.UpdatedAt)
		}
		return int(b.ID - a.ID)
	})
	return listed, nil
}

func (p *Projects) Create(_ context.Context, draft domain.ProjectDraft, reviewToken string, createdBy int64) (domain.Project, error) {
	if err := p.check("Create"); err != nil {
		return domain.Project{}, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.insert(domain.Project{Name: draft.Name, Client: draft.Client, ReviewToken: reviewToken, CreatedBy: createdBy}), nil
}

func (p *Projects) Touch(_ context.Context, id int64) error {
	if err := p.check("Touch"); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.items {
		if p.items[i].ID == id {
			p.items[i].UpdatedAt = Now()
			p.touches[id]++
			return nil
		}
	}
	return domain.ErrProjectNotFound
}

func (p *Projects) Touches(id int64) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.touches[id]
}
