package testkit

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"needcode/content/trace"
)

func TestEqualUnordered(t *testing.T) {
	if !EqualUnordered([]int{1, 0}, []int{0, 1}) {
		t.Fatalf("expected [1,0] == [0,1] unordered")
	}
	if EqualUnordered([]int{1, 1}, []int{0, 1}) {
		t.Fatalf("expected [1,1] != [0,1]")
	}
	// Coordinate pair order MUST be preserved inside outer slice
	if EqualUnordered([][]int{{0, 4}}, [][]int{{4, 0}}) {
		t.Fatalf("EqualUnordered must NOT reorder inner slice: [0,4] != [4,0]")
	}
	if !EqualUnordered([][]int{{1, 3}, {-2, 2}}, [][]int{{-2, 2}, {1, 3}}) {
		t.Fatalf("EqualUnordered should ignore outer order")
	}
	// Duplicate permutations MUST fail
	dupPerms := [][]int{{1, 2, 3}, {1, 2, 3}, {1, 2, 3}, {1, 2, 3}, {1, 2, 3}, {1, 2, 3}}
	wantPerms := [][]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1}}
	if EqualUnordered(dupPerms, wantPerms) {
		t.Fatalf("EqualUnordered must reject duplicate elements")
	}
}

func TestEqualUnorderedNested(t *testing.T) {
	got := [][]int{{2, -1, -1}, {1, 0, -1}}
	want := [][]int{{-1, 0, 1}, {-1, -1, 2}}
	if !EqualUnorderedNested(got, want) {
		t.Fatalf("expected nested set-of-sets equal")
	}
	gotStr := [][]string{{"tan", "nat"}, {"bat"}, {"eat", "tea", "ate"}}
	wantStr := [][]string{{"bat"}, {"nat", "tan"}, {"ate", "eat", "tea"}}
	if !EqualUnorderedNested(gotStr, wantStr) {
		t.Fatalf("expected nested string sets equal")
	}
	if EqualUnorderedNested([][]int{{1, 2}, {1, 2}}, [][]int{{1, 2}, {2, 3}}) {
		t.Fatalf("expected mismatch on duplicate inner sets")
	}
}

func TestRunCaseWritesEventsAndTraceCaseID(t *testing.T) {
	dir := t.TempDir()
	resFile := filepath.Join(dir, "results.jsonl")
	traceFile := filepath.Join(dir, "trace.bin")
	t.Setenv("NEEDCODE_RESULT_FILE", resFile)
	t.Setenv("NEEDCODE_TRACE_FILE", traceFile)

	RunCase(t, CaseSpec{
		ID:              "sample-1",
		Name:            "Ví dụ 1",
		Kind:            "sample",
		InputDisplay:    "[2,7]",
		ExpectedDisplay: "[0,1]",
	}, func() (string, error) {
		trace.Vars("buoc-1", "i", 0, "sum", 9)
		return "[0,1]", nil
	})

	raw, err := os.ReadFile(resFile)
	if err != nil {
		t.Fatalf("read result file: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSONL events (start+end), got %d: %s", len(lines), string(raw))
	}
	var endEvt EventRecord
	if err := json.Unmarshal([]byte(lines[1]), &endEvt); err != nil {
		t.Fatalf("unmarshal end event: %v", err)
	}
	if endEvt.Event != "case_end" || endEvt.Status != "pass" || endEvt.CaseID != "sample-1" {
		t.Fatalf("unexpected end event: %+v", endEvt)
	}

	frames, err := trace.ReadTraceFile(traceFile)
	if err != nil {
		t.Fatalf("ReadTraceFile: %v", err)
	}
	if len(frames) != 1 || frames[0].CaseID != "sample-1" {
		t.Fatalf("expected 1 trace frame tagged with sample-1, got %+v", frames)
	}
}

func TestPerfDeadlineSubprocessHelper(t *testing.T) {
	if os.Getenv("NEEDCODE_TEST_PERF_SUBPROCESS") != "1" {
		t.Skip("helper subprocess only")
	}
	RunPerfCase(t, CaseSpec{
		ID:   "perf-hang",
		Name: "Kiểm thử vòng lặp vô hạn",
		Kind: "perf",
	}, 80*time.Millisecond, func() error {
		for {
			time.Sleep(10 * time.Millisecond)
		}
	})
}

func TestRunPerfCaseGoroutineDeadline(t *testing.T) {
	dir := t.TempDir()
	resFile := filepath.Join(dir, "perf_results.jsonl")

	start := time.Now()
	cmd := exec.Command(os.Args[0], "-test.run=^TestPerfDeadlineSubprocessHelper$")
	cmd.Env = append(os.Environ(),
		"NEEDCODE_TEST_PERF_SUBPROCESS=1",
		"NEEDCODE_RESULT_FILE="+resFile,
	)
	out, err := cmd.CombinedOutput()
	elapsed := time.Since(start)
	if err == nil {
		t.Fatalf("expected non-zero exit on perf deadline TLE; output=%s", string(out))
	}
	if elapsed < 350*time.Millisecond || elapsed > 3*time.Second {
		t.Fatalf("expected subprocess to terminate near 5*80ms=400ms, got %v", elapsed)
	}

	raw, readErr := os.ReadFile(resFile)
	if readErr != nil {
		t.Fatalf("read perf result file: %v (output=%s)", readErr, string(out))
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected case_start + case_end TLE, got: %s", string(raw))
	}
	var endEvt EventRecord
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &endEvt); err != nil {
		t.Fatalf("unmarshal end event: %v", err)
	}
	if endEvt.Status != "tle" || endEvt.DurationMS < 350 {
		t.Fatalf("expected tle status with duration >= 350ms, got %+v", endEvt)
	}
}

func TestCustomInputExpectedHelpers(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.json")
	expPath := filepath.Join(dir, "exp.json")
	if err := os.WriteFile(inPath, []byte(`{"nums":[3,2,4],"target":6}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEEDCODE_CUSTOM_INPUT_FILE", inPath)
	t.Setenv("NEEDCODE_CUSTOM_EXPECTED_FILE", expPath)

	var in struct {
		Nums   []int `json:"nums"`
		Target int   `json:"target"`
	}
	if err := CustomInputJSON(&in); err != nil {
		t.Fatalf("CustomInputJSON: %v", err)
	}
	if in.Target != 6 || len(in.Nums) != 3 {
		t.Fatalf("unexpected custom input: %+v", in)
	}
	if err := WriteCustomExpected([]int{1, 2}); err != nil {
		t.Fatalf("WriteCustomExpected: %v", err)
	}
	var got []int
	if err := ReadCustomExpected(&got); err != nil {
		t.Fatalf("ReadCustomExpected: %v", err)
	}
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("unexpected custom expected: %v", got)
	}
}
