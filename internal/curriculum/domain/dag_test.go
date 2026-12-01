package domain

import (
	"testing"

	"needcode/content/manifest"
)

func TestValidateDAG(t *testing.T) {
	valid := []manifest.Group{
		{Slug: "a", TrackID: "dsa", Order: 1, DependsOn: nil},
		{Slug: "b", TrackID: "dsa", Order: 2, DependsOn: []string{"a"}},
		{Slug: "c", TrackID: "dsa", Order: 3, DependsOn: []string{"a", "b"}},
	}
	if err := ValidateDAG(valid); err != nil {
		t.Fatalf("expected valid DAG, got %v", err)
	}

	cyclic := []manifest.Group{
		{Slug: "a", TrackID: "dsa", Order: 1, DependsOn: []string{"b"}},
		{Slug: "b", TrackID: "dsa", Order: 2, DependsOn: []string{"a"}},
	}
	if err := ValidateDAG(cyclic); err == nil {
		t.Fatalf("expected error on cyclic DAG, got nil")
	}

	missingDep := []manifest.Group{
		{Slug: "a", TrackID: "dsa", Order: 1, DependsOn: []string{"nonexistent"}},
	}
	if err := ValidateDAG(missingDep); err == nil {
		t.Fatalf("expected error on missing dependency, got nil")
	}
}

func TestSelectNextUnitSkipsSolvedNeedsReviewOptionalAndToolkit(t *testing.T) {
	groups := []manifest.Group{
		{Slug: "go-toolkit", TrackID: "dsa", Order: 0},
		{Slug: "arrays-and-hashing", TrackID: "dsa", Order: 1},
		{Slug: "two-pointers", TrackID: "dsa", Order: 2},
	}
	units := []manifest.Unit{
		{Slug: "go-slices", TrackID: "dsa", Group: "go-toolkit", Order: 1, Priority: "core"},
		{Slug: "contains-duplicate", TrackID: "dsa", Group: "arrays-and-hashing", Order: 1, Priority: "core"},
		{Slug: "two-sum", TrackID: "dsa", Group: "arrays-and-hashing", Order: 2, Priority: "core"},
		{Slug: "optional-bonus", TrackID: "dsa", Group: "arrays-and-hashing", Order: 3, Priority: "optional"},
		{Slug: "valid-palindrome", TrackID: "dsa", Group: "two-pointers", Order: 1, Priority: "core"},
	}

	// Default starts at go-toolkit
	if got := SelectNextUnit("dsa", groups, units, map[string]string{}, false); got != "go-slices" {
		t.Fatalf("got %q, want go-slices", got)
	}
	// With skipToolkit=true, jumps to Stage 1
	if got := SelectNextUnit("dsa", groups, units, map[string]string{}, true); got != "contains-duplicate" {
		t.Fatalf("got %q, want contains-duplicate", got)
	}
	// Skips solved, needs_review, AND priority=optional!
	statuses := map[string]string{
		"go-slices":          "solved",
		"contains-duplicate": "solved",
		"two-sum":            "needs_review",
	}
	if got := SelectNextUnit("dsa", groups, units, statuses, false); got != "valid-palindrome" {
		t.Fatalf("got %q, want valid-palindrome (skipping solved, needs_review, optional)", got)
	}
}
