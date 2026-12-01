package usecase

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	platformsqlite "needcode/internal/platform/sqlite"
	progresssqlite "needcode/internal/progress/adapters/sqlite"
	"needcode/internal/progress/domain"
)

func newTestProgressService(t *testing.T, now time.Time) *Service {
	t.Helper()
	db, err := platformsqlite.Open(context.Background(), filepath.Join(t.TempDir(), "svc.db"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	return NewService(progresssqlite.NewRepository(db), func() time.Time { return now }, loc)
}

func TestNonSRSSubmitMarksSolved(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	svc := newTestProgressService(t, now)

	_, prog, err := svc.RecordSubmission(ctx, domain.SubmissionRecord{
		Slug: "db-01-atomic-file", Mode: "submit", Passed: true, PassedCount: 3, TotalCount: 3,
	}, "byo-db", false)
	if err != nil {
		t.Fatalf("RecordSubmission failed: %v", err)
	}
	if prog.Status != domain.StatusSolved || prog.NextReviewDate != "" || prog.LastSolvedAt == "" {
		t.Fatalf("expected non-SRS solved immediately with empty next_review_date, got %+v", prog)
	}

	prog2, err := svc.Reflect(ctx, "db-01-atomic-file", "byo-db", false, domain.ReflectionInput{
		Note: "Đã hiểu atomic rename + fsync parent dir.",
	})
	if err != nil {
		t.Fatalf("Reflect non-SRS failed: %v", err)
	}
	if prog2.Status != domain.StatusSolved || prog2.NextReviewDate != "" || prog2.ReflectionNote == "" {
		t.Fatalf("unexpected non-SRS reflect progress: %+v", prog2)
	}
}

func TestDSAAutoSRSOnSubmitAndDownwardOnlyReflect(t *testing.T) {
	ctx := context.Background()
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, loc)
	svc := newTestProgressService(t, now)

	// Reflect before passing MUST fail with ErrNotPassed
	if _, err := svc.Reflect(ctx, "two-sum", "dsa", true, domain.ReflectionInput{Autonomy: domain.AutonomySolo}); !errors.Is(err, ErrNotPassed) {
		t.Fatalf("expected ErrNotPassed before passing submit, got %v", err)
	}

	// Passing submit immediately persists default solo SRS schedule (even if user closes drawer!)
	att, prog, err := svc.RecordSubmission(ctx, domain.SubmissionRecord{
		Slug: "two-sum", Mode: "submit", Passed: true, PassedCount: 5, TotalCount: 5, InterviewMode: true,
	}, "dsa", true)
	if err != nil {
		t.Fatalf("RecordSubmission failed: %v", err)
	}
	if !att.PassedInAttempt || !att.InterviewModeClean {
		t.Fatalf("expected passed_in_attempt & interview_mode_clean, got %+v", att)
	}
	if prog.Status != domain.StatusSolved || prog.IntervalDays != 2 || prog.NextReviewDate != "2026-12-03" || !prog.InterviewAC {
		t.Fatalf("expected immediate auto-SRS on submit, got %+v", prog)
	}

	// Reflect downgrading solo -> light_hint recomputes from pre-submit state -> interval=1, next=2026-12-02
	prog2, err := svc.Reflect(ctx, "two-sum", "dsa", true, domain.ReflectionInput{
		Autonomy:        domain.AutonomyLightHint,
		ComplexityTime:  "O(n)",
		ComplexitySpace: "O(n)",
		Note:            "Dùng map tra cứu target - x.",
	})
	if err != nil {
		t.Fatalf("Reflect failed: %v", err)
	}
	if prog2.IntervalDays != 1 || prog2.NextReviewDate != "2026-12-02" || prog2.ComplexityTime != "O(n)" {
		t.Fatalf("expected downgraded light_hint SRS recomputed from pre-submit, got %+v", prog2)
	}
}

func TestPeekedPersistsAndNotTriggeredPostAC(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	svc := newTestProgressService(t, now)

	// Peek BEFORE pass -> peeked_solution = true persists & prevents upgrade in Reflect
	att, err := svc.UnlockSolution(ctx, "three-sum")
	if err != nil || !att.PeekedSolution {
		t.Fatalf("expected peeked_solution=true before pass, got %+v err=%v", att, err)
	}
	_, prog, err := svc.RecordSubmission(ctx, domain.SubmissionRecord{
		Slug: "three-sum", Mode: "submit", Passed: true, PassedCount: 4, TotalCount: 4,
	}, "dsa", true)
	if err != nil {
		t.Fatal(err)
	}
	if prog.Status != domain.StatusNeedsReview {
		t.Fatalf("expected needs_review after peeked pass, got %+v", prog)
	}
	// Attempt to claim solo in Reflect MUST be clamped to peeked
	progRef, err := svc.Reflect(ctx, "three-sum", "dsa", true, domain.ReflectionInput{Autonomy: domain.AutonomySolo})
	if err != nil {
		t.Fatal(err)
	}
	if progRef.Status != domain.StatusNeedsReview || progRef.AutonomyLevel != string(domain.AutonomyPeeked) {
		t.Fatalf("Reflect allowed upgrading peeked to solo: %+v", progRef)
	}

	// Peek AFTER passing TestAll MUST NOT trigger peeked_solution!
	if _, _, err := svc.RecordSubmission(ctx, domain.SubmissionRecord{
		Slug: "valid-anagram", Mode: "submit", Passed: true, PassedCount: 3, TotalCount: 3,
	}, "dsa", true); err != nil {
		t.Fatal(err)
	}
	attPost, err := svc.UnlockSolution(ctx, "valid-anagram")
	if err != nil {
		t.Fatal(err)
	}
	if attPost.PeekedSolution {
		t.Fatalf("unlocking solution AFTER passing TestAll must NOT set peeked_solution=true")
	}
}
