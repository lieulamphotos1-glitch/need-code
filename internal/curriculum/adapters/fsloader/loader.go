package fsloader

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"needcode/content/manifest"
	"needcode/internal/curriculum/domain"
	"needcode/internal/curriculum/ports"
)

// Loader nạp toàn bộ nội dung đa track từ đĩa và hỗ trợ gấp overlay snapshot(k) = snapshot(k-1) + overlay(k).
type Loader struct {
	contentDir    string
	tracks        []manifest.Track
	tracksByID    map[string]manifest.Track
	groups        []manifest.Group
	groupsBySlug  map[string]manifest.Group
	groupsByTrack map[string][]manifest.Group
	units         []manifest.Unit
	unitsBySlug   map[string]manifest.Unit
	unitsByTrack  map[string][]manifest.Unit
	unitsByGroup  map[string][]manifest.Unit
	unitDirs      map[string]string
}

// Load nạp tracks.json cùng toàn bộ groups và units dưới content/tracks/<id>/.
func Load(contentDir string) (*Loader, error) {
	tracksPath := filepath.Join(contentDir, "tracks.json")
	rawTracks, err := os.ReadFile(tracksPath)
	if err != nil {
		return nil, fmt.Errorf("không đọc được %s: %w", tracksPath, err)
	}
	var reg manifest.TrackRegistry
	if err := manifest.DecodeStrict(rawTracks, &reg); err != nil {
		return nil, fmt.Errorf("tracks.json không hợp lệ: %w", err)
	}

	l := &Loader{
		contentDir:    contentDir,
		tracks:        reg.Tracks,
		tracksByID:    make(map[string]manifest.Track, len(reg.Tracks)),
		groupsBySlug:  make(map[string]manifest.Group),
		groupsByTrack: make(map[string][]manifest.Group),
		unitsBySlug:   make(map[string]manifest.Unit),
		unitsByTrack:  make(map[string][]manifest.Unit),
		unitsByGroup:  make(map[string][]manifest.Unit),
		unitDirs:      make(map[string]string),
	}

	for _, tr := range reg.Tracks {
		if err := manifest.ValidateSlug(tr.ID); err != nil {
			return nil, fmt.Errorf("track id không hợp lệ %q: %w", tr.ID, err)
		}
		if _, dup := l.tracksByID[tr.ID]; dup {
			return nil, fmt.Errorf("trùng track id: %q", tr.ID)
		}
		l.tracksByID[tr.ID] = tr

		trackRoot := filepath.Join(contentDir, "tracks", tr.ID)
		if err := l.loadTrackGroups(tr.ID, filepath.Join(trackRoot, "groups")); err != nil {
			return nil, err
		}
		if err := domain.ValidateDAG(l.groupsByTrack[tr.ID]); err != nil {
			return nil, fmt.Errorf("track %q DAG không hợp lệ: %w", tr.ID, err)
		}
		if err := l.loadTrackUnits(tr.ID, filepath.Join(trackRoot, "units")); err != nil {
			return nil, err
		}
	}

	// Kiểm tra chuỗi previous_unit không có chu trình và trỏ tới unit tồn tại.
	for _, u := range l.units {
		if u.PreviousUnit != "" {
			if _, ok := l.unitsBySlug[u.PreviousUnit]; !ok {
				return nil, fmt.Errorf("unit %q khai báo previous_unit %q không tồn tại", u.Slug, u.PreviousUnit)
			}
		}
	}

	return l, nil
}

func (l *Loader) loadTrackGroups(trackID, groupsDir string) error {
	entries, err := os.ReadDir(groupsDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var list []manifest.Group
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		p := filepath.Join(groupsDir, e.Name())
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var g manifest.Group
		if err := manifest.DecodeStrict(raw, &g); err != nil {
			return fmt.Errorf("group %s không hợp lệ: %w", p, err)
		}
		if err := manifest.ValidateSlug(g.Slug); err != nil {
			return fmt.Errorf("group slug %q không hợp lệ: %w", g.Slug, err)
		}
		if g.TrackID != trackID {
			return fmt.Errorf("group %q khai báo track_id=%q nhưng nằm trong track %q", g.Slug, g.TrackID, trackID)
		}
		if _, dup := l.groupsBySlug[g.Slug]; dup {
			return fmt.Errorf("trùng group slug: %q", g.Slug)
		}
		l.groupsBySlug[g.Slug] = g
		list = append(list, g)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Order != list[j].Order {
			return list[i].Order < list[j].Order
		}
		return list[i].Slug < list[j].Slug
	})
	l.groupsByTrack[trackID] = list
	l.groups = append(l.groups, list...)
	return nil
}

