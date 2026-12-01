package runner

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"needcode/content/manifest"
	currhttp "needcode/internal/curriculum/adapters/httpapi"
	currports "needcode/internal/curriculum/ports"
	curriculumuc "needcode/internal/curriculum/usecase"
	"needcode/internal/platform/httpserver"
	proghttp "needcode/internal/progress/adapters/httpapi"
	progdomain "needcode/internal/progress/domain"
	progressuc "needcode/internal/progress/usecase"
)

type CaseResultDTO struct {
	CaseID          string  `json:"case_id"`
	Name            string  `json:"name"`
	Kind            string  `json:"kind"`
	Status          string  `json:"status"`
	InputDisplay    string  `json:"input_display"`
	ExpectedDisplay string  `json:"expected_display"`
	ActualDisplay   string  `json:"actual_display"`
	Stdout          string  `json:"stdout"`
	Error           string  `json:"error"`
	RenderHint      string  `json:"render_hint"`
	DurationMS      float64 `json:"duration_ms"`
	AllocBytes      uint64  `json:"alloc_bytes"`
}

type CompileErrorDTO struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
}

type TraceFrameDTO struct {
	Seq    int             `json:"seq"`
	CaseID string          `json:"case_id"`
	Engine string          `json:"engine"`
	Label  string          `json:"label"`
	State  json.RawMessage `json:"state"`
}

type RunResultDTO struct {
	Passed        bool              `json:"passed"`
	PassedCount   int               `json:"passed_count"`
	TotalCount    int               `json:"total_count"`
	TLECount      int               `json:"tle_count"`
	RuntimeMS     float64           `json:"runtime_ms"`
	AllocBytes    uint64            `json:"alloc_bytes"`
	TimedOut      bool              `json:"timed_out"`
	Cases         []CaseResultDTO   `json:"cases"`
	CompileErrors []CompileErrorDTO `json:"compile_errors"`
	TraceFrames   []TraceFrameDTO   `json:"trace_frames"`
	RawOutput     string            `json:"raw_output"`
}

// HTTPHandler kết nối runner, curriculum và progress cho các thao tác workspace và kiểm thử.
type HTTPHandler struct {
	runner     *Service
	curriculum *curriculumuc.Service
	progress   *progressuc.Service
	clock      func() time.Time
}

// NewHTTPHandler khởi tạo runner HTTP handler.
func NewHTTPHandler(r *Service, c *curriculumuc.Service, p *progressuc.Service, clock func() time.Time) *HTTPHandler {
	if clock == nil {
		clock = time.Now
	}
	return &HTTPHandler{runner: r, curriculum: c, progress: p, clock: clock}
}

// Register gắn toàn bộ route đơn vị bài học (get, draft, baseline, format, run, submit) vào apiMux.
func (h *HTTPHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/units/{slug}", h.handleGetUnit)
	mux.HandleFunc("PUT /api/units/{slug}/draft", h.handlePutDraft)
	mux.HandleFunc("POST /api/units/{slug}/baseline", h.handleBaseline)
	mux.HandleFunc("POST /api/units/{slug}/format", h.handleFormat)
	mux.HandleFunc("POST /api/units/{slug}/run", h.handleRun)
	mux.HandleFunc("POST /api/units/{slug}/submit", h.handleSubmit)
}

func workspaceKeyFor(u manifest.Unit) string {
	if u.WorkspaceGroup != "" {
		return u.WorkspaceGroup
	}
	return u.Slug
}

func toRunnerFiles(in []currports.FileContent) []FileContent {
	out := make([]FileContent, 0, len(in))
	for _, f := range in {
		out = append(out, FileContent{Name: f.Name, Content: f.Content})
	}
	return out
}

func toEditorFileDTOs(in []EditorFile) []currhttp.EditorFileDTO {
	out := make([]currhttp.EditorFileDTO, 0, len(in))
	for _, f := range in {
		out = append(out, currhttp.EditorFileDTO{
			Name:        f.Name,
			Content:     f.Content,
			LSPURI:      f.LSPURI,
			Editable:    f.Editable,
			IsReference: f.IsReference,
		})
	}
	return out
}

