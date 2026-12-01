package dsa_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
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
	// Kiểm tra "..." trong văn bản (bỏ qua dấu ... trong Go variadic như `extra ...int` hoặc `slice...`).
	cleaned := strings.ReplaceAll(s, "extra ...", "")
	cleaned = strings.ReplaceAll(cleaned, "nums...", "")
	cleaned = strings.ReplaceAll(cleaned, "path...", "")
	cleaned = strings.ReplaceAll(cleaned, "src...", "")
	cleaned = strings.ReplaceAll(cleaned, "...) ", "")
	if strings.Contains(cleaned, "...") {
		// Chỉ báo lỗi nếu xuất hiện chuỗi ... đứng độc lập như văn bản giữ chỗ.
		for _, tok := range strings.Fields(cleaned) {
			t := strings.Trim(tok, ".,;:!?()[]\"'`")
			if t == "" && strings.Contains(tok, "...") {
				return "chứa placeholder ..."
			}
			if strings.HasPrefix(tok, "...") && !unicode.IsLetter(rune(tok[len(tok)-1])) {
				return "chứa placeholder ..."
			}
		}
	}
	return ""
}

func loadDSAGroupsAndUnits(t *testing.T) ([]manifest.Group, []manifest.Unit, map[string]string) {
	t.Helper()
	groupsDir := "groups"
	unitsDir := "units"

	gEntries, err := os.ReadDir(groupsDir)
	if err != nil {
		t.Fatalf("đọc thư mục groups thất bại: %v", err)
	}
	var groups []manifest.Group
	for _, e := range gEntries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(groupsDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var g manifest.Group
		if err := manifest.DecodeStrict(raw, &g); err != nil {
			t.Fatalf("group %s không hợp lệ: %v", e.Name(), err)
		}
		groups = append(groups, g)
	}

	uEntries, err := os.ReadDir(unitsDir)
	if err != nil {
		t.Fatalf("đọc thư mục units thất bại: %v", err)
	}
	var units []manifest.Unit
	unitDirs := make(map[string]string)
	for _, e := range uEntries {
		if !e.IsDir() {
			continue
		}
		uDir := filepath.Join(unitsDir, e.Name())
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
	return groups, units, unitDirs
}

func TestDSAManifestsDAGAndQuality(t *testing.T) {
	groups, units, unitDirs := loadDSAGroupsAndUnits(t)

	groupBySlug := make(map[string]manifest.Group, len(groups))
	seenGroupOrder := make(map[int]string)
	for _, g := range groups {
		if err := manifest.ValidateSlug(g.Slug); err != nil {
			t.Errorf("group slug không hợp lệ %q: %v", g.Slug, err)
		}
		if g.TrackID != "dsa" {
			t.Errorf("group %q có track_id=%q != dsa", g.Slug, g.TrackID)
		}
		if _, dup := groupBySlug[g.Slug]; dup {
			t.Errorf("trùng group slug %q", g.Slug)
		}
		groupBySlug[g.Slug] = g
		if prev, dup := seenGroupOrder[g.Order]; dup {
			t.Errorf("trùng order=%d giữa group %q và %q", g.Order, prev, g.Slug)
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

		// Cấm cạnh heap-priority-queue -> intervals theo Spec Phụ lục A.1
		if g.Slug == "intervals" && slices.Contains(g.DependsOn, "heap-priority-queue") {
			t.Errorf("group intervals KHÔNG ĐƯỢC phụ thuộc heap-priority-queue")
		}

		if g.Visualizer != nil {
			if len(g.Visualizer.Steps) == 0 {
				t.Errorf("group %q khai báo visualizer nhưng steps rỗng", g.Slug)
			}
			for i, st := range g.Visualizer.Steps {
				if _, err := trace.DecodeEngineState(g.Visualizer.Engine, st.State); err != nil {
					t.Errorf("group %q visualizer step %d sai schema: %v", g.Slug, i, err)
				}
			}
		}
	}

	// Kiểm tra DAG không chu trình và mọi depends_on tồn tại
	state := make(map[string]int)
	var dfs func(slug string)
	dfs = func(slug string) {
		state[slug] = 1
		for _, dep := range groupBySlug[slug].DependsOn {
			if _, ok := groupBySlug[dep]; !ok {
				t.Errorf("group %q phụ thuộc %q không tồn tại", slug, dep)
				continue
			}
			if state[dep] == 1 {
				t.Errorf("phát hiện chu trình DAG tại %q -> %q", slug, dep)
			} else if state[dep] == 0 {
				dfs(dep)
			}
		}
		state[slug] = 2
	}
	for _, g := range groups {
		if state[g.Slug] == 0 {
			dfs(g.Slug)
		}
	}

	seenUnitSlug := make(map[string]bool)
	seenGroupUnitOrder := make(map[string]string)

	for _, u := range units {
		if err := manifest.ValidateSlug(u.Slug); err != nil {
			t.Errorf("unit slug không hợp lệ %q: %v", u.Slug, err)
		}
		if u.TrackID != "dsa" {
			t.Errorf("unit %q có track_id=%q != dsa", u.Slug, u.TrackID)
		}
		if _, ok := groupBySlug[u.Group]; !ok {
			t.Errorf("unit %q thuộc group không tồn tại %q", u.Slug, u.Group)
		}
		if seenUnitSlug[u.Slug] {
			t.Errorf("trùng unit slug %q", u.Slug)
		}
		seenUnitSlug[u.Slug] = true

		ordKey := fmt.Sprintf("%s#%d", u.Group, u.Order)
		if prev, dup := seenGroupUnitOrder[ordKey]; dup {
			t.Errorf("trùng (group, order)=%s giữa %q và %q", ordKey, prev, u.Slug)
		}
		seenGroupUnitOrder[ordKey] = u.Slug

		// Mọi bài blind-75 bắt buộc kèm neetcode-150
		if slices.Contains(u.Lists, "blind-75") && !slices.Contains(u.Lists, "neetcode-150") {
			t.Errorf("unit %q có tag blind-75 nhưng thiếu neetcode-150", u.Slug)
		}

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
			t.Errorf("unit %q thiếu văn phong tiếng Việt có dấu ở đề bài/giải thích", u.Slug)
		}

		if u.Group != "go-toolkit" {
			if len(u.Hints) != 4 {
				t.Errorf("unit %q phải có đúng 4 tầng gợi ý, nhận %d", u.Slug, len(u.Hints))
			}
			for i, h := range u.Hints {
				if h.Level != i+1 {
					t.Errorf("unit %q hint[%d].level = %d, muốn %d", u.Slug, i, h.Level, i+1)
				}
				if hasEmoji(h.Title) || hasEmoji(h.BodyMD) {
					t.Errorf("unit %q hint %d chứa emoji", u.Slug, h.Level)
				}
				if strings.Contains(h.BodyMD, "func ") {
					t.Errorf("unit %q hint %d rò rỉ cú pháp Go (func ) bị cấm", u.Slug, h.Level)
				}
				if reason := hasPlaceholderProse(h.BodyMD); reason != "" {
					t.Errorf("unit %q hint %d %s", u.Slug, h.Level, reason)
				}
				if !hasVietnameseDiacritic(h.BodyMD) {
					t.Errorf("unit %q hint %d thiếu tiếng Việt có dấu", u.Slug, h.Level)
				}
			}
		}

		uDir := unitDirs[u.Slug]
		for _, reqFile := range []string{"starter.go", "solution.go", "unit_test.go"} {
			if _, err := os.Stat(filepath.Join(uDir, reqFile)); err != nil {
				t.Errorf("unit %q thiếu file %s", u.Slug, reqFile)
			}
		}
		if !u.NoPerf {
			for _, reqPerf := range []string{"perf_test.go", "perf_race_test.go", "brute.go"} {
				if _, err := os.Stat(filepath.Join(uDir, reqPerf)); err != nil {
					t.Errorf("unit perf %q (no_perf=false) thiếu file %s", u.Slug, reqPerf)
				}
			}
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

func prepareTempUnitWorkspace(t *testing.T, rootTmp, contentAbs, slug, uDir, implFile string) string {
	t.Helper()
	pkgDir := filepath.Join(rootTmp, slug)
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	implRaw, err := os.ReadFile(filepath.Join(uDir, implFile))
	if err != nil {
		t.Fatalf("đọc %s/%s: %v", slug, implFile, err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "solution.go"), []byte(manifest.StripBuildIgnore(string(implRaw))), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tf := range []string{"unit_test.go", "perf_test.go", "perf_race_test.go"} {
		p := filepath.Join(uDir, tf)
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if err := os.WriteFile(filepath.Join(pkgDir, tf), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return pkgDir
}

func initTempGoMod(t *testing.T, rootTmp string) string {
	t.Helper()
	contentAbs, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	goMod := fmt.Sprintf("module dsa-validate-tmp\n\ngo 1.27\n\nrequire needcode/content v0.0.0\n\nreplace needcode/content => %s\n", contentAbs)
	if err := os.WriteFile(filepath.Join(rootTmp, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	return contentAbs
}

func TestAllDSAStartersCompileAndFail(t *testing.T) {
	_, units, unitDirs := loadDSAGroupsAndUnits(t)
	rootTmp := t.TempDir()
	contentAbs := initTempGoMod(t, rootTmp)

	workers := runtime.NumCPU()
	if workers > 6 {
		workers = 6
	}
	if workers < 2 {
		workers = 2
	}

	type errItem struct {
		slug string
		msg  string
	}
	jobs := make(chan manifest.Unit, len(units))
	for _, u := range units {
		jobs <- u
	}
	close(jobs)

	var (
		mu   sync.Mutex
		errs []errItem
		wg   sync.WaitGroup
	)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				pkgDir := prepareTempUnitWorkspace(t, rootTmp, contentAbs, "starter-"+u.Slug, unitDirs[u.Slug], "starter.go")
				binPath := filepath.Join(pkgDir, "unit.test")

				// 1. Starter + unit_test + perf_test PHẢI biên dịch sạch.
				cCmd := exec.Command("go", "test", "-c", "-o", binPath, ".")
				cCmd.Dir = pkgDir
				cCmd.Env = cleanGoEnv()
				if out, err := cCmd.CombinedOutput(); err != nil {
					mu.Lock()
					errs = append(errs, errItem{u.Slug, fmt.Sprintf("starter không biên dịch được: %v\n%s", err, string(out))})
					mu.Unlock()
					continue
				}

				// 2. Chạy TestAll trên starter PHẢI thất bại (không được pass rỗng).
				rCmd := exec.Command(binPath, "-test.run=^TestAll$")
				rCmd.Dir = pkgDir
				rCmd.Env = cleanGoEnv()
				if out, err := rCmd.CombinedOutput(); err == nil {
					mu.Lock()
					errs = append(errs, errItem{u.Slug, fmt.Sprintf("starter lại PASS TestAll một cách bất thường:\n%s", string(out))})
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()

	for _, e := range errs {
		t.Errorf("[%s] %s", e.slug, e.msg)
	}
}

func parsePerfEvent(path string) (testkit.EventRecord, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return testkit.EventRecord{}, false
	}
	var last testkit.EventRecord
	found := false
	for _, ln := range strings.Split(string(raw), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		var ev testkit.EventRecord
		if err := json.Unmarshal([]byte(ln), &ev); err != nil {
			continue
		}
		if ev.Event == "case_end" && ev.Kind == "perf" {
			last = ev
			found = true
		}
	}
	return last, found
}

func TestPerfCalibration(t *testing.T) {
	if os.Getenv("NEEDCODE_CALIBRATE") != "1" {
		t.Skip("đặt NEEDCODE_CALIBRATE=1 để hiệu chỉnh ngưỡng 5x (solution <= 15ms, brute >= 1000ms TLE)")
	}
	_, units, unitDirs := loadDSAGroupsAndUnits(t)
	rootTmp := t.TempDir()
	contentAbs := initTempGoMod(t, rootTmp)

	var perfUnits []manifest.Unit
	for _, u := range units {
		if !u.NoPerf {
			perfUnits = append(perfUnits, u)
		}
	}

	// Pha 1: Chạy solution.go tuần tự để không bị nhiễu CPU contention (đòi hỏi <= 15ms).
	for _, u := range perfUnits {
		pkgDir := prepareTempUnitWorkspace(t, rootTmp, contentAbs, "opt-"+u.Slug, unitDirs[u.Slug], "solution.go")
		binPath := filepath.Join(pkgDir, "opt.test")
		resFile := filepath.Join(pkgDir, "opt_res.jsonl")

		cCmd := exec.Command("go", "test", "-c", "-o", binPath, ".")
		cCmd.Dir = pkgDir
		cCmd.Env = cleanGoEnv()
		if out, err := cCmd.CombinedOutput(); err != nil {
			t.Errorf("[%s] solution biên dịch lỗi: %v\n%s", u.Slug, err, string(out))
			continue
		}
		rCmd := exec.Command(binPath, "-test.run=^TestAll$")
		rCmd.Dir = pkgDir
		rCmd.Env = cleanGoEnv("NEEDCODE_RESULT_FILE=" + resFile)
		if out, err := rCmd.CombinedOutput(); err != nil {
			t.Errorf("[%s] solution thất bại TestAll: %v\n%s", u.Slug, err, string(out))
			continue
		}
		ev, ok := parsePerfEvent(resFile)
		if !ok {
			t.Errorf("[%s] không tìm thấy sự kiện perf case_end từ solution", u.Slug)
			continue
		}
		if ev.Status != "pass" || ev.DurationMS > 15.0 {
			t.Errorf("[%s] solution perf không đạt ngưỡng <= 15ms: status=%s duration=%.2fms", u.Slug, ev.Status, ev.DurationMS)
		} else {
			t.Logf("[OPT OK] %-42s %.2f ms", u.Slug, ev.DurationMS)
		}
	}

	// Pha 2: Chạy brute.go song song với 4 worker (đòi hỏi TLE với duration >= 1000ms do RunPerfCase cắt ở budget*5).
	jobs := make(chan manifest.Unit, len(perfUnits))
	for _, u := range perfUnits {
		jobs <- u
	}
	close(jobs)

	var (
		mu   sync.Mutex
		errs []string
		logs []string
		wg   sync.WaitGroup
	)
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				pkgDir := prepareTempUnitWorkspace(t, rootTmp, contentAbs, "brute-"+u.Slug, unitDirs[u.Slug], "brute.go")
				binPath := filepath.Join(pkgDir, "brute.test")
				resFile := filepath.Join(pkgDir, "brute_res.jsonl")

				cCmd := exec.Command("go", "test", "-c", "-o", binPath, ".")
				cCmd.Dir = pkgDir
				cCmd.Env = cleanGoEnv()
				if out, err := cCmd.CombinedOutput(); err != nil {
					mu.Lock()
					errs = append(errs, fmt.Sprintf("[%s] brute.go biên dịch lỗi: %v\n%s", u.Slug, err, string(out)))
					mu.Unlock()
					continue
				}
				rCmd := exec.Command(binPath, "-test.run=^TestAll$")
				rCmd.Dir = pkgDir
				rCmd.Env = cleanGoEnv("NEEDCODE_RESULT_FILE=" + resFile)
				out, err := rCmd.CombinedOutput()
				if err == nil {
					mu.Lock()
					errs = append(errs, fmt.Sprintf("[%s] brute.go lại PASS TestAll thay vì TLE:\n%s", u.Slug, string(out)))
					mu.Unlock()
					continue
				}
				ev, ok := parsePerfEvent(resFile)
				if !ok {
					mu.Lock()
					errs = append(errs, fmt.Sprintf("[%s] brute.go không ghi được sự kiện perf TLE (có thể sai chức năng trước khi tới runPerf):\n%s", u.Slug, string(out)))
					mu.Unlock()
					continue
				}
				if ev.Status != "tle" || ev.DurationMS < 995.0 {
					mu.Lock()
					errs = append(errs, fmt.Sprintf("[%s] brute.go chưa chạm ngưỡng TLE >= 1000ms: status=%s duration=%.2fms", u.Slug, ev.Status, ev.DurationMS))
					mu.Unlock()
					continue
				}
				mu.Lock()
				logs = append(logs, fmt.Sprintf("[BRUTE TLE OK] %-36s status=%s %.0f ms", u.Slug, ev.Status, ev.DurationMS))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	for _, l := range logs {
		t.Log(l)
	}
	for _, e := range errs {
		t.Error(e)
	}
}

func TestDSACountTarget(t *testing.T) {
	groups, units, _ := loadDSAGroupsAndUnits(t)

	groupStage := make(map[string]int, len(groups))
	patternCount := 0
	for _, g := range groups {
		groupStage[g.Slug] = g.Stage
		if g.Slug != "go-toolkit" {
			patternCount++
		}
	}
	if patternCount != 14 {
		t.Errorf("cần đúng 14 DSA Pattern groups, nhận %d", patternCount)
	}

	toolkitCount := 0
	dsaCount := 0
	perfCount := 0
	noPerfCount := 0
	stageCount := map[int]int{}
	for _, u := range units {
		if u.Group == "go-toolkit" {
			toolkitCount++
			continue
		}
		dsaCount++
		stageCount[groupStage[u.Group]]++
		if u.NoPerf {
			noPerfCount++
		} else {
			perfCount++
		}
	}
	if toolkitCount != 6 {
		t.Errorf("cần đúng 6 go-toolkit units, nhận %d", toolkitCount)
	}
	if dsaCount != 81 {
		t.Errorf("cần đúng 81 DSA units, nhận %d", dsaCount)
	}
	if stageCount[1] != 29 || stageCount[2] != 32 || stageCount[3] != 20 {
		t.Errorf("cần đúng phân bổ chặng 29/32/20, nhận %d/%d/%d", stageCount[1], stageCount[2], stageCount[3])
	}
	if perfCount != 42 || noPerfCount != 39 {
		t.Errorf("cần đúng 42 perf + 39 no_perf, nhận %d perf + %d no_perf", perfCount, noPerfCount)
	}
}