func (l *Loader) loadTrackUnits(trackID, unitsDir string) error {
	entries, err := os.ReadDir(unitsDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var list []manifest.Unit
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		uDir := filepath.Join(unitsDir, e.Name())
		uPath := filepath.Join(uDir, "unit.json")
		raw, err := os.ReadFile(uPath)
		if err != nil {
			return fmt.Errorf("không đọc được %s: %w", uPath, err)
		}
		var u manifest.Unit
		if err := manifest.DecodeStrict(raw, &u); err != nil {
			return fmt.Errorf("unit %s không hợp lệ: %w", uPath, err)
		}
		if err := manifest.ValidateSlug(u.Slug); err != nil {
			return fmt.Errorf("unit slug %q không hợp lệ: %w", u.Slug, err)
		}
		if u.Slug != e.Name() {
			return fmt.Errorf("thư mục unit %q không khớp slug %q", e.Name(), u.Slug)
		}
		if u.TrackID != trackID {
			return fmt.Errorf("unit %q khai báo track_id=%q nhưng nằm trong %q", u.Slug, u.TrackID, trackID)
		}
		if _, ok := l.groupsBySlug[u.Group]; !ok {
			return fmt.Errorf("unit %q tham chiếu group không tồn tại %q", u.Slug, u.Group)
		}
		if _, dup := l.unitsBySlug[u.Slug]; dup {
			return fmt.Errorf("trùng unit slug: %q", u.Slug)
		}
		l.unitsBySlug[u.Slug] = u
		l.unitDirs[u.Slug] = uDir
		list = append(list, u)
	}

	groupOrder := make(map[string]int, len(l.groupsByTrack[trackID]))
	for _, g := range l.groupsByTrack[trackID] {
		groupOrder[g.Slug] = g.Order
	}
	sort.Slice(list, func(i, j int) bool {
		gi, gj := groupOrder[list[i].Group], groupOrder[list[j].Group]
		if gi != gj {
			return gi < gj
		}
		if list[i].Order != list[j].Order {
			return list[i].Order < list[j].Order
		}
		return list[i].Slug < list[j].Slug
	})

	l.unitsByTrack[trackID] = list
	l.units = append(l.units, list...)
	for _, u := range list {
		l.unitsByGroup[u.Group] = append(l.unitsByGroup[u.Group], u)
	}
	return nil
}

func (l *Loader) Tracks() []manifest.Track { return l.tracks }

func (l *Loader) TrackByID(id string) (manifest.Track, bool) {
	tr, ok := l.tracksByID[id]
	return tr, ok
}

func (l *Loader) GroupsByTrack(trackID string) []manifest.Group {
	return l.groupsByTrack[trackID]
}

func (l *Loader) GroupBySlug(slug string) (manifest.Group, bool) {
	g, ok := l.groupsBySlug[slug]
	return g, ok
}

func (l *Loader) UnitsByTrack(trackID string) []manifest.Unit {
	return l.unitsByTrack[trackID]
}

func (l *Loader) UnitsByGroup(groupSlug string) []manifest.Unit {
	return l.unitsByGroup[groupSlug]
}

func (l *Loader) AllUnits() []manifest.Unit { return l.units }

func (l *Loader) UnitBySlug(slug string) (manifest.Unit, bool) {
	u, ok := l.unitsBySlug[slug]
	return u, ok
}

func (l *Loader) UnitDir(slug string) (string, bool) {
	d, ok := l.unitDirs[slug]
	return d, ok
}

