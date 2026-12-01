package httpapi

import (
	"errors"
	"net/http"

	"needcode/content/manifest"
	currhttp "needcode/internal/curriculum/adapters/httpapi"
	currports "needcode/internal/curriculum/ports"
	curriculumuc "needcode/internal/curriculum/usecase"
	"needcode/internal/platform/httpserver"
	"needcode/internal/progress/domain"
	progressuc "needcode/internal/progress/usecase"
)

// Handler xử lý các endpoint hàng đợi hôm nay, gợi ý/lời giải, chốt tư duy và tùy chọn.
type Handler struct {
	curriculum *curriculumuc.Service
	progress   *progressuc.Service
}

// NewHandler khởi tạo progress HTTP handler.
func NewHandler(curr *curriculumuc.Service, prog *progressuc.Service) *Handler {
	return &Handler{curriculum: curr, progress: prog}
}

// Register gắn các route progress vào apiMux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/today", h.handleToday)
	mux.HandleFunc("POST /api/units/{slug}/hints", h.handleHints)
	mux.HandleFunc("POST /api/units/{slug}/reflect", h.handleReflect)
	mux.HandleFunc("GET /api/preferences", h.handleGetPreferences)
	mux.HandleFunc("PUT /api/preferences", h.handlePutPreferences)
}

func (h *Handler) handleToday(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	prefs, err := h.progress.GetPreferences(ctx)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được tùy chọn.")
		return
	}
	progMap, err := h.progress.ListAllProgressMap(ctx)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được tiến độ.")
		return
	}

	allUnits := h.curriculum.AllUnits()
	freqBySlug := make(map[string]string, len(allUnits))
	unitBySlug := make(map[string]manifest.Unit, len(allUnits))
	statusBySlug := make(map[string]string, len(progMap))
	for slug, p := range progMap {
		statusBySlug[slug] = string(p.Status)
	}

	var stats ProgressStatsDTO
	for _, u := range allUnits {
		freqBySlug[u.Slug] = u.Frequency
		unitBySlug[u.Slug] = u
		p := progMap[u.Slug]
		switch u.TrackID {
		case "dsa":
			if u.Group != "go-toolkit" {
				stats.TotalDSA++
				if p.Status == domain.StatusSolved {
					stats.SolvedDSA++
				}
				if p.InterviewAC {
					stats.InterviewACDSA++
				}
			}
		case "byo-db":
			stats.TotalByoDB++
			if p.Status == domain.StatusSolved {
				stats.SolvedByoDB++
			}
		}
	}

	dueAll, err := h.progress.ListDueReviewsOrdered(ctx, freqBySlug)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được danh sách đến hạn ôn.")
		return
	}
	// Chỉ giữ các bài tồn tại trong curriculum và có SRS bật.
	dueFiltered := make([]currhttp.UnitSummaryDTO, 0, len(dueAll))
	for _, dp := range dueAll {
		u, ok := unitBySlug[dp.Slug]
		if !ok {
			continue
		}
		srsEnabled, _ := h.curriculum.EffectiveFlags(u)
		if !srsEnabled {
			continue
		}
		dueFiltered = append(dueFiltered, currhttp.ToUnitSummaryDTO(u, dp, true))
	}
	stats.DueToday = len(dueFiltered)

	reviewCap := prefs.DailyReviewCap
	if reviewCap <= 0 {
		reviewCap = 3
	}
	overflow := 0
	if len(dueFiltered) > reviewCap {
		overflow = len(dueFiltered) - reviewCap
	}

	nextByTrack := make(map[string]*currhttp.UnitSummaryDTO)
	for _, tr := range h.curriculum.Tracks() {
		nextSlug := h.curriculum.SelectNextUnit(tr.ID, statusBySlug, prefs.SkipToolkit)
		if nextSlug == "" {
			nextByTrack[tr.ID] = nil
			continue
		}
		u := unitBySlug[nextSlug]
		srsEnabled, _ := h.curriculum.EffectiveFlags(u)
		dto := currhttp.ToUnitSummaryDTO(u, progMap[nextSlug], srsEnabled)
		nextByTrack[tr.ID] = &dto
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"due_reviews":    dueFiltered,
		"overflow_count": overflow,
		"next_by_track":  nextByTrack,
		"stats":          stats,
		"skip_toolkit":   prefs.SkipToolkit,
	})
}

