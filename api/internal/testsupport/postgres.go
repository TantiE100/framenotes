package testsupport

import (
	"context"
	"testing"

	"framenotes/api/internal/platform/database"
)

func CreateEditor(t *testing.T, db *database.DB, email string) int64 {
	t.Helper()
	ctx := context.Background()
	var id int64
	err := db.Conn(ctx).QueryRow(ctx, `INSERT INTO editor (name, email, password_hash) VALUES ('Editor', $1, 'hash') RETURNING id`, email).Scan(&id)
	if err != nil {
		t.Fatalf("create editor: %v", err)
	}
	return id
}
