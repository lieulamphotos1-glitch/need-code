# NeedCode Track 1 (DSA Golang) Content Bank Implementation Plan (Plan 2 of 3 — v2.1 Final)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Author, calibrate, and machine-verify the complete Vietnamese Golang DSA track under `content/tracks/dsa/`: Group 0 `go-toolkit` (6 units) + 14 Pattern Groups (with typed SVG visualizer datasets) + all 81 curated DSA units (29 Stage 1 + 32 Stage 2 + 20 Stage 3), split into **1 bite-sized task per Pattern** so every single problem gets deep Vietnamese explanations, exact checkers, and machine-verified `brute.go` performance calibration.

**Architecture:** All DSA content lives inside `content/tracks/dsa/{groups,units}` with its own isolated validator `content/tracks/dsa/validate_test.go` (`package dsa_test` — zero symbol clash with Plan 3's `content/tracks/byo-db/validate_test.go`!). Exact `frequency`, `lists`, and `depends_on` tags are pinned verbatim in **Spec v4.1 Appendix A**. Each unit defines `unit.json` (parsed via frozen `content/manifest`), `starter.go` (`//go:build ignore`), `solution.go`, `unit_test.go` (`TestSample`, `TestAll` calling `runPerf(t)` at the end, `TestCustom` using `NEEDCODE_CUSTOM_INPUT_FILE`/`EXPECTED_FILE`), plus `perf_test.go` (`!race`), `perf_race_test.go` (`race`), and `brute.go` (`//go:build ignore`) for the 42 perf-enabled units.

**Tech Stack:** Go 1.27 stdlib only (`needcode/content`), frozen `content/manifest`, `content/ds`, `content/testkit`, `content/trace`.

**Spec:** [2026-12-01-needcode-platform-design.md](../specs/2026-12-01-needcode-platform-design.md) (v4.1 — Sections 2.2, 3, 5, 6.3 & Appendix A)

**Prerequisite:** **Plan 1 Tasks 1–8** completed (`make check` / Go tests green). Runs in parallel with Plan 1 frontend Tasks 9–14 and Plan 3 with zero package collisions!

## Global Constraints

- Strictly **zero emojis**, zero `"..."` / `"TODO"` placeholders, and mandatory natural Vietnamese prose (verified by diacritic check in `content/tracks/dsa/validate_test.go`).
- Hints 1–4 follow **Spec Appendix A.3** (1: Tín hiệu nhận diện -> 2: Cách thô & Nút thắt -> 3: Ý tưởng cốt lõi & Bất biến -> 4: Pseudocode) and MUST NOT leak Go code (`func ` definitions forbidden in hint bodies).
- `content/go.mod` MUST keep Go 1.27 and **zero external dependencies**. Never modify `content/manifest/schema.go` (frozen in Plan 1 Task 1).
- **Exact tags & DAG:** Copy `frequency`, `lists`, `depends_on`, `compare`, `io_style`, `render_hint` verbatim from **Spec v4.1 Appendix A.1 & A.2**. Every `"blind-75"` unit carries `"neetcode-150"`.
- **Exact checker separation:**
  - `unordered` (`testkit.EqualUnordered` — sorts outer slice ONLY, preserves inner element order): `two-sum`, `top-k-frequent-elements`, `k-closest-points-to-origin`, `permutations`, `generate-parentheses`, `pacific-atlantic-water-flow`, `word-search-ii`.
  - `unordered_nested` (`testkit.EqualUnorderedNested` — sorts inner AND outer, ONLY for set-of-sets): `group-anagrams`, `three-sum`, `subsets`, `combination-sum`.
  - `custom`: `clone-graph` (`ds.GraphsEqualDeep`).
- **Perf ordering & machine calibration law:**
  - `TestAll` ALWAYS runs all functional/edge cases FIRST and calls `runPerf(t)` as its FINAL step (`perf_test.go` `//go:build !race` defines `runPerf(t)`; `perf_race_test.go` `//go:build race` defines empty `func runPerf(t *testing.T) {}`).
  - Every perf-enabled unit (42 units) ships `brute.go` (`//go:build ignore`). Under `NEEDCODE_CALIBRATE=1 go -C content test -run TestPerfCalibration ./tracks/dsa`, validator asserts **`solution.go <= 15ms`** AND **`brute.go >= 1000ms`** (killed cleanly at `budget * 5 = 1000ms` by `RunPerfCase`'s goroutine deadline — never hangs!).
- **Starter verification includes `perf_test.go` + `perf_race_test.go`** so broken perf signatures never hide until first user submit.

## Review Focus

1. **Duplicate/transposed outputs passing `unordered` checkers:** `permutations` returning `[1,2,3]` six times or `k-closest`/`pacific-atlantic` returning `[0,4]` instead of `[4,0]` MUST fail both `TestAll` and `TestCustom` (pinned in Tasks 1, 10, 11, 12).
2. **`perf_test.go` running before functional tests or hanging `NEEDCODE_CALIBRATE=1`:** Using `runPerf(t)` at the end of `TestAll` with `perf_test.go` (`!race`) + `perf_race_test.go` (`race`) and `RunPerfCase`'s 1s goroutine deadline guarantees functional cases run first and exponential brutes (`LCS n=22`, `coin-change 40`, `unique-paths 18x18`) terminate cleanly in 1s with `tle` (pinned in Tasks 1 & 3–16).
3. **Strict 5x perf calibration margin (`<= 15ms` optimal vs `>= 1000ms` brute):** Every one of the 42 perf units ships `brute.go` verified via `NEEDCODE_CALIBRATE=1` (pinned in Task 1 & Task 17).
4. **In-place / cyclic-list corruption & custom-test oversized/malformed inputs:** `reverse-string` and `reorder-list` snapshot pre-mutation input BEFORE calling user code; `linked-list-cycle` bounds traversal; `TestCustom` reads `NEEDCODE_CUSTOM_INPUT_FILE` and `NEEDCODE_CUSTOM_EXPECTED_FILE` with strict JSON validation (pinned in Tasks 4, 8, 17).
5. **Placeholder prose, Go code leaked into hints, duplicate `(group, order)` or missing `neetcode-150` tags:** Enforced automatically by `content/tracks/dsa/validate_test.go` on every commit (pinned in Task 1).

---

## Canonical DSA Content Contracts (`group.json` & `unit.json`)

### `content/tracks/dsa/groups/<slug>.json`
```json
{
  "slug": "two-pointers",
  "track_id": "dsa",
  "title": "Two Pointers (Hai con trỏ)",
  "stage": 1,
  "order": 2,
  "depends_on": ["arrays-and-hashing"],
  "summary": "Dùng hai chỉ số di chuyển có quy luật để khử vòng lặp lồng O(n^2) xuống O(n).",
  "when_to_use": ["Mảng hoặc chuỗi đã sắp xếp", "Tìm cặp hoặc bộ ba thỏa điều kiện tổng", "So sánh đối xứng hai đầu hoặc xử lý tại chỗ O(1) bộ nhớ"],
  "signals": ["mảng đã sắp xếp", "đối xứng hai đầu", "cặp phần tử có tổng bằng K"],
  "invariant": "Mọi cặp ngoài phạm vi [L, R] đã bị loại trừ chắc chắn nhờ tính đơn điệu.",
  "mental_model_md": "## Bản chất của Two Pointers\n...",
  "go_template": "l, r := 0, len(nums)-1\nfor l < r {\n\t// kiểm tra điều kiện và thu hẹp một phía\n}",
  "pitfalls": ["Quên sắp xếp mảng trước khi dịch con trỏ", "Không bỏ qua phần tử trùng trong 3Sum", "Dùng l <= r nhầm với l < r khi cần 2 chỉ số phân biệt"],
  "visualizer": { "engine": "array_pointer", "title": "Two Sum II — Thu hẹp hai đầu", "steps": [] }
}
```

### `content/tracks/dsa/units/<slug>/unit.json`
```json
{
  "slug": "two-sum",
  "track_id": "dsa",
  "group": "arrays-and-hashing",
  "order": 3,
  "title": "Two Sum — Tìm hai số có tổng bằng Target",
  "frequency": "must-know",
  "difficulty": "easy",
  "priority": "core",
  "lists": ["blind-75", "grind-75", "neetcode-150"],
  "signals": ["tìm cặp phần tử", "tra cứu phần bù target - x trong O(1)"],
  "compare": "unordered",
  "io_style": "function",
  "render_hint": "default",
  "no_perf": false,
  "statement_md": "Cho mảng số nguyên `nums` và số nguyên `target`...",
  "examples": [{ "input": "nums = [2, 7, 11, 15], target = 9", "output": "[0, 1]", "explanation": "Vì nums[0] + nums[1] == 9." }],
  "constraints": ["2 <= len(nums) <= 10^5", "Mỗi đầu vào có đúng một cặp nghiệm"],
  "hints": [
    { "level": 1, "title": "Tín hiệu nhận diện", "body_md": "..." },
    { "level": 2, "title": "Cách thô & Nút thắt", "body_md": "..." },
    { "level": 3, "title": "Ý tưởng cốt lõi & Bất biến", "body_md": "..." },
    { "level": 4, "title": "Khung thuật toán (Pseudocode)", "body_md": "..." }
  ],
  "explanation_md": "...",
  "time_complexity": "O(n)",
  "space_complexity": "O(n)",
  "complexity_options": ["O(1)", "O(log n)", "O(n)", "O(n log n)", "O(n^2)"],
  "sample_custom_input": "{\"nums\": [2, 7, 11, 15], \"target\": 9}"
}
```

---

## Perf Test Matrix (42 Perf Units + 39 `no_perf` DSA Units = 81)

- **Perf-enabled units (42 units — each ships `perf_test.go`, `perf_race_test.go`, and `brute.go`; calibration: optimal `<= 15ms`, brute `>= 1000ms`):**
  - *Arrays & Hashing (5):* `contains-duplicate` (dup at tail, $n=100k$), `two-sum` (pair at tail, $n=100k$), `top-k-frequent-elements` ($n=100k$), `product-of-array-except-self` ($n=100k$), `longest-consecutive-sequence` ($n=100k$).
  - *Two Pointers (4):* `two-sum-ii-sorted` (pair at middle, $n=100k$), `three-sum` ($n=3{,}500$ adversarial -> $O(n^3)$ `>= 1000ms` vs $O(n^2)$ `<= 15ms`), `container-with-most-water` ($n=100k$), `trapping-rain-water` ($n=100k$).
  - *Sliding Window (5):* `max-sum-subarray-k` ($n=100k, k=50k$), `best-time-to-buy-and-sell-stock` ($n=100k$), `longest-substring-without-repeating` ($n=100k$), `longest-repeating-character-replacement` ($n=80k$), `minimum-window-substring` ($n=80k$).
  - *Stack (2):* `daily-temperatures` (descending + spike at end, $n=100k$), `largest-rectangle-in-histogram` (ascending ramp, $n=100k$).
  - *Binary Search (4):* `binary-search-classic` ($200k$ repeated lookups), `koko-eating-bananas` ($n=50k$, large piles $10^9$), `find-minimum-in-rotated-sorted-array` (large $n$ repeated queries), `search-in-rotated-sorted-array` (large $n$ repeated queries).
  - *Linked List (1):* `lru-cache` ($80k$ `put`/`get` ops, $O(1)$ vs $O(n)$ scan).
  - *Trees (1):* `construct-binary-tree-from-preorder-inorder` ($n=30k$, map lookup $O(n)$ vs linear scan $O(n^2)$).
  - *Heap (3):* `kth-largest-element-in-array` ($n=100k, k=50k$), `k-closest-points-to-origin` ($n=100k, k=100$), `find-median-from-data-stream` ($25k$ inserts, two-heap vs re-sort).
  - *Graphs (2):* `rotting-oranges` ($300\times 300$ grid), `course-schedule` ($50k$ nodes/edges).
  - *Tries (1):* `word-search-ii` (shared prefixes on $12\times 12$ board, Trie vs per-word DFS).
  - *Intervals (3):* `merge-intervals` ($80k$), `non-overlapping-intervals` ($80k$), `meeting-rooms-ii` ($80k$).
  - *Greedy (4):* `maximum-subarray` ($n=100k$), `jump-game` ($n=50k$ adversarial near-end jump), `jump-game-ii` ($n=50k$), `gas-station` ($n=100k$, start at `n-1`).
  - *DP (7):* `climbing-stairs` ($n=44$), `house-robber` ($n=44$), `house-robber-ii` ($n=44$), `coin-change` (amount 40, coins `{1,2,5}`), `longest-increasing-subsequence` ($n=50k$, patience $O(n \log n)$ vs $O(n^2)$), `unique-paths` ($18\times 18$), `longest-common-subsequence` (len 22 alternating strings — fixed single value, brute killed cleanly at 1s by `RunPerfCase` deadline!).
- **Non-perf units (`"no_perf": true`, correctness + edge cases only, still define empty `runPerf(t)` in `unit_test.go`):** all 6 `go-toolkit` units + 39 DSA units (`valid-anagram`, `group-anagrams`, `reverse-string`, `valid-palindrome`, `valid-parentheses`, `min-stack`, `evaluate-reverse-polish-notation`, `search-insert-position`, `search-a-2d-matrix`, `middle-of-linked-list`, `reverse-linked-list`, `merge-two-sorted-lists`, `linked-list-cycle`, `remove-nth-node-from-end`, `reorder-list`, `max-depth-binary-tree`, `invert-binary-tree`, `same-tree`, `subtree-of-another-tree`, `binary-tree-level-order-traversal`, `validate-binary-search-tree`, `lowest-common-ancestor-of-bst`, `kth-smallest-element-in-bst`, `last-stone-weight`, `subsets`, `combination-sum`, `permutations`, `generate-parentheses`, `word-search`, `flood-fill`, `number-of-islands`, `clone-graph`, `pacific-atlantic-water-flow`, `number-of-connected-components`, `implement-trie`, `design-add-and-search-words`, `meeting-rooms`, `insert-interval`, `assign-cookies`).

---

### Task 1: Isolated DSA Validator, Starter Check (+`perf_test.go`) & `brute.go` Calibration Harness (`content/tracks/dsa/validate_test.go`)

**Files:**
- Create: `content/tracks/dsa/validate_test.go` (`package dsa_test`)

**Interfaces:**
- Consumes: frozen `needcode/content/manifest`, `needcode/content/trace` (`DecodeEngineState`).
- Produces:
  - `TestDSAManifestsDAGAndQuality`: decodes `groups/*.json` and `units/*/unit.json` with `DisallowUnknownFields()`; validates every group visualizer via `trace.DecodeEngineState`; rejects emojis, `"..."`, `"TODO"`; enforces Vietnamese diacritics; forbids `func ` in hints 1–4; checks unique slugs and `(group, order)`; enforces `blind-75` implies `neetcode-150`; validates 14-Pattern DAG (`order 1..14`, NO `heap -> intervals`).
  - `TestAllDSAStartersCompileAndFail`: strips `//go:build ignore` from `starter.go`, copies `starter.go` + `unit_test.go` + `perf_test.go` + `perf_race_test.go` into temp workspace, runs `go test -run '^TestAll$'`, asserts compilation succeeds AND test fails!
  - `TestPerfCalibration` (enabled when `NEEDCODE_CALIBRATE=1`): for every unit with `no_perf == false`, verifies `solution.go <= 15ms` AND `brute.go` triggers `tle` with `duration >= 1000ms` (hitting `RunPerfCase`'s 1s goroutine deadline cleanly)!
  - `TestDSACountTarget` (guarded by `NEEDCODE_VERIFY_COMPLETE=1` until Task 17): asserts exact `6` toolkit units, `14` DSA pattern groups, `81` DSA problems (`29 + 32 + 20`, `42` perf + `39` `no_perf`).

- [ ] **Step 1: Write `content/tracks/dsa/validate_test.go`**
- [ ] **Step 2: Run against Plan 1 smoke units (`two-sum`, `go-slices-and-capacity`) including `NEEDCODE_CALIBRATE=1`**

Run: `NEEDCODE_CALIBRATE=1 go -C content test -v ./tracks/dsa`
Expected: PASS.

- [ ] **Step 3: Commit**

```zsh
git add content/tracks/dsa/validate_test.go
git commit -m "test(dsa): add isolated track validator, starter (+perf), and 5x brute calibration harness"
```

---

### Task 2: Group 0 — Complete `go-toolkit` (6 Units inside Track `dsa`)

**Files:**
- Update/Create: `content/tracks/dsa/groups/go-toolkit.json` (`order: 0, srs_enabled: false, hints_enabled: false`)
- Verify/Create 6 units under `content/tracks/dsa/units/`: `go-slices-and-capacity`, `go-maps-and-sets`, `go-strings-runes-bytes`, `go-sorting-and-slices-pkg`, `go-stack-queue-deque`, `go-container-heap`.

- [ ] **Step 1: Author the 5 remaining `go-toolkit` units (each with `TestSample` + `TestAll` via `testkit.RunCase`)**
- [ ] **Step 2: Run `go -C content test ./tracks/dsa/...`**
- [ ] **Step 3: Commit** (`feat(dsa): complete go-toolkit group (6 interactive Go DSA units)`)

---

### Task 3: Pattern 1 — Arrays & Hashing (`arrays-and-hashing.json` + 7 Units)

**Files:**
- Update: `content/tracks/dsa/groups/arrays-and-hashing.json` (full Vietnamese Mental Model + `array_pointer` visualizer steps)
- Verify/Create 7 units: `contains-duplicate` (perf+brute), `valid-anagram`, `two-sum` (`unordered`, perf+brute), `group-anagrams` (`unordered_nested`), `top-k-frequent-elements` (`unordered`, perf+brute), `product-of-array-except-self` (perf+brute), `longest-consecutive-sequence` (perf+brute).

- [ ] **Step 1: Author pattern JSON and all 7 units with shared checkers + `brute.go` for perf units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...` and verify all 7 pass + starters compile/fail + brutes TLE**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 1 Arrays & Hashing (7 units)`)

---

### Task 4: Pattern 2 — Two Pointers (`two-pointers.json` + 6 Units)

**Files:**
- Create: `content/tracks/dsa/groups/two-pointers.json` (`array_pointer` visualizer)
- Create 6 units: `reverse-string` (`inplace` — snapshot input pre-mutation!), `valid-palindrome`, `two-sum-ii-sorted` (perf+brute), `three-sum` (`unordered_nested`, perf $n=3{,}500$ + brute), `container-with-most-water` (perf+brute), `trapping-rain-water` (perf+brute).

- [ ] **Step 1: Author pattern JSON and all 6 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 2 Two Pointers (6 units)`)

---

### Task 5: Pattern 3 — Sliding Window (`sliding-window.json` + 5 Units)

**Files:**
- Create: `content/tracks/dsa/groups/sliding-window.json` (`array_pointer` visualizer)
- Create 5 units (all 5 perf+brute): `max-sum-subarray-k`, `best-time-to-buy-and-sell-stock`, `longest-substring-without-repeating`, `longest-repeating-character-replacement`, `minimum-window-substring`.

- [ ] **Step 1: Author pattern JSON and all 5 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 3 Sliding Window (5 units)`)

---

### Task 6: Pattern 4 — Stack & Monotonic Stack (`stack-monotonic-stack.json` + 5 Units)

**Files:**
- Create: `content/tracks/dsa/groups/stack-monotonic-stack.json` (`stack_queue` visualizer)
- Create 5 units: `valid-parentheses`, `min-stack` (`design`), `evaluate-reverse-polish-notation`, `daily-temperatures` (perf+brute), `largest-rectangle-in-histogram` (perf+brute).

- [ ] **Step 1: Author pattern JSON and all 5 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 4 Stack & Monotonic Stack (5 units)`)

---

### Task 7: Pattern 5 — Binary Search (`binary-search.json` + 6 Units — *Stage 1 Complete: 29 Units*)

**Files:**
- Create: `content/tracks/dsa/groups/binary-search.json` (`array_pointer` visualizer)
- Create 6 units: `binary-search-classic` (perf+brute), `search-insert-position`, `search-a-2d-matrix`, `koko-eating-bananas` (perf+brute), `find-minimum-in-rotated-sorted-array` (perf+brute), `search-in-rotated-sorted-array` (perf+brute).

- [ ] **Step 1: Author pattern JSON and all 6 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 5 Binary Search (6 units, Stage 1 complete)`)

