package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	platformsqlite "needcode/internal/platform/sqlite"
	"needcode/internal/progress/domain"
)

func TestListDueReviewsExcludesEmptyNextReviewDate(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "progress.db")
	db, err := platformsqlite.Open(ctx, dbPath, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	repo := NewRepository(db)

	// 1. Non-SRS byo-db row: solved with empty next_review_date
	if err := repo.UpsertProgress(ctx, domain.ProblemProgress{
		Slug: "db-01-atomic-file", TrackID: "byo-db", Status: domain.StatusSolved,
		NextReviewDate: "", EaseFactor: 2.5, UpdatedAt: "2026-12-01T00:00:00Z",
	}); err != nil {
		t.Fatal(err)
	}
	// 2. Attempted DSA row with empty next_review_date
	if err := repo.UpsertProgress(ctx, domain.ProblemProgress{
		Slug: "valid-anagram", TrackID: "dsa", Status: domain.StatusAttempted,
		NextReviewDate: "", EaseFactor: 2.5, UpdatedAt: "2026-12-01T00:00:00Z",
	}); err != nil {
		t.Fatal(err)
	}
	// 3. Future DSA row (not due yet)
	if err := repo.UpsertProgress(ctx, domain.ProblemProgress{
		Slug: "three-sum", TrackID: "dsa", Status: domain.StatusSolved,
		NextReviewDate: "2026-12-05", EaseFactor: 2.5, UpdatedAt: "2026-12-01T00:00:00Z",
	}); err != nil {
		t.Fatal(err)
	}
	// 4. Actually due DSA row
	if err := repo.UpsertProgress(ctx, domain.ProblemProgress{
		Slug: "two-sum", TrackID: "dsa", Status: domain.StatusSolved,
		NextReviewDate: "2026-12-01", EaseFactor: 2.5, UpdatedAt: "2026-12-01T00:00:00Z",
	}); err != nil {
		t.Fatal(err)
	}

	due, err := repo.ListDueReviews(ctx, "2026-12-01")
	if err != nil {
		t.Fatalf("ListDueReviews failed: %v", err)
	}
	if len(due) != 1 || due[0].Slug != "two-sum" {
		t.Fatalf("expected ONLY two-sum as due review, got %+v", due)
	}
}