func (h *Handler) handleHints(w http.ResponseWriter, r *http.Request) {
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
		Action string `json:"action"`
		Level  int    `json:"level"`
	}
	if err := httpserver.DecodeJSON(w, r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	var (
		att        domain.ActiveAttempt
		err        error
		unlockSol  bool
		solFiles   []currports.FileContent
	)
	switch req.Action {
	case "unlock_hint":
		if req.Level < 1 || req.Level > len(u.Hints) {
			httpserver.WriteError(w, http.StatusBadRequest, "Tầng gợi ý không hợp lệ.")
			return
		}
		att, err = h.progress.UnlockHint(r.Context(), slug, req.Level)
	case "unlock_solution":
		att, err = h.progress.UnlockSolution(r.Context(), slug)
		unlockSol = true
	default:
		httpserver.WriteError(w, http.StatusBadRequest, "Hành động không hợp lệ (chỉ nhận unlock_hint hoặc unlock_solution).")
		return
	}
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không cập nhật được trạng thái gợi ý.")
		return
	}
	if unlockSol || att.PeekedSolution || att.PassedInAttempt {
		solFiles, _ = h.curriculum.ResolveSnapshot(slug)
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"active_attempt": ToActiveAttemptDTO(u, att, unlockSol, solFiles),
	})
}

func (h *Handler) handleReflect(w http.ResponseWriter, r *http.Request) {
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
		Autonomy        string `json:"autonomy"`
		ComplexityTime  string `json:"complexity_time"`
		ComplexitySpace string `json:"complexity_space"`
		Note            string `json:"note"`
	}
	if err := httpserver.DecodeJSON(w, r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	srsEnabled, _ := h.curriculum.EffectiveFlags(u)
	prog, err := h.progress.Reflect(r.Context(), slug, u.TrackID, srsEnabled, domain.ReflectionInput{
		Autonomy:        domain.Autonomy(req.Autonomy),
		ComplexityTime:  req.ComplexityTime,
		ComplexitySpace: req.ComplexitySpace,
		Note:            req.Note,
	})
	if err != nil {
		if errors.Is(err, progressuc.ErrNotPassed) {
			httpserver.WriteError(w, http.StatusConflict, "Bài chưa vượt qua toàn bộ TestAll trong lượt thử hiện tại.")
			return
		}
		httpserver.WriteError(w, http.StatusInternalServerError, "Không lưu được chốt tư duy.")
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"progress": ToProgressDTO(prog),
	})
}

func (h *Handler) handleGetPreferences(w http.ResponseWriter, r *http.Request) {
	prefs, err := h.progress.GetPreferences(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được tùy chọn.")
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, PreferencesDTO{
		Theme:          prefs.Theme,
		VimMode:        prefs.VimMode,
		FontSize:       prefs.FontSize,
		DailyReviewCap: prefs.DailyReviewCap,
		SkipToolkit:    prefs.SkipToolkit,
	})
}

func (h *Handler) handlePutPreferences(w http.ResponseWriter, r *http.Request) {
	var req PreferencesDTO
	if err := httpserver.DecodeJSON(w, r, &req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	saved, err := h.progress.SavePreferences(r.Context(), domain.UserPreferences{
		Theme:          req.Theme,
		VimMode:        req.VimMode,
		FontSize:       req.FontSize,
		DailyReviewCap: req.DailyReviewCap,
		SkipToolkit:    req.SkipToolkit,
	})
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không lưu được tùy chọn.")
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, PreferencesDTO{
		Theme:          saved.Theme,
		VimMode:        saved.VimMode,
		FontSize:       saved.FontSize,
		DailyReviewCap: saved.DailyReviewCap,
		SkipToolkit:    saved.SkipToolkit,
	})
}