---

### Task 8: Pattern 6 — Linked List (`linked-list.json` + 7 Units)

**Files:**
- Create: `content/tracks/dsa/groups/linked-list.json` (`linked_list` visualizer)
- Create 7 units: `middle-of-linked-list`, `reverse-linked-list`, `merge-two-sorted-lists`, `linked-list-cycle` (`cyclic_list` with bounded traversal), `remove-nth-node-from-end`, `reorder-list` (`inplace` with pre-mutation snapshot), `lru-cache` (`design`, perf $80k$ ops + brute). Set `render_hint: "linked_list"` on the 6 list-node units!

- [ ] **Step 1: Author pattern JSON and all 7 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 6 Linked List (7 units)`)

---

### Task 9: Pattern 7 — Trees DFS & BFS (`trees.json` + 9 Units)

**Files:**
- Create: `content/tracks/dsa/groups/trees.json` (`tree` visualizer)
- Create 9 units (all `render_hint: "binary_tree"`): `max-depth-binary-tree`, `invert-binary-tree`, `same-tree`, `subtree-of-another-tree` (`no_perf`), `binary-tree-level-order-traversal`, `validate-binary-search-tree`, `lowest-common-ancestor-of-bst`, `kth-smallest-element-in-bst` (`no_perf`), `construct-binary-tree-from-preorder-inorder` (perf+brute).

- [ ] **Step 1: Author pattern JSON and all 9 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 7 Trees DFS & BFS (9 units)`)

