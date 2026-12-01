package manifest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// TrackRegistry la cau truc goc cua content/tracks.json.
type TrackRegistry struct {
	Tracks []Track `json:"tracks"`
}

// Track mo ta mot lo trinh thuc hanh Go (vi du: dsa, byo-db).
type Track struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	TimeoutS     int    `json:"timeout_s"`
	SRSEnabled   bool   `json:"srs_enabled"`
	HintsEnabled bool   `json:"hints_enabled"`
}

// VisualizerStep la mot buoc trong bo truc quan hoa tinh cua nhom bai.
type VisualizerStep struct {
	Label       string          `json:"label"`
	Description string          `json:"description,omitempty"`
	State       json.RawMessage `json:"state"`
}

// VisualizerSpec mo ta bo truc quan hoa theo engine chuan cua content/trace.
type VisualizerSpec struct {
	Engine string           `json:"engine"`
	Title  string           `json:"title"`
	Steps  []VisualizerStep `json:"steps"`
}

// Group mo ta mot Pattern DSA, nhom go-toolkit, hoac mot Giai doan byo-db.
type Group struct {
	Slug          string          `json:"slug"`
	TrackID       string          `json:"track_id"`
	Title         string          `json:"title"`
	Summary       string          `json:"summary"`
	Invariant     string          `json:"invariant"`
	MentalModelMD string          `json:"mental_model_md"`
	GoTemplate    string          `json:"go_template"`
	Priority      string          `json:"priority,omitempty"`
	Stage         int             `json:"stage"`
	Order         int             `json:"order"`
	DependsOn     []string        `json:"depends_on"`
	WhenToUse     []string        `json:"when_to_use"`
	Signals       []string        `json:"signals"`
	Pitfalls      []string        `json:"pitfalls"`
	SRSEnabled    *bool           `json:"srs_enabled,omitempty"`
	HintsEnabled  *bool           `json:"hints_enabled,omitempty"`
	Visualizer    *VisualizerSpec `json:"visualizer,omitempty"`
}

// EffectiveSRSEnabled tra ve trang thai SRS hieu luc cua nhom (ke thua tu track neu nil).
func (g Group) EffectiveSRSEnabled(track Track) bool {
	if g.SRSEnabled != nil {
		return *g.SRSEnabled
	}
	return track.SRSEnabled
}

// EffectiveHintsEnabled tra ve trang thai he thong goi y hieu luc cua nhom.
func (g Group) EffectiveHintsEnabled(track Track) bool {
	if g.HintsEnabled != nil {
		return *g.HintsEnabled
	}
	return track.HintsEnabled
}

// Example la mot vi du minh hoa dau vao/dau ra trong de bai.
type Example struct {
	Input       string `json:"input"`
	Output      string `json:"output"`
	Explanation string `json:"explanation,omitempty"`
}

// Hint la mot tang goi y theo khung su pham 4 tang.
type Hint struct {
	Level  int    `json:"level"`
	Title  string `json:"title"`
	BodyMD string `json:"body_md"`
}

// Unit la manifest chuan dung chung cho moi bai DSA, Go Toolkit va moc byo-db.
type Unit struct {
	Slug              string    `json:"slug"`
	TrackID           string    `json:"track_id"`
	Group             string    `json:"group"`
	Title             string    `json:"title"`
	Frequency         string    `json:"frequency,omitempty"`
	Difficulty        string    `json:"difficulty,omitempty"`
	Priority          string    `json:"priority,omitempty"`
	Compare           string    `json:"compare,omitempty"`
	IOStyle           string    `json:"io_style,omitempty"`
	RenderHint        string    `json:"render_hint,omitempty"`
	WorkspaceGroup    string    `json:"workspace_group,omitempty"`
	PreviousUnit      string    `json:"previous_unit,omitempty"`
	StatementMD       string    `json:"statement_md"`
	ExplanationMD     string    `json:"explanation_md"`
	TimeComplexity    string    `json:"time_complexity,omitempty"`
	SpaceComplexity   string    `json:"space_complexity,omitempty"`
	SampleCustomInput string    `json:"sample_custom_input,omitempty"`
	Order             int       `json:"order"`
	TimeoutS          int       `json:"timeout_s,omitempty"`
	Lists             []string  `json:"lists,omitempty"`
	Signals           []string  `json:"signals,omitempty"`
	Constraints       []string  `json:"constraints,omitempty"`
	ComplexityOptions []string  `json:"complexity_options,omitempty"`
	TouchedFiles      []string  `json:"touched_files,omitempty"`
	Examples          []Example `json:"examples,omitempty"`
	Hints             []Hint    `json:"hints,omitempty"`
	Race              bool      `json:"race,omitempty"`
	NoPerf            bool      `json:"no_perf,omitempty"`
}

