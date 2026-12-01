# NeedCode Core Platform Implementation Plan (Plan 1 of 3 — v2.1 Final)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the complete, security-hardened, Docker Linux-ready single-binary Go 1.27 NeedCode platform supporting unified multi-track Go practice (`dsa` + `byo-db`, ready for future `concurrency`), `go test -overlay` execution with separate compile/run timeouts and in-process perf deadlines, 1 `gopls@v0.24.0` per WebSocket session, crash-proof `WriteAt` live `content/trace` visualization of user Go data structures, SRS + non-SRS milestone completion, and the Editorial Minimal Web SPA.

**Architecture:** Single Go 1.27 binary (`cmd/needcode`, compiled with `-tags embedweb` in production/Docker so `web/dist` never dirties git!) embedding `web/dist` and the zero-dependency nested Go module `content/` (`module needcode/content`, `go 1.27`). All tracks share one layout `content/tracks/<id>/{groups,units}` parsed by a frozen shared schema package `content/manifest`. Plans 2 and 3 unblock immediately after **Task 8** (with separate per-track validators in `content/tracks/<id>/validate_test.go`). Inside the frontend, `WorkspacePage` + `TestConsole` ship immediately after `GoEditor` (Task 11), ahead of the two split Visualizer tasks (Tasks 12–13).

**Tech Stack:** Go 1.27 (`net/http`, `log/slog`, `time/tzdata`, `modernc.org/sqlite`, `github.com/coder/websocket`), Linux Docker (`golang:1.27-bookworm` + `gcc` + `gopls@v0.24.0` + `TZ=Asia/Ho_Chi_Minh` + `GOCACHE=/opt/needcode/gocache` + `init: true`), Vite + React 19 + TypeScript + Tailwind CSS v4 + CodeMirror 6 (`@codemirror/lang-go`, `@codemirror/lsp-client`, `@replit/codemirror-vim`) + `marked` + `dompurify` + `@fontsource/ibm-plex-sans` + `@fontsource/jetbrains-mono` + `lucide-react` + `vitest`.

**Spec:** [2026-12-01-needcode-platform-design.md](../specs/2026-12-01-needcode-platform-design.md) (v4.1 — includes Appendix A: Content & UX Contract)

## Global Constraints

- Strictly **zero emojis** in UI copy, source code, logs, tests, CLI output, and comments.
- **100% natural Vietnamese** UI and prose (keeping idiomatic CS/Go terms).
- **Unified Go 1.27 everywhere:** `go 1.27` in root `go.mod`, `content/go.mod`, and workspace `go.mod`; `golang:1.27-bookworm` in `Dockerfile`; pin `gopls@v0.24.0`; set `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOWORK=off` on every `go` and `gopls` subprocess.
- **Zero-dep nested `content/` module:** `content/go.mod` uses Go stdlib only; root imports it via `require needcode/content v0.0.0` + `replace needcode/content => ./content`.
- **Unified track layout:** `content/tracks/<id>/groups/*.json` + `content/tracks/<id>/units/<slug>/`. Go Toolkit is group `go-toolkit` (`order: 0, srs_enabled: false, hints_enabled: false`) inside track `dsa` — NO separate `toolkit_progress` table or `/api/toolkit/*` subsystem.
- **Security:** single `BIND_ADDR` (default `127.0.0.1:3333` locally, `0.0.0.0:3333` in Docker), `ALLOWED_HOSTS` derived from `BIND_ADDR` port, **refuse startup if `BIND_ADDR` is non-loopback OR any host in `ALLOWED_HOSTS` is non-loopback while `ACCESS_TOKEN == ""`**, `Content-Type: application/json` (`415`) + scheme-agnostic `Origin` & `Sec-Fetch-Site` (`403`) on mutations, strict `coder/websocket` Origin check, strict `slug`/`filename` path traversal validation.
- **Universal test contract:** every unit defines `TestSample` and `TestAll` via `testkit.RunCase`; `Passed = (exitCode == 0) && (len(cases) > 0) && (failed == 0) && (tle == 0)`.
- **WCAG AA (`>= 4.5:1`):** exact tokens from Spec Section 7; zero Monaco/ReactFlow/D3; zero CDN requests.

## Review Focus

1. **Build/embed/clean-git hygiene:** `content/embed.go` embeds only existing paths at each task (always including `go.mod`, `manifest`, `trace`); `web/embed_prod.go` (`//go:build embedweb`) + `web/embed_dev.go` (`//go:build !embedweb`) keep `web/dist/` out of git permanently; every `byo-db` `.go` file under `units/*` carries `//go:build ignore`; tier-3 extracted `content` passes `go -C <extracted> test ./...` (pinned in Tasks 1, 2, 8, 14).
2. **Perf goroutine deadline, crash-proof `WriteAt` trace, stack overflow & concurrent runs (H2, H3):** `RunPerfCase` runs `fn` in a goroutine with `budget * 5` deadline -> writes `tle` + `Sync()` + `os.Exit(1)` (never hangs!); `trace` writes first 20 frames immediately and last 180 frames into fixed 64KB slots via `WriteAt` with `case_id` so SIGKILL/crash preserves final frames; `runner` splits `go test -c` from execution timeout (`unit.TimeoutS` override or `track.TimeoutS`), distinguishes crash vs TLE, and kills `-pid` `SIGKILL` (pinned in Tasks 1 & 6).
3. **Reloading `gopls`, non-loopback `BIND_ADDR` token guard, `wss://` & `TZ`:** 1 `gopls` per WS session fixes reload `initialize`; non-loopback `BIND_ADDR` (`0.0.0.0:3333`) or `ALLOWED_HOSTS` without `ACCESS_TOKEN` refuses startup; `lspTransport.ts` picks `wss://` on HTTPS; `TZ=Asia/Ho_Chi_Minh` + `time/tzdata` + SQLite `next_review_date <> ''` prevents midnight/empty-string SRS bugs (pinned in Tasks 2, 3, 5, 7, 10, 14).
4. **DSA auto-SRS on submit, downward-only `/reflect`, non-SRS completion, optional skip, disk-as-truth `byo-db` & reference tab:** Passing DSA submit persists default `SuggestAutonomy` SRS immediately (closing Reflection never drops SRS); `/reflect` checks `passed_in_attempt == 1` and only permits keeping or downgrading autonomy; non-SRS submit marks `solved`; `SelectNextUnit` skips `solved`, `needs_review`, AND `priority == "optional"`; existing `touched_files` surface read-only `"Khung chương này"` tab; Baseline backs up to `<DATA_DIR>/backups/<ts>/` first (pinned in Tasks 4, 5, 6, 8, 11).
5. **Complete REST DTO contract, typed visualizers, Vitest & browser screenshots:** Every DTO field below is mirrored 1:1 between Go `dto.go` and TS `types.ts`; `content/trace/schema.go` is verified by `DisallowUnknownFields`; Vitest tests every visualizer + `UnlockGate` + Interview Mode snippet stripping; Tasks 11 & 14 run real `browser` subagent smoke checks saving screenshots to `<Artifact Directory>/screenshots/` (pinned in Tasks 1, 8, 9, 10, 11, 12, 13, 14).

