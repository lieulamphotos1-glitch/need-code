package usecase

import (
	"slices"
	"strings"

	"needcode/content/manifest"
	"needcode/internal/curriculum/domain"
	"needcode/internal/curriculum/ports"
)

// Service điều phối truy vấn lộ trình, lọc bài, cờ hiệu lực SRS/Hints và gấp overlay.
type Service struct {
	repo ports.Repository
}

// NewService khởi tạo curriculum Service từ Repository.
func NewService(repo ports.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Tracks() []manifest.Track {
	return s.repo.Tracks()
}

func (s *Service) TrackByID(id string) (manifest.Track, bool) {
	return s.repo.TrackByID(id)
}

func (s *Service) GroupsByTrack(trackID string) []manifest.Group {
	return s.repo.GroupsByTrack(trackID)
}

func (s *Service) GroupBySlug(slug string) (manifest.Group, bool) {
	return s.repo.GroupBySlug(slug)
}

func (s *Service) UnitsByTrack(trackID string) []manifest.Unit {
	return s.repo.UnitsByTrack(trackID)
}

func (s *Service) UnitsByGroup(groupSlug string) []manifest.Unit {
	return s.repo.UnitsByGroup(groupSlug)
}

func (s *Service) AllUnits() []manifest.Unit {
	return s.repo.AllUnits()
}

func (s *Service) UnitBySlug(slug string) (manifest.Unit, bool) {
	return s.repo.UnitBySlug(slug)
}

func (s *Service) UnitDir(slug string) (string, bool) {
	return s.repo.UnitDir(slug)
}

func (s *Service) StarterFiles(slug string) ([]ports.FileContent, error) {
	return s.repo.StarterFiles(slug)
}

func (s *Service) ResolveSnapshot(slug string) ([]ports.FileContent, error) {
	return s.repo.ResolveSnapshot(slug)
}

func (s *Service) ResolveBaseline(slug string) ([]ports.FileContent, error) {
	return s.repo.ResolveBaseline(slug)
}

func (s *Service) TestOverlayContents(slug string) ([]ports.FileContent, error) {
	return s.repo.TestOverlayContents(slug)
}

// EffectiveFlags trả về cờ SRS và Hints hiệu lực của một đơn vị học.
func (s *Service) EffectiveFlags(u manifest.Unit) (srsEnabled bool, hintsEnabled bool) {
	tr, ok := s.repo.TrackByID(u.TrackID)
	if !ok {
		return false, false
	}
	g, ok := s.repo.GroupBySlug(u.Group)
	if !ok {
		return tr.SRSEnabled, tr.HintsEnabled
	}
	return g.EffectiveSRSEnabled(tr), g.EffectiveHintsEnabled(tr)
}

// EffectiveTimeoutS trả về timeout (giây) áp dụng cho unit (ưu tiên unit.TimeoutS nếu > 0).
func (s *Service) EffectiveTimeoutS(u manifest.Unit) int {
	if u.TimeoutS > 0 {
		return u.TimeoutS
	}
	if tr, ok := s.repo.TrackByID(u.TrackID); ok && tr.TimeoutS > 0 {
		return tr.TimeoutS
	}
	return 5
}

// SelectNextUnit tìm slug bài kế tiếp trong track cho người học.
func (s *Service) SelectNextUnit(trackID string, statusBySlug map[string]string, skipToolkit bool) string {
	return domain.SelectNextUnit(
		trackID,
		s.repo.GroupsByTrack(trackID),
		s.repo.UnitsByTrack(trackID),
		statusBySlug,
		skipToolkit,
	)
}

// FilterUnits lọc bài học theo track, nhóm, tần suất, danh sách, trạng thái và từ khóa tìm kiếm.
func (s *Service) FilterUnits(filter ports.UnitFilter, statusBySlug map[string]string, statusFilter string) []manifest.Unit {
	all := s.repo.AllUnits()
	q := strings.ToLower(strings.TrimSpace(filter.Query))
	out := make([]manifest.Unit, 0, len(all))
	for _, u := range all {
		if filter.TrackID != "" && u.TrackID != filter.TrackID {
			continue
		}
		if filter.Group != "" && u.Group != filter.Group {
			continue
		}
		if filter.Frequency != "" && u.Frequency != filter.Frequency {
			continue
		}
		if filter.List != "" && !slices.Contains(u.Lists, filter.List) {
			continue
		}
		if statusFilter != "" {
			st := statusBySlug[u.Slug]
			if st == "" {
				st = "unstarted"
			}
			if st != statusFilter {
				continue
			}
		}
		if q != "" {
			matched := strings.Contains(strings.ToLower(u.Slug), q) ||
				strings.Contains(strings.ToLower(u.Title), q) ||
				strings.Contains(strings.ToLower(u.Group), q)
			if !matched {
				for _, sig := range u.Signals {
					if strings.Contains(strings.ToLower(sig), q) {
						matched = true
						break
					}
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, u)
	}
	return out
}