---

### Task 10: Pattern 8 — Heap / Priority Queue (`heap-priority-queue.json` + 4 Units)

**Files:**
- Create: `content/tracks/dsa/groups/heap-priority-queue.json` (`stack_queue` visualizer)
- Create 4 units: `last-stone-weight`, `kth-largest-element-in-array` (perf+brute), `k-closest-points-to-origin` (**`unordered`** — outer sort ONLY so `[4,0] != [0,4]`!, perf+brute), `find-median-from-data-stream` (`design`, perf+brute).

- [ ] **Step 1: Author pattern JSON and all 4 units (pinning `[4,0] != [0,4]` negative checker unit test on `k-closest-points-to-origin`!)**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 8 Heap / Priority Queue (4 units)`)

---

### Task 11: Pattern 9 — Backtracking (`backtracking.json` + 5 Units)

**Files:**
- Create: `content/tracks/dsa/groups/backtracking.json` (`tree` decision-tree visualizer)
- Create 5 units: `subsets` (`unordered_nested`), `combination-sum` (`unordered_nested`), `permutations` (**`unordered`** — includes negative test asserting `[1,2,3]` repeated 6 times FAILS checker!), `generate-parentheses` (`unordered`), `word-search`.

- [ ] **Step 1: Author pattern JSON and all 5 units (with duplicate-permutation rejection test in `permutations/unit_test.go`!)**
- [ ] **Step 2: Run `go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 9 Backtracking (5 units)`)

---

### Task 12: Pattern 10 — Graphs (`graphs.json` + 7 Units — *Stage 2 Complete: 61 Units*)

**Files:**
- Create: `content/tracks/dsa/groups/graphs.json` (`grid_graph` visualizer)
- Create 7 units: `flood-fill`, `number-of-islands`, `clone-graph` (`custom` via `ds.GraphsEqualDeep` + `render_hint: "graph"`), `rotting-oranges` (perf+brute), `pacific-atlantic-water-flow` (**`unordered`** — `[4,0] != [0,4]`!), `course-schedule` (perf+brute), `number-of-connected-components`.

- [ ] **Step 1: Author pattern JSON and all 7 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 10 Graphs (7 units, Stage 2 complete)`)

