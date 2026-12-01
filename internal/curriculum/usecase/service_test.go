package usecase

import (
	"testing"

	"needcode/content/manifest"
	"needcode/internal/curriculum/ports"
)

type stubRepo struct {
	tracks []manifest.Track
	groups []manifest.Group
	units  []manifest.Unit
}

func (s *stubRepo) Tracks() []manifest.Track { return s.tracks }
func (s *stubRepo) TrackByID(id string) (manifest.Track, bool) {
	for _, tr := range s.tracks {
		if tr.ID == id {
			return tr, true
		}
	}
	return manifest.Track{}, false
}
func (s *stubRepo) GroupsByTrack(trackID string) []manifest.Group {
	var out []manifest.Group
	for _, g := range s.groups {
		if g.TrackID == trackID {
			out = append(out, g)
		}
	}
	return out
}
func (s *stubRepo) GroupBySlug(slug string) (manifest.Group, bool) {
	for _, g := range s.groups {
		if g.Slug == slug {
			return g, true
		}
	}
	return manifest.Group{}, false
}
func (s *stubRepo) UnitsByTrack(trackID string) []manifest.Unit {
	var out []manifest.Unit
	for _, u := range s.units {
		if u.TrackID == trackID {
			out = append(out, u)
		}
	}
	return out
}
func (s *stubRepo) UnitsByGroup(groupSlug string) []manifest.Unit {
	var out []manifest.Unit
	for _, u := range s.units {
		if u.Group == groupSlug {
			out = append(out, u)
		}
	}
	return out
}
func (s *stubRepo) AllUnits() []manifest.Unit { return s.units }
func (s *stubRepo) UnitBySlug(slug string) (manifest.Unit, bool) {
	for _, u := range s.units {
		if u.Slug == slug {
			return u, true
		}
	}
	return manifest.Unit{}, false
}
func (s *stubRepo) UnitDir(slug string) (string, bool)               { return "", false }
func (s *stubRepo) StarterFiles(slug string) ([]ports.FileContent, error) { return nil, nil }
func (s *stubRepo) ResolveSnapshot(slug string) ([]ports.FileContent, error) { return nil, nil }
func (s *stubRepo) ResolveBaseline(slug string) ([]ports.FileContent, error) { return nil, nil }
func (s *stubRepo) TestOverlayContents(slug string) ([]ports.FileContent, error) { return nil, nil }

func TestFilterUnits(t *testing.T) {
	svc := NewService(&stubRepo{
		tracks: []manifest.Track{{ID: "dsa", SRSEnabled: true, HintsEnabled: true}},
		groups: []manifest.Group{{Slug: "arrays-and-hashing", TrackID: "dsa", Order: 1}},
		units: []manifest.Unit{
			{Slug: "two-sum", TrackID: "dsa", Group: "arrays-and-hashing", Title: "Two Sum", Frequency: "must-know", Lists: []string{"blind-75", "neetcode-150"}, Order: 1},
			{Slug: "longest-consecutive-sequence", TrackID: "dsa", Group: "arrays-and-hashing", Title: "Longest Consecutive", Frequency: "high", Lists: []string{"blind-75", "neetcode-150"}, Order: 2},
		},
	})

	res := svc.FilterUnits(ports.UnitFilter{
		TrackID:   "dsa",
		Frequency: "must-know",
		List:      "blind-75",
		Query:     "sum",
	}, map[string]string{"two-sum": "solved"}, "solved")

	if len(res) != 1 || res[0].Slug != "two-sum" {
		t.Fatalf("unexpected FilterUnits result: %+v", res)
	}
}
