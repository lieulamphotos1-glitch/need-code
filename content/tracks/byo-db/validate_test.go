package byodb_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"

	"needcode/content/manifest"
	"needcode/content/testkit"
	"needcode/content/trace"
)

func hasEmoji(s string) bool {
	for _, r := range s {
		if (r >= 0x1F300 && r <= 0x1FAFF) ||
			(r >= 0x2600 && r <= 0x27BF) ||
			(r >= 0xFE00 && r <= 0xFE0F) ||
			r == 0x200D {
			return true
		}
	}
	return false
}

func hasVietnameseDiacritic(s string) bool {
	const viet = "ăâđêôơưĂÂĐÊÔƠƯáàảãạấầẩẫậắằẳẵặéèẻẽẹếềểễệíìỉĩịóòỏõọốồổỗộớờởỡợúùủũụứừửữựýỳỷỹỵ"
	for _, r := range s {
		if strings.ContainsRune(viet, r) {
			return true
		}
	}
	return false
}

func hasPlaceholderProse(s string) string {
	if strings.Contains(s, "TODO") {
		return "chứa TODO"
	}
	if strings.Contains(s, "...") {
		for _, tok := range strings.Fields(s) {
			if !strings.Contains(tok, "...") {
				continue
			}
			t := strings.Trim(tok, ".,;:!?()[]\"'`")
			if t == "" {
				return "chứa placeholder ..."
			}
			// Cho phép variadic Go dạng "...BNode" hoặc "args..."
			core := strings.Trim(tok, "()[]\"'`,;:")
			if strings.HasPrefix(core, "...") {
				rest := strings.TrimPrefix(core, "...")
				if rest == "" || !unicode.IsLetter(rune(rest[0])) {
					return "chứa placeholder ..."
				}
			}
		}
	}
	return ""
}

func hasBuildIgnoreHeader(raw []byte) bool {
	lines := strings.Split(string(raw), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if trimmed == "" {
			continue
		}
		return trimmed == "//go:build ignore"
	}
	return false
}

func loadByoDB(t *testing.T) ([]manifest.Group, []manifest.Unit, map[string]string) {
	t.Helper()

	gEntries, err := os.ReadDir("groups")
	if err != nil {
		t.Fatalf("đọc thư mục groups thất bại: %v", err)
	}
	var groups []manifest.Group
	for _, e := range gEntries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join("groups", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var g manifest.Group
		if err := manifest.DecodeStrict(raw, &g); err != nil {
			t.Fatalf("group %s không hợp lệ: %v", e.Name(), err)
		}
		groups = append(groups, g)
	}

	uEntries, err := os.ReadDir("units")
	if err != nil {
		t.Fatalf("đọc thư mục units thất bại: %v", err)
	}
	var units []manifest.Unit
	unitDirs := make(map[string]string)
	for _, e := range uEntries {
		if !e.IsDir() {
			continue
		}
		uDir := filepath.Join("units", e.Name())
		raw, err := os.ReadFile(filepath.Join(uDir, "unit.json"))
		if err != nil {
			t.Fatalf("đọc %s/unit.json thất bại: %v", uDir, err)
		}
		var u manifest.Unit
		if err := manifest.DecodeStrict(raw, &u); err != nil {
			t.Fatalf("unit %s không hợp lệ: %v", e.Name(), err)
		}
		if u.Slug != e.Name() {
			t.Fatalf("slug %q không khớp tên thư mục %q", u.Slug, e.Name())
		}
		units = append(units, u)
		unitDirs[u.Slug] = uDir
	}

	slices.SortFunc(units, func(a, b manifest.Unit) int {
		if a.Order != b.Order {
			return a.Order - b.Order
		}
		return strings.Compare(a.Slug, b.Slug)
	})

	return groups, units, unitDirs
}

