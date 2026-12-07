package app

import (
	"context"
	"fmt"
	"io"

	"framenotes/api/internal/application/editor"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/infrastructure/outbound/bcrypt"
	"framenotes/api/internal/infrastructure/outbound/postgres"
	"framenotes/api/internal/platform/database"
)

type EditorDependencies struct {
	DB         *database.DB
	BcryptCost int
	Random     io.Reader
	Output     io.Writer
}

func CreateEditor(ctx context.Context, dependencies EditorDependencies, email, name string) error {
	editors, err := editor.NewUseCase(postgres.NewEditorRepository(dependencies.DB), bcrypt.NewHasher(dependencies.BcryptCost), dependencies.Random)
	if err != nil {
		return err
	}
	created, password, err := editors.Create(ctx, domain.EditorProfile{Email: email, Name: name})
	if err != nil {
		return fmt.Errorf("create-editor %s: %w", email, err)
	}
	_, err = fmt.Fprintf(dependencies.Output, "Editor %s creado.\nContraseña: %s\n", created.Email, password)
	return err
}