---

### Task 13: Pattern 11 — Tries (`tries.json` + 3 Units)

**Files:**
- Create: `content/tracks/dsa/groups/tries.json` (`tree` prefix-tree visualizer)
- Create 3 units: `implement-trie` (`design`), `design-add-and-search-words` (`design`), `word-search-ii` (`unordered`, perf+brute).

- [ ] **Step 1: Author pattern JSON and all 3 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 11 Tries (3 units)`)

---

### Task 14: Pattern 12 — Intervals (`intervals.json` + 5 Units)

**Files:**
- Create: `content/tracks/dsa/groups/intervals.json` (`depends_on: ["arrays-and-hashing"]` ONLY — NO `heap` edge!; `interval_timeline` visualizer)
- Create 5 units: `meeting-rooms`, `insert-interval`, `merge-intervals` (perf+brute), `non-overlapping-intervals` (perf+brute), `meeting-rooms-ii` (perf+brute).

- [ ] **Step 1: Author pattern JSON and all 5 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 12 Intervals (5 units)`)

---

### Task 15: Pattern 13 — Greedy (`greedy.json` + 5 Units)

**Files:**
- Create: `content/tracks/dsa/groups/greedy.json` (`array_pointer` visualizer)
- Create 5 units: `assign-cookies`, `maximum-subarray` (perf+brute), `jump-game` (perf+brute), `jump-game-ii` (perf+brute), `gas-station` (perf+brute).

