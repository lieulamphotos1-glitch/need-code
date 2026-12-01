package manifest

import (
	"testing"
)

func TestValidateSlug(t *testing.T) {
	valid := []string{"two-sum", "db-01-atomic-file", "go-toolkit", "a", "a1-b2"}
	for _, s := range valid {
		if err := ValidateSlug(s); err != nil {
			t.Errorf("ValidateSlug(%q) unexpected error: %v", s, err)
		}
	}

	invalid := []string{"", "../etc", "a/b", "a\\b", "Upper", "-lead", "trail-", "a..b", "has space", "a_b"}
	for _, s := range invalid {
		if err := ValidateSlug(s); err == nil {
			t.Errorf("ValidateSlug(%q) expected error, got nil", s)
		}
	}
}

func TestValidateFilename(t *testing.T) {
	valid := []string{"solution.go", "kv.go", "ql_parser.go", "index_lab.go", "a1.go"}
	for _, f := range valid {
		if err := ValidateFilename(f); err != nil {
			t.Errorf("ValidateFilename(%q) unexpected error: %v", f, err)
		}
	}

	invalid := []string{"", "../evil.go", "sub/a.go", "sub\\a.go", "unit_test.go", "readme.md", ".hidden.go", "a..go", "has space.go"}
	for _, f := range invalid {
		if err := ValidateFilename(f); err == nil {
			t.Errorf("ValidateFilename(%q) expected error, got nil", f)
		}
	}
}

func TestStripBuildIgnore(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "go build ignore with blank line",
			in:   "//go:build ignore\n\npackage main\n\nfunc f() {}\n",
			want: "package main\n\nfunc f() {}\n",
		},
		{
			name: "both modern and legacy build ignore",
			in:   "//go:build ignore\n// +build ignore\n\npackage byodb\n",
			want: "package byodb\n",
		},
		{
			name: "crlf line endings",
			in:   "//go:build ignore\r\n\r\npackage byodb\r\n",
			want: "package byodb\r\n",
		},
		{
			name: "normal file unchanged",
			in:   "package dsa\n\nfunc twoSum() {}\n",
			want: "package dsa\n\nfunc twoSum() {}\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StripBuildIgnore(tc.in)
			if got != tc.want {
				t.Errorf("StripBuildIgnore() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDecodeStrictAndEffectiveFlags(t *testing.T) {
	rawTrack := []byte(`{"tracks":[{"id":"dsa","title":"DSA","description":"Desc","timeout_s":5,"srs_enabled":true,"hints_enabled":true}]}`)
	var reg TrackRegistry
	if err := DecodeStrict(rawTrack, &reg); err != nil {
		t.Fatalf("DecodeStrict valid tracks failed: %v", err)
	}
	if len(reg.Tracks) != 1 || reg.Tracks[0].ID != "dsa" {
		t.Fatalf("unexpected tracks: %+v", reg.Tracks)
	}

	unknownField := []byte(`{"slug":"two-sum","extra_bogus":1}`)
	var u Unit
	if err := DecodeStrict(unknownField, &u); err == nil {
		t.Fatalf("expected error on unknown JSON field, got nil")
	}

	f := false
	g := Group{Slug: "go-toolkit", TrackID: "dsa", SRSEnabled: &f, HintsEnabled: &f}
	if g.EffectiveSRSEnabled(reg.Tracks[0]) {
		t.Errorf("expected group SRSEnabled=false to override track true")
	}
	if g.EffectiveHintsEnabled(reg.Tracks[0]) {
		t.Errorf("expected group HintsEnabled=false to override track true")
	}
	gDefault := Group{Slug: "arrays-and-hashing", TrackID: "dsa"}
	if !gDefault.EffectiveSRSEnabled(reg.Tracks[0]) || !gDefault.EffectiveHintsEnabled(reg.Tracks[0]) {
		t.Errorf("expected nil group overrides to inherit track flags")
	}
}
