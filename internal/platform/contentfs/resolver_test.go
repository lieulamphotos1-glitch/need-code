package contentfs

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"needcode/content"
)

func TestResolveTier3ExtractedContentPassesGoTest(t *testing.T) {
	emptyCwd := t.TempDir()
	dataDir := t.TempDir()

	resolved, source, err := Resolve("", emptyCwd, dataDir, content.FS)
	if err != nil {
		t.Fatalf("Resolve tier-3 failed: %v", err)
	}
	if source != "embedded" {
		t.Fatalf("source = %q, want embedded", source)
	}
	if _, err := os.Stat(filepath.Join(resolved, "go.mod")); err != nil {
		t.Fatalf("extracted go.mod missing: %v", err)
	}

	// Idempotent second call reuses extracted directory
	resolved2, source2, err := Resolve("", emptyCwd, dataDir, content.FS)
	if err != nil || resolved2 != resolved || source2 != "embedded" {
		t.Fatalf("second Resolve mismatch: (%q,%q,%v) vs %q", resolved2, source2, err, resolved)
	}

	// Actually run `go -C <extracted> test ./...` offline to prove standalone extraction is complete!
	cmd := exec.Command("go", "-C", resolved, "test", "./...")
	cmd.Env = append(os.Environ(),
		"GOTOOLCHAIN=local",
		"GOPROXY=off",
		"GOWORK=off",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("extracted content failed go test ./...: %v\n%s", err, string(out))
	}
}

func TestResolveTier1AndTier2(t *testing.T) {
	tmp := t.TempDir()
	contentDir := filepath.Join(tmp, "content")
	if err := os.MkdirAll(contentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contentDir, "go.mod"), []byte("module needcode/content\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Tier 1: explicit
	dir1, src1, err := Resolve(contentDir, t.TempDir(), t.TempDir(), content.FS)
	if err != nil || src1 != "env" || dir1 != contentDir {
		t.Fatalf("Tier 1 failed: dir=%q src=%q err=%v", dir1, src1, err)
	}

	// Tier 2: cwd/content/go.mod
	dir2, src2, err := Resolve("", tmp, t.TempDir(), content.FS)
	if err != nil || src2 != "local" || dir2 != contentDir {
		t.Fatalf("Tier 2 failed: dir=%q src=%q err=%v", dir2, src2, err)
	}
}