func readGoDirStripped(dir string) ([]ports.FileContent, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []ports.FileContent
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		if err := manifest.ValidateFilename(e.Name()); err != nil {
			return nil, err
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, ports.FileContent{
			Name:    e.Name(),
			Content: manifest.StripBuildIgnore(string(b)),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// StarterFiles trả về danh sách file khởi đầu của unit (hỗ trợ cả starter.go đơn file và starter/*.go đa file).
func (l *Loader) StarterFiles(slug string) ([]ports.FileContent, error) {
	uDir, ok := l.unitDirs[slug]
	if !ok {
		return nil, fmt.Errorf("không tìm thấy unit %q", slug)
	}
	starterDir := filepath.Join(uDir, "starter")
	if st, err := os.Stat(starterDir); err == nil && st.IsDir() {
		return readGoDirStripped(starterDir)
	}
	starterFile := filepath.Join(uDir, "starter.go")
	raw, err := os.ReadFile(starterFile)
	if err != nil {
		return nil, fmt.Errorf("không đọc được starter của %q: %w", slug, err)
	}
	return []ports.FileContent{{
		Name:    "solution.go",
		Content: manifest.StripBuildIgnore(string(raw)),
	}}, nil
}

func (l *Loader) solutionOverlayFiles(slug string) ([]ports.FileContent, error) {
	uDir, ok := l.unitDirs[slug]
	if !ok {
		return nil, fmt.Errorf("không tìm thấy unit %q", slug)
	}
	solDir := filepath.Join(uDir, "solution")
	if st, err := os.Stat(solDir); err == nil && st.IsDir() {
		return readGoDirStripped(solDir)
	}
	solFile := filepath.Join(uDir, "solution.go")
	raw, err := os.ReadFile(solFile)
	if err != nil {
		return nil, fmt.Errorf("không đọc được lời giải của %q: %w", slug, err)
	}
	return []ports.FileContent{{
		Name:    "solution.go",
		Content: manifest.StripBuildIgnore(string(raw)),
	}}, nil
}

// ResolveSnapshot gấp đệ quy snapshot(k) = snapshot(k-1) + overlay(k) (đã bỏ //go:build ignore).
func (l *Loader) ResolveSnapshot(slug string) ([]ports.FileContent, error) {
	chain := []string{}
	seen := map[string]bool{}
	cur := slug
	for cur != "" {
		if seen[cur] {
			return nil, fmt.Errorf("phát hiện chu trình previous_unit tại %q", cur)
		}
		seen[cur] = true
		u, ok := l.unitsBySlug[cur]
		if !ok {
			return nil, fmt.Errorf("không tìm thấy unit %q trong chuỗi overlay", cur)
		}
		chain = append(chain, cur)
		cur = u.PreviousUnit
	}

	merged := make(map[string]string)
	for i := len(chain) - 1; i >= 0; i-- {
		overlay, err := l.solutionOverlayFiles(chain[i])
		if err != nil {
			return nil, err
		}
		for _, f := range overlay {
			merged[f.Name] = f.Content
		}
	}

	out := make([]ports.FileContent, 0, len(merged))
	for name, content := range merged {
		out = append(out, ports.FileContent{Name: name, Content: content})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ResolveBaseline trả về snapshot(k-1) làm nền khi người học nhấn Nạp khung chuẩn (Baseline).
func (l *Loader) ResolveBaseline(slug string) ([]ports.FileContent, error) {
	u, ok := l.unitsBySlug[slug]
	if !ok {
		return nil, fmt.Errorf("không tìm thấy unit %q", slug)
	}
	if u.PreviousUnit == "" {
		return nil, nil
	}
	return l.ResolveSnapshot(u.PreviousUnit)
}

// TestOverlayContents đọc các file *_test.go của unit (đã bỏ //go:build ignore) để nạp qua go test -overlay.
func (l *Loader) TestOverlayContents(slug string) ([]ports.FileContent, error) {
	uDir, ok := l.unitDirs[slug]
	if !ok {
		return nil, fmt.Errorf("không tìm thấy unit %q", slug)
	}
	entries, err := os.ReadDir(uDir)
	if err != nil {
		return nil, err
	}
	var out []ports.FileContent
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(uDir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, ports.FileContent{
			Name:    e.Name(),
			Content: manifest.StripBuildIgnore(string(b)),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
