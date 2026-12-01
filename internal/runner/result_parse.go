package runner

import (
	"encoding/json"
	"os"
	"strings"

	"needcode/content/testkit"
)

// CaseResult biểu diễn kết quả chi tiết của một test case.
type CaseResult struct {
	CaseID          string
	Name            string
	Kind            string
	Status          string // "pass" | "fail" | "tle"
	InputDisplay    string
	ExpectedDisplay string
	ActualDisplay   string
	Stdout          string
	Error           string
	RenderHint      string
	DurationMS      float64
	AllocBytes      uint64
}

func trimCrashExcerpt(raw string) string {
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	var keep []string
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" || strings.HasPrefix(t, "=== RUN") || strings.HasPrefix(t, "FAIL\t") {
			continue
		}
		keep = append(keep, t)
		if len(keep) >= 8 {
			break
		}
	}
	excerpt := strings.Join(keep, "\n")
	if len(excerpt) > 1000 {
		excerpt = excerpt[:1000]
	}
	if excerpt == "" {
		return "Tiến trình kết thúc bất thường (crash hoặc tràn ngăn xếp)."
	}
	return excerpt
}

// parseResultEvents đọc NEEDCODE_RESULT_FILE JSONL và tổng hợp các case dang dở khi tiến trình bị timeout hoặc crash.
func parseResultEvents(path string, timedOut bool, rawOutput string) []CaseResult {
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return nil
	}

	var order []string
	byID := make(map[string]*CaseResult)
	finished := make(map[string]bool)

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var ev testkit.EventRecord
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			continue
		}
		if ev.CaseID == "" {
			continue
		}
		switch ev.Event {
		case "case_start":
			if _, exists := byID[ev.CaseID]; !exists {
				order = append(order, ev.CaseID)
			}
			byID[ev.CaseID] = &CaseResult{
				CaseID:          ev.CaseID,
				Name:            ev.Name,
				Kind:            ev.Kind,
				Status:          "fail",
				InputDisplay:    ev.InputDisplay,
				ExpectedDisplay: ev.ExpectedDisplay,
				RenderHint:      ev.RenderHint,
			}
		case "case_end":
			if _, exists := byID[ev.CaseID]; !exists {
				order = append(order, ev.CaseID)
			}
			byID[ev.CaseID] = &CaseResult{
				CaseID:          ev.CaseID,
				Name:            ev.Name,
				Kind:            ev.Kind,
				Status:          ev.Status,
				InputDisplay:    ev.InputDisplay,
				ExpectedDisplay: ev.ExpectedDisplay,
				ActualDisplay:   ev.ActualDisplay,
				Stdout:          ev.Stdout,
				Error:           ev.Error,
				RenderHint:      ev.RenderHint,
				DurationMS:      ev.DurationMS,
				AllocBytes:      ev.AllocBytes,
			}
			finished[ev.CaseID] = true
		}
	}

	out := make([]CaseResult, 0, len(order))
	for _, id := range order {
		c := byID[id]
		if !finished[id] {
			if timedOut {
				c.Status = "tle"
				c.Error = "Quá thời gian thực thi (TLE)."
			} else {
				c.Status = "fail"
				c.Error = trimCrashExcerpt(rawOutput)
			}
		}
		out = append(out, *c)
	}
	return out
}
