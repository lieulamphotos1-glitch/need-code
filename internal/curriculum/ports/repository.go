package ports

import "needcode/content/manifest"

// FileContent biểu diễn một file mã nguồn Go trong starter, overlay hoặc workspace.
type FileContent struct {
	Name    string
	Content string
}

// UnitFilter chứa tiêu chí lọc danh sách bài học đa chiều.
type UnitFilter struct {
	TrackID   string
	Group     string
	Frequency string
	List      string
	Query     string
}

// Repository trừu tượng hóa kho nội dung đa track và bộ gấp overlay snapshot.
type Repository interface {
	Tracks() []manifest.Track
	TrackByID(id string) (manifest.Track, bool)
	GroupsByTrack(trackID string) []manifest.Group
	GroupBySlug(slug string) (manifest.Group, bool)
	UnitsByTrack(trackID string) []manifest.Unit
	UnitsByGroup(groupSlug string) []manifest.Unit
	AllUnits() []manifest.Unit
	UnitBySlug(slug string) (manifest.Unit, bool)
	UnitDir(slug string) (string, bool)
	StarterFiles(slug string) ([]FileContent, error)
	ResolveSnapshot(slug string) ([]FileContent, error)
	ResolveBaseline(slug string) ([]FileContent, error)
	TestOverlayContents(slug string) ([]FileContent, error)
}