---

## Complete Field-Level REST JSON API Contract (Go `dto.go` <-> TS `types.ts`)

### Core DTO Schemas
- `TrackDTO`: `{ id: string, title: string, description: string, timeout_s: int, srs_enabled: bool, hints_enabled: bool, unit_count: int, solved_count: int }`
- `RoadmapGroupDTO`: `{ slug: string, track_id: string, title: string, stage: int, order: int, depends_on: string[], priority: string, srs_enabled: bool, hints_enabled: bool, total_units: int, solved_units: int, interview_ac_units: int, recommended_next: bool }`
- `GroupDetailDTO`: `{ slug, track_id, title, summary, invariant, mental_model_md, go_template: string, stage, order: int, depends_on, when_to_use, signals, pitfalls: string[], srs_enabled, hints_enabled: bool, visualizer: VisualizerSpec | null }`
- `UnitSummaryDTO`: `{ slug, track_id, group_slug, title, frequency, difficulty, priority, status, next_review_date: string, order: int, lists, signals: string[], interview_ac: bool, srs_enabled: bool }`
- `UnitDetailDTO`: `{ slug, track_id, group_slug, title, frequency, difficulty, priority, compare, io_style, render_hint, workspace_group, previous_unit, statement_md, time_complexity, space_complexity, sample_custom_input: string, order, timeout_s: int, lists, signals, constraints, complexity_options, touched_files: string[], examples: ExampleDTO[], race, no_perf, srs_enabled, hints_enabled: bool, hint_count: int }`
- `ExampleDTO`: `{ input: string, output: string, explanation: string }`
- `HintDTO`: `{ level: int, title: string, body_md: string }`
- `FileContentDTO`: `{ name: string, content: string }`
- `EditorFileDTO`: `{ name: string, content: string, lsp_uri: string, editable: bool, is_reference: bool }` *(when `byo-db` `touched_files` already exists on disk, server also appends a read-only entry with `name: "<file> (Khung chương này)"`, `editable: false`, `is_reference: true`, `lsp_uri: ""`!)*
- `ActiveAttemptDTO`: `{ max_hint_level: int, peeked_solution: bool, passed_in_attempt: bool, interview_mode_clean: bool, suggested_autonomy: string, unlocked_hints: HintDTO[], solution_unlocked: bool, solution_files?: FileContentDTO[], explanation_md?: string }`
- `ProgressDTO`: `{ slug, track_id, status, autonomy_level, next_review_date, last_solved_at, reflection_note, complexity_time, complexity_space: string, interview_ac: bool, ease_factor: float64, interval_days, repetitions, hints_used_last: int }`
- `CaseResultDTO`: `{ case_id, name, kind, status ("pass"|"fail"|"tle"), input_display, expected_display, actual_display, stdout, error, render_hint: string, duration_ms: float64, alloc_bytes: uint64 }`
- `CompileErrorDTO`: `{ file: string, line: int, column: int, message: string }`
- `TraceFrameDTO`: `{ seq: int, case_id: string, engine: string, label: string, state: any }`
- `RunResultDTO`: `{ passed: bool, passed_count, total_count, tle_count: int, runtime_ms: float64, alloc_bytes: uint64, timed_out: bool, cases: CaseResultDTO[], compile_errors: CompileErrorDTO[], trace_frames: TraceFrameDTO[], raw_output: string }`
- `SubmissionSummaryDTO`: `{ id: int64, mode: string, passed: bool, passed_count, total_count, tle_count: int, runtime_ms: float64, alloc_bytes: uint64, hints_used: int, interview_mode: bool, created_at: string }`
- `ProgressStatsDTO`: `{ total_dsa: int, solved_dsa: int, interview_ac_dsa: int, total_byodb: int, solved_byodb: int, due_today: int }`

### Endpoints
- `GET /api/health` -> `{ ok, gopls_available, auth_required: bool, content_source: string }`
- `GET /api/auth/status` -> `{ locked: bool }`
- `POST /api/auth/unlock` `{ token: string }` -> `200 { ok: true }` + `HttpOnly; SameSite=Strict` cookie
- `GET /api/tracks` -> `{ tracks: TrackDTO[] }`
- `GET /api/today` -> `{ due_reviews: UnitSummaryDTO[], overflow_count: int, next_by_track: Record<string, UnitSummaryDTO | null>, stats: ProgressStatsDTO, skip_toolkit: bool }`
- `GET /api/roadmap?track=<id>` -> `{ track: TrackDTO, groups: RoadmapGroupDTO[] }`
- `GET /api/groups/{slug}` -> `{ group: GroupDetailDTO, units: UnitSummaryDTO[] }`
- `GET /api/units?track=&group=&frequency=&list=&status=&q=` -> `{ units: UnitSummaryDTO[] }`
- `GET /api/units/{slug}` -> `{ unit: UnitDetailDTO, group_visualizer: VisualizerSpec | null, files: EditorFileDTO[], missing_prerequisites: string[], active_attempt: ActiveAttemptDTO, progress: ProgressDTO, submissions: SubmissionSummaryDTO[] }`
- `POST /api/units/{slug}/hints` `{ action: "unlock_hint"|"unlock_solution", level?: int }` -> `{ active_attempt: ActiveAttemptDTO }`
- `PUT /api/units/{slug}/draft` `{ files: FileContentDTO[] }` -> `{ saved_at: string }`
- `POST /api/units/{slug}/baseline` `{ confirm: true }` -> `{ backup_dir: string, files: EditorFileDTO[] }`
- `POST /api/units/{slug}/format` `{ filename: string, content: string }` -> `{ formatted: string }`
- `POST /api/units/{slug}/run` `{ mode: "sample"|"custom", custom_input?: string, files: FileContentDTO[] }` -> `RunResultDTO`
- `POST /api/units/{slug}/submit` `{ interview_mode: bool, files: FileContentDTO[] }` -> `{ result: RunResultDTO, active_attempt: ActiveAttemptDTO, progress: ProgressDTO }`
- `POST /api/units/{slug}/reflect` `{ autonomy?: string, complexity_time?: string, complexity_space?: string, note: string }` -> `{ progress: ProgressDTO }`
- `GET/PUT /api/preferences` -> `{ theme: "dark"|"light", vim_mode: bool, font_size: int, daily_review_cap: int, skip_toolkit: bool }`

---

### Task 1: Repository Bootstrap, Nested `content/` Module, Frozen `manifest`, `ds`, `testkit` (Perf Deadline) & Crash-Proof `WriteAt` `trace` SDK

