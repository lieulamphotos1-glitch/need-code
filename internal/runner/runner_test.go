package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func contentDirForTest(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", "..", "content"))
}

func writeTestOverlayFile(t *testing.T, dir, name, src string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestZeroCasesNeverPasses(t *testing.T) {
	svc, err := NewService(t.TempDir(), contentDirForTest(t), 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ovDir := t.TempDir()
	testPath := writeTestOverlayFile(t, ovDir, "unit_test.go", `package p
import "testing"
func TestAll(t *testing.T) {
	// Intentionally calls nothing -> 0 cases recorded!
}
`)
	res, err := svc.Run(context.Background(), RunRequest{
		WorkspaceKey:     "zero-cases",
		Mode:             "all",
		Timeout:          5 * time.Second,
		Files:            []FileContent{{Name: "solution.go", Content: "package p\n"}},
		TestOverlayFiles: map[string]string{"unit_test.go": testPath},
	})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if res.Passed {
		t.Fatalf("expected Passed=false when 0 cases recorded, got %+v", res)
	}
}

func TestGoTestOverlayLeavesWorkspaceClean(t *testing.T) {
	svc, err := NewService(t.TempDir(), contentDirForTest(t), 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ovDir := t.TempDir()
	testPath := writeTestOverlayFile(t, ovDir, "unit_test.go", `package p
import (
	"testing"
	"needcode/content/testkit"
)
func TestAll(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{ID: "c1", Name: "ok", Kind: "sample"}, func() (string, error) {
		if add(2, 3) != 5 {
			t.Fatal("bad")
		}
		return "5", nil
	})
}
`)
	res, err := svc.Run(context.Background(), RunRequest{
		WorkspaceKey:     "clean-overlay",
		Mode:             "all",
		Timeout:          5 * time.Second,
		Files:            []FileContent{{Name: "solution.go", Content: "package p\nfunc add(a, b int) int { return a + b }\n"}},
		TestOverlayFiles: map[string]string{"unit_test.go": testPath},
	})
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if !res.Passed || res.PassedCount != 1 {
		t.Fatalf("expected pass with 1 case, got %+v", res)
	}

	wsDir := filepath.Join(svc.WorkspaceRoot(), "clean-overlay")
	entries, err := os.ReadDir(wsDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), "_test.go") {
			t.Fatalf("workspace directory polluted with test file: %s", e.Name())
		}
	}
}

func TestInfiniteLoopTLEVsStackOverflowCrash(t *testing.T) {
	svc, err := NewService(t.TempDir(), contentDirForTest(t), 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ovDir := t.TempDir()
	testPath := writeTestOverlayFile(t, ovDir, "unit_test.go", `package p
import (
	"testing"
	"needcode/content/testkit"
)
func TestAll(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{ID: "c1", Name: "case 1", Kind: "sample"}, func() (string, error) {
		return "ok", nil
	})
	testkit.RunCase(t, testkit.CaseSpec{ID: "c2", Name: "case 2", Kind: "hidden"}, func() (string, error) {
		runBad()
		return "ok", nil
	})
}
`)

	// 1. Infinite loop -> Case 1 pass, Case 2 tle
	resTLE, err := svc.Run(context.Background(), RunRequest{
		WorkspaceKey:     "tle-test",
		Mode:             "all",
		Timeout:          600 * time.Millisecond,
		Files:            []FileContent{{Name: "solution.go", Content: "package p\nfunc runBad() { for {} }\n"}},
		TestOverlayFiles: map[string]string{"unit_test.go": testPath},
	})
	if err != nil {
		t.Fatalf("TLE Run error: %v", err)
	}
	if resTLE.Passed || !resTLE.TimedOut || len(resTLE.Cases) != 2 {
		t.Fatalf("expected TimedOut with 2 cases, got %+v", resTLE)
	}
	if resTLE.Cases[0].Status != "pass" || resTLE.Cases[1].Status != "tle" {
		t.Fatalf("expected [pass, tle], got [%s, %s]", resTLE.Cases[0].Status, resTLE.Cases[1].Status)
	}

	// 2. Stack overflow -> Case 1 pass, Case 2 fail (NOT tle!)
	resCrash, err := svc.Run(context.Background(), RunRequest{
		WorkspaceKey: "crash-test",
		Mode:         "all",
		Timeout:      5 * time.Second,
		Files: []FileContent{{
			Name: "solution.go",
			Content: `package p
func recurse(n int) int {
	var buf [4096]byte
	buf[0] = byte(n)
	return int(buf[0]) + recurse(n+1)
}
func runBad() { _ = recurse(1) }
`,
		}},
		TestOverlayFiles: map[string]string{"unit_test.go": testPath},
	})
	if err != nil {
		t.Fatalf("Crash Run error: %v", err)
	}
	if resCrash.Passed || resCrash.TimedOut || len(resCrash.Cases) != 2 {
		t.Fatalf("expected crash (TimedOut=false) with 2 cases, got %+v", resCrash)
	}
	if resCrash.Cases[0].Status != "pass" || resCrash.Cases[1].Status != "fail" {
		t.Fatalf("expected [pass, fail] on stack overflow, got [%s, %s]", resCrash.Cases[0].Status, resCrash.Cases[1].Status)
	}
	if resCrash.Cases[1].Error == "" {
		t.Fatalf("expected stderr excerpt on crash case")
	}
}

func TestSeparateCompileAndRunTimeout(t *testing.T) {
	// Compile takes >100ms, execution takes <10ms -> short run timeout (400ms) MUST NOT abort compilation!
	svc, err := NewService(t.TempDir(), contentDirForTest(t), 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ovDir := t.TempDir()
	testPath := writeTestOverlayFile(t, ovDir, "unit_test.go", `package p
import (
	"testing"
	"needcode/content/testkit"
)
func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{ID: "s1", Name: "fast", Kind: "sample"}, func() (string, error) {
		return "ok", nil
	})
}
`)
	res, err := svc.Run(context.Background(), RunRequest{
		WorkspaceKey:     "split-timeout",
		Mode:             "sample",
		Timeout:          500 * time.Millisecond,
		Files:            []FileContent{{Name: "solution.go", Content: "package p\n"}},
		TestOverlayFiles: map[string]string{"unit_test.go": testPath},
	})
	if err != nil || !res.Passed {
		t.Fatalf("expected pass with separate compile timeout, got res=%+v err=%v", res, err)
	}
}

func TestConcurrentRunsSameWorkspaceCancelPrior(t *testing.T) {
	svc, err := NewService(t.TempDir(), contentDirForTest(t), 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ovDir := t.TempDir()
	testPath := writeTestOverlayFile(t, ovDir, "unit_test.go", `package p
import (
	"testing"
	"needcode/content/testkit"
)
func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{ID: "s1", Name: "run", Kind: "sample"}, func() (string, error) {
		work()
		return "ok", nil
	})
}
`)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = svc.Run(context.Background(), RunRequest{
			WorkspaceKey:     "same-ws",
			Mode:             "sample",
			Timeout:          5 * time.Second,
			Files:            []FileContent{{Name: "solution.go", Content: "package p\nfunc work() { for {} }\n"}},
			TestOverlayFiles: map[string]string{"unit_test.go": testPath},
		})
	}()

	time.Sleep(150 * time.Millisecond)

	res2, err := svc.Run(context.Background(), RunRequest{
		WorkspaceKey:     "same-ws",
		Mode:             "sample",
		Timeout:          5 * time.Second,
		Files:            []FileContent{{Name: "solution.go", Content: "package p\nfunc work() {}\n"}},
		TestOverlayFiles: map[string]string{"unit_test.go": testPath},
	})
	wg.Wait()
	if err != nil || !res2.Passed {
		t.Fatalf("second run should cancel prior and pass cleanly, got res=%+v err=%v", res2, err)
	}
}

func TestBaselineCreatesBackupBeforeOverwrite(t *testing.T) {
	svc, err := NewService(t.TempDir(), contentDirForTest(t), 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	origContent := "package byodb\n// user custom code\n"
	if err := svc.WriteWorkspaceFiles("byo-db", []FileContent{{Name: "kv.go", Content: origContent}}); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC)
	backupDir, files, err := svc.ApplyBaselineWithBackup(
		"byo-db",
		[]FileContent{{Name: "kv.go", Content: "package byodb\n// baseline ch06\n"}},
		[]FileContent{{Name: "freelist.go", Content: "package byodb\n// starter ch07\n"}},
		func() time.Time { return now },
	)
	if err != nil {
		t.Fatalf("ApplyBaselineWithBackup failed: %v", err)
	}
	if backupDir == "" {
		t.Fatalf("expected non-empty backupDir")
	}
	bakData, err := os.ReadFile(filepath.Join(backupDir, "kv.go"))
	if err != nil {
		t.Fatalf("read backed up kv.go: %v", err)
	}
	if string(bakData) != origContent {
		t.Fatalf("backup mismatch: got %q, want %q", string(bakData), origContent)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 files after baseline+starter, got %d", len(files))
	}
}

func TestCustomInputViaFilesAndMalformedInputValidation(t *testing.T) {
	svc, err := NewService(t.TempDir(), contentDirForTest(t), 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}

	// Build a temporary reference package inside content-style layout
	refDir := filepath.Join(svc.WorkspaceRoot(), "_ref-oracle-test")
	if err := os.MkdirAll(refDir, 0o755); err != nil {
		t.Fatal(err)
	}
	oracleSol := "package p\nfunc doubleVal(x int) int { return x * 2 }\n"
	customTest := `package p
import (
	"fmt"
	"os"
	"testing"
	"needcode/content/testkit"
)
func TestCustom(t *testing.T) {
	var in struct { X int ` + "`json:\"x\"`" + ` }
	if err := testkit.CustomInputJSON(&in); err != nil {
		testkit.RunCase(t, testkit.CaseSpec{ID: "custom-1", Name: "Custom", Kind: "custom"}, func() (string, error) {
			return "", err
		})
		return
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		if err := testkit.WriteCustomExpected(doubleVal(in.X)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID: "custom-1", Name: "Custom", Kind: "custom",
		InputDisplay: fmt.Sprintf("x=%d", in.X), ExpectedDisplay: fmt.Sprintf("%d", want),
	}, func() (string, error) {
		got := doubleVal(in.X)
		if got != want {
			return fmt.Sprintf("%d", got), fmt.Errorf("got %d, want %d", got, want)
		}
		return fmt.Sprintf("%d", got), nil
	})
}
`
	if err := os.WriteFile(filepath.Join(refDir, "solution.go"), []byte(oracleSol), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refDir, "unit_test.go"), []byte(customTest), 0o644); err != nil {
		t.Fatal(err)
	}

	// Valid custom JSON passes via oracle
	res, err := svc.Run(context.Background(), RunRequest{
		WorkspaceKey:     "custom-ok",
		Mode:             "custom",
		CustomInput:      `{"x": 21}`,
		Timeout:          5 * time.Second,
		Files:            []FileContent{{Name: "solution.go", Content: oracleSol}},
		TestOverlayFiles: map[string]string{"unit_test.go": filepath.Join(refDir, "unit_test.go")},
		ReferencePkgDir:  refDir,
	})
	if err != nil || !res.Passed || len(res.Cases) != 1 || res.Cases[0].ExpectedDisplay != "42" {
		t.Fatalf("custom valid failed: res=%+v err=%v", res, err)
	}

	// Malformed JSON fails cleanly without crashing
	resBad, err := svc.Run(context.Background(), RunRequest{
		WorkspaceKey:     "custom-ok",
		Mode:             "custom",
		CustomInput:      `{bad json`,
		Timeout:          5 * time.Second,
		Files:            []FileContent{{Name: "solution.go", Content: oracleSol}},
		TestOverlayFiles: map[string]string{"unit_test.go": filepath.Join(refDir, "unit_test.go")},
		ReferencePkgDir:  refDir,
	})
	if err != nil {
		t.Fatalf("malformed custom Run error: %v", err)
	}
	if resBad.Passed {
		t.Fatalf("expected malformed custom JSON to fail")
	}
}

func TestPathTraversalRejected(t *testing.T) {
	svc, err := NewService(t.TempDir(), contentDirForTest(t), 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, badName := range []string{"../evil.go", "sub/a.go", "unit_test.go"} {
		if err := svc.WriteWorkspaceFiles("two-sum", []FileContent{{Name: badName, Content: "package p\n"}}); err == nil {
			t.Errorf("expected path traversal rejection for %q", badName)
		}
	}
	if err := svc.WriteWorkspaceFiles("../escape", []FileContent{{Name: "solution.go", Content: "package p\n"}}); err == nil {
		t.Errorf("expected workspace key traversal rejection")
	}
}
