package fsloader

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadUnifiedTracksAndOverlayFolding(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "tracks.json"), `{
		"tracks": [
			{"id":"byo-db","title":"BYO DB","description":"DB track","timeout_s":20,"srs_enabled":false,"hints_enabled":true}
		]
	}`)
	writeFile(t, filepath.Join(dir, "tracks/byo-db/groups/phase-1.json"), `{
		"slug":"phase-1","track_id":"byo-db","title":"Giai đoạn 1","summary":"Tóm tắt","invariant":"Bất biến",
		"mental_model_md":"## Mô hình","go_template":"","stage":1,"order":1,"depends_on":[],"when_to_use":[],"signals":[],"pitfalls":[]
	}`)

	// m1 creates a.go
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m1/unit.json"), `{
		"slug":"m1","track_id":"byo-db","group":"phase-1","title":"M1","order":1,"priority":"core",
		"workspace_group":"byo-db","touched_files":["a.go"],"statement_md":"m1","explanation_md":"e1"
	}`)
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m1/starter/a.go"), "//go:build ignore\n\npackage byodb\n// starter a1\n")
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m1/solution/a.go"), "//go:build ignore\n\npackage byodb\nconst A = 1\n")
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m1/milestone_test.go"), "//go:build ignore\n\npackage byodb\n")

	// m2 modifies a.go + adds b.go
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m2/unit.json"), `{
		"slug":"m2","track_id":"byo-db","group":"phase-1","title":"M2","order":2,"priority":"core",
		"workspace_group":"byo-db","previous_unit":"m1","touched_files":["a.go","b.go"],"statement_md":"m2","explanation_md":"e2"
	}`)
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m2/starter/b.go"), "//go:build ignore\n\npackage byodb\n// starter b2\n")
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m2/solution/a.go"), "//go:build ignore\n\npackage byodb\nconst A = 2\n")
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m2/solution/b.go"), "//go:build ignore\n\npackage byodb\nconst B = 2\n")
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m2/milestone_test.go"), "//go:build ignore\n\npackage byodb\n")

	// m3 modifies b.go only
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m3/unit.json"), `{
		"slug":"m3","track_id":"byo-db","group":"phase-1","title":"M3","order":3,"priority":"core",
		"workspace_group":"byo-db","previous_unit":"m2","touched_files":["b.go"],"statement_md":"m3","explanation_md":"e3"
	}`)
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m3/starter/b.go"), "//go:build ignore\n\npackage byodb\n// starter b3\n")
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m3/solution/b.go"), "//go:build ignore\n\npackage byodb\nconst B = 3\n")
	writeFile(t, filepath.Join(dir, "tracks/byo-db/units/m3/milestone_test.go"), "//go:build ignore\n\npackage byodb\n")

	loader, err := Load(dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	snap3, err := loader.ResolveSnapshot("m3")
	if err != nil {
		t.Fatalf("ResolveSnapshot(m3): %v", err)
	}
	got3 := map[string]string{}
	for _, f := range snap3 {
		got3[f.Name] = f.Content
	}
	if got3["a.go"] != "package byodb\nconst A = 2\n" || got3["b.go"] != "package byodb\nconst B = 3\n" {
		t.Fatalf("unexpected m3 snapshot: %+v", got3)
	}

	base3, err := loader.ResolveBaseline("m3")
	if err != nil {
		t.Fatalf("ResolveBaseline(m3): %v", err)
	}
	gotBase3 := map[string]string{}
	for _, f := range base3 {
		gotBase3[f.Name] = f.Content
	}
	if gotBase3["a.go"] != "package byodb\nconst A = 2\n" || gotBase3["b.go"] != "package byodb\nconst B = 2\n" {
		t.Fatalf("unexpected m3 baseline: %+v", gotBase3)
	}
}