func toRunResultDTO(res RunResult) RunResultDTO {
	cases := make([]CaseResultDTO, 0, len(res.Cases))
	for _, c := range res.Cases {
		cases = append(cases, CaseResultDTO{
			CaseID:          c.CaseID,
			Name:            c.Name,
			Kind:            c.Kind,
			Status:          c.Status,
			InputDisplay:    c.InputDisplay,
			ExpectedDisplay: c.ExpectedDisplay,
			ActualDisplay:   c.ActualDisplay,
			Stdout:          c.Stdout,
			Error:           c.Error,
			RenderHint:      c.RenderHint,
			DurationMS:      c.DurationMS,
			AllocBytes:      c.AllocBytes,
		})
	}
	compErrs := make([]CompileErrorDTO, 0, len(res.CompileErrors))
	for _, ce := range res.CompileErrors {
		compErrs = append(compErrs, CompileErrorDTO{
			File:    ce.File,
			Line:    ce.Line,
			Column:  ce.Column,
			Message: ce.Message,
		})
	}
	frames := make([]TraceFrameDTO, 0, len(res.TraceFrames))
	for _, tf := range res.TraceFrames {
		frames = append(frames, TraceFrameDTO{
			Seq:    tf.Seq,
			CaseID: tf.CaseID,
			Engine: tf.Engine,
			Label:  tf.Label,
			State:  tf.State,
		})
	}
	return RunResultDTO{
		Passed:        res.Passed,
		PassedCount:   res.PassedCount,
		TotalCount:    res.TotalCount,
		TLECount:      res.TLECount,
		RuntimeMS:     res.RuntimeMS,
		AllocBytes:    res.AllocBytes,
		TimedOut:      res.TimedOut,
		Cases:         cases,
		CompileErrors: compErrs,
		TraceFrames:   frames,
		RawOutput:     res.RawOutput,
	}
}

func (h *HTTPHandler) collectTestOverlayPaths(slug string) (map[string]string, string, error) {
	uDir, ok := h.curriculum.UnitDir(slug)
	if !ok {
		return nil, "", os.ErrNotExist
	}
	entries, err := os.ReadDir(uDir)
	if err != nil {
		return nil, "", err
	}
	overlay := make(map[string]string)
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), "_test.go") {
			overlay[e.Name()] = filepath.Join(uDir, e.Name())
		}
	}
	return overlay, uDir, nil
}