// ValidateSlug kiem tra slug hop le, chan path traversal va ky tu la.
func ValidateSlug(slug string) error {
	if len(slug) == 0 || len(slug) > 80 {
		return fmt.Errorf("slug khong hop le: do dai phai trong [1, 80]")
	}
	if strings.Contains(slug, "..") || strings.ContainsAny(slug, `/\`) {
		return fmt.Errorf("slug chua ky tu duong dan bi cam: %q", slug)
	}
	if slug[0] == '-' || slug[len(slug)-1] == '-' {
		return fmt.Errorf("slug khong duoc bat dau hoac ket thuc bang dau gach ngang: %q", slug)
	}
	for i := 0; i < len(slug); i++ {
		c := slug[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		isDash := c == '-'
		if !isLower && !isDigit && !isDash {
			return fmt.Errorf("slug chua ky tu khong hop le %q trong %q", c, slug)
		}
	}
	return nil
}

// ValidateFilename kiem tra ten file Go trong workspace, chan path traversal va file *_test.go.
func ValidateFilename(name string) error {
	if len(name) == 0 || len(name) > 128 {
		return fmt.Errorf("ten file khong hop le: %q", name)
	}
	if strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("ten file chua duong dan bi cam: %q", name)
	}
	if !strings.HasSuffix(name, ".go") {
		return fmt.Errorf("chi chap nhan file .go: %q", name)
	}
	if strings.HasSuffix(name, "_test.go") {
		return fmt.Errorf("khong duoc phep ghi file test: %q", name)
	}
	base := strings.TrimSuffix(name, ".go")
	if len(base) == 0 {
		return fmt.Errorf("ten file rong: %q", name)
	}
	first := base[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || (first >= '0' && first <= '9')) {
		return fmt.Errorf("ten file phai bat dau bang chu cai hoac chu so: %q", name)
	}
	for i := 0; i < len(base); i++ {
		c := base[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-'
		if !ok {
			return fmt.Errorf("ten file chua ky tu khong hop le %q trong %q", c, name)
		}
	}
	return nil
}

// StripBuildIgnore bo dong //go:build ignore (va // +build ignore neu co) o dau file nguon Go.
func StripBuildIgnore(src string) string {
	lines := strings.Split(src, "\n")
	idx := 0
	stripped := false
	for idx < len(lines) {
		trimmed := strings.TrimSpace(strings.TrimSuffix(lines[idx], "\r"))
		if trimmed == "//go:build ignore" || trimmed == "// +build ignore" {
			idx++
			stripped = true
			continue
		}
		break
	}
	if !stripped {
		return src
	}
	for idx < len(lines) && strings.TrimSpace(strings.TrimSuffix(lines[idx], "\r")) == "" {
		idx++
	}
	return strings.Join(lines[idx:], "\n")
}

// DecodeStrict giai ma JSON nghiem ngat, tu choi truong la va du lieu du thua.
func DecodeStrict(data []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("du lieu JSON du thua: %w", err)
	}
	return fmt.Errorf("du lieu JSON du thua sau doi tuong chinh")
}
