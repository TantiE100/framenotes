package testsupport

import (
	"context"
	"strings"
	"sync"

	"framenotes/api/internal/domain"
)

type storedEditor struct {
	editor domain.Editor
	hash   string
}

type Editors struct {
	Failures
	mu      sync.Mutex
	nextID  int64
	editors []storedEditor
}

func NewEditors() *Editors {
	return &Editors{}
}

func (e *Editors) Seed(profile domain.EditorProfile, passwordHash string) domain.Editor {
	editor, _ := e.Create(context.Background(), profile, passwordHash)
	return editor
}

func (e *Editors) Find(_ context.Context, id int64) (domain.Editor, error) {
	if err := e.check("Find"); err != nil {
		return domain.Editor{}, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, stored := range e.editors {
		if stored.editor.ID == id {
			return stored.editor, nil
		}
	}
	return domain.Editor{}, domain.ErrEditorNotFound
}

func (e *Editors) FindCredentialsByEmail(_ context.Context, email string) (domain.EditorCredentials, error) {
	if err := e.check("FindCredentialsByEmail"); err != nil {
		return domain.EditorCredentials{}, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, stored := range e.editors {
		if strings.EqualFold(stored.editor.Email, email) {
			return domain.EditorCredentials{ID: stored.editor.ID, PasswordHash: stored.hash}, nil
		}
	}
	return domain.EditorCredentials{}, domain.ErrEditorNotFound
}

func (e *Editors) Create(_ context.Context, profile domain.EditorProfile, passwordHash string) (domain.Editor, error) {
	if err := e.check("Create"); err != nil {
		return domain.Editor{}, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, stored := range e.editors {
		if strings.EqualFold(stored.editor.Email, profile.Email) {
			return domain.Editor{}, domain.ErrEmailTaken
		}
	}
	e.nextID++
	created := Now()
	editor := domain.Editor{ID: e.nextID, Name: profile.Name, Email: profile.Email, CreatedAt: created, UpdatedAt: created}
	e.editors = append(e.editors, storedEditor{editor: editor, hash: passwordHash})
	return editor, nil
}

func (e *Editors) Count() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.editors)
}
