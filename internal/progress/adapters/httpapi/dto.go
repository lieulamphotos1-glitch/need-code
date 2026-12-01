package httpapi

import (
	"needcode/content/manifest"
	currhttp "needcode/internal/curriculum/adapters/httpapi"
	currports "needcode/internal/curriculum/ports"
	"needcode/internal/progress/domain"
)

type ActiveAttemptDTO struct {
	MaxHintLevel       int                       `json:"max_hint_level"`
	PeekedSolution     bool                      `json:"peeked_solution"`
	PassedInAttempt    bool                      `json:"passed_in_attempt"`
	InterviewModeClean bool                      `json:"interview_mode_clean"`
	SuggestedAutonomy  string                    `json:"suggested_autonomy"`
	UnlockedHints      []currhttp.HintDTO        `json:"unlocked_hints"`
	SolutionUnlocked   bool                      `json:"solution_unlocked"`
	SolutionFiles      []currhttp.FileContentDTO `json:"solution_files,omitempty"`
	ExplanationMD      string                    `json:"explanation_md,omitempty"`
}

type ProgressDTO struct {
	Slug            string  `json:"slug"`
	TrackID         string  `json:"track_id"`
	Status          string  `json:"status"`
	AutonomyLevel   string  `json:"autonomy_level"`
	NextReviewDate  string  `json:"next_review_date"`
	LastSolvedAt    string  `json:"last_solved_at"`
	ReflectionNote  string  `json:"reflection_note"`
	ComplexityTime  string  `json:"complexity_time"`
	ComplexitySpace string  `json:"complexity_space"`
	InterviewAC     bool    `json:"interview_ac"`
	EaseFactor      float64 `json:"ease_factor"`
	IntervalDays    int     `json:"interval_days"`
	Repetitions     int     `json:"repetitions"`
	HintsUsedLast   int     `json:"hints_used_last"`
}

type SubmissionSummaryDTO struct {
	ID            int64   `json:"id"`
	Mode          string  `json:"mode"`
	Passed        bool    `json:"passed"`
	PassedCount   int     `json:"passed_count"`
	TotalCount    int     `json:"total_count"`
	TLECount      int     `json:"tle_count"`
	RuntimeMS     float64 `json:"runtime_ms"`
	AllocBytes    uint64  `json:"alloc_bytes"`
	HintsUsed     int     `json:"hints_used"`
	InterviewMode bool    `json:"interview_mode"`
	CreatedAt     string  `json:"created_at"`
}

type ProgressStatsDTO struct {
	TotalDSA       int `json:"total_dsa"`
	SolvedDSA      int `json:"solved_dsa"`
	InterviewACDSA int `json:"interview_ac_dsa"`
	TotalByoDB     int `json:"total_byodb"`
	SolvedByoDB    int `json:"solved_byodb"`
	DueToday       int `json:"due_today"`
}

type PreferencesDTO struct {
	Theme          string `json:"theme"`
	VimMode        bool   `json:"vim_mode"`
	FontSize       int    `json:"font_size"`
	DailyReviewCap int    `json:"daily_review_cap"`
	SkipToolkit    bool   `json:"skip_toolkit"`
}

func ToProgressDTO(p domain.ProblemProgress) ProgressDTO {
	status := string(p.Status)
	if status == "" {
		status = string(domain.StatusUnstarted)
	}
	ease := p.EaseFactor
	if ease == 0 {
		ease = 2.5
	}
	return ProgressDTO{
		Slug:            p.Slug,
		TrackID:         p.TrackID,
		Status:          status,
		AutonomyLevel:   p.AutonomyLevel,
		NextReviewDate:  p.NextReviewDate,
		LastSolvedAt:    p.LastSolvedAt,
		ReflectionNote:  p.ReflectionNote,
		ComplexityTime:  p.ComplexityTime,
		ComplexitySpace: p.ComplexitySpace,
		InterviewAC:     p.InterviewAC,
		EaseFactor:      ease,
		IntervalDays:    p.IntervalDays,
		Repetitions:     p.Repetitions,
		HintsUsedLast:   p.HintsUsedLast,
	}
}

func ToActiveAttemptDTO(u manifest.Unit, att domain.ActiveAttempt, forceUnlockSolution bool, solFiles []currports.FileContent) ActiveAttemptDTO {
	unlocked := make([]currhttp.HintDTO, 0, len(u.Hints))
	for _, h := range u.Hints {
		if h.Level <= att.MaxHintLevel {
			unlocked = append(unlocked, currhttp.HintDTO{
				Level:  h.Level,
				Title:  h.Title,
				BodyMD: h.BodyMD,
			})
		}
	}
	solUnlocked := forceUnlockSolution || att.PeekedSolution || att.PassedInAttempt
	dto := ActiveAttemptDTO{
		MaxHintLevel:       att.MaxHintLevel,
		PeekedSolution:     att.PeekedSolution,
		PassedInAttempt:    att.PassedInAttempt,
		InterviewModeClean: att.InterviewModeClean,
		SuggestedAutonomy:  string(domain.SuggestAutonomy(att)),
		UnlockedHints:      unlocked,
		SolutionUnlocked:   solUnlocked,
	}
	if solUnlocked {
		files := make([]currhttp.FileContentDTO, 0, len(solFiles))
		for _, f := range solFiles {
			files = append(files, currhttp.FileContentDTO{Name: f.Name, Content: f.Content})
		}
		dto.SolutionFiles = files
		dto.ExplanationMD = u.ExplanationMD
	}
	return dto
}

func ToSubmissionDTOs(subs []domain.SubmissionRecord) []SubmissionSummaryDTO {
	out := make([]SubmissionSummaryDTO, 0, len(subs))
	for _, s := range subs {
		out = append(out, SubmissionSummaryDTO{
			ID:            s.ID,
			Mode:          s.Mode,
			Passed:        s.Passed,
			PassedCount:   s.PassedCount,
			TotalCount:    s.TotalCount,
			TLECount:      s.TLECount,
			RuntimeMS:     s.RuntimeMS,
			AllocBytes:    s.AllocBytes,
			HintsUsed:     s.HintsUsed,
			InterviewMode: s.InterviewMode,
			CreatedAt:     s.CreatedAt,
		})
	}
	return out
}
