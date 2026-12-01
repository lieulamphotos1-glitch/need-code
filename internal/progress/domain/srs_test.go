package domain

import (
	"math"
	"testing"
	"time"
)

func TestComputeNextReviewAllTransitions(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		t.Fatalf("load Asia/Ho_Chi_Minh: %v", err)
	}
	// 23:45 local on 2026-12-01
	lateNight := time.Date(2026, 12, 1, 23, 45, 0, 0, loc)
	today := lateNight.In(loc).Format("2006-01-02")

	// 1. First solve solo -> interval=2, reps=1, ease=2.6, status=solved, next=2026-12-03
	p := ProblemProgress{Slug: "two-sum", TrackID: "dsa", EaseFactor: 2.5}
	p1 := ComputeNextReview(p, AutonomySolo, true, today, lateNight)
	if p1.Status != StatusSolved || p1.IntervalDays != 2 || p1.Repetitions != 1 || math.Abs(p1.EaseFactor-2.6) > 1e-9 || p1.NextReviewDate != "2026-12-03" || !p1.InterviewAC {
		t.Fatalf("first solo mismatch: %+v", p1)
	}

	// 2. Second solve solo on due date -> interval=5, reps=2, ease=2.7
	p2 := ComputeNextReview(p1, AutonomySolo, false, "2026-12-03", lateNight.Add(48*time.Hour))
	if p2.IntervalDays != 5 || p2.Repetitions != 2 || math.Abs(p2.EaseFactor-2.7) > 1e-9 || p2.NextReviewDate != "2026-12-08" || !p2.InterviewAC {
		t.Fatalf("second solo mismatch: %+v", p2)
	}

	// 3. Third solve solo -> round(5 * 2.7) = 14, ease=2.8, monotonic cap 180
	p3 := ComputeNextReview(p2, AutonomySolo, false, "2026-12-08", lateNight.Add(7*24*time.Hour))
	if p3.IntervalDays != 14 || p3.Repetitions != 3 || math.Abs(p3.EaseFactor-2.8) > 1e-9 {
		t.Fatalf("third solo mismatch: %+v", p3)
	}
	high := ProblemProgress{Slug: "x", TrackID: "dsa", Status: StatusSolved, IntervalDays: 150, Repetitions: 5, EaseFactor: 2.95, NextReviewDate: "2026-12-01"}
	capped := ComputeNextReview(high, AutonomySolo, false, "2026-12-01", lateNight)
	if capped.IntervalDays != 180 || math.Abs(capped.EaseFactor-3.0) > 1e-9 {
		t.Fatalf("cap 180 / ease 3.0 mismatch: %+v", capped)
	}

	// 4. First & second light_hint -> interval=1, then 3, ease unchanged
	lh1 := ComputeNextReview(ProblemProgress{Slug: "a", TrackID: "dsa", EaseFactor: 2.5}, AutonomyLightHint, false, today, lateNight)
	if lh1.Status != StatusSolved || lh1.IntervalDays != 1 || lh1.Repetitions != 1 || lh1.EaseFactor != 2.5 || lh1.NextReviewDate != "2026-12-02" {
		t.Fatalf("first light_hint mismatch: %+v", lh1)
	}
	// At 07:00 next morning (2026-12-02), it IS due!
	morning := time.Date(2026, 12, 2, 7, 0, 0, 0, loc)
	if !(lh1.NextReviewDate <= morning.In(loc).Format("2006-12-02")) {
		t.Fatalf("expected 23:45 solve with interval 1 to be due at 07:00 next day")
	}
	lh2 := ComputeNextReview(lh1, AutonomyLightHint, false, "2026-12-02", morning)
	if lh2.IntervalDays != 3 || lh2.Repetitions != 2 || lh2.EaseFactor != 2.5 {
		t.Fatalf("second light_hint mismatch: %+v", lh2)
	}

	// 5. heavy_hint shrinks interval to max(1, min(3, round(prev*0.5))), needs_review, reps=0, ease-0.15
	hh := ComputeNextReview(p3, AutonomyHeavyHint, false, "2026-12-22", lateNight)
	if hh.Status != StatusNeedsReview || hh.Repetitions != 0 || hh.IntervalDays != 3 || math.Abs(hh.EaseFactor-2.65) > 1e-9 {
		t.Fatalf("heavy_hint mismatch: %+v", hh)
	}

	// 6. peeked resets interval=1, reps=0, needs_review, ease-0.20 (floor 1.3)
	pk := ComputeNextReview(ProblemProgress{Slug: "x", TrackID: "dsa", IntervalDays: 20, Repetitions: 4, EaseFactor: 1.35, NextReviewDate: "2026-12-01"}, AutonomyPeeked, false, "2026-12-01", lateNight)
	if pk.Status != StatusNeedsReview || pk.IntervalDays != 1 || pk.Repetitions != 0 || math.Abs(pk.EaseFactor-1.3) > 1e-9 {
		t.Fatalf("peeked mismatch: %+v", pk)
	}

	// 7. Early re-solve: solo keeps schedule; heavy_hint shrinks to needs_review
	earlySolo := ComputeNextReview(p2, AutonomySolo, true, "2026-12-04", lateNight)
	if earlySolo.NextReviewDate != "2026-12-08" || earlySolo.IntervalDays != 5 || earlySolo.Repetitions != 2 || !earlySolo.InterviewAC {
		t.Fatalf("early solo should preserve schedule: %+v", earlySolo)
	}
	earlyHeavy := ComputeNextReview(p2, AutonomyHeavyHint, false, "2026-12-04", lateNight)
	if earlyHeavy.Status != StatusNeedsReview || earlyHeavy.Repetitions != 0 || earlyHeavy.IntervalDays != 3 {
		t.Fatalf("early heavy_hint should shrink to needs_review: %+v", earlyHeavy)
	}

	// 8. Exit needs_review only via solo/light_hint
	exited := ComputeNextReview(hh, AutonomyLightHint, false, hh.NextReviewDate, lateNight)
	if exited.Status != StatusSolved {
		t.Fatalf("expected light_hint to exit needs_review to solved, got %q", exited.Status)
	}
}

func TestSuggestAndClampAutonomy(t *testing.T) {
	if got := SuggestAutonomy(ActiveAttempt{}); got != AutonomySolo {
		t.Fatalf("got %q, want solo", got)
	}
	if got := SuggestAutonomy(ActiveAttempt{MaxHintLevel: 2}); got != AutonomyLightHint {
		t.Fatalf("got %q, want light_hint", got)
	}
	if got := SuggestAutonomy(ActiveAttempt{MaxHintLevel: 3}); got != AutonomyHeavyHint {
		t.Fatalf("got %q, want heavy_hint", got)
	}
	if got := SuggestAutonomy(ActiveAttempt{PeekedSolution: true}); got != AutonomyPeeked {
		t.Fatalf("got %q, want peeked", got)
	}

	// Cannot upgrade peeked -> solo
	if got := ClampAutonomy(AutonomySolo, AutonomyPeeked); got != AutonomyPeeked {
		t.Fatalf("ClampAutonomy allowed upgrade: got %q, want peeked", got)
	}
	// CAN downgrade solo -> light_hint
	if got := ClampAutonomy(AutonomyLightHint, AutonomySolo); got != AutonomyLightHint {
		t.Fatalf("ClampAutonomy blocked downgrade: got %q, want light_hint", got)
	}
}