- [ ] **Step 1: Author pattern JSON and all 5 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 13 Greedy (5 units)`)

---

### Task 16: Pattern 14 — Dynamic Programming 1D & 2D (`dynamic-programming.json` + 7 Units — *All 81 DSA Units Complete!*)

**Files:**
- Create: `content/tracks/dsa/groups/dynamic-programming.json` (`dp_table` visualizer)
- Create 7 units (all 7 perf+brute): `climbing-stairs`, `house-robber`, `house-robber-ii`, `coin-change`, `longest-increasing-subsequence` ($n=50{,}000$ so $O(n^2)$ reliably TLEs!), `unique-paths`, `longest-common-subsequence`.

- [ ] **Step 1: Author pattern JSON and all 7 units**
- [ ] **Step 2: Run `NEEDCODE_CALIBRATE=1 NEEDCODE_VERIFY_COMPLETE=1 go -C content test ./...`**
- [ ] **Step 3: Commit** (`feat(dsa): add Pattern 14 Dynamic Programming (7 units, 81 DSA units complete)`)

---

### Task 17: Lock Unconditional DSA Count Gate & Full Calibration Audit

**Files:**
- Modify: `content/tracks/dsa/validate_test.go` (enable `TestDSACountTarget` unconditionally — `6` toolkit, `14` patterns, `81` problems: `42` perf + `39` `no_perf`)

- [ ] **Step 1: Run full `NEEDCODE_CALIBRATE=1 go -C content test -v ./tracks/dsa` and `make check`**

Expected: PASS — all 81 DSA + 6 Toolkit reference solutions pass, all 87 starters compile & fail `TestAll`, all 42 `brute.go` perf calibrations prove optimal `<= 15ms` and brute force `>= 1000ms` (`tle`), and 0 schema/DAG/emoji/tag violations!

- [ ] **Step 2: Commit**

```zsh
git add content/tracks/dsa/validate_test.go
git commit -m "test(dsa): lock unconditional 87-unit DSA validation and 5x perf calibration gate"
```
