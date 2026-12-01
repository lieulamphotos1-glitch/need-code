package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var embeddedMigrations embed.FS

// Open mở CSDL SQLite với WAL + foreign_keys và áp dụng migration chuẩn có sao lưu tự động.
func Open(ctx context.Context, dbPath string, clock func() time.Time) (*sql.DB, error) {
	sub, err := fs.Sub(embeddedMigrations, "migrations")
	if err != nil {
		return nil, err
	}
	return OpenWithMigrations(ctx, dbPath, sub, clock)
}

// OpenWithMigrations mở CSDL SQLite và áp dụng tập migration cung cấp (hỗ trợ kiểm thử sao lưu trước migration).
func OpenWithMigrations(ctx context.Context, dbPath string, migFS fs.FS, clock func() time.Time) (*sql.DB, error) {
	if clock == nil {
		clock = time.Now
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("không tạo được thư mục chứa SQLite: %w", err)
	}

	existed := false
	if st, err := os.Stat(dbPath); err == nil && st.Size() > 0 {
		existed = true
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("mở SQLite thất bại: %w", err)
	}
	db.SetMaxOpenConns(1)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("kiểm tra kết nối SQLite thất bại: %w", err)
	}

	if _, err := db.ExecContext(ctx, `PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("thiết lập PRAGMA SQLite thất bại: %w", err)
	}

	if err := applyMigrations(ctx, db, dbPath, existed, migFS, clock); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func applyMigrations(ctx context.Context, db *sql.DB, dbPath string, existed bool, migFS fs.FS, clock func() time.Time) error {
	if migFS == nil {
		return nil
	}

	entries, err := fs.ReadDir(migFS, ".")
	if err != nil {
		return fmt.Errorf("đọc thư mục migrations thất bại: %w", err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil
	}

	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		return fmt.Errorf("tạo bảng schema_migrations thất bại: %w", err)
	}

	applied := make(map[string]bool)
	rows, err := db.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			rows.Close()
			return err
		}
		applied[v] = true
	}
	rows.Close()

	var pending []string
	for _, f := range files {
		if !applied[f] {
			pending = append(pending, f)
		}
	}
	if len(pending) == 0 {
		return nil
	}

	// Nếu DB đã tồn tại và có migration mới đang chờ, sao lưu bản nhất quán trước khi áp dụng.
	if existed && len(applied) > 0 {
		ts := clock().UTC().Format("20060102-150405")
		bakPath := fmt.Sprintf("%s.bak.%s", dbPath, ts)
		escaped := strings.ReplaceAll(bakPath, "'", "''")
		if _, err := db.ExecContext(ctx, fmt.Sprintf(`VACUUM INTO '%s'`, escaped)); err != nil {
			return fmt.Errorf("sao lưu SQLite trước migration thất bại: %w", err)
		}
	}

	nowStr := clock().UTC().Format(time.RFC3339)
	for _, f := range pending {
		sqlBytes, err := fs.ReadFile(migFS, f)
		if err != nil {
			return fmt.Errorf("đọc migration %s thất bại: %w", f, err)
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("chạy migration %s thất bại: %w", f, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, f, nowStr); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("ghi lịch sử migration %s thất bại: %w", f, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
