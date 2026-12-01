package testkit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
	"time"

	"needcode/content/trace"
)

func init() {
	// Gioi han stack 64MB de de quy vo han crash som va ro rang thay vi an het RAM.
	debug.SetMaxStack(64 << 20)
}

// CaseSpec mo ta mot test case trong Hop dong Kiem thu Chung.
type CaseSpec struct {
	ID              string
	Name            string
	Kind            string // "sample" | "hidden" | "edge" | "perf" | "custom"
	InputDisplay    string
	ExpectedDisplay string
	RenderHint      string // "default" | "linked_list" | "binary_tree" | "graph"
}

// EventRecord la mot dong JSONL duoc ghi vao NEEDCODE_RESULT_FILE.
type EventRecord struct {
	Event           string  `json:"event"`
	CaseID          string  `json:"case_id"`
	Name            string  `json:"name"`
	Kind            string  `json:"kind"`
	Status          string  `json:"status,omitempty"`
	InputDisplay    string  `json:"input_display,omitempty"`
	ExpectedDisplay string  `json:"expected_display,omitempty"`
	ActualDisplay   string  `json:"actual_display,omitempty"`
	Stdout          string  `json:"stdout,omitempty"`
	Error           string  `json:"error,omitempty"`
	RenderHint      string  `json:"render_hint,omitempty"`
	DurationMS      float64 `json:"duration_ms,omitempty"`
	AllocBytes      uint64  `json:"alloc_bytes,omitempty"`
}

var eventMu sync.Mutex

func writeEvent(ev EventRecord) {
	path := os.Getenv("NEEDCODE_RESULT_FILE")
	if path == "" {
		return
	}
	eventMu.Lock()
	defer eventMu.Unlock()

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()

	line, err := json.Marshal(ev)
	if err != nil {
		return
	}
	line = append(line, '\n')
	_, _ = f.Write(line)
	_ = f.Sync()
}

func captureStdout(fn func()) string {
	// Chi bat stdout khi dang chay qua runner (co NEEDCODE_RESULT_FILE) de khong anh huong go test -v thong thuong.
	if os.Getenv("NEEDCODE_RESULT_FILE") == "" {
		fn()
		return ""
	}
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		fn()
		return ""
	}
	os.Stdout = w
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		const maxCapture = 16384
		_, _ = io.Copy(&buf, io.LimitReader(r, maxCapture))
		_, _ = io.Copy(io.Discard, r)
	}()

	func() {
		defer func() {
			os.Stdout = orig
			_ = w.Close()
		}()
		fn()
	}()
	<-done
	_ = r.Close()
	return buf.String()
}

// RunCase thuc thi mot test case chuc nang/bien, tu gan case_id cho trace, bat panic, do bo nho va ghi JSONL.
func RunCase(t *testing.T, spec CaseSpec, fn func() (actualDisplay string, err error)) {
	t.Helper()
	if spec.Kind == "" {
		spec.Kind = "hidden"
	}
	if spec.RenderHint == "" {
		spec.RenderHint = "default"
	}

	writeEvent(EventRecord{
		Event:           "case_start",
		CaseID:          spec.ID,
		Name:            spec.Name,
		Kind:            spec.Kind,
		InputDisplay:    spec.InputDisplay,
		ExpectedDisplay: spec.ExpectedDisplay,
		RenderHint:      spec.RenderHint,
	})

	trace.SetCurrentCaseID(spec.ID)
	defer trace.SetCurrentCaseID("")

	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	var (
		actual  string
		caseErr error
		elapsed time.Duration
	)
	stdout := captureStdout(func() {
		start := time.Now()
		defer func() {
			elapsed = time.Since(start)
			if r := recover(); r != nil {
				caseErr = fmt.Errorf("panic trong quá trình chạy: %v", r)
			}
		}()
		actual, caseErr = fn()
	})

	runtime.ReadMemStats(&memAfter)
	var allocBytes uint64
	if memAfter.TotalAlloc >= memBefore.TotalAlloc {
		allocBytes = memAfter.TotalAlloc - memBefore.TotalAlloc
	}

	status := "pass"
	errStr := ""
	if caseErr != nil {
		status = "fail"
		errStr = caseErr.Error()
	}

	writeEvent(EventRecord{
		Event:           "case_end",
		CaseID:          spec.ID,
		Name:            spec.Name,
		Kind:            spec.Kind,
		Status:          status,
		InputDisplay:    spec.InputDisplay,
		ExpectedDisplay: spec.ExpectedDisplay,
		ActualDisplay:   actual,
		Stdout:          stdout,
		Error:           errStr,
		RenderHint:      spec.RenderHint,
		DurationMS:      float64(elapsed.Nanoseconds()) / 1e6,
		AllocBytes:      allocBytes,
	})

	if caseErr != nil {
		t.Errorf("[%s] %s: %v", spec.ID, spec.Name, caseErr)
	}
}

