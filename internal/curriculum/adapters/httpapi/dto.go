package httpapi

import (
	"needcode/content/manifest"
	progressdomain "needcode/internal/progress/domain"
)

type TrackDTO struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	TimeoutS     int    `json:"timeout_s"`
	SRSEnabled   bool   `json:"srs_enabled"`
	HintsEnabled bool   `json:"hints_enabled"`
	UnitCount    int    `json:"unit_count"`
	SolvedCount  int    `json:"solved_count"`
}

type RoadmapGroupDTO struct {
	Slug             string   `json:"slug"`
	TrackID          string   `json:"track_id"`
	Title            string   `json:"title"`
	Stage            int      `json:"stage"`
	Order            int      `json:"order"`
	DependsOn        []string `json:"depends_on"`
	Priority         string   `json:"priority"`
	SRSEnabled       bool     `json:"srs_enabled"`
	HintsEnabled     bool     `json:"hints_enabled"`
	TotalUnits       int      `json:"total_units"`
	SolvedUnits      int      `json:"solved_units"`
	InterviewACUnits int      `json:"interview_ac_units"`
	RecommendedNext  bool     `json:"recommended_next"`
}

type GroupDetailDTO struct {
	Slug          string                   `json:"slug"`
	TrackID       string                   `json:"track_id"`
	Title         string                   `json:"title"`
	Summary       string                   `json:"summary"`
	Invariant     string                   `json:"invariant"`
	MentalModelMD string                   `json:"mental_model_md"`
	GoTemplate    string                   `json:"go_template"`
	Stage         int                      `json:"stage"`
	Order         int                      `json:"order"`
	DependsOn     []string                 `json:"depends_on"`
	WhenToUse     []string                 `json:"when_to_use"`
	Signals       []string                 `json:"signals"`
	Pitfalls      []string                 `json:"pitfalls"`
	SRSEnabled    bool                     `json:"srs_enabled"`
	HintsEnabled  bool                     `json:"hints_enabled"`
	Visualizer    *manifest.VisualizerSpec `json:"visualizer"`
}

type UnitSummaryDTO struct {
	Slug           string   `json:"slug"`
	TrackID        string   `json:"track_id"`
	GroupSlug      string   `json:"group_slug"`
	Title          string   `json:"title"`
	Frequency      string   `json:"frequency"`
	Difficulty     string   `json:"difficulty"`
	Priority       string   `json:"priority"`
	Status         string   `json:"status"`
	NextReviewDate string   `json:"next_review_date"`
	Order          int      `json:"order"`
	Lists          []string `json:"lists"`
	Signals        []string `json:"signals"`
	InterviewAC    bool     `json:"interview_ac"`
	SRSEnabled     bool     `json:"srs_enabled"`
}

type ExampleDTO struct {
	Input       string `json:"input"`
	Output      string `json:"output"`
	Explanation string `json:"explanation"`
}

type HintDTO struct {
	Level  int    `json:"level"`
	Title  string `json:"title"`
	BodyMD string `json:"body_md"`
}

type FileContentDTO struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type EditorFileDTO struct {
	Name        string `json:"name"`
	Content     string `json:"content"`
	LSPURI      string `json:"lsp_uri"`
	Editable    bool   `json:"editable"`
	IsReference bool   `json:"is_reference"`
}

type UnitDetailDTO struct {
	Slug              string       `json:"slug"`
	TrackID           string       `json:"track_id"`
	GroupSlug         string       `json:"group_slug"`
	Title             string       `json:"title"`
	Frequency         string       `json:"frequency"`
	Difficulty        string       `json:"difficulty"`
	Priority          string       `json:"priority"`
	Compare           string       `json:"compare"`
	IOStyle           string       `json:"io_style"`
	RenderHint        string       `json:"render_hint"`
	WorkspaceGroup    string       `json:"workspace_group"`
	PreviousUnit      string       `json:"previous_unit"`
	StatementMD       string       `json:"statement_md"`
	TimeComplexity    string       `json:"time_complexity"`
	SpaceComplexity   string       `json:"space_complexity"`
	SampleCustomInput string       `json:"sample_custom_input"`
	Order             int          `json:"order"`
	TimeoutS          int          `json:"timeout_s"`
	Lists             []string     `json:"lists"`
	Signals           []string     `json:"signals"`
	Constraints       []string     `json:"constraints"`
	ComplexityOptions []string     `json:"complexity_options"`
	TouchedFiles      []string     `json:"touched_files"`
	Examples          []ExampleDTO `json:"examples"`
	Race              bool         `json:"race"`
	NoPerf            bool         `json:"no_perf"`
	SRSEnabled        bool         `json:"srs_enabled"`
	HintsEnabled      bool         `json:"hints_enabled"`
	HintCount         int          `json:"hint_count"`
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func ToUnitSummaryDTO(u manifest.Unit, prog progressdomain.ProblemProgress, srsEnabled bool) UnitSummaryDTO {
	status := string(prog.Status)
	if status == "" {
		status = string(progressdomain.StatusUnstarted)
	}
	priority := u.Priority
	if priority == "" {
		priority = "core"
	}
	return UnitSummaryDTO{
		Slug:           u.Slug,
		TrackID:        u.TrackID,
		GroupSlug:      u.Group,
		Title:          u.Title,
		Frequency:      u.Frequency,
		Difficulty:     u.Difficulty,
		Priority:       priority,
		Status:         status,
		NextReviewDate: prog.NextReviewDate,
		Order:          u.Order,
		Lists:          nonNilStrings(u.Lists),
		Signals:        nonNilStrings(u.Signals),
		InterviewAC:    prog.InterviewAC,
		SRSEnabled:     srsEnabled,
	}
}

func ToUnitDetailDTO(u manifest.Unit, srsEnabled, hintsEnabled bool, effectiveTimeoutS int) UnitDetailDTO {
	examples := make([]ExampleDTO, 0, len(u.Examples))
	for _, ex := range u.Examples {
		examples = append(examples, ExampleDTO{
			Input:       ex.Input,
			Output:      ex.Output,
			Explanation: ex.Explanation,
		})
	}
	priority := u.Priority
	if priority == "" {
		priority = "core"
	}
	return UnitDetailDTO{
		Slug:              u.Slug,
		TrackID:           u.TrackID,
		GroupSlug:         u.Group,
		Title:             u.Title,
		Frequency:         u.Frequency,
		Difficulty:        u.Difficulty,
		Priority:          priority,
		Compare:           u.Compare,
		IOStyle:           u.IOStyle,
		RenderHint:        u.RenderHint,
		WorkspaceGroup:    u.WorkspaceGroup,
		PreviousUnit:      u.PreviousUnit,
		StatementMD:       u.StatementMD,
		TimeComplexity:    u.TimeComplexity,
		SpaceComplexity:   u.SpaceComplexity,
		SampleCustomInput: u.SampleCustomInput,
		Order:             u.Order,
		TimeoutS:          effectiveTimeoutS,
		Lists:             nonNilStrings(u.Lists),
		Signals:           nonNilStrings(u.Signals),
		Constraints:       nonNilStrings(u.Constraints),
		ComplexityOptions: nonNilStrings(u.ComplexityOptions),
		TouchedFiles:      nonNilStrings(u.TouchedFiles),
		Examples:          examples,
		Race:              u.Race,
		NoPerf:            u.NoPerf,
		SRSEnabled:        srsEnabled,
		HintsEnabled:      hintsEnabled,
		HintCount:         len(u.Hints),
	}
}