**Files:**
- Create: `go.mod`, `.gitignore`, `web/embed_prod.go` (`//go:build embedweb`), `web/embed_dev.go` (`//go:build !embedweb`)
- Create: `content/go.mod` (`go 1.27`, 0 deps), `content/embed.go` (`//go:embed go.mod tracks.json manifest ds testkit trace`), `content/tracks.json`
- Create: `content/manifest/{schema.go,schema_test.go}`
- Create: `content/ds/{list.go,tree.go,graph.go,ds_test.go}`
- Create: `content/testkit/{kit.go,compare.go,kit_test.go}`
- Create: `content/trace/{schema.go,trace.go,bnode_decode.go,trace_test.go}`

**Interfaces (Frozen here — Plan 2 & Plan 3 consume WITHOUT modifying `manifest/schema.go`!):**
- Produces (`needcode/content`): `var FS embed.FS`
- Produces (`needcode/content/manifest`):
  - `Track{ID, Title, Description string; TimeoutS int; SRSEnabled, HintsEnabled bool}`
  - `Group{Slug, TrackID, Title, Summary, Invariant, MentalModelMD, GoTemplate, Priority string; Stage, Order int; DependsOn, WhenToUse, Signals, Pitfalls []string; SRSEnabled, HintsEnabled *bool; Visualizer *VisualizerSpec}`
  - `Unit{Slug, TrackID, Group, Title, Frequency, Difficulty, Priority, Compare, IOStyle, RenderHint, WorkspaceGroup, PreviousUnit, StatementMD, ExplanationMD, TimeComplexity, SpaceComplexity, SampleCustomInput string; Order, TimeoutS int; Lists, Signals, Constraints, ComplexityOptions, TouchedFiles []string; Examples []Example; Hints []Hint; Race, NoPerf bool}`
  - `Example{Input, Output, Explanation string}`, `Hint{Level int; Title, BodyMD string}`, `VisualizerSpec{Engine, Title string; Steps []VisualizerStep}`
  - `ValidateSlug(string) error`, `ValidateFilename(string) error`, `StripBuildIgnore(string) string`
- Produces (`needcode/content/testkit`):
  - `RunCase` (sets active `case_id` via `trace.SetCurrentCaseID(spec.ID)` before calling `fn`, clears on defer!), `RunPerfCase` (**H2 fix:** runs `fn` in goroutine, `select` with `time.After(budget * 5)` -> writes `case_end{status:"tle", duration_ns}`, `Sync()`, calls `os.Exit(1)`!), `EqualUnordered[T any]`, `EqualUnorderedNested[T cmp.Ordered]`, `CustomInputJSON`, `WriteCustomExpected`, `ReadCustomExpected`, `debug.SetMaxStack(64 << 20)`.
- Produces (`needcode/content/trace`):
  - `schema.go`: typed Go structs for all 9 visualizer engines + `KVVarsState` (`engine: "kv_vars"`), `DecodeEngineState(engine string, raw json.RawMessage) (any, error)` with `DisallowUnknownFields()`.
  - **H3 Crash-Proof File Format (`NEEDCODE_TRACE_FILE`):** Fixed binary/JSON-framed file layout — first 20 frames appended sequentially at offset `0..headEnd`; remaining frames written immediately into a fixed **180-slot ring region** via **`f.WriteAt(slotBytes, headLimit + (tailSeq % 180) * 65536)`** (64KB max per frame; `trace.BTree` truncates with warning if >64KB; every frame includes `case_id`!). `ReadTraceFile(path string) ([]TraceFrame, error)` reads head + sorted tail slots cleanly even after `SIGKILL` or fatal stack overflow!

- [ ] **Step 1: Initialize git, `.gitignore` (`web/dist/` ignored completely!), `web/embed_prod.go` + `web/embed_dev.go`, `go.mod`, `content/go.mod`, `content/tracks.json`, `content/embed.go`**
- [ ] **Step 2: Write failing tests for `manifest`, `ds`, `testkit` (including H2 goroutine deadline subprocess test for `for {}` finishing in ~1s with `tle`!), and `trace` (including H3 `WriteAt` ring-file recovery after 250 frames, >64KB `BTree` truncation, `case_id` tagging, corrupt `BNode`, cyclic `BTree`)**
- [ ] **Step 3: Run `go -C content test ./...` to verify failure**
- [ ] **Step 4: Implement `manifest`, `ds`, `testkit`, and `trace`**
- [ ] **Step 5: Run `go -C content vet ./... && go -C content test -race -v ./...` and commit**

```zsh
git add .gitignore go.mod web/embed_prod.go web/embed_dev.go content/go.mod content/embed.go content/tracks.json content/manifest content/ds content/testkit content/trace
git commit -m "feat: bootstrap Go 1.27 modules, frozen manifest schema, ds, testkit with perf deadline, and crash-proof WriteAt trace SDK"
```

---

### Task 2: Platform Config (`BIND_ADDR`), Logger, Content Resolver (Tier-3 `go test` Verified) & SQLite Auto-Backup Migrations

**Files:**
- Create: `internal/platform/config/{config.go,config_test.go}`
- Create: `internal/platform/logging/logging.go`
- Create: `internal/platform/contentfs/{resolver.go,resolver_test.go}`
- Create: `internal/platform/sqlite/{db.go,db_test.go,migrations/001_init.sql}`

**Interfaces:**
- Produces (`internal/platform/config`):
  - `type Config struct { BindAddr string; AllowedHosts []string; AccessToken string; DataDir string; ContentDir string; DevOrigin string; GoplsPath string; CompileTimeout time.Duration }`
  - `Load(args []string, getenv func(string) string) (Config, error)` — derives default `AllowedHosts` from `BindAddr`'s port; returns explicit startup error if `BindAddr` is non-loopback (`!= 127.0.0.1`, `!= [::1]`, `!= localhost`, e.g., `0.0.0.0:3333`) **OR** any host in `AllowedHosts` is non-loopback while `AccessToken == ""`!
- Produces (`internal/platform/contentfs`): `Resolve(explicitDir, cwd, dataDir string, embedded fs.FS) (resolvedDir, source string, err error)`
- Produces (`internal/platform/sqlite`): `Open(ctx context.Context, dbPath string, clock func() time.Time) (*sql.DB, error)` (5 tables only: `problem_progress`, `active_attempts`, `code_drafts`, `submissions`, `user_preferences`, plus `schema_migrations`; auto-backup `needcode.db.bak.<ts>` before any pending migration).

