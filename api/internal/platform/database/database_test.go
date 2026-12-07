package database_test

import (
	"context"
	"errors"
	"testing"

	"framenotes/api/internal/platform/database"
	"framenotes/api/internal/platform/database/databasetest"
	"framenotes/api/migrations"
)

func freshDatabase(t *testing.T) string {
	return databasetest.NewURL(t)
}

func TestMigrateCreatesTheSchemaWithoutAccounts(t *testing.T) {
	databaseURL := freshDatabase(t)
	version, err := database.Migrate(databaseURL, migrations.Files)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if again, err := database.Migrate(databaseURL, migrations.Files); err != nil || again != version {
		t.Fatalf("second migrate should be a no-op, got version %d error %v", again, err)
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer db.Close()

	var tables int
	db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'
		AND table_name IN ('account', 'session', 'upload', 'template', 'presentation', 'asset', 'slide', 'source', 'source_chunk', 'dataset', 'data_row', 'agent_run', 'revision', 'revision_change', 'agent_step', 'preference', 'preference_offer', 'export')`).Scan(&tables)
	if tables != 18 {
		t.Fatalf("expected 18 tables, got %d", tables)
	}

	var accounts int
	db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM account`).Scan(&accounts)
	if accounts != 0 {
		t.Fatalf("migrations create no accounts, got %d", accounts)
	}
}

func TestInTxRollsBackOnError(t *testing.T) {
	databaseURL := freshDatabase(t)
	if _, err := database.Migrate(databaseURL, migrations.Files); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	ctx := context.Background()
	db, err := database.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer db.Close()

	failure := errors.New("abort")
	err = db.InTx(ctx, func(ctx context.Context) error {
		if _, err := db.Conn(ctx).Exec(ctx, `INSERT INTO account (name, email, password_hash) VALUES ('Ana', 'ana@example.com', 'hash')`); err != nil {
			return err
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("expected the callback error, got %v", err)
	}
	var count int
	db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM account`).Scan(&count)
	if count != 0 {
		t.Fatalf("insert should have been rolled back, found %d rows", count)
	}

	if err := db.InTx(ctx, func(ctx context.Context) error {
		_, err := db.Conn(ctx).Exec(ctx, `INSERT INTO account (name, email, password_hash) VALUES ('Ana', 'ana@example.com', 'hash')`)
		return err
	}); err != nil {
		t.Fatalf("commit: %v", err)
	}
	db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM account`).Scan(&count)
	if count != 1 {
		t.Fatalf("expected committed row, found %d", count)
	}
}

func TestPingAndConnectFailures(t *testing.T) {
	databaseURL := freshDatabase(t)
	ctx := context.Background()
	db, err := database.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := db.Conn(ctx).Exec(ctx, "SELECT 1"); err != nil {
		t.Fatalf("query: %v", err)
	}
	if err := db.Ping(ctx); err != nil {
		t.Fatalf("a connected database answers the ping: %v", err)
	}
	db.Close()
	if err := db.Ping(ctx); err == nil {
		t.Fatal("a closed database does not answer the ping")
	}
	if _, err := database.Connect(ctx, "postgres://nobody:wrong@127.0.0.1:1/none?connect_timeout=1"); err == nil {
		t.Fatal("an unreachable database must fail to connect")
	}
	if _, err := database.Connect(ctx, "::not a url::"); err == nil {
		t.Fatal("an invalid url must fail")
	}
	if _, err := database.Migrate("postgres://nobody:wrong@127.0.0.1:1/none?connect_timeout=1", migrations.Files); err == nil {
		t.Fatal("migrating an unreachable database must fail")
	}
}

func TestNestedTransactionsJoinTheOuterOne(t *testing.T) {
	databaseURL := freshDatabase(t)
	database.Migrate(databaseURL, migrations.Files)
	ctx := context.Background()
	db, _ := database.Connect(ctx, databaseURL)
	defer db.Close()
	abort := errors.New("abort")
	db.InTx(ctx, func(ctx context.Context) error {
		db.InTx(ctx, func(ctx context.Context) error {
			_, err := db.Conn(ctx).Exec(ctx, `INSERT INTO account (name, email, password_hash) VALUES ('Ana', 'ana@example.com', 'hash')`)
			return err
		})
		return abort
	})
	var count int
	db.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM account`).Scan(&count)
	if count != 0 {
		t.Fatal("an inner transaction commits only with the outer one")
	}
}
