package domain

import (
	"fmt"
	"sort"

	"needcode/content/manifest"
)

// ValidateDAG kiểm tra đồ thị phụ thuộc giữa các nhóm trong cùng một track không có chu trình và không thiếu nút đích.
func ValidateDAG(groups []manifest.Group) error {
	bySlug := make(map[string]manifest.Group, len(groups))
	for _, g := range groups {
		if _, dup := bySlug[g.Slug]; dup {
			return fmt.Errorf("trùng group slug: %q", g.Slug)
		}
		bySlug[g.Slug] = g
	}

	// 0 = chưa thăm, 1 = đang thăm, 2 = xong
	state := make(map[string]int, len(groups))
	var dfs func(slug string) error
	dfs = func(slug string) error {
		state[slug] = 1
		g := bySlug[slug]
		for _, dep := range g.DependsOn {
			if _, ok := bySlug[dep]; !ok {
				return fmt.Errorf("nhóm %q phụ thuộc vào nhóm không tồn tại %q", slug, dep)
			}
			switch state[dep] {
			case 1:
				return fmt.Errorf("phát hiện chu trình phụ thuộc tại %q -> %q", slug, dep)
			case 0:
				if err := dfs(dep); err != nil {
					return err
				}
			}
		}
		state[slug] = 2
		return nil
	}

	for _, g := range groups {
		if state[g.Slug] == 0 {
			if err := dfs(g.Slug); err != nil {
				return err
			}
		}
	}
	return nil
}

// SelectNextUnit chọn bài tiếp theo một cách tất định: bỏ qua solved, needs_review, priority=optional, và go-toolkit nếu skipToolkit=true.
func SelectNextUnit(trackID string, groups []manifest.Group, units []manifest.Unit, statusBySlug map[string]string, skipToolkit bool) string {
	trackGroups := make([]manifest.Group, 0, len(groups))
	for _, g := range groups {
		if g.TrackID == trackID {
			trackGroups = append(trackGroups, g)
		}
	}
	sort.Slice(trackGroups, func(i, j int) bool {
		if trackGroups[i].Order != trackGroups[j].Order {
			return trackGroups[i].Order < trackGroups[j].Order
		}
		return trackGroups[i].Slug < trackGroups[j].Slug
	})

	unitsByGroup := make(map[string][]manifest.Unit)
	for _, u := range units {
		if u.TrackID == trackID {
			unitsByGroup[u.Group] = append(unitsByGroup[u.Group], u)
		}
	}
	for slug := range unitsByGroup {
		list := unitsByGroup[slug]
		sort.Slice(list, func(i, j int) bool {
			if list[i].Order != list[j].Order {
				return list[i].Order < list[j].Order
			}
			return list[i].Slug < list[j].Slug
		})
		unitsByGroup[slug] = list
	}

	for _, g := range trackGroups {
		if skipToolkit && g.Slug == "go-toolkit" {
			continue
		}
		for _, u := range unitsByGroup[g.Slug] {
			if u.Priority == "optional" {
				continue
			}
			st := statusBySlug[u.Slug]
			if st == "solved" || st == "needs_review" {
				continue
			}
			return u.Slug
		}
	}
	return ""
}
