package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestOpenWALForeignKeysTablesAndBackupBeforeMigration(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "needcode.db")
	now := time.Date(2026, 12, 1, 10, 30, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	db, err := Open(ctx, dbPath, clock)
	if err != nil {
		t.Fatalf("Open initial failed: %v", err)
	}

	// Check WAL mode
	var journalMode string
	if err := db.QueryRowContext(ctx, `PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatal(err)
	}
	if strings.ToLower(journalMode) != "wal" {
		t.Errorf("journal_mode = %q, want wal", journalMode)
	}

	// Check foreign_keys = 1
	var fk int
	if err := db.QueryRowContext(ctx, `PRAGMA foreign_keys;`).Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if fk != 1 {
		t.Errorf("foreign_keys = %d, want 1", fk)
	}

	// Verify exact 5 domain tables + schema_migrations
	wantTables := []string{"active_attempts", "code_drafts", "problem_progress", "schema_migrations", "submissions", "user_preferences"}
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var gotTables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		gotTables = append(gotTables, name)
	}
	rows.Close()
	if strings.Join(gotTables, ",") != strings.Join(wantTables, ",") {
		t.Fatalf("tables = %v, want %v", gotTables, wantTables)
	}
	db.Close()

	// Reopening with no pending migrations MUST NOT create backup files
	db2, err := Open(ctx, dbPath, clock)
	if err != nil {
		t.Fatalf("second Open failed: %v", err)
	}
	db2.Close()

	baks, _ := filepath.Glob(dbPath + ".bak.*")
	if len(baks) != 0 {
		t.Fatalf("expected zero redundant backups when up-to-date, got %v", baks)
	}

	// Opening with a pending mock 002 migration MUST create backup BEFORE applying 002
	mockFS := fstest.MapFS{
		"001_init.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
		"002_mock.sql": &fstest.MapFile{Data: []byte("CREATE TABLE mock_extra (id INTEGER PRIMARY KEY);")},
	}
	db3, err := OpenWithMigrations(ctx, dbPath, mockFS, clock)
	if err != nil {
		t.Fatalf("OpenWithMigrations failed: %v", err)
	}
	defer db3.Close()

	baks, _ = filepath.Glob(dbPath + ".bak.*")
	if len(baks) != 1 {
		t.Fatalf("expected 1 backup before applying pending 002 migration, got %v", baks)
	}

	// Verify backup file is valid SQLite without mock_extra
	bakDB, err := OpenWithMigrations(ctx, baks[0], fstest.MapFS{}, clock)
	if err != nil {
		t.Fatalf("open backup db: %v", err)
	}
	defer bakDB.Close()
	var cnt int
	if err := bakDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='mock_extra'`).Scan(&cnt); err != nil {
		t.Fatal(err)
	}
	if cnt != 0 {
		t.Fatalf("backup should represent pre-migration state without mock_extra")
	}
}