func (h *HTTPHandler) handleGetUnit(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if err := manifest.ValidateSlug(slug); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "Slug bài không hợp lệ.")
		return
	}
	u, ok := h.curriculum.UnitBySlug(slug)
	if !ok {
		httpserver.WriteError(w, http.StatusNotFound, "Không tìm thấy bài học.")
		return
	}

	ctx := r.Context()
	srsEnabled, hintsEnabled := h.curriculum.EffectiveFlags(u)
	effectiveTimeout := h.curriculum.EffectiveTimeoutS(u)

	var groupViz *manifest.VisualizerSpec
	if g, ok := h.curriculum.GroupBySlug(u.Group); ok {
		groupViz = g.Visualizer
	}

	starters, err := h.curriculum.StarterFiles(slug)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được mã nguồn khởi đầu.")
		return
	}

	wsKey := workspaceKeyFor(u)
	missingPrereqs := []string{}
	var editorFiles []currhttp.EditorFileDTO

	if u.WorkspaceGroup != "" {
		// Mô hình Disk-as-Truth cho byo-db: kiểm tra file nền từ mốc trước và các file touched đã tồn tại trên đĩa.
		baselineFiles, _ := h.curriculum.ResolveBaseline(slug)
		prereqs := make([]string, 0, len(baselineFiles))
		for _, bf := range baselineFiles {
			prereqs = append(prereqs, bf.Name)
		}

		wsDir, _ := h.runner.WorkspaceDir(wsKey)
		preExisting := make(map[string]bool)
		for _, sf := range starters {
			if _, statErr := os.Stat(filepath.Join(wsDir, sf.Name)); statErr == nil {
				preExisting[sf.Name] = true
			}
		}

		_, files, missing, err := h.runner.EnsureWorkspace(wsKey, toRunnerFiles(starters), prereqs)
		if err != nil {
			httpserver.WriteError(w, http.StatusInternalServerError, "Không khởi tạo được workspace.")
			return
		}
		if missing != nil {
			missingPrereqs = missing
		}
		editorFiles = toEditorFileDTOs(files)

		// Với file trong touched_files đã tồn tại trên đĩa từ mốc trước, thêm tab chỉ đọc "Khung chương này".
		for _, sf := range starters {
			if preExisting[sf.Name] {
				editorFiles = append(editorFiles, currhttp.EditorFileDTO{
					Name:        sf.Name + " (Khung chương này)",
					Content:     sf.Content,
					LSPURI:      "",
					Editable:    false,
					IsReference: true,
				})
			}
		}
	} else {
		// Đơn vị cô lập (DSA, go-toolkit, db-01, db-02): dùng code_drafts nếu có, đồng bộ ra workspace cho gopls.
		drafts, err := h.progress.GetDrafts(ctx, slug)
		if err != nil {
			httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được bản nháp.")
			return
		}
		if len(drafts) > 0 {
			df := make([]FileContent, 0, len(drafts))
			for _, d := range drafts {
				df = append(df, FileContent{Name: d.Filename, Content: d.Content})
			}
			if err := h.runner.WriteWorkspaceFiles(wsKey, df); err != nil {
				httpserver.WriteError(w, http.StatusInternalServerError, "Không đồng bộ được bản nháp ra workspace.")
				return
			}
			files, err := h.runner.ReadWorkspaceFiles(wsKey)
			if err != nil {
				httpserver.WriteError(w, http.StatusInternalServerError, "Không đọc được file workspace.")
				return
			}
			editorFiles = toEditorFileDTOs(files)
		} else {
			_, files, _, err := h.runner.EnsureWorkspace(wsKey, toRunnerFiles(starters), nil)
			if err != nil {
				httpserver.WriteError(w, http.StatusInternalServerError, "Không khởi tạo được workspace.")
				return
			}
			editorFiles = toEditorFileDTOs(files)
		}
	}

	att, err := h.progress.GetActiveAttempt(ctx, slug)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được lượt thử hiện tại.")
		return
	}
	prog, err := h.progress.GetProgress(ctx, slug, u.TrackID)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được tiến độ bài.")
		return
	}
	subs, err := h.progress.ListSubmissions(ctx, slug, 20)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được lịch sử nộp.")
		return
	}

	var solFiles []currports.FileContent
	if att.PeekedSolution || att.PassedInAttempt {
		solFiles, _ = h.curriculum.ResolveSnapshot(slug)
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"unit":                  currhttp.ToUnitDetailDTO(u, srsEnabled, hintsEnabled, effectiveTimeout),
		"group_visualizer":      groupViz,
		"files":                 editorFiles,
		"missing_prerequisites": missingPrereqs,
		"active_attempt":        proghttp.ToActiveAttemptDTO(u, att, false, solFiles),
		"progress":              proghttp.ToProgressDTO(prog),
		"submissions":           proghttp.ToSubmissionDTOs(subs),
	})
}

