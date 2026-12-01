package httpapi

import (
	"net/http"

	"needcode/content/manifest"
	"needcode/internal/curriculum/ports"
	curriculumuc "needcode/internal/curriculum/usecase"
	"needcode/internal/platform/httpserver"
	progressdomain "needcode/internal/progress/domain"
	progressuc "needcode/internal/progress/usecase"
)

// Handler xử lý các endpoint đọc lộ trình, track, nhóm bài và danh sách unit.
type Handler struct {
	curriculum *curriculumuc.Service
	progress   *progressuc.Service
}

// NewHandler khởi tạo curriculum HTTP handler.
func NewHandler(curr *curriculumuc.Service, prog *progressuc.Service) *Handler {
	return &Handler{curriculum: curr, progress: prog}
}

// Register gắn các route curriculum vào apiMux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tracks", h.handleTracks)
	mux.HandleFunc("GET /api/roadmap", h.handleRoadmap)
	mux.HandleFunc("GET /api/groups/{slug}", h.handleGroupDetail)
	mux.HandleFunc("GET /api/units", h.handleListUnits)
}

func statusMap(progMap map[string]progressdomain.ProblemProgress) map[string]string {
	m := make(map[string]string, len(progMap))
	for slug, p := range progMap {
		m[slug] = string(p.Status)
	}
	return m
}

func (h *Handler) handleTracks(w http.ResponseWriter, r *http.Request) {
	progMap, err := h.progress.ListAllProgressMap(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được tiến độ người dùng.")
		return
	}
	tracks := h.curriculum.Tracks()
	dtos := make([]TrackDTO, 0, len(tracks))
	for _, tr := range tracks {
		units := h.curriculum.UnitsByTrack(tr.ID)
		solved := 0
		for _, u := range units {
			if progMap[u.Slug].Status == progressdomain.StatusSolved {
				solved++
			}
		}
		dtos = append(dtos, TrackDTO{
			ID:           tr.ID,
			Title:        tr.Title,
			Description:  tr.Description,
			TimeoutS:     tr.TimeoutS,
			SRSEnabled:   tr.SRSEnabled,
			HintsEnabled: tr.HintsEnabled,
			UnitCount:    len(units),
			SolvedCount:  solved,
		})
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"tracks": dtos})
}

func (h *Handler) handleRoadmap(w http.ResponseWriter, r *http.Request) {
	trackID := r.URL.Query().Get("track")
	if trackID == "" {
		trackID = "dsa"
	}
	if err := manifest.ValidateSlug(trackID); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "Track không hợp lệ.")
		return
	}
	tr, ok := h.curriculum.TrackByID(trackID)
	if !ok {
		httpserver.WriteError(w, http.StatusNotFound, "Không tìm thấy track.")
		return
	}

	progMap, err := h.progress.ListAllProgressMap(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được tiến độ.")
		return
	}
	prefs, err := h.progress.GetPreferences(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được tùy chọn.")
		return
	}

	nextSlug := h.curriculum.SelectNextUnit(trackID, statusMap(progMap), prefs.SkipToolkit)
	nextGroupSlug := ""
	if nextSlug != "" {
		if nu, ok := h.curriculum.UnitBySlug(nextSlug); ok {
			nextGroupSlug = nu.Group
		}
	}

	trackUnits := h.curriculum.UnitsByTrack(trackID)
	trackSolved := 0
	for _, u := range trackUnits {
		if progMap[u.Slug].Status == progressdomain.StatusSolved {
			trackSolved++
		}
	}

	groups := h.curriculum.GroupsByTrack(trackID)
	groupDTOs := make([]RoadmapGroupDTO, 0, len(groups))
	for _, g := range groups {
		gUnits := h.curriculum.UnitsByGroup(g.Slug)
		solved := 0
		interviewAC := 0
		for _, u := range gUnits {
			p := progMap[u.Slug]
			if p.Status == progressdomain.StatusSolved {
				solved++
			}
			if p.InterviewAC {
				interviewAC++
			}
		}
		prio := g.Priority
		if prio == "" {
			prio = "core"
		}
		groupDTOs = append(groupDTOs, RoadmapGroupDTO{
			Slug:             g.Slug,
			TrackID:          g.TrackID,
			Title:            g.Title,
			Stage:            g.Stage,
			Order:            g.Order,
			DependsOn:        nonNilStrings(g.DependsOn),
			Priority:         prio,
			SRSEnabled:       g.EffectiveSRSEnabled(tr),
			HintsEnabled:     g.EffectiveHintsEnabled(tr),
			TotalUnits:       len(gUnits),
			SolvedUnits:      solved,
			InterviewACUnits: interviewAC,
			RecommendedNext:  g.Slug == nextGroupSlug,
		})
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"track": TrackDTO{
			ID:           tr.ID,
			Title:        tr.Title,
			Description:  tr.Description,
			TimeoutS:     tr.TimeoutS,
			SRSEnabled:   tr.SRSEnabled,
			HintsEnabled: tr.HintsEnabled,
			UnitCount:    len(trackUnits),
			SolvedCount:  trackSolved,
		},
		"groups": groupDTOs,
	})
}

func (h *Handler) handleGroupDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if err := manifest.ValidateSlug(slug); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "Slug nhóm không hợp lệ.")
		return
	}
	g, ok := h.curriculum.GroupBySlug(slug)
	if !ok {
		httpserver.WriteError(w, http.StatusNotFound, "Không tìm thấy nhóm bài.")
		return
	}
	tr, _ := h.curriculum.TrackByID(g.TrackID)
	progMap, err := h.progress.ListAllProgressMap(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được tiến độ.")
		return
	}

	srsEnabled := g.EffectiveSRSEnabled(tr)
	units := h.curriculum.UnitsByGroup(g.Slug)
	unitDTOs := make([]UnitSummaryDTO, 0, len(units))
	for _, u := range units {
		unitDTOs = append(unitDTOs, ToUnitSummaryDTO(u, progMap[u.Slug], srsEnabled))
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]any{
		"group": GroupDetailDTO{
			Slug:          g.Slug,
			TrackID:       g.TrackID,
			Title:         g.Title,
			Summary:       g.Summary,
			Invariant:     g.Invariant,
			MentalModelMD: g.MentalModelMD,
			GoTemplate:    g.GoTemplate,
			Stage:         g.Stage,
			Order:         g.Order,
			DependsOn:     nonNilStrings(g.DependsOn),
			WhenToUse:     nonNilStrings(g.WhenToUse),
			Signals:       nonNilStrings(g.Signals),
			Pitfalls:      nonNilStrings(g.Pitfalls),
			SRSEnabled:    srsEnabled,
			HintsEnabled:  g.EffectiveHintsEnabled(tr),
			Visualizer:    g.Visualizer,
		},
		"units": unitDTOs,
	})
}

func (h *Handler) handleListUnits(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	progMap, err := h.progress.ListAllProgressMap(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "Không tải được tiến độ.")
		return
	}

	filtered := h.curriculum.FilterUnits(ports.UnitFilter{
		TrackID:   q.Get("track"),
		Group:     q.Get("group"),
		Frequency: q.Get("frequency"),
		List:      q.Get("list"),
		Query:     q.Get("q"),
	}, statusMap(progMap), q.Get("status"))

	dtos := make([]UnitSummaryDTO, 0, len(filtered))
	for _, u := range filtered {
		srsEnabled, _ := h.curriculum.EffectiveFlags(u)
		dtos = append(dtos, ToUnitSummaryDTO(u, progMap[u.Slug], srsEnabled))
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"units": dtos})
}