func TestByoDBGroupsAndManifests(t *testing.T) {
	groups, units, unitDirs := loadByoDB(t)

	groupBySlug := make(map[string]manifest.Group, len(groups))
	seenGroupOrder := make(map[int]string)
	for _, g := range groups {
		if err := manifest.ValidateSlug(g.Slug); err != nil {
			t.Errorf("group slug không hợp lệ %q: %v", g.Slug, err)
		}
		if g.TrackID != "byo-db" {
			t.Errorf("group %q có track_id=%q != byo-db", g.Slug, g.TrackID)
		}
		if _, dup := groupBySlug[g.Slug]; dup {
			t.Errorf("trùng group slug %q", g.Slug)
		}
		groupBySlug[g.Slug] = g
		if prev, dup := seenGroupOrder[g.Order]; dup {
			t.Errorf("trùng order=%d giữa %q và %q", g.Order, prev, g.Slug)
		}
		seenGroupOrder[g.Order] = g.Slug

		for field, txt := range map[string]string{
			"title":           g.Title,
			"summary":         g.Summary,
			"invariant":       g.Invariant,
			"mental_model_md": g.MentalModelMD,
		} {
			if hasEmoji(txt) {
				t.Errorf("group %q.%s chứa emoji bị cấm", g.Slug, field)
			}
			if reason := hasPlaceholderProse(txt); reason != "" {
				t.Errorf("group %q.%s %s", g.Slug, field, reason)
			}
		}
		if !hasVietnameseDiacritic(g.Summary + " " + g.MentalModelMD) {
			t.Errorf("group %q thiếu văn phong tiếng Việt có dấu", g.Slug)
		}

		if g.Visualizer != nil {
			if len(g.Visualizer.Steps) == 0 {
				t.Errorf("group %q có visualizer rỗng", g.Slug)
			}
			for i, st := range g.Visualizer.Steps {
				if _, err := trace.DecodeEngineState(g.Visualizer.Engine, st.State); err != nil {
					t.Errorf("group %q visualizer step %d sai schema: %v", g.Slug, i, err)
				}
			}
		}
	}

	if len(groups) != 8 {
		t.Errorf("cần đủ 8 giai đoạn byo-db, nhận %d", len(groups))
	}
	if p2, ok := groupBySlug["byodb-phase-02"]; !ok || p2.Visualizer == nil || p2.Visualizer.Engine != "btree_page_layout" {
		t.Errorf("byodb-phase-02 bắt buộc phải có visualizer engine btree_page_layout")
	}
	if p6, ok := groupBySlug["byodb-phase-06"]; !ok || p6.Visualizer == nil || p6.Visualizer.Engine != "mvcc_timeline" {
		t.Errorf("byodb-phase-06 bắt buộc phải có visualizer engine mvcc_timeline")
	}
	if p7, ok := groupBySlug["byodb-phase-07"]; !ok || p7.Priority != "optional" {
		t.Errorf("byodb-phase-07 bắt buộc có priority=optional")
	}
	if p8, ok := groupBySlug["byodb-phase-08"]; !ok || p8.Priority != "core" || slices.Contains(p8.DependsOn, "byodb-phase-07") {
		t.Errorf("byodb-phase-08 bắt buộc có priority=core và không phụ thuộc byodb-phase-07")
	}

	// Kiểm tra DAG depends_on giữa các giai đoạn
	vis := make(map[string]int)
	var dfsGroup func(slug string)
	dfsGroup = func(slug string) {
		vis[slug] = 1
		for _, dep := range groupBySlug[slug].DependsOn {
			if _, ok := groupBySlug[dep]; !ok {
				t.Errorf("group %q phụ thuộc %q không tồn tại", slug, dep)
				continue
			}
			if vis[dep] == 1 {
				t.Errorf("phát hiện chu trình DAG group tại %q -> %q", slug, dep)
			} else if vis[dep] == 0 {
				dfsGroup(dep)
			}
		}
		vis[slug] = 2
	}
	for _, g := range groups {
		if vis[g.Slug] == 0 {
			dfsGroup(g.Slug)
		}
	}

	unitBySlug := make(map[string]manifest.Unit, len(units))
	seenUnitOrder := make(map[int]string)
	for _, u := range units {
		if err := manifest.ValidateSlug(u.Slug); err != nil {
			t.Errorf("unit slug không hợp lệ %q: %v", u.Slug, err)
		}
		if u.TrackID != "byo-db" {
			t.Errorf("unit %q có track_id=%q != byo-db", u.Slug, u.TrackID)
		}
		if _, ok := groupBySlug[u.Group]; !ok {
			t.Errorf("unit %q thuộc group không tồn tại %q", u.Slug, u.Group)
		}
		if _, dup := unitBySlug[u.Slug]; dup {
			t.Errorf("trùng unit slug %q", u.Slug)
		}
		unitBySlug[u.Slug] = u
		if prev, dup := seenUnitOrder[u.Order]; dup {
			t.Errorf("trùng unit order=%d giữa %q và %q", u.Order, prev, u.Slug)
		}
		seenUnitOrder[u.Order] = u.Slug

		for field, txt := range map[string]string{
			"title":          u.Title,
			"statement_md":   u.StatementMD,
			"explanation_md": u.ExplanationMD,
		} {
			if hasEmoji(txt) {
				t.Errorf("unit %q.%s chứa emoji bị cấm", u.Slug, field)
			}
			if reason := hasPlaceholderProse(txt); reason != "" {
				t.Errorf("unit %q.%s %s", u.Slug, field, reason)
			}
		}
		if !hasVietnameseDiacritic(u.StatementMD) || !hasVietnameseDiacritic(u.ExplanationMD) {
			t.Errorf("unit %q thiếu văn phong tiếng Việt có dấu", u.Slug)
		}

		if len(u.Hints) != 4 {
			t.Errorf("unit %q phải có đúng 4 tầng gợi ý, nhận %d", u.Slug, len(u.Hints))
		}
		for i, h := range u.Hints {
			if h.Level != i+1 {
				t.Errorf("unit %q hint[%d].level=%d != %d", u.Slug, i, h.Level, i+1)
			}
			if hasEmoji(h.Title) || hasEmoji(h.BodyMD) {
				t.Errorf("unit %q hint %d chứa emoji", u.Slug, h.Level)
			}
			if strings.Contains(h.BodyMD, "func ") {
				t.Errorf("unit %q hint %d rò rỉ cú pháp Go (func )", u.Slug, h.Level)
			}
			if reason := hasPlaceholderProse(h.BodyMD); reason != "" {
				t.Errorf("unit %q hint %d %s", u.Slug, h.Level, reason)
			}
			if !hasVietnameseDiacritic(h.BodyMD) {
				t.Errorf("unit %q hint %d thiếu tiếng Việt có dấu", u.Slug, h.Level)
			}
		}

		if len(u.TouchedFiles) == 0 {
			t.Errorf("unit %q phải khai báo touched_files", u.Slug)
		}
		uDir := unitDirs[u.Slug]
		for _, tf := range u.TouchedFiles {
			if err := manifest.ValidateFilename(tf); err != nil {
				t.Errorf("unit %q có touched_file không hợp lệ %q: %v", u.Slug, tf, err)
			}
			for _, sub := range []string{"solution", "starter"} {
				p := filepath.Join(uDir, sub, tf)
				if _, err := os.Stat(p); err != nil {
					t.Errorf("unit %q thiếu %s/%s", u.Slug, sub, tf)
				}
			}
		}

		// B1 build hygiene: mọi file .go bên trong units/<slug>/ bắt buộc bắt đầu bằng //go:build ignore
		if _, err := os.Stat(filepath.Join(uDir, "milestone_test.go")); err != nil {
			t.Errorf("unit %q thiếu milestone_test.go", u.Slug)
		}
		err := filepath.WalkDir(uDir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if !hasBuildIgnoreHeader(raw) {
				t.Errorf("file %s thiếu //go:build ignore ở đầu file (quy tắc B1)", path)
			}
			return nil
		})
		if err != nil {
			t.Errorf("duyệt %s thất bại: %v", uDir, err)
		}
	}

	// Kiểm tra chuỗi previous_unit không có chu trình và tham chiếu hợp lệ
	for _, u := range units {
		seen := map[string]bool{u.Slug: true}
		cur := u.PreviousUnit
		for cur != "" {
			if seen[cur] {
				t.Errorf("phát hiện chu trình previous_unit tại %q -> %q", u.Slug, cur)
				break
			}
			seen[cur] = true
			prev, ok := unitBySlug[cur]
			if !ok {
				t.Errorf("unit %q tham chiếu previous_unit=%q không tồn tại", u.Slug, cur)
				break
			}
			cur = prev.PreviousUnit
		}
	}
}