// RunPerfCase thực thi bài kiểm thử hiệu năng có deadline nội bộ (budget*5) để cắt đứt brute force mà không bao giờ treo.
func RunPerfCase(t *testing.T, spec CaseSpec, budget time.Duration, fn func() error) {
	t.Helper()
	if spec.Kind == "" {
		spec.Kind = "perf"
	}
	if spec.RenderHint == "" {
		spec.RenderHint = "default"
	}
	if budget <= 0 {
		budget = 200 * time.Millisecond
	}
	deadline := budget * 5

	writeEvent(EventRecord{
		Event:           "case_start",
		CaseID:          spec.ID,
		Name:            spec.Name,
		Kind:            spec.Kind,
		InputDisplay:    spec.InputDisplay,
		ExpectedDisplay: spec.ExpectedDisplay,
		RenderHint:      spec.RenderHint,
	})

	trace.SetCurrentCaseID(spec.ID)
	defer trace.SetCurrentCaseID("")

	type perfOut struct {
		elapsed time.Duration
		err     error
	}

	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	done := make(chan perfOut, 1)
	go func() {
		start := time.Now()
		var err error
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic trong test hiệu năng: %v", r)
			}
			done <- perfOut{elapsed: time.Since(start), err: err}
		}()
		err = fn()
	}()

	timer := time.NewTimer(deadline)
	defer timer.Stop()

	select {
	case res := <-done:
		runtime.ReadMemStats(&memAfter)
		var allocBytes uint64
		if memAfter.TotalAlloc >= memBefore.TotalAlloc {
			allocBytes = memAfter.TotalAlloc - memBefore.TotalAlloc
		}
		ms := float64(res.elapsed.Nanoseconds()) / 1e6
		budgetMS := float64(budget.Nanoseconds()) / 1e6
		if res.err != nil {
			writeEvent(EventRecord{
				Event:           "case_end",
				CaseID:          spec.ID,
				Name:            spec.Name,
				Kind:            spec.Kind,
				Status:          "fail",
				InputDisplay:    spec.InputDisplay,
				ExpectedDisplay: spec.ExpectedDisplay,
				ActualDisplay:   fmt.Sprintf("%.2fms", ms),
				Error:           res.err.Error(),
				RenderHint:      spec.RenderHint,
				DurationMS:      ms,
				AllocBytes:      allocBytes,
			})
			t.Errorf("[%s] %s: %v", spec.ID, spec.Name, res.err)
			return
		}
		if res.elapsed > budget {
			errMsg := fmt.Sprintf("Vượt ngân sách thời gian: %.2fms > %.0fms", ms, budgetMS)
			writeEvent(EventRecord{
				Event:           "case_end",
				CaseID:          spec.ID,
				Name:            spec.Name,
				Kind:            spec.Kind,
				Status:          "tle",
				InputDisplay:    spec.InputDisplay,
				ExpectedDisplay: spec.ExpectedDisplay,
				ActualDisplay:   fmt.Sprintf("%.2fms", ms),
				Error:           errMsg,
				RenderHint:      spec.RenderHint,
				DurationMS:      ms,
				AllocBytes:      allocBytes,
			})
			t.Errorf("[%s] %s: %s", spec.ID, spec.Name, errMsg)
			return
		}
		writeEvent(EventRecord{
			Event:           "case_end",
			CaseID:          spec.ID,
			Name:            spec.Name,
			Kind:            spec.Kind,
			Status:          "pass",
			InputDisplay:    spec.InputDisplay,
			ExpectedDisplay: spec.ExpectedDisplay,
			ActualDisplay:   fmt.Sprintf("%.2fms", ms),
			RenderHint:      spec.RenderHint,
			DurationMS:      ms,
			AllocBytes:      allocBytes,
		})
	case <-timer.C:
		deadlineMS := float64(deadline.Nanoseconds()) / 1e6
		budgetMS := float64(budget.Nanoseconds()) / 1e6
		errMsg := fmt.Sprintf("Quá thời gian tối đa (TLE >= %.0fms, ngân sách %.0fms)", deadlineMS, budgetMS)
		writeEvent(EventRecord{
			Event:           "case_end",
			CaseID:          spec.ID,
			Name:            spec.Name,
			Kind:            spec.Kind,
			Status:          "tle",
			InputDisplay:    spec.InputDisplay,
			ExpectedDisplay: spec.ExpectedDisplay,
			ActualDisplay:   fmt.Sprintf(">= %.0fms (TLE)", deadlineMS),
			Error:           errMsg,
			RenderHint:      spec.RenderHint,
			DurationMS:      deadlineMS,
		})
		fmt.Fprintf(os.Stderr, "[%s] %s: %s\n", spec.ID, spec.Name, errMsg)
		os.Exit(1)
	}
}