func (h *HTTPHandler) handlePutDraft(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if err := manifest.ValidateSlug(slug); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "Slug bài không hợp lệ.")
		return
	}
	u, ok := h.curriculum.UnitBySlug(slug)
	if !ok {
		httpserver.WriteError(w, http.StatusNotFound, "Không tìm thấy bài học.")
		return
	}

	var req struct {
		Files []currhttp.FileContentDTO `json:"files"`
	}
	if err := httpserver.DecodeJSON(w, r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.Files) == 0 {
		httpserver.WriteError(w, http.StatusBadRequest, "Danh sách file cần lưu không được rỗng.")
		return
	}

	runFiles := make([]FileContent, 0, len(req.Files))
	drafts := make([]progdomain.CodeDraft, 0, len(req.Files))
	for _, f := range req.Files {
		if err := manifest.ValidateFilename(f.Name); err != nil {
			httpserver.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		runFiles = append(runFiles, FileContent{Name: f.Name, Content: f.Content})
		drafts = append(drafts, progdomain.CodeDraft{Slug: slug, Filename: f.Name, Content: f.Content})
	}

	wsKey := workspaceKeyFor(u)
	if err := h.runner.WriteWorkspaceFiles(wsKey, runFiles); err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không ghi được file xuống workspace.")
		return
	}

	savedAt := h.clock().UTC().Format(time.RFC3339)
	if u.WorkspaceGroup == "" {
		ts, err := h.progress.SaveDrafts(r.Context(), slug, drafts)
		if err != nil {
			httpserver.WriteError(w, http.StatusInternalServerError, "Không lưu được bản nháp vào SQLite.")
			return
		}
		savedAt = ts
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]string{"saved_at": savedAt})
}

func (h *HTTPHandler) handleBaseline(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if err := manifest.ValidateSlug(slug); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "Slug bài không hợp lệ.")
		return
	}
	u, ok := h.curriculum.UnitBySlug(slug)
	if !ok {
		httpserver.WriteError(w, http.StatusNotFound, "Không tìm thấy bài học.")
		return
	}

	var req struct {
		Confirm bool `json:"confirm"`
	}
	if err := httpserver.DecodeJSON(w, r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !req.Confirm {
		httpserver.WriteError(w, http.StatusBadRequest, "Cần xác nhận confirm: true trước khi nạp khung chuẩn.")
		return
	}

	baselineFiles, err := h.curriculum.ResolveBaseline(slug)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tổng hợp được snapshot baseline của mốc trước.")
		return
	}
	starters, err := h.curriculum.StarterFiles(slug)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được starter của mốc hiện tại.")
		return
	}

	wsKey := workspaceKeyFor(u)
	backupDir, files, err := h.runner.ApplyBaselineWithBackup(wsKey, toRunnerFiles(baselineFiles), toRunnerFiles(starters), h.clock)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Nạp baseline thất bại: "+err.Error())
		return
	}

	editorFiles := toEditorFileDTOs(files)
	inBaseline := make(map[string]bool, len(baselineFiles))
	for _, bf := range baselineFiles {
		inBaseline[bf.Name] = true
	}
	for _, sf := range starters {
		if inBaseline[sf.Name] {
			editorFiles = append(editorFiles, currhttp.EditorFileDTO{
				Name:        sf.Name + " (Khung chương này)",
				Content:     sf.Content,
				LSPURI:      "",
				Editable:    false,
				IsReference: true,
			})
		}
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"backup_dir": backupDir,
		"files":      editorFiles,
	})
}

func (h *HTTPHandler) handleFormat(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if err := manifest.ValidateSlug(slug); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "Slug bài không hợp lệ.")
		return
	}
	if _, ok := h.curriculum.UnitBySlug(slug); !ok {
		httpserver.WriteError(w, http.StatusNotFound, "Không tìm thấy bài học.")
		return
	}

	var req struct {
		Filename string `json:"filename"`
		Content  string `json:"content"`
	}
	if err := httpserver.DecodeJSON(w, r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Filename != "" {
		if err := manifest.ValidateFilename(req.Filename); err != nil {
			httpserver.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	formatted, err := h.runner.Format(r.Context(), req.Content)
	if err != nil {
		httpserver.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]string{"formatted": formatted})
}

func (h *HTTPHandler) handleRun(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if err := manifest.ValidateSlug(slug); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "Slug bài không hợp lệ.")
		return
	}
	u, ok := h.curriculum.UnitBySlug(slug)
	if !ok {
		httpserver.WriteError(w, http.StatusNotFound, "Không tìm thấy bài học.")
		return
	}

	var req struct {
		Mode        string                    `json:"mode"`
		CustomInput string                    `json:"custom_input"`
		Files       []currhttp.FileContentDTO `json:"files"`
	}
	if err := httpserver.DecodeJSON(w, r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Mode != "sample" && req.Mode != "custom" {
		httpserver.WriteError(w, http.StatusBadRequest, "mode không hợp lệ (chỉ nhận sample hoặc custom).")
		return
	}
	runFiles := make([]FileContent, 0, len(req.Files))
	for _, f := range req.Files {
		if err := manifest.ValidateFilename(f.Name); err != nil {
			httpserver.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		runFiles = append(runFiles, FileContent{Name: f.Name, Content: f.Content})
	}

	overlay, uDir, err := h.collectTestOverlayPaths(slug)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tìm thấy bộ test của bài học.")
		return
	}

	refDir := ""
	if req.Mode == "custom" {
		refDir = uDir
	}
	timeout := time.Duration(h.curriculum.EffectiveTimeoutS(u)) * time.Second
	res, err := h.runner.Run(r.Context(), RunRequest{
		WorkspaceKey:     workspaceKeyFor(u),
		Mode:             req.Mode,
		CustomInput:      req.CustomInput,
		Race:             false,
		CaptureTrace:     true,
		Timeout:          timeout,
		Files:            runFiles,
		TestOverlayFiles: overlay,
		ReferencePkgDir:  refDir,
	})
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Thực thi kiểm thử thất bại: "+err.Error())
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, toRunResultDTO(res))
}