func cleanGoEnv(extras ...string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "GOTOOLCHAIN=") || strings.HasPrefix(kv, "GOPROXY=") || strings.HasPrefix(kv, "GOWORK=") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off")
	env = append(env, extras...)
	return env
}

func initTempGoMod(t *testing.T, rootTmp string) {
	t.Helper()
	contentAbs, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	goMod := fmt.Sprintf("module byodb-validate-tmp\n\ngo 1.27\n\nrequire needcode/content v0.0.0\n\nreplace needcode/content => %s\n", contentAbs)
	if err := os.WriteFile(filepath.Join(rootTmp, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
}

func resolveSolutionSnapshot(t *testing.T, slug string, unitBySlug map[string]manifest.Unit, unitDirs map[string]string) map[string]string {
	t.Helper()
	var chain []string
	cur := slug
	seen := make(map[string]bool)
	for cur != "" {
		if seen[cur] {
			t.Fatalf("chu trình previous_unit tại %q", cur)
		}
		seen[cur] = true
		chain = append(chain, cur)
		u, ok := unitBySlug[cur]
		if !ok {
			t.Fatalf("không tìm thấy unit %q trong chuỗi overlay", cur)
		}
		cur = u.PreviousUnit
	}
	slices.Reverse(chain)

	files := make(map[string]string)
	for _, s := range chain {
		solDir := filepath.Join(unitDirs[s], "solution")
		entries, err := os.ReadDir(solDir)
		if err != nil {
			t.Fatalf("đọc %s: %v", solDir, err)
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(solDir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			files[e.Name()] = manifest.StripBuildIgnore(string(raw))
		}
	}
	return files
}

func writeOverlayPackage(t *testing.T, pkgDir string, files map[string]string, milestoneTestPath string) {
	t.Helper()
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(pkgDir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	testRaw, err := os.ReadFile(milestoneTestPath)
	if err != nil {
		t.Fatalf("đọc %s: %v", milestoneTestPath, err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "milestone_test.go"), []byte(manifest.StripBuildIgnore(string(testRaw))), 0o644); err != nil {
		t.Fatal(err)
	}
}

func parseResultFile(t *testing.T, path string) (int, int) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("không mở được NEEDCODE_RESULT_FILE %s: %v", path, err)
	}
	defer f.Close()
	passed := 0
	failed := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev testkit.EventRecord
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("dòng JSONL không hợp lệ: %v (%s)", err, line)
		}
		if ev.Event == "case_end" {
			if ev.Status == "pass" {
				passed++
			} else {
				failed++
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("đọc JSONL thất bại: %v", err)
	}
	return passed, failed
}

func TestByoDBOverlaySnapshotsPass(t *testing.T) {
	_, units, unitDirs := loadByoDB(t)
	unitBySlug := make(map[string]manifest.Unit, len(units))
	for _, u := range units {
		unitBySlug[u.Slug] = u
	}

	rootTmp := t.TempDir()
	initTempGoMod(t, rootTmp)

	liveTraceUnits := map[string]bool{
		"db-03-bnode-format":       true,
		"db-04-btree-insert-split": true,
		"db-05-btree-delete-merge": true,
		"db-06-kv-mmap-meta":       true,
		"db-07-freelist-reuse":     true,
	}

	for _, u := range units {
		u := u
		t.Run(u.Slug, func(t *testing.T) {
			files := resolveSolutionSnapshot(t, u.Slug, unitBySlug, unitDirs)
			pkgDir := filepath.Join(rootTmp, "sol-"+u.Slug)
			writeOverlayPackage(t, pkgDir, files, filepath.Join(unitDirs[u.Slug], "milestone_test.go"))

			for _, testPattern := range []string{"^TestSample$", "^TestAll$"} {
				resFile := filepath.Join(pkgDir, fmt.Sprintf("res-%s.jsonl", strings.Trim(testPattern, "^$")))
				traceFile := filepath.Join(pkgDir, fmt.Sprintf("trace-%s.bin", strings.Trim(testPattern, "^$")))

				args := []string{"test", "-count=1"}
				if u.Race {
					args = append(args, "-race")
				}
				args = append(args, "-run", testPattern, ".")
				cmd := exec.Command("go", args...)
				cmd.Dir = pkgDir
				cmd.Env = cleanGoEnv(
					"NEEDCODE_RESULT_FILE="+resFile,
					"NEEDCODE_TRACE_FILE="+traceFile,
				)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("snapshot %s thất bại ở %s: %v\n%s", u.Slug, testPattern, err, string(out))
				}
				passed, failed := parseResultFile(t, resFile)
				if passed == 0 || failed > 0 {
					t.Fatalf("snapshot %s (%s): kỳ vọng passed > 0 và failed == 0, nhận passed=%d failed=%d\n%s",
						u.Slug, testPattern, passed, failed, string(out))
				}

				if testPattern == "^TestAll$" && liveTraceUnits[u.Slug] {
					frames, err := trace.ReadTraceFile(traceFile)
					if err != nil {
						t.Fatalf("đọc trace file của %s thất bại: %v", u.Slug, err)
					}
					hasLayout := false
					for _, fr := range frames {
						if fr.Engine == "btree_page_layout" {
							hasLayout = true
							break
						}
					}
					if !hasLayout {
						t.Fatalf("mốc %s bắt buộc phải phát ít nhất 1 frame trực quan btree_page_layout khi chạy TestAll", u.Slug)
					}
				}
			}
		})
	}
}

func TestByoDBStartersCompileAndFail(t *testing.T) {
	_, units, unitDirs := loadByoDB(t)
	unitBySlug := make(map[string]manifest.Unit, len(units))
	for _, u := range units {
		unitBySlug[u.Slug] = u
	}

	rootTmp := t.TempDir()
	initTempGoMod(t, rootTmp)

	for _, u := range units {
		u := u
		t.Run(u.Slug, func(t *testing.T) {
			files := make(map[string]string)
			if u.PreviousUnit != "" {
				files = resolveSolutionSnapshot(t, u.PreviousUnit, unitBySlug, unitDirs)
			}
			starterDir := filepath.Join(unitDirs[u.Slug], "starter")
			entries, err := os.ReadDir(starterDir)
			if err != nil {
				t.Fatalf("đọc %s: %v", starterDir, err)
			}
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(starterDir, e.Name()))
				if err != nil {
					t.Fatal(err)
				}
				files[e.Name()] = manifest.StripBuildIgnore(string(raw))
			}

			pkgDir := filepath.Join(rootTmp, "starter-"+u.Slug)
			writeOverlayPackage(t, pkgDir, files, filepath.Join(unitDirs[u.Slug], "milestone_test.go"))

			binPath := filepath.Join(pkgDir, "milestone.test")
			cCmd := exec.Command("go", "test", "-c", "-o", binPath, ".")
			cCmd.Dir = pkgDir
			cCmd.Env = cleanGoEnv()
			if out, err := cCmd.CombinedOutput(); err != nil {
				t.Fatalf("starter %s (snapshot prev + starter) không biên dịch được: %v\n%s", u.Slug, err, string(out))
			}

			rCmd := exec.Command(binPath, "-test.run=^TestAll$")
			rCmd.Dir = pkgDir
			rCmd.Env = cleanGoEnv()
			if out, err := rCmd.CombinedOutput(); err == nil {
				t.Fatalf("starter %s lại PASS TestAll một cách bất thường:\n%s", u.Slug, string(out))
			}
		})
	}
}

func TestByoDBCountTarget(t *testing.T) {
	if os.Getenv("NEEDCODE_VERIFY_BYODB_COMPLETE") != "1" {
		t.Skip("bật NEEDCODE_VERIFY_BYODB_COMPLETE=1 (khóa vô điều kiện ở Task 8)")
	}
	groups, units, _ := loadByoDB(t)
	if len(groups) != 8 {
		t.Errorf("cần đúng 8 giai đoạn byo-db, nhận %d", len(groups))
	}
	if len(units) != 15 {
		t.Errorf("cần đúng 15 mốc byo-db, nhận %d", len(units))
	}
	coreCount := 0
	optCount := 0
	for _, u := range units {
		if u.Priority == "optional" {
			optCount++
		} else {
			coreCount++
		}
	}
	if coreCount != 13 || optCount != 2 {
		t.Errorf("cần đúng 13 core + 2 optional milestones, nhận %d core + %d optional", coreCount, optCount)
	}
}
