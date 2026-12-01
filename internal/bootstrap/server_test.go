package bootstrap

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"needcode/internal/platform/config"
	"needcode/web"
)

func contentDirForBootstrapTest(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", "..", "content"))
}

func doJSON(t *testing.T, h http.Handler, method, path, host string, body any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, "http://"+host+path, &buf)
	req.Host = host
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestFullStackAPIIntegration(t *testing.T) {
	ctx := context.Background()
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, loc)

	cfg := config.Config{
		BindAddr:       "127.0.0.1:3333",
		AllowedHosts:   []string{"localhost:3333", "127.0.0.1:3333"},
		AccessToken:    "integration-secret",
		DataDir:        t.TempDir(),
		ContentDir:     contentDirForBootstrapTest(t),
		GoplsPath:      "gopls",
		CompileTimeout: 15 * time.Second,
	}

	app, err := NewApp(ctx, cfg, web.DistFS(), func() time.Time { return now }, loc)
	if err != nil {
		t.Fatalf("NewApp failed: %v", err)
	}
	defer app.Close()

	h := app.Server.Handler
	host := "localhost:3333"

	// 1. Security rejections: spoofed Host -> 403; text/plain -> 415; missing token -> 401; unlock -> cookie -> 200
	if rec := doJSON(t, h, http.MethodGet, "/api/tracks", "evil.com:3333", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("spoofed Host got %d, want 403", rec.Code)
	}
	reqPlain := httptest.NewRequest(http.MethodPost, "http://"+host+"/api/auth/unlock", bytes.NewBufferString(`{"token":"integration-secret"}`))
	reqPlain.Host = host
	reqPlain.Header.Set("Content-Type", "text/plain")
	recPlain := httptest.NewRecorder()
	h.ServeHTTP(recPlain, reqPlain)
	if recPlain.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain got %d, want 415", recPlain.Code)
	}

	if rec := doJSON(t, h, http.MethodGet, "/api/tracks", host, nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /api/tracks got %d, want 401", rec.Code)
	}

	recUnlock := doJSON(t, h, http.MethodPost, "/api/auth/unlock", host, map[string]string{"token": "integration-secret"})
	if recUnlock.Code != http.StatusOK || len(recUnlock.Result().Cookies()) == 0 {
		t.Fatalf("unlock failed: code=%d body=%s", recUnlock.Code, recUnlock.Body.String())
	}
	sessionCookie := recUnlock.Result().Cookies()[0]

	// 2. Tracks, Roadmap, Today
	recTracks := doJSON(t, h, http.MethodGet, "/api/tracks", host, nil, sessionCookie)
	if recTracks.Code != http.StatusOK {
		t.Fatalf("/api/tracks got %d: %s", recTracks.Code, recTracks.Body.String())
	}
	var tracksResp struct {
		Tracks []struct {
			ID string `json:"id"`
		} `json:"tracks"`
	}
	if err := json.Unmarshal(recTracks.Body.Bytes(), &tracksResp); err != nil || len(tracksResp.Tracks) != 2 {
		t.Fatalf("unexpected tracks: %s", recTracks.Body.String())
	}

	for _, tr := range []string{"dsa", "byo-db"} {
		recRM := doJSON(t, h, http.MethodGet, "/api/roadmap?track="+tr, host, nil, sessionCookie)
		if recRM.Code != http.StatusOK {
			t.Fatalf("/api/roadmap?track=%s got %d: %s", tr, recRM.Code, recRM.Body.String())
		}
	}

	// 3. two-sum full lifecycle: GET -> POST /hints -> POST /run sample -> POST /run custom -> POST /submit -> POST /reflect -> GET /api/today
	recUnit := doJSON(t, h, http.MethodGet, "/api/units/two-sum", host, nil, sessionCookie)
	if recUnit.Code != http.StatusOK {
		t.Fatalf("GET two-sum got %d: %s", recUnit.Code, recUnit.Body.String())
	}

	recHint := doJSON(t, h, http.MethodPost, "/api/units/two-sum/hints", host, map[string]any{
		"action": "unlock_hint", "level": 1,
	}, sessionCookie)
	if recHint.Code != http.StatusOK {
		t.Fatalf("unlock hint got %d: %s", recHint.Code, recHint.Body.String())
	}
	// Reload GET two-sum verifies hint persisted
	recUnit2 := doJSON(t, h, http.MethodGet, "/api/units/two-sum", host, nil, sessionCookie)
	var unitBody struct {
		ActiveAttempt struct {
			MaxHintLevel int `json:"max_hint_level"`
		} `json:"active_attempt"`
	}
	_ = json.Unmarshal(recUnit2.Body.Bytes(), &unitBody)
	if unitBody.ActiveAttempt.MaxHintLevel != 1 {
		t.Fatalf("expected persisted max_hint_level=1, got %d", unitBody.ActiveAttempt.MaxHintLevel)
	}

	// Unordered solution returning [i, j] (i.e. [2, 1] for nums=[3,2,4], target=6) MUST pass!
	twoSumCode := `package twosum

func twoSum(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))
	for i, x := range nums {
		if j, ok := seen[target-x]; ok {
			return []int{i, j}
		}
		seen[x] = i
	}
	return nil
}
`
	filesPayload := []map[string]string{{"name": "solution.go", "content": twoSumCode}}

	recRunSample := doJSON(t, h, http.MethodPost, "/api/units/two-sum/run", host, map[string]any{
		"mode": "sample", "files": filesPayload,
	}, sessionCookie)
	if recRunSample.Code != http.StatusOK {
		t.Fatalf("run sample got %d: %s", recRunSample.Code, recRunSample.Body.String())
	}
	var runRes struct {
		Passed      bool `json:"passed"`
		PassedCount int  `json:"passed_count"`
	}
	_ = json.Unmarshal(recRunSample.Body.Bytes(), &runRes)
	if !runRes.Passed || runRes.PassedCount != 3 {
		t.Fatalf("expected sample pass (3 cases), got: %s", recRunSample.Body.String())
	}

	recRunCustom := doJSON(t, h, http.MethodPost, "/api/units/two-sum/run", host, map[string]any{
		"mode":         "custom",
		"custom_input": `{"nums":[3,2,4],"target":6}`,
		"files":        filesPayload,
	}, sessionCookie)
	if recRunCustom.Code != http.StatusOK {
		t.Fatalf("run custom got %d: %s", recRunCustom.Code, recRunCustom.Body.String())
	}
	runRes = struct {
		Passed      bool `json:"passed"`
		PassedCount int  `json:"passed_count"`
	}{}
	_ = json.Unmarshal(recRunCustom.Body.Bytes(), &runRes)
	if !runRes.Passed || runRes.PassedCount != 1 {
		t.Fatalf("expected custom unordered [2,1] pass, got: %s", recRunCustom.Body.String())
	}

	recSubmit := doJSON(t, h, http.MethodPost, "/api/units/two-sum/submit", host, map[string]any{
		"interview_mode": true,
		"files":          filesPayload,
	}, sessionCookie)
	if recSubmit.Code != http.StatusOK {
		t.Fatalf("submit two-sum got %d: %s", recSubmit.Code, recSubmit.Body.String())
	}
	var subResp struct {
		Result struct {
			Passed bool `json:"passed"`
		} `json:"result"`
		Progress struct {
			Status         string `json:"status"`
			NextReviewDate string `json:"next_review_date"`
		} `json:"progress"`
	}
	_ = json.Unmarshal(recSubmit.Body.Bytes(), &subResp)
	if !subResp.Result.Passed || subResp.Progress.Status != "solved" || subResp.Progress.NextReviewDate != "2026-12-02" {
		t.Fatalf("unexpected submit response (expected light_hint auto-SRS next=2026-12-02): %s", recSubmit.Body.String())
	}

	recReflect := doJSON(t, h, http.MethodPost, "/api/units/two-sum/reflect", host, map[string]any{
		"autonomy":         "light_hint",
		"complexity_time":  "O(n)",
		"complexity_space": "O(n)",
		"note":             "Dùng map tra cứu phần bù target - x trong O(1).",
	}, sessionCookie)
	if recReflect.Code != http.StatusOK {
		t.Fatalf("reflect two-sum got %d: %s", recReflect.Code, recReflect.Body.String())
	}

	// 4. Non-SRS units (go-slices-and-capacity and db-01-atomic-file) flip to solved immediately & NEVER appear in due_reviews
	goSlicesSol, err := os.ReadFile(filepath.Join(cfg.ContentDir, "tracks/dsa/units/go-slices-and-capacity/solution.go"))
	if err != nil {
		t.Fatal(err)
	}
	recSubToolkit := doJSON(t, h, http.MethodPost, "/api/units/go-slices-and-capacity/submit", host, map[string]any{
		"interview_mode": false,
		"files":          []map[string]string{{"name": "solution.go", "content": string(goSlicesSol)}},
	}, sessionCookie)
	if recSubToolkit.Code != http.StatusOK {
		t.Fatalf("submit go-slices got %d: %s", recSubToolkit.Code, recSubToolkit.Body.String())
	}
	_ = json.Unmarshal(recSubToolkit.Body.Bytes(), &subResp)
	if !subResp.Result.Passed || subResp.Progress.Status != "solved" || subResp.Progress.NextReviewDate != "" {
		t.Fatalf("expected non-SRS toolkit solved with empty next_review_date: %s", recSubToolkit.Body.String())
	}

	db01SolRaw, err := os.ReadFile(filepath.Join(cfg.ContentDir, "tracks/byo-db/units/db-01-atomic-file/solution/storage.go"))
	if err != nil {
		t.Fatal(err)
	}
	// Strip //go:build ignore as the editor would send
	db01Sol := string(bytes.TrimPrefix(db01SolRaw, []byte("//go:build ignore\n\n")))
	recSubDB01 := doJSON(t, h, http.MethodPost, "/api/units/db-01-atomic-file/submit", host, map[string]any{
		"interview_mode": false,
		"files":          []map[string]string{{"name": "storage.go", "content": db01Sol}},
	}, sessionCookie)
	if recSubDB01.Code != http.StatusOK {
		t.Fatalf("submit db-01 got %d: %s", recSubDB01.Code, recSubDB01.Body.String())
	}
	_ = json.Unmarshal(recSubDB01.Body.Bytes(), &subResp)
	if !subResp.Result.Passed || subResp.Progress.Status != "solved" || subResp.Progress.NextReviewDate != "" {
		t.Fatalf("expected non-SRS db-01 solved with empty next_review_date: %s", recSubDB01.Body.String())
	}

	recToday := doJSON(t, h, http.MethodGet, "/api/today", host, nil, sessionCookie)
	if recToday.Code != http.StatusOK {
		t.Fatalf("GET /api/today got %d: %s", recToday.Code, recToday.Body.String())
	}
	var todayResp struct {
		DueReviews []struct {
			Slug string `json:"slug"`
		} `json:"due_reviews"`
	}
	_ = json.Unmarshal(recToday.Body.Bytes(), &todayResp)
	if len(todayResp.DueReviews) != 0 {
		t.Fatalf("expected 0 due_reviews today (db-01 & go-slices never SRS, two-sum due tomorrow), got %+v", todayResp.DueReviews)
	}

	// 5. Path traversal GET /api/units/..%2Fetc -> 400
	recTrav := doJSON(t, h, http.MethodGet, "/api/units/..%2Fetc", host, nil, sessionCookie)
	if recTrav.Code != http.StatusBadRequest {
		t.Fatalf("path traversal got %d, want 400: %s", recTrav.Code, recTrav.Body.String())
	}
}