func (h *HTTPHandler) handleSubmit(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if err := manifest.ValidateSlug(slug); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "Slug bài không hợp lệ.")
		return
	}
	u, ok := h.curriculum.UnitBySlug(slug)
	if !ok {
		httpserver.WriteError(w, http.StatusNotFound, "Không tìm thấy bài học.")
		return
	}

	var req struct {
		InterviewMode bool                      `json:"interview_mode"`
		Files         []currhttp.FileContentDTO `json:"files"`
	}
	if err := httpserver.DecodeJSON(w, r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	runFiles := make([]FileContent, 0, len(req.Files))
	drafts := make([]progdomain.CodeDraft, 0, len(req.Files))
	for _, f := range req.Files {
		if err := manifest.ValidateFilename(f.Name); err != nil {
			httpserver.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		runFiles = append(runFiles, FileContent{Name: f.Name, Content: f.Content})
		drafts = append(drafts, progdomain.CodeDraft{Slug: slug, Filename: f.Name, Content: f.Content})
	}

	overlay, _, err := h.collectTestOverlayPaths(slug)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tìm thấy bộ test của bài học.")
		return
	}

	if u.WorkspaceGroup == "" && len(drafts) > 0 {
		_, _ = h.progress.SaveDrafts(r.Context(), slug, drafts)
	}

	timeout := time.Duration(h.curriculum.EffectiveTimeoutS(u)) * time.Second
	res, err := h.runner.Run(r.Context(), RunRequest{
		WorkspaceKey:     workspaceKeyFor(u),
		Mode:             "all",
		Race:             u.Race,
		CaptureTrace:     true,
		Timeout:          timeout,
		Files:            runFiles,
		TestOverlayFiles: overlay,
	})
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Nộp bài thất bại: "+err.Error())
		return
	}

	srsEnabled, _ := h.curriculum.EffectiveFlags(u)
	att, prog, err := h.progress.RecordSubmission(r.Context(), progdomain.SubmissionRecord{
		Slug:          slug,
		Mode:          "submit",
		Passed:        res.Passed,
		PassedCount:   res.PassedCount,
		TotalCount:    res.TotalCount,
		TLECount:      res.TLECount,
		RuntimeMS:     res.RuntimeMS,
		AllocBytes:    res.AllocBytes,
		InterviewMode: req.InterviewMode,
	}, u.TrackID, srsEnabled)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không ghi nhận được kết quả nộp bài.")
		return
	}

	var solFiles []currports.FileContent
	if att.PeekedSolution || att.PassedInAttempt {
		solFiles, _ = h.curriculum.ResolveSnapshot(slug)
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"result":         toRunResultDTO(res),
		"active_attempt": proghttp.ToActiveAttemptDTO(u, att, false, solFiles),
		"progress":       proghttp.ToProgressDTO(prog),
	})
}