- [ ] **Step 1: Add `modernc.org/sqlite` and write failing tests (B2, B5, Review Focus #1 & #3)**

- `config_test.go`: tests `BIND_ADDR`, `ALLOWED_HOSTS`, `ACCESS_TOKEN` env loading; asserts `BIND_ADDR=0.0.0.0:3333` with empty `ACCESS_TOKEN` FAILS startup AND `ALLOWED_HOSTS=needcode.internal:3333` with empty `ACCESS_TOKEN` FAILS startup; both succeed when `ACCESS_TOKEN` is set!
- `resolver_test.go` (B2): tier-3 test extracts `content.FS` to temp `dataDir` and **actually runs `go -C <extracted> test ./...`** (with `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOWORK=off`) asserting extracted `go.mod`, `ds`, `testkit`, `trace`, `manifest` compile and pass!
- `db_test.go`: verifies WAL, `foreign_keys=1`, 5 tables, zero redundant backup when up to date, verified `.bak.*` created before applying a mock pending migration `002`.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/platform/...`
Expected: FAIL.

- [ ] **Step 3: Implement `config`, `logging`, `contentfs`, and `sqlite` + `001_init.sql`**

- [ ] **Step 4: Run tests and commit**

Run: `go test -race -v ./internal/platform/...`
Expected: PASS.

```zsh
git add go.mod go.sum internal/platform/config internal/platform/logging internal/platform/contentfs internal/platform/sqlite
git commit -m "feat: add platform config with non-loopback token guard, content resolver, and sqlite migrations"
```

---

### Task 3: Security Middleware (`BindAddr`, `AllowedHosts`, `AccessToken`, Scheme-Agnostic Origin) & HTTP Server Core

**Files:**
- Create: `internal/platform/httpserver/{security.go,security_test.go,respond.go,server.go}`

**Interfaces:**
- Produces (`internal/platform/httpserver`):
  - `type SecurityConfig struct { BindAddr string; AllowedHosts []string; AccessToken string; DevOrigin string }`
  - `SecurityMiddleware(cfg SecurityConfig, next http.Handler) http.Handler`
  - `RegisterAuthRoutes(mux *http.ServeMux, accessToken string)` (`GET /api/auth/status`, `POST /api/auth/unlock`)
  - `AllowedWSOriginPatterns(cfg SecurityConfig) []string`
  - `NewServer(cfg SecurityConfig, apiMux *http.ServeMux, spaFS fs.FS, logger *slog.Logger) *http.Server` (sets `Addr: cfg.BindAddr` — NEVER hardcodes `127.0.0.1`! B5 fixed!)

- [ ] **Step 1: Write failing security tests (B5, Review Focus #3)**

Table-driven tests in `security_test.go`:
1. Whitelisted `Host` (`localhost:3333`, `needcode.internal:3333`) -> `200`; spoofed `Host: evil.com:3333` -> `403`.
2. `POST` with `Content-Type: text/plain` (`no-cors`) -> `415`; `application/json; charset=utf-8` -> `200`.
3. `POST` with `Origin: https://needcode.internal:3333` (Tailscale HTTPS reverse proxy — scheme-agnostic host:port match against `AllowedHosts`!) -> `200`; `Origin: https://evil.com` -> `403`.
4. `POST` with `Sec-Fetch-Site: cross-site` -> `403`.
5. `AccessToken: "topsecret"`: unauthenticated `GET /api/today` -> `401`; `GET /api/health` and `GET /api/auth/status` -> `200`; `POST /api/auth/unlock` wrong token -> `401`; correct token -> `200` + `HttpOnly; SameSite=Strict` cookie; follow-up request with cookie -> `200`.
6. `NewServer` sets `srv.Addr == cfg.BindAddr` (`"0.0.0.0:3333"` when configured).

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/platform/httpserver/...`
Expected: FAIL.

- [ ] **Step 3: Implement `security.go`, `respond.go`, `server.go`**

- [ ] **Step 4: Run tests and commit**

Run: `go test -race -v ./internal/platform/httpserver/...`
Expected: PASS.

```zsh
git add internal/platform/httpserver
git commit -m "feat: add BindAddr/AllowedHosts/AccessToken security middleware and HTTP server"
```

---

### Task 4: Curriculum Bounded Context (`internal/curriculum`) — Unified Tracks/Groups/Units & Overlay Snapshot Resolver

**Files:**
- Create: `internal/curriculum/domain/{dag.go,dag_test.go}`
- Create: `internal/curriculum/ports/repository.go`
- Create: `internal/curriculum/usecase/{service.go,service_test.go}`
- Create: `internal/curriculum/adapters/fsloader/{loader.go,loader_test.go}`

**Interfaces:**
- Consumes: `needcode/content/manifest` (single source of truth for `Track`, `Group`, `Unit` structs!).
- Produces (`internal/curriculum/domain`):
  - `ValidateDAG(groups []manifest.Group) error`
  - `SelectNextUnit(trackID string, groups []manifest.Group, units []manifest.Unit, statusBySlug map[string]string, skipToolkit bool) string` (skips `"solved"`, `"needs_review"`, AND `unit.Priority == "optional"` so skipping `db-13..14` advances directly to `db-15`! Skips group `"go-toolkit"` when `skipToolkit == true`!)
- Produces (`internal/curriculum/adapters/fsloader`):
  - Loads all tracks declared in `content/tracks.json` via uniform `tracks/<id>/groups/*.json` + `tracks/<id>/units/<slug>/`.
  - Computes **Overlay Snapshots** cleanly for units declaring `previous_unit`: `ResolveSnapshot(unitSlug) ([]FileContent, error)` folds `snapshot(k) = snapshot(k-1) + overlay(k)` (stripping `//go:build ignore`); `ResolveBaseline(unitSlug)` returns `snapshot(k-1)`!

- [ ] **Step 1: Write failing tests for DAG, `SelectNextUnit` (skipping `needs_review` & `skipToolkit`), filtering, and overlay folding**

- `dag_test.go`: acyclic DAG passes; cycle fails; `SelectNextUnit` skips `"solved"` AND `"needs_review"`, and skips `"go-toolkit"` when `skipToolkit=true`.
- `loader_test.go`: tests unified `tracks/<id>/{groups,units}` loading AND tests 3-step overlay chain (`m1` creates `a.go`, `m2` modifies `a.go` + adds `b.go`, `m3` modifies `b.go`) asserting `ResolveSnapshot("m3")` and `ResolveBaseline("m3")` produce exact expected file contents!

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/curriculum/...`
Expected: FAIL.

- [ ] **Step 3: Implement `domain`, `ports`, `usecase`, and `adapters/fsloader`**

- [ ] **Step 4: Run tests and commit**

Run: `go test -race -v ./internal/curriculum/...`
Expected: PASS.

```zsh
git add internal/curriculum
git commit -m "feat: add unified multi-track curriculum loader with overlay snapshot resolver"
```

---

### Task 5: Progress & SRS Bounded Context (`internal/progress`) — SRS, Non-SRS Completion & Empty-Date Guard

**Files:**
- Create: `internal/progress/domain/{models.go,srs.go,srs_test.go}`
- Create: `internal/progress/ports/repository.go`
- Create: `internal/progress/usecase/{service.go,service_test.go}`
- Create: `internal/progress/adapters/sqlite/{repo.go,repo_test.go}`

**Interfaces:**
- Produces (`internal/progress/domain`): `ComputeNextReview(prev, autonomy, interviewClean, todayLocal) ProblemProgress`, `SuggestAutonomy(attempt) Autonomy`.
- Produces (`internal/progress/usecase`):
  - `RecordSubmission(ctx, sub SubmissionRecord, srsEnabled bool) (ActiveAttempt, ProblemProgress, error)`:
    - If `sub.Mode == "submit" && sub.Passed && !srsEnabled`: **immediately marks `status = "solved"` and `last_solved_at = nowUTC`!**
    - If `sub.Mode == "submit" && sub.Passed && srsEnabled`: updates `active_attempts.passed_in_attempt = 1` (and `interview_mode_clean = 1` if `sub.InterviewMode && max_hint_level == 0 && peeked_solution == 0`), **snapshots pre-submit `problem_progress` and immediately persists the default SRS schedule using `SuggestAutonomy(attempt)`** so closing the Reflection Drawer never leaves a solved DSA problem unscheduled!
  - `Reflect(ctx, slug string, srsEnabled bool, input ReflectionInput) (ProblemProgress, error)`:
    - If `srsEnabled`: verifies `passed_in_attempt == 1` (`ErrNotPassed` otherwise), **clamps `input.Autonomy` to at most `SuggestAutonomy(attempt)` (user may keep or downgrade autonomy, NEVER upgrade above server telemetry!)**, recomputes SRS from pre-submit state, saves note/Big-O, and resets `active_attempts`.
    - If `!srsEnabled`: saves `reflection_note` (preserving `status = "solved"`) and resets `active_attempts`.
  - `DueReviews(ctx, cap int)`: SQLite query **`WHERE status IN ('solved', 'needs_review') AND next_review_date <> '' AND next_review_date <= ?`**, ordered by `status == 'needs_review'` first -> `frequency` (`must-know > high > medium`) -> oldest `next_review_date` -> `slug`!

- [ ] **Step 1: Write failing tests pinning SRS math, SQLite empty-date bug, and non-SRS completion (Review Focus #3 & #4)**

- `srs_test.go`: all 10 SRS transitions (monotonic `solo`/`light_hint` cap `180`, shrinking `heavy_hint`, `peeked` reset, 23:45 local -> 07:00 due via `Asia/Ho_Chi_Minh`, early re-solve keeps schedule on `solo`/`light_hint` & shrinks on `heavy_hint`/`peeked`, `needs_review -> solved`, `interview_ac`).
- `repo_test.go`: inserts a `byo-db` row (`next_review_date = ""`) and an `attempted` DSA row (`next_review_date = ""`) plus 1 due DSA row (`next_review_date = "2026-12-01"`) -> asserts `ListDueReviews("2026-12-01")` returns **ONLY** the 1 due DSA row (zero empty-date false matches!).
- `service_test.go`:
  - `TestNonSRSSubmitMarksSolved`: passing submit with `srsEnabled=false` immediately sets `status == "solved"`; subsequent `Reflect(srsEnabled=false)` stores note without setting `next_review_date`.
  - `TestPeekedPersistsAndNotTriggeredPostAC`: unlock solution before pass -> `peeked=1` persists; unlock after pass -> `peeked=0`.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/progress/...`
Expected: FAIL.

- [ ] **Step 3: Implement `domain`, `ports`, `usecase`, and `adapters/sqlite`**

- [ ] **Step 4: Run tests and commit**

Run: `go test -race -v ./internal/progress/...`
Expected: PASS.

```zsh
git add internal/progress
git commit -m "feat: add progress and SRS engine with non-SRS completion and empty-date SQLite guard"
```

---

### Task 6: Unified Workspace & `go test -overlay` Runner (`internal/runner`)

**Files:**
- Create: `internal/runner/{workspace.go,compiler_parse.go,result_parse.go,runner.go,runner_test.go}`

**Interfaces:**
- Produces (`internal/runner`):
  - `NewService(dataDir, contentDir string, compileTimeout time.Duration) (*Service, error)`
  - `EnsureWorkspace(key string, starterFiles []FileContent, requiredPrereqs []string) (dir string, files []EditorFile, missingPrereqs []string, err error)`
    - Writes `<DATA_DIR>/workspaces/go.mod` with full `module needcode-workspaces`, `go 1.27`, `require needcode/content v0.0.0`, `replace needcode/content => <contentDir>` (B6!).
    - Only seeds missing files from `starterFiles`; NEVER overwrites existing user files; returns `missingPrereqs` if earlier milestone files are absent!
  - `ReadWorkspaceFiles(key string) ([]EditorFile, error)` & `WriteWorkspaceFiles(key string, files []FileContent) error` (disk-as-truth for `workspace_group` units, strict `manifest.ValidateFilename` path check!).
  - `ApplyBaselineWithBackup(key string, baselineFiles, starterFiles []FileContent, clock func() time.Time) (backupDir string, files []EditorFile, err error)` — copies existing workspace files into `<DATA_DIR>/backups/<key>-<YYYYMMDD-HHMMSS>/` BEFORE writing baseline + starter!
  - `Format(ctx, code) (string, error)` (`gofmt`, 2s timeout).
  - `Run(ctx, RunRequest) (RunResult, error)`:
    - `RunRequest{WorkspaceKey, Mode ("sample"|"all"|"custom"), CustomInput string, Race bool, CaptureTrace bool, Timeout time.Duration, Files []FileContent, TestOverlayFiles map[string]string, ReferencePkgDir string}`
    - **Uses `go test -c -overlay <ov.json> -o <testbin>`** (15s compile timeout, ZERO test files written to workspace directory!), then executes `<testbin> -test.v -test.run ...` under `req.Timeout` (`5s` DSA / `20s` `byo-db`) with `Setpgid: true`, `cmd.Cancel = SIGKILL(-pid)`, `cmd.WaitDelay = 2*time.Second`, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOWORK=off`, `NEEDCODE_RESULT_FILE`, `NEEDCODE_TRACE_FILE`, and for custom tests `NEEDCODE_CUSTOM_INPUT_FILE` + `NEEDCODE_CUSTOM_EXPECTED_FILE`!
    - Enforces **`Passed = (exitCode == 0) && (len(cases) > 0) && (failed == 0) && (tle == 0)`**!
    - Distinguishes `timedOut == true` (`tle`) from crash/stack-overflow (`fail` + stderr excerpt)!

- [ ] **Step 1: Write failing tests covering all runner invariants (Review Focus #2 & #4)**

In `internal/runner/runner_test.go`:
1. `TestZeroCasesNeverPasses`: test binary exiting 0 with empty `NEEDCODE_RESULT_FILE` -> `Passed == false` with error message!
2. `TestGoTestOverlayLeavesWorkspaceClean`: runs `TestAll` via `-overlay` and asserts ZERO `*_test.go` files exist inside `<DATA_DIR>/workspaces/<key>/` during or after execution!
3. `TestInfiniteLoopTLEVsStackOverflowCrash`: Case 1 passes + Case 2 `for {}` -> Case 1 `pass`, Case 2 `tle`, `-pid` killed cleanly; Case 1 passes + Case 2 infinite recursion hitting 64MB stack limit -> Case 1 `pass`, Case 2 `fail` (NOT `tle`!) with stderr excerpt!
4. `TestSeparateCompileAndRunTimeout`: verifies compile step runs under `CompileTimeout` independently of short `Timeout`.
5. `TestConcurrentRunsSameWorkspaceCancelPrior`: rapid overlapping runs cancel prior run cleanly without racing files.
6. `TestBaselineCreatesBackupBeforeOverwrite`: verifies existing user file is preserved verbatim inside `<DATA_DIR>/backups/.../` before baseline overwrites workspace.
7. `TestCustomInputViaFilesAndMalformedInputValidation`: exercises `NEEDCODE_CUSTOM_INPUT_FILE` + `NEEDCODE_CUSTOM_EXPECTED_FILE` with oracle + user code.
8. `TestPathTraversalRejected`: rejects `../evil.go` and `sub/a.go`.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/runner/...`
Expected: FAIL.

- [ ] **Step 3: Implement `workspace.go`, `compiler_parse.go`, `result_parse.go`, `runner.go`**

- [ ] **Step 4: Run tests and commit**

Run: `go test -race -v ./internal/runner/...`
Expected: PASS.

```zsh
git add internal/runner
git commit -m "feat: add go test -overlay runner with split compile/run timeout, crash vs TLE, and baseline backups"
```

---

### Task 7: Per-Connection Local `gopls@v0.24.0` WebSocket Bridge (`internal/lsp`)

**Files:**
- Create: `internal/lsp/{bridge.go,lsp_test.go}`

**Interfaces:**
- Produces (`internal/lsp`):
  - `NewBridge(workspaceRoot, goplsPath string, allowedOrigins []string, logger *slog.Logger) *Bridge`
  - `(b *Bridge) Available() bool`
  - `(b *Bridge) ServeHTTP(w http.ResponseWriter, r *http.Request)`:
    - Accepts `WS /api/lsp` via `coder/websocket` with strict `OriginPatterns: allowedOrigins`.
    - Spawns a **fresh `gopls serve` subprocess for this WS connection** (`GOTOOLCHAIN=local`, `GOPROXY=off`, `GOWORK=off`, `Dir: workspaceRoot`) and kills it (`Setpgid: true` + `SIGKILL`) immediately when the WS closes (eliminates `gopls` 2nd `initialize` rejection on page reload!).
    - Tracks active session with a mutex so a new browser reload cleanly closes the prior WS + its `gopls` process.

- [ ] **Step 1: Add `github.com/coder/websocket` and write failing tests (Review Focus #3)**

- `TestWSOriginRejected`: `Origin: https://evil.com` -> `403`.
- `TestGracefulDegradeMissingGopls`: missing binary -> `Available() == false`, `503`.
- `TestReloadSecondInitializeSucceeds`: connects WS #1 -> sends LSP `initialize` -> closes WS #1 -> connects WS #2 -> sends LSP `initialize` + `textDocument/didOpen` -> succeeds cleanly with zero "already initialized" error and zero leaked `gopls` processes!

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/lsp/...`
Expected: FAIL.

- [ ] **Step 3: Implement `bridge.go`**

- [ ] **Step 4: Run tests and commit**

Run: `go test -race -v ./internal/lsp/...`
Expected: PASS.

```zsh
git add go.mod go.sum internal/lsp
git commit -m "feat: add per-session gopls WebSocket bridge supporting clean page reloads"
```

---

### Task 8: HTTP Adapters, Bootstrap Wiring, CLI (`time/tzdata`) & Minimal Smoke Content (**Unblocks Plans 2 & 3!**)

**Files:**
- Create: `internal/curriculum/adapters/httpapi/{dto.go,handler.go}`
- Create: `internal/progress/adapters/httpapi/{dto.go,handler.go}`
- Create: `internal/runner/httpapi.go`
- Create: `internal/bootstrap/{infra.go,server.go,server_test.go}`
- Create: `cmd/needcode/main.go` (includes `import _ "time/tzdata"`!)
- Modify: `content/embed.go` (update to `//go:embed go.mod tracks.json manifest ds testkit trace tracks`)
- Create minimal smoke content (3 units total so Plans 2 & 3 don't duplicate work!):
  - `content/tracks/dsa/groups/{go-toolkit.json,arrays-and-hashing.json}`
  - `content/tracks/dsa/units/go-slices-and-capacity/{unit.json,starter.go,solution.go,unit_test.go}`
  - `content/tracks/dsa/units/two-sum/{unit.json,starter.go,solution.go,brute.go,unit_test.go,perf_test.go,perf_race_test.go}`
  - `content/tracks/byo-db/groups/byodb-phase-01.json`
  - `content/tracks/byo-db/units/db-01-atomic-file/{unit.json,starter/storage.go,solution/storage.go,milestone_test.go}` *(all Go files inside `db-01` carry `//go:build ignore` — B1!)*

- [ ] **Step 1: Create the 3 smoke units and verify `go -C content vet ./... && go -C content test ./...` passes (B1 & B2)**

Run: `go -C content vet ./... && go -C content test -race ./ds ./testkit ./trace ./manifest && go -C content test ./...`
Expected: PASS (0 build errors with `db-01` present!).

- [ ] **Step 2: Write failing full-stack HTTP integration test `internal/bootstrap/server_test.go`**

Exercises:
1. Security rejection (`Host`, `text/plain`, `ACCESS_TOKEN` 401 -> `/api/auth/unlock` cookie -> 200).
2. `GET /api/tracks`, `GET /api/today` (verifies `db-01` & `go-slices` NEVER show up as SRS due reviews!), `GET /api/roadmap?track=dsa`, `GET /api/roadmap?track=byo-db`.
3. `two-sum` full lifecycle: `GET` -> `POST /hints` (persists across reload) -> `POST /run` sample -> `POST /run` custom `{"nums":[3,2,4],"target":6}` (unordered `[2,1]` passes via oracle!) -> `POST /submit` (`interview_mode: true`) -> `POST /reflect` -> `GET /api/today` verifies SRS scheduled!
4. Non-SRS `go-slices-and-capacity` and `db-01-atomic-file`: `POST /submit` passing immediately flips `progress.status == "solved"`!
5. Path traversal `GET /api/units/..%2Fetc` -> `400`.

- [ ] **Step 3: Implement HTTP handlers, `internal/bootstrap`, and `cmd/needcode/main.go`**

- [ ] **Step 4: Run full Go verification and commit (**Plans 2 & 3 can now start in parallel!**)**

Run: `go vet ./... && go -C content vet ./... && go test -race ./... && go -C content test ./...`
Expected: PASS.

```zsh
git add cmd internal/curriculum/adapters/httpapi internal/progress/adapters/httpapi internal/runner/httpapi.go internal/bootstrap content/
git commit -m "feat: wire unified REST/WS API, CLI with tzdata, and smoke units across dsa and byo-db"
```

---

### Task 9: Frontend Shell, WCAG AA Tokens, Offline Fonts, Markdown Renderer & `UnlockGate`

**Files:**
- Create: `web/package.json`, `web/vite.config.ts` (`changeOrigin: true`, WS proxy `/api/lsp`), `web/tsconfig.json`, `web/index.html`, `web/vitest.config.ts`
- Create: `web/src/{main.tsx,App.tsx}`, `web/src/styles/{tokens.css,global.css}`
- Create: `web/src/api/{types.ts,client.ts}` (mirroring the exact REST JSON contract from above!)
- Create: `web/src/hooks/{useTheme.ts,usePreferences.ts,useKeyboardShortcuts.ts}`
- Create: `web/src/components/{AppShell.tsx,TrackSwitcher.tsx,UnlockGate.tsx,CommandPalette.tsx,TagBadges.tsx,MarkdownView.tsx}`
- Create: `web/src/components/__tests__/UnlockGate.test.tsx`

- [ ] **Step 1: Install frontend packages with `pnpm` (including `@codemirror/lsp-client`, `marked`, `dompurify`, `vitest`)**

Install strictly: `react`, `react-dom`, `react-router-dom`, `lucide-react`, `marked`, `dompurify`, `@fontsource/ibm-plex-sans`, `@fontsource/jetbrains-mono`, `@codemirror/state`, `@codemirror/view`, `@codemirror/language`, `@codemirror/lang-go`, `@codemirror/lsp-client`, `@codemirror/autocomplete`, `@codemirror/lint`, `@codemirror/commands`, `@lezer/highlight`, `@replit/codemirror-vim`, and dev deps `vite`, `@vitejs/plugin-react`, `typescript`, `tailwindcss`, `@tailwindcss/vite`, `vitest`, `@types/react`, `@types/react-dom`.

- [ ] **Step 2: Implement `tokens.css` (all WCAG AA tokens from Spec Section 7.3), `UnlockGate.tsx`, `MarkdownView.tsx` (`marked` + `dompurify`), `AppShell.tsx`, `CommandPalette.tsx` (native `<dialog>`)**

- [ ] **Step 3: Run Vitest + TypeScript strict check + build and commit**

Run: `pnpm --dir web test && pnpm --dir web exec tsc --noEmit && pnpm --dir web build`
Expected: PASS.

```zsh
git add web/package.json web/pnpm-lock.yaml web/vite.config.ts web/vitest.config.ts web/tsconfig.json web/index.html web/src
git commit -m "feat(web): scaffold Editorial Minimal shell, WCAG AA tokens, UnlockGate, and API client"
```

---

### Task 10: CodeMirror 6 Go Editor (`@codemirror/lsp-client`), Multi-File Tabs & Airtight Interview Mode

**Files:**
- Create: `web/src/editor/{cmTheme.ts,lspTransport.ts,EditorToolbar.tsx,GoEditor.tsx}`
- Create: `web/src/editor/__tests__/interviewMode.test.ts`

**Interfaces:**
- Uses official `@codemirror/lsp-client` (`LSPClient`, `Transport`) wired directly to `${location.protocol === "https:" ? "wss:" : "ws:"}//${location.host}/api/lsp` (reconnecting cleanly when switching back to Practice Mode).
- **Airtight Interview Mode (Review Focus #4):**
  - Detaches `@codemirror/lsp-client` plugin compartment AND disables `@codemirror/lang-go`'s built-in autocomplete/snippet source (`goLanguage` highlight/indent only, NO `autocompletion()`!).
  - Still renders inline `compileErrors` from Run/Submit!
  - Auto-hides file tabs when `files.length === 1`; shows crisp multi-file tabs (plus read-only `"Khung chương này"` badge when `is_reference === true`) when `files.length > 1`.

- [ ] **Step 1: Implement `cmTheme.ts`, `lspTransport.ts`, `EditorToolbar.tsx`, `GoEditor.tsx`, and `interviewMode.test.ts` (asserting Interview Mode strips both LSP and `lang-go` completion extensions)**

- [ ] **Step 2: Verify TypeScript + Vitest + build and commit**

Run: `pnpm --dir web test && pnpm --dir web exec tsc --noEmit && pnpm --dir web build`
Expected: PASS.

```zsh
git add web/src/editor
git commit -m "feat(web): add CodeMirror 6 Go editor with @codemirror/lsp-client and airtight Interview Mode"
```

---

### Task 11: Core Playable App — `WorkspacePage`, `TestConsole`, `TodayPage` & `RoadmapPage` *(Early Playable Milestone!)*

**Files:**
- Create: `web/src/components/{RoadmapTreeSVG.tsx,ByoDBRoadmapView.tsx,HintLadder.tsx,TestConsole.tsx,ReflectionDrawer.tsx}`
- Create: `web/src/pages/{TodayPage.tsx,RoadmapPage.tsx,GroupPage.tsx,WorkspacePage.tsx}`
- Modify: `web/src/App.tsx` (routes: `/`, `/roadmap`, `/groups/:slug`, `/units/:slug`)

**Interfaces:**
- `TodayPage`: Due SRS queue (soft cap 3 + neutral expander), Next DSA unit + `"Bỏ qua sang Chặng 1"` toggle (`skip_toolkit`), Next `byo-db` milestone.
- `RoadmapPage`: `?track=dsa` (`Cây lộ trình` SVG DAG non-blocking + `Bảng & Ôn gấp` 3-layer filters) & `?track=byo-db` (8 Phases / 15 Milestones with `Cốt lõi` / `Có thể cắt nếu trễ`).
- `WorkspacePage`: resizable split-pane (42%/58%); Interview Mode passes `interview_mode: true` on Submit and gates `Gợi ý` tab behind native `<dialog>` confirmation; shows `Nạp khung chuẩn (Baseline)` banner when `missing_prerequisites.length > 0`; `ReflectionDrawer` renders SRS controls when `srs_enabled: true` and calm **Checkpoint** note drawer when `srs_enabled: false`! Placeholder visualizer slot wired to `VisualizerRegistry` (completed in Tasks 12–13).

- [ ] **Step 1: Implement all core components and pages**

- [ ] **Step 2: Verify `tsc`, `vitest`, `build`, and run an early smoke check via the `browser` subagent against `two-sum` + `db-01`**

Run: `pnpm --dir web test && pnpm --dir web exec tsc --noEmit && pnpm --dir web build`
Start local backend + browser subagent check on `http://127.0.0.1:3333` verifying `Today`, `Roadmap`, and `two-sum` Run/Submit flow cleanly. Expected: PASS.

- [ ] **Step 3: Commit**

```zsh
git add web/src/components web/src/pages web/src/App.tsx
git commit -m "feat(web): implement Today queue, Roadmap Tree SVG, BYO-DB roadmap, and WorkspacePage"
```

---

### Task 12: 7 DSA Pure-SVG Visualizers + `StructurePreview` + Vitest Smoke Suite

**Files:**
- Create: `web/src/visualizers/{types.ts,StepperControls.tsx,ArrayPointerVisualizer.tsx,StackQueueVisualizer.tsx,LinkedListVisualizer.tsx,TreeVisualizer.tsx,GridGraphVisualizer.tsx,DPTableVisualizer.tsx,IntervalTimelineVisualizer.tsx,StructurePreview.tsx,VisualizerRegistry.tsx}`
- Create: `web/src/visualizers/__tests__/dsaVisualizers.test.tsx`

- [ ] **Step 1: Mirror `content/trace/schema.go` 1:1 in `types.ts` and implement all 7 DSA SVG engines + `StructurePreview` (with coral mismatch highlighting)**

- [ ] **Step 2: Write Vitest `renderToStaticMarkup` tests covering every DSA visualizer engine + `StructurePreview` on real fixtures (Review Focus #5)**

- [ ] **Step 3: Run `pnpm --dir web test && pnpm --dir web exec tsc --noEmit && pnpm --dir web build` and commit**

```zsh
git add web/src/visualizers
git commit -m "feat(web): add 7 DSA pure-SVG visualizers, StructurePreview, and Vitest suite"
```

---

### Task 13: DB & Live Trace Visualizers (`BTreePageVisualizer` 4KB `[]byte` Inspector, `MVCCSnapshotVisualizer`, `KVVarsInspector`, `LiveTraceTab`)

**Files:**
- Create: `web/src/visualizers/{BTreePageVisualizer.tsx,MVCCSnapshotVisualizer.tsx,KVVarsInspector.tsx,LiveTraceTab.tsx}`
- Modify: `web/src/visualizers/VisualizerRegistry.tsx` (register `btree_page_layout`, `mvcc_timeline`, `kv_vars`), `web/src/components/TestConsole.tsx` (mount `LiveTraceTab`)
- Create: `web/src/visualizers/__tests__/dbVisualizers.test.tsx`

- [ ] **Step 1: Implement `BTreePageVisualizer` (Multi-Level B+Tree Explorer + clickable 4KB `BNode []byte` Byte-Map & Hex/ASCII Inspector + warning banners for corrupt offsets), `MVCCSnapshotVisualizer`, `KVVarsInspector`, and `LiveTraceTab`**

- [ ] **Step 2: Write Vitest `renderToStaticMarkup` tests covering valid 4KB `BNode`, corrupt `BNode` warning banner, multi-level `BTree`, `MVCC`, and `KVVars` (Review Focus #5)**

- [ ] **Step 3: Run `pnpm --dir web test && pnpm --dir web exec tsc --noEmit && pnpm --dir web build` and commit**

```zsh
git add web/src/visualizers web/src/components/TestConsole.tsx
git commit -m "feat(web): add live B+Tree/4KB BNode byte-map inspector, MVCC visualizer, and LiveTraceTab"
```

---

### Task 14: Linux Docker Packaging (`golang:1.27-bookworm`, `gopls@v0.24.0`, `TZ`, `init: true`), `Makefile` (`make check`) & Browser Screenshot Verification

**Files:**
- Create: `Makefile`, `Dockerfile`, `docker-compose.yml`, `.dockerignore`

- [ ] **Step 1: Author `Dockerfile` (Go 1.27 + `gcc` + `gopls@v0.24.0` + `TZ=Asia/Ho_Chi_Minh`), `docker-compose.yml` (`init: true`), and `Makefile`**

- `Dockerfile`:
  - Stage 1 (`FROM node:22-bookworm-slim` + `pnpm`): builds `web/dist`.
  - Stage 2 (`FROM golang:1.27-bookworm`): installs pinned `go install golang.org/x/tools/gopls@v0.24.0`, builds `go build -tags embedweb -o /out/needcode ./cmd/needcode`.
  - Stage 3 (`FROM golang:1.27-bookworm` — single concrete base with Go 1.27 + `gcc` + `libc6-dev`): copies `/out/needcode` and `/go/bin/gopls`, creates UID 1000 `needcode`, sets `ENV TZ=Asia/Ho_Chi_Minh BIND_ADDR=0.0.0.0:3333 DATA_DIR=/data GOCACHE=/opt/needcode/gocache GOTOOLCHAIN=local GOPROXY=off GOWORK=off`, pre-warms `/opt/needcode/gocache` (OUTSIDE `/data` volume so image rebuilds always refresh cache!) by running `go -C /app/content test ./ds ./testkit ./trace ./manifest` at build time!
- `docker-compose.yml`: **`init: true`**, `needcode_data:/data`, `127.0.0.1:3333:3333`, **`ACCESS_TOKEN=${NEEDCODE_TOKEN:?set NEEDCODE_TOKEN before starting Docker}`** (mandatory because `BIND_ADDR=0.0.0.0:3333`!), `mem_limit: 1g`, `pids_limit: 256`, `healthcheck`.
- `Makefile` `make check`:
  1. `go vet ./...`
  2. `go -C content vet ./...`
  3. `go test -race ./...`
  4. `go -C content test -race ./ds ./testkit ./trace ./manifest`
  5. `go -C content test ./...`
  6. `pnpm --dir web test`
  7. `pnpm --dir web exec tsc --noEmit && pnpm --dir web build`
  8. `go build -tags embedweb -o bin/needcode ./cmd/needcode`

- [ ] **Step 2: Run `make check`, verify standalone binary outside repo, and run `browser` subagent verification with screenshots saved to `<Artifact Directory>/screenshots/`**

Run: `make check`
Expected: PASS (exit 0), `git status` clean (zero dirty `web/dist/*` tracked files!). Verify standalone `bin/needcode` in `/tmp/needcode-smoke`, launch `browser` subagent to capture Dark + Light screenshots into `<Artifact Directory>/screenshots/` (Today, Roadmap Tree, `two-sum` Run/Submit/Reflect, `gopls` reload, Interview Mode, `db-01`), and verify `docker build` if Docker daemon is available locally.

- [ ] **Step 3: Commit**

```zsh
git add Makefile Dockerfile docker-compose.yml .dockerignore
git commit -m "chore: add Go 1.27 Linux Dockerfile, compose with init:true, and full make check gate"
```
