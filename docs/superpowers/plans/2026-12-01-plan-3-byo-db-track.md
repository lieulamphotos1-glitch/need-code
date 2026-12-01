# NeedCode Track 2 (Build Your Own Database From Scratch in Go) Implementation Plan (Plan 3 of 3 — v2.1 Final Overlay Model)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the complete, book-faithful **Build Your Own Database From Scratch in Go (`byo-db`)** track under `content/tracks/byo-db/`, structured across 8 Phases and 15 Milestones mapped 1:1 to `docs/references/Build-Your-Own-Database-From-Scratch-in-Go.vi.epub` using an **overlay snapshot model** (`snapshot(k) = snapshot(k-1) + overlay(k)`), exact book struct/API evolution (with mandatory per-milestone "Khác với sách" notes for every test hook or convenience wrapper), live 4KB `BNode []byte` & `BTree` visualization via `content/trace`, `-race` concurrency verification on `db-12`, and an independent `SIGKILL` process-crash consistency & benchmark harness on `db-15`.

**Architecture:** Milestones `db-01` and `db-02` are isolated foundation labs (`workspace_group: ""`). Milestones `db-03` through `db-15` evolve one package (`package byodb`) in the disk-as-truth workspace `<DATA_DIR>/workspaces/byo-db/`. Each milestone stores ONLY its overlay (`solution/`) and chapter starter (`starter/`), all tagged `//go:build ignore` alongside `milestone_test.go`. Its validator lives in its own isolated package **`content/tracks/byo-db/validate_test.go` (`package byodb_test`)** so Plan 2 and Plan 3 execute in parallel with ZERO symbol collisions and ZERO edits to `content/manifest/schema.go`!

**Tech Stack:** Go 1.27 stdlib only (`os.OpenFile`, `File.WriteAt`, `File.Sync`, `syscall.Mmap`, `syscall.Munmap`, `encoding/binary`, `sync`, `os/exec`), frozen `content/manifest`, `content/testkit`, `content/trace`.

**Spec:** [2026-12-01-needcode-platform-design.md](../specs/2026-12-01-needcode-platform-design.md) (v4.1 — Sections 2.2, 4, 5.2, 6.3)

**Source Book:** `docs/references/Build-Your-Own-Database-From-Scratch-in-Go.vi.epub` (Chapters 00–14)

**Prerequisite:** **Plan 1 Tasks 1–8** completed (`make check` / Go tests green). Completely independent of Plan 2 (`content/tracks/byo-db/validate_test.go` vs `content/tracks/dsa/validate_test.go`)!

## Global Constraints

- Strictly **zero emojis**, zero `"..."` / `"TODO"` placeholders in Vietnamese prose, natural Vietnamese matching the EPUB's terminology.
- **Go 1.27 & zero external dependencies in `content/`:** Never modify `content/manifest/schema.go` (frozen in Plan 1 Task 1).
- **B1 build hygiene:** EVERY `.go` file inside `content/tracks/byo-db/units/*/` (`starter/*.go`, `solution/*.go`, `milestone_test.go`) starts with `//go:build ignore` so `go -C content vet ./... && go -C content test ./...` ALWAYS succeeds cleanly.
- **Universal test contract:** EVERY milestone `db-01..db-15` defines `TestSample` and `TestAll`, invoking `testkit.RunCase` for every check (`cases > 0` required!).
- **Book-Faithfulness & Per-Milestone "Khác với sách" Box:** Follow exact book struct/method names (`BNode`, `BTree`, `KV`, `FreeList`, `UpdateReq`, `DeleteReq`, `KVTX`, `DBTX`, `CombinedIter`, `KeyRange`, `CommittedTX`, `detectConflicts`, `Parser`, `pStmt`, `QLEvalContex`, `RecordIter`). Whenever a milestone introduces a deliberate stdlib substitution, test hook, or convenience wrapper (`SortedArrayIndex` in `db-02`; `os.OpenFile`/`WriteAt`/`Sync` + `mmapInitSize`/`writeAtFn`/`fsyncFn` in `db-06`; `DB_SIG="BuildYourOwnDB07"` + `onPageWrite` in `db-07`; `ErrTxConflict` wrapping `detectConflicts() bool` in `db-12`; `ParseSQL`/`ExecSQL` wrappers calling book `Parser`/`pStmt`/`qlEval` in `db-13..14`), document it explicitly in a **"Khác với sách"** callout inside that milestone's `statement_md`!
- **Existing-file upgrade ergonomics (Medium #3):** When a milestone modifies an existing file in `touched_files` (e.g. `kv.go` in `db-07`), the UI shows the milestone's starter as a read-only **"Khung chương này"** tab AND the milestone's `statement_md` explicitly lists every new struct field, method signature, and test hook to add (noting initial compile errors while editing an existing file are normal).
- **Live user-code visualization (`db-03..db-07`):** Every Phase 2–3 `milestone_test.go` emits live `trace.BNode` and/or `trace.BTree` snapshots of the user's real `[]byte` buffers on BOTH passing and failing runs!
- **Optional Phase 7 decoupling:** `db-13` and `db-14` carry `"priority": "optional"`. `db-15` sets `"previous_unit": "db-12-mvcc-occ"` and `"timeout_s": 60` so cutting Phase 7 NEVER breaks Phase 8!

## Review Focus

1. **Overlay composition & starter compile/fail integrity across all 15 milestones:** `content/tracks/byo-db/validate_test.go` folds `snapshot(k) = snapshot(k-1) + overlay(k)`, runs `TestSample` + `TestAll` on `snapshot(k)` (with `-race` on `db-12`), and verifies `snapshot(k-1) + starter(k)` compiles cleanly and fails `TestAll` (pinned in Task 1).
2. **Observable `writeAtFn` + `fsyncFn` ordering & Docker-friendly `mmap`/FreeList timing (`db-06`, `db-07`):** `db-06` keeps only `file *os.File` (no duplicate `fd int`), exposes `var mmapInitSize = 64 << 20` (lowered to `64 << 10` in test) + injectable `writeAtFn` & `fsyncFn` directly recording and asserting **`writeData -> fsync -> writeMeta -> fsync`**; `db-07` uses ~300 commits (`< 3s` on Docker volumes) + `onPageWrite` hook proving zero in-place overwrites of previous committed root pages before meta update (explicitly excluding FreeList `LNode` pages, which Ch07 updates in-place!) (pinned in Task 4).
3. **Order-preserving binary codec (`db-09`, `db-10`):** Negative/zero/positive `int64` (`math.MinInt64..-1..0..1..math.MaxInt64`), strings with embedded `\x00`/`\x01`, and `encodeKeyPartial` `+infinity` (`0xff`) / `-infinity` (empty) must sort identically as raw bytes (pinned in Task 5).
4. **Ch12 16-byte FreeList, `CombinedIter`, & `-race` + value-based Snapshot/OCC verification (`db-12`):** Combines `race: true` with strict value assertions verifying readers on `v1` see uncorrupted `v1` values after FreeList churn, writers see pending writes via `CombinedIter`, and overlapping `KeyRange` commits fail with `ErrTxConflict` (pinned in Task 6).
5. **Honest `SIGKILL` process-crash consistency, independent verifier & `timeout_s: 60` (`db-15`):** Reframed accurately as "nhất quán khi process crash (`SIGKILL`)"; **`verifyDBIntegrity` lives strictly inside `milestone_test.go`**; 20 cycles capped at `<= 1.5s/cycle` + fixed benchmark `500` writes / `5,000` reads (`< 8s`) well within `timeout_s: 60` (pinned in Task 8).

---

## Overlay Evolution Map (`content/tracks/byo-db/`)

```text
content/tracks/byo-db/
  groups/
    byodb-phase-01.json ... byodb-phase-08.json    # 8 Phase guides + typed BTreePageVisualizer & MVCCSnapshotVisualizer JSON
  units/
    db-01-atomic-file/          # isolated (storage.go)
    db-02-index-tradeoffs/      # isolated (index_lab.go)
    db-03-bnode-format/         # prev: ""           | overlay: [bnode.go]
    db-04-btree-insert-split/   # prev: db-03        | overlay: [btree.go]
    db-05-btree-delete-merge/   # prev: db-04        | overlay: [btree.go] (adds Delete/Merge)
    db-06-kv-mmap-meta/         # prev: db-05        | overlay: [kv.go] (32B meta DB_SIG06, mmap, fsyncFn, updateOrRevert)
    db-07-freelist-reuse/       # prev: db-06        | overlay: [kv.go, freelist.go] (64B meta DB_SIG07, 8B LNode, page.updates)
    db-08-tables-crud/          # prev: db-07        | overlay: [btree.go, kv.go, table.go] (UpdateReq MODE_*, TableDef PKeys/Prefix, DB)
    db-09-range-scan/           # prev: db-08        | overlay: [iter.go, encode.go, scan.go] (BIter, order-preserving codec, Scanner)
    db-10-secondary-index/      # prev: db-09        | overlay: [btree.go, kv.go, encode.go, table.go, scan.go] (Indexes[0]=PK, UpdateReq.Old, encodeKeyPartial)
    db-11-atomic-tx/            # prev: db-10        | overlay: [btree.go, kv.go, table.go, scan.go, tx.go] (DeleteReq, KVTX, DBTX)
    db-12-mvcc-occ/             # prev: db-11        | overlay: [freelist.go, kv.go, tx.go] (16B FreeList, CombinedIter, ongoing, history, mutex, OCC; race: true)
    db-13-sql-parser/           # prev: db-12 (opt)  | overlay: [ql_parser.go] (QLNode, QLSelect/Update/Delete/Scan)
    db-14-sql-interpreter/      # prev: db-13 (opt)  | overlay: [ql_eval.go] (QLEvalContex, qlScanInit, RecordIter)
    db-15-crash-kill9-bench/    # prev: db-12 (core) | overlay: [crash_bench.go] (benchmark helper; verifyIntegrity lives in milestone_test.go!)
```

### Canonical `unit.json` Example for a `byo-db` Overlay Milestone
```json
{
  "slug": "db-07-freelist-reuse",
  "track_id": "byo-db",
  "group": "byodb-phase-03",
  "order": 7,
  "title": "Free List: Thu hồi & Tái sử dụng trang 4KB trên đĩa",
  "priority": "core",
  "workspace_group": "byo-db",
  "previous_unit": "db-06-kv-mmap-meta",
  "touched_files": ["freelist.go", "kv.go"],
  "race": false,
  "signals": ["linked list 4KB trên đĩa", "SetMaxSeq ngăn ghi đè trang thuộc root cũ"],
  "statement_md": "...",
  "hints": [
    { "level": 1, "title": "Tín hiệu thiết kế", "body_md": "..." },
    { "level": 2, "title": "Vấn đề của file append-only", "body_md": "..." },
    { "level": 3, "title": "Bất biến SetMaxSeq & cấu trúc LNode", "body_md": "..." },
    { "level": 4, "title": "Khung cài đặt từng bước", "body_md": "..." }
  ],
  "explanation_md": "..."
}
```

---

### Task 1: 8 Phase Guides, Typed Visualizer Datasets & Isolated Track Overlay Validator (`content/tracks/byo-db/validate_test.go`)

**Files:**
- Create/Update: `content/tracks/byo-db/groups/byodb-phase-01.json` through `byodb-phase-08.json`
- Create: `content/tracks/byo-db/validate_test.go` (`package byodb_test`)

**Interfaces:**
- Consumes: frozen `needcode/content/manifest`, `needcode/content/trace` (`DecodeEngineState`).
- Produces:
  - `TestByoDBGroupsAndManifests`: validates all 8 phase groups (including `btree_page_layout` in Phase 2 and `mvcc_timeline` in Phase 6 via `trace.DecodeEngineState` with `DisallowUnknownFields()`), all milestone `unit.json` schemas, zero emojis, zero `"..."`/`"TODO"` prose placeholders, Vietnamese diacritics, and `//go:build ignore` presence on every `.go` file inside `units/*`.
  - `TestByoDBOverlaySnapshotsPass` (Review Focus #1): for each milestone `db-01..db-15` present, folds `snapshot(k) = snapshot(k-1) + overlay(k)` into a temp Go package, copies stripped `milestone_test.go`, runs `go test` (`-race` when `unit.Race == true`) asserting `TestSample` AND `TestAll` pass with `cases > 0`!
  - `TestByoDBStartersCompileAndFail` (Review Focus #1): folds `snapshot(k-1) + starter(k)` + stripped `milestone_test.go`, asserting compilation succeeds and `TestAll` FAILS!
  - `TestByoDBCountTarget` (guarded by `NEEDCODE_VERIFY_BYODB_COMPLETE=1` until Task 8): asserts exact `8` phases and `15` milestones (`13` core + `2` optional).

- [ ] **Step 1: Author all 8 Phase guides (`byodb-phase-01..08.json`) with verified typed JSON for `btree_page_layout` (Phase 2) and `mvcc_timeline` (Phase 6)**
- [ ] **Step 2: Implement `content/tracks/byo-db/validate_test.go` and verify against Plan 1 smoke milestone `db-01-atomic-file`**

Run: `go -C content vet ./... && go -C content test -v ./tracks/byo-db`
Expected: PASS.

- [ ] **Step 3: Commit**

```zsh
git add content/tracks/byo-db/groups content/tracks/byo-db/validate_test.go
git commit -m "feat(byodb): add 8 Phase guides, typed B+Tree/MVCC visualizers, and isolated overlay validator"
```

---

### Task 2: Phase 1 — Storage Fundamentals & Indexing Tradeoffs (`db-01`, `db-02`)

**Files:**
- Enhance: `content/tracks/byo-db/units/db-01-atomic-file/{unit.json,starter/storage.go,solution/storage.go,milestone_test.go}`
- Create: `content/tracks/byo-db/units/db-02-index-tradeoffs/{unit.json,starter/index_lab.go,solution/index_lab.go,milestone_test.go}`

- [ ] **Step 1: Enhance `db-01` & author `db-02` matching Ch 00–02**

- `db-01`: `SaveData2(path string, data []byte) error` (creates temp file in same dir, writes, `Sync()`, `Close()`, atomic `os.Rename`, `Sync()` parent dir) + `AppendLogRecord` / `RecoverLogRecords` (handles torn/truncated tail). In `milestone_test.go`, distinguish true atomic rename from plain `os.WriteFile` by checking: (a) a concurrent reader goroutine never sees half-written/empty content during 50 rapid overwrites, (b) original file inode changes on update (proving rename rather than in-place truncate!), and (c) torn-tail append-log recovery!
- `db-02`: `SortedArrayIndex` (`Build`, `Get`, `RangeScan`) + workload comparison lab explaining why COW B+Tree fits general OLTP better than Hashtable or LSM-Tree.

- [ ] **Step 2: Verify via `go -C content test -v ./tracks/byo-db` and commit**

```zsh
git add content/tracks/byo-db/units/db-01-atomic-file content/tracks/byo-db/units/db-02-index-tradeoffs
git commit -m "feat(byodb): add Phase 1 milestones (atomic rename/log recovery and indexing tradeoffs)"
```

---

### Task 3: Phase 2 — Copy-on-Write B+Tree Core (`db-03`, `db-04`, `db-05` — Exact Ch 03–05 Book APIs)

**Files:**
- Create `content/tracks/byo-db/units/db-03-bnode-format/{unit.json,starter/bnode.go,solution/bnode.go,milestone_test.go}`
- Create `content/tracks/byo-db/units/db-04-btree-insert-split/{unit.json,starter/btree.go,solution/btree.go,milestone_test.go}`
- Create `content/tracks/byo-db/units/db-05-btree-delete-merge/{unit.json,starter/btree.go,solution/btree.go,milestone_test.go}`

**Interfaces (Exact Book Ch 04–05):**
- `db-03`: `BNode []byte`, `HEADER = 4`, `BTREE_PAGE_SIZE = 4096`, `BTREE_MAX_KEY_SIZE = 1000`, `BTREE_MAX_VAL_SIZE = 3000`, `BNODE_NODE = 1`, `BNODE_LEAF = 2`, `btype`, `nkeys`, `setHeader`, `getPtr`/`setPtr`, `getOffset`/`setOffset`, `kvPos`, `getKey`/`getVal`, `nbytes`, `nodeAppendKV`, `nodeAppendRange`.
- `db-04`: `BTree{root uint64, get func(uint64) []byte, new func([]byte) uint64, del func(uint64)}`, `nodeLookupLE`, `leafInsert`, `leafUpdate`, `nodeSplit2`, `nodeSplit3`, `treeInsert`, `Insert(key, val []byte)`, `Get(key []byte) ([]byte, bool)` *(NO premature `UpdateReq`/`InsertReq`!)*.
- `db-05` (overlay on `btree.go`): `leafDelete`, `shouldMerge`, `nodeMerge`, `nodeReplace2Kid`, `treeDelete`, `Delete(key []byte) bool`.

- [ ] **Step 1: Author `db-03`, `db-04`, `db-05` overlays, starters, Vietnamese guides, and invariant tests with live `trace.BNode` / `trace.BTree` emission**

- Every milestone test emits live `trace.BNode` / `trace.BTree` snapshots (on BOTH pass and fail!) so learners visually inspect their real 4KB `[]byte` layouts, splits (`nodeSplit2`/`nodeSplit3`), and merges!
- `db-05` runs a deterministic seeded 1,500-op mixed insert/update/delete wave against a Go `map[string]string` oracle + tree balance/sorted/page-refcount verifier.

- [ ] **Step 2: Run `go -C content vet ./... && go -C content test -v ./tracks/byo-db` and commit**

```zsh
git add content/tracks/byo-db/units/db-03-* content/tracks/byo-db/units/db-04-* content/tracks/byo-db/units/db-05-*
git commit -m "feat(byodb): add Phase 2 Copy-on-Write B+Tree overlays (db-03..db-05) with live BNode/BTree tracing"
```

---

### Task 4: Phase 3 — Persistent KV Store, `mmap`, Meta Page & Free List (`db-06`, `db-07` — Exact Ch 06–07 Book APIs)

**Files:**
- Create `content/tracks/byo-db/units/db-06-kv-mmap-meta/{unit.json,starter/kv.go,solution/kv.go,milestone_test.go}`
- Create `content/tracks/byo-db/units/db-07-freelist-reuse/{unit.json,starter/{freelist.go,kv.go},solution/{freelist.go,kv.go},milestone_test.go}`

**Interfaces (Exact Book Ch 06–07 + documented "Khác với sách" hooks):**
- `db-06` (`kv.go`):
  - `var mmapInitSize = 64 << 20` (matches book 64MB default; test overrides to `64 << 10`).
  - `const DB_SIG = "BuildYourOwnDB06"` (32-byte Meta Page 0: `sig(16) | root(8) | flushed(8)`).
  - `KV{Path string, file *os.File, tree BTree, mmap struct{total int; chunks [][]byte}, page struct{flushed uint64; temp [][]byte}, failed bool, writeAtFn func([]byte, int64) (int, error), fsyncFn func(*os.File) error}` *(single `file *os.File` — no duplicate `fd int`; `writeAtFn` defaults to `db.file.WriteAt`, `fsyncFn` defaults to `(*os.File).Sync`)*.
  - Uses stdlib `os.OpenFile` + `File.WriteAt` + `File.Sync` (file + parent dir) + `syscall.Mmap`/`Munmap` — documented transparently in `db-06`'s **"Khác với sách"** box (alongside `mmapInitSize`, `writeAtFn`, `fsyncFn`).
  - `Open()`, `Close()`, `Get(key)`, `Set(key, val)`, `Del(key)`, `updateOrRevert`.
- `db-07` (overlay `kv.go` + new `freelist.go`):
  - `const DB_SIG = "BuildYourOwnDB07"` (64-byte Meta Page 0 adding `headPage`, `headSeq`, `tailPage`, `tailSeq` — noted in `db-07`'s **"Khác với sách"** box alongside `onPageWrite`).
  - `LNode []byte`, `FREE_LIST_HEADER = 8`, `FREE_LIST_CAP = (BTREE_PAGE_SIZE - FREE_LIST_HEADER) / 8`.
  - `FreeList{get, new, set, headPage, headSeq, tailPage, tailSeq, maxSeq}` with `PopHead() uint64`, `PushTail(ptr uint64)`, `SetMaxSeq()`.
  - `KV.page` upgrades to `{flushed uint64; nappend uint64; updates map[uint64][]byte}` + `pageAlloc`/`pageWrite` + observable `onPageWrite func(ptr uint64)` hook for tests!

- [ ] **Step 1: Author `db-06` and `db-07` overlays, starters, guides, and tests pinning Review Focus #2**

Key tests:
- `db-06`:
  1. Sets `mmapInitSize = 64 << 10`, writes enough 2KB entries to trigger >= 3 chunk extensions, closes & reopens DB, verifies 100% key survival + emits live `trace.BTree` from mmap pages!
  2. **Injected `writeAtFn` + `fsyncFn` ordering test:** records every write offset (`offset > 0` -> `"writeData"`, `offset == 0` -> `"writeMeta"`) and `"fsync"` event during `Set` and asserts exact crash-safe sequence **`writeData -> fsync -> writeMeta -> fsync`**!
  3. Rejects corrupted `DB_SIG` file cleanly.
- `db-07`:
  1. Runs **6 rounds x 25 keys (~300 commits, finishes in `< 3s` on Docker volumes!)** of insert + delete, asserting file size stabilizes (proving real page recycling via FreeList!).
  2. Uses `onPageWrite` hook to verify that during a commit, NO **B+Tree page** reachable from the previous committed root is ever written in-place before meta-page update (explicitly excluding FreeList `LNode` pages, which Ch07 legitimately updates in-place!).

- [ ] **Step 2: Run `go -C content vet ./... && go -C content test -v ./tracks/byo-db` and commit**

```zsh
git add content/tracks/byo-db/units/db-06-* content/tracks/byo-db/units/db-07-*
git commit -m "feat(byodb): add Phase 3 persistent KV, mmap, fsync-order check, and FreeList overlays (db-06..db-07)"
```

---

### Task 5: Phase 4 — Tables, CRUD, Range Scan & Secondary Indexes (`db-08`, `db-09`, `db-10` — Exact Ch 08–10 Book APIs)

**Files:**
- Create `content/tracks/byo-db/units/db-08-tables-crud/{unit.json,starter/{btree.go,kv.go,table.go},solution/{btree.go,kv.go,table.go},milestone_test.go}`
- Create `content/tracks/byo-db/units/db-09-range-scan/{unit.json,starter/{iter.go,encode.go,scan.go},solution/{iter.go,encode.go,scan.go},milestone_test.go}`
- Create `content/tracks/byo-db/units/db-10-secondary-index/{unit.json,starter/{btree.go,kv.go,encode.go,table.go,scan.go},solution/{btree.go,kv.go,encode.go,table.go,scan.go},milestone_test.go}`

**Interfaces (Exact Book Ch 08–10):**
- `db-08`: introduces `MODE_UPSERT`, `MODE_UPDATE_ONLY`, `MODE_INSERT_ONLY`, `UpdateReq{tree, Added, Key, Val, Mode}` in `btree.go`/`kv.go`; `TYPE_BYTES`, `TYPE_INT64`, `Value`, `Record` (`AddStr`, `AddInt64`, `Get`), `TableDef{Name, Types, Cols, PKeys, Prefix}`, `TDEF_META`, `TDEF_TABLE`, `DB{Path, kv}` (`Open`, `Close`, `TableNew`, `Get`, `Insert`, `Update`, `Upsert`, `Delete`).
- `db-09`: introduces `BIter{tree, path, pos}` (`SeekLE`, `CMP_GE/GT/LT/LE`, `Seek`, `Next`, `Prev`, `Deref`, `Valid`), order-preserving `encode.go` (`int64` XOR `1<<63` big-endian; string escape `\x00 -> \x01\x01`, `\x01 -> \x01\x02`, terminated `\x00`), `Scanner{Cmp1, Cmp2, Key1, Key2}` (`Valid`, `Next`, `Deref`), `DB.Scan`.
- `db-10`: updates `TableDef` to `Indexes [][]string` (`Indexes[0]` = primary key) + `Prefixes []uint32`; updates `UpdateReq` adding `Updated bool`, `Old []byte`; adds `encodeKeyPartial` (`0xff` `+infinity` for `CMP_GT`/`CMP_LE`); updates `dbUpdate`/`dbScan` for secondary index selection & atomic maintenance.

- [ ] **Step 1: Author `db-08`, `db-09`, `db-10` overlays, starters, guides, and tests pinning Review Focus #3**

Pin explicit test cases in `db-09` for `[math.MinInt64, -100, -1, 0, 1, 100, math.MaxInt64]` and `["a", "a\x00", "a\x00b", "a\x01", "b"]`, and in `db-10` asserting zero orphan secondary index keys after updating indexed columns and deleting rows.

- [ ] **Step 2: Run `go -C content vet ./... && go -C content test -v ./tracks/byo-db` and commit**

```zsh
git add content/tracks/byo-db/units/db-08-* content/tracks/byo-db/units/db-09-* content/tracks/byo-db/units/db-10-*
git commit -m "feat(byodb): add Phase 4 tables, order-preserving range scan, and secondary indexes (db-08..db-10)"
```

---

### Task 6: Phase 5 & Phase 6 — Atomic Transactions (`db-11`) & MVCC Snapshot Isolation + OCC (`db-12`, `race: true`)

**Files:**
- Create `content/tracks/byo-db/units/db-11-atomic-tx/{unit.json,starter/{btree.go,kv.go,table.go,scan.go,tx.go},solution/{btree.go,kv.go,table.go,scan.go,tx.go},milestone_test.go}`
- Create `content/tracks/byo-db/units/db-12-mvcc-occ/{unit.json,starter/{freelist.go,kv.go,tx.go},solution/{freelist.go,kv.go,tx.go},milestone_test.go}`

**Interfaces (Exact Book Ch 11–12 — ZERO invented `KVReader`/`BeginRead`/`SetMaxVer`!):**
- `db-11`: adds `DeleteReq`, `KVTX{db *KV, meta []byte}` (`Begin`, `Commit`, `Abort`, `Get`, `Seek`, `Update`, `Del`), `DBTX{kv KVTX, db *DB}` (`Begin`, `Commit`, `Abort`, `TableNew`, `Get`, `Set`, `Delete`, `Scan`).
- `db-12` (`"race": true`):
  - `freelist.go`: **16-byte items `{ptr uint64, ver uint64}`**, `FREE_LIST_CAP = (BTREE_PAGE_SIZE - FREE_LIST_HEADER) / 16`, `FreeList` fields `maxSeq`, `maxVer`, `curVer`!
  - `kv.go`: `KV` adds `version uint64` (persisted in meta page), `ongoing []uint64`, `history []CommittedTX`, `mutex sync.Mutex`, `CommittedTX{version uint64, writes []KeyRange}`, `var ErrTxConflict = errors.New("transaction conflict")`.
  - `tx.go`: `KVTX` adds `snapshot BTree`, `pending BTree` (1-byte delete flag), `version uint64`, `reads []KeyRange`, **`CombinedIter{top *BIter, bot *BIter}`** (so reads/scans inside a tx see its own uncommitted writes over the snapshot!), and `detectConflicts(kv, tx)`.

- [ ] **Step 1: Author `db-11` and `db-12` overlays, starters, guides, and `-race` + value-assertion tests pinning Review Focus #4**

`db-12` tests (executed with `go test -race`!):
1. **Read-Your-Own-Writes (`CombinedIter`):** Inside an uncommitted `KVTX`, insert/update/delete keys and verify `tx.Get` AND `tx.Seek` range scan observe the pending writes merged cleanly over `snapshot`!
2. **Snapshot Isolation + 16-byte FreeList Deferral:** Tx R1 starts at `v1`; concurrent writer commits 80 updates/deletes (`v2..v20`); assert R1 still reads exact `v1` values (value check catches premature `mmap` reuse that `-race` cannot see!); after R1 ends, verify FreeList reclaims deferred pages!
3. **OCC Conflict Detection:** Concurrent W1 & W2 read overlapping `KeyRange` -> first commit wins, second returns `errors.Is(err, ErrTxConflict)`; disjoint writers both commit!
4. **Concurrent Multi-Goroutine Stress under `-race`:** 6 reader goroutines + 4 writer goroutines performing transactional balance transfers with retry on `ErrTxConflict` -> asserts zero data races and exact total balance conservation!

- [ ] **Step 2: Run `go -C content vet ./... && go -C content test -v ./tracks/byo-db` (executes `-race` on `db-12`) and commit**

```zsh
git add content/tracks/byo-db/units/db-11-* content/tracks/byo-db/units/db-12-*
git commit -m "feat(byodb): add Phase 5 atomic TX and Phase 6 Ch12 16-byte FreeList, CombinedIter, and OCC (-race)"
```

---

### Task 7: Phase 7 — Simple SQL Parser & Interpreter *(Optional Priority)* (`db-13`, `db-14`)

**Files:**
- Create `content/tracks/byo-db/units/db-13-sql-parser/{unit.json,starter/ql_parser.go,solution/ql_parser.go,milestone_test.go}` (`priority: "optional"`, `previous_unit: "db-12-mvcc-occ"`)
- Create `content/tracks/byo-db/units/db-14-sql-interpreter/{unit.json,starter/ql_eval.go,solution/ql_eval.go,milestone_test.go}` (`priority: "optional"`, `previous_unit: "db-13-sql-parser"`)

**Interfaces (Exact Book Ch 13–14 + documented "Khác với sách" convenience wrappers):**
- `db-13`: book's `Parser`, `pStmt`, `pSelect`, `pScan`, `QLNode{Type, I64, Str, Kids}`, `QLScan{Table, Key1, Key2, Filter, Offset, Limit}`, `QLSelect`, `QLUpdate`, `QLDelete` (+ `QLCreateTable`, `QLInsert`, and thin entry wrapper `ParseSQL(input string) (any, error)` calling `pStmt(&Parser{...})` — documented in `db-13`'s **"Khác với sách"** box).
- `db-14`: book's exact **`QLEvalContex{env Record, out Value, err error}`**, `qlEval`, `qlScanInit`, `RecordIter`, `qlSelectIter`, `qlScanIter` (+ thin entry wrapper `(db *DB) ExecSQL(tx *DBTX, query string) ([]Record, error)` documented in `db-14`'s **"Khác với sách"** box).

- [ ] **Step 1: Author `db-13` and `db-14` overlays, starters, guides, and SQL AST/E2E execution tests**
- [ ] **Step 2: Run `go -C content vet ./... && go -C content test -v ./tracks/byo-db` and commit**

```zsh
git add content/tracks/byo-db/units/db-13-* content/tracks/byo-db/units/db-14-*
git commit -m "feat(byodb): add Phase 7 optional SQL parser and query interpreter (db-13..db-14)"
```

---

### Task 8: Phase 8 — Process Crash Consistency (`SIGKILL` / `kill -9`), Benchmark & Design Doc (`db-15`, Core Priority, `timeout_s: 60`)

**Files:**
- Create `content/tracks/byo-db/units/db-15-crash-kill9-bench/{unit.json,starter/crash_bench.go,solution/crash_bench.go,milestone_test.go}` (`priority: "core"`, **`previous_unit: "db-12-mvcc-occ"`**, **`timeout_s: 60`**!)
- Modify: `content/tracks/byo-db/validate_test.go` (enable `TestByoDBCountTarget` unconditionally: `8` phases, `15` milestones)

**Interfaces:**
- `crash_bench.go` (user implements benchmark harness): `type BenchStats struct { Ops int; Elapsed time.Duration; OpsPerSec float64; P50, P95 time.Duration }`, `RunKVBenchmark(dbPath string, writes, reads int) (setStats, getStats BenchStats, err error)`.
- `milestone_test.go` (**owns independent `verifyDBIntegrity(kv *KV) error`** — user CANNOT fake `Valid: true`!):
  - `TestCrashWorkerHelper` (triggered via `NEEDCODE_CRASH_WORKER=1`): commits atomic 2-key pairs `("k:<seq>", "mirror:<seq>")` via `KVTX` and prints `"ACK:<seq>\n"` only after `Commit()` returns `nil`.
  - `TestSample` (fast 3-cycle `SIGKILL` smoke + integrity check + small benchmark `50` writes / `200` reads).
  - `TestAll`:
    1. **20-cycle `SIGKILL` (`kill -9`) process-crash consistency test (`<= 1.5s/cycle`, total `<= 30s`):** spawns worker subprocess, sends real `child.Process.Kill()` after 3–6 acked commits (or 1.5s cap), reopens DB after every kill, runs **independent `verifyDBIntegrity(kv)`** (walks B+Tree + 16-byte FreeList verifying sorted order, balance, valid page bounds, zero duplicate page references), asserts every `ACK`ed `seq` has BOTH keys and any unacked `seq` is all-or-nothing! Guide explicitly explains: *test này xác minh tính nhất quán nguyên tử khi tiến trình chết đột ngột (`SIGKILL`); thứ tự `fsync` chống mất điện đã được kiểm bằng hook `writeAtFn` + `fsyncFn` ở `db-06`*.
    2. **Fixed-scale throughput benchmark (`n = 500` writes / `5,000` reads, finishes `< 8s` on Docker volumes):** asserts `setStats.Ops == 500`, `getStats.Ops == 5000`, `OpsPerSec > 0`, and emits P50/P95 metrics cleanly in `testkit` output.
  - Guide includes structured Vietnamese **Architecture Design Doc Checklist** for the learner's final checkpoint note.

- [ ] **Step 1: Author `db-15` overlay, starter, guide, and independent `milestone_test.go`**
- [ ] **Step 2: Lock unconditional `TestByoDBCountTarget` and run complete full-repo `make check`**

Run: `make check`
Expected: PASS (exit 0) across Go root, `content/` (`ds`, `testkit`, `trace`, `manifest`, all 15 `byo-db` overlay snapshots + starters + `-race` on `db-12` + 20-cycle `SIGKILL` on `db-15`, and all 87 DSA units once Plan 2 completes), Vitest, TypeScript, Vite bundle, and `bin/needcode`!

- [ ] **Step 3: Commit**

```zsh
git add content/tracks/byo-db/units/db-15-* content/tracks/byo-db/validate_test.go
git commit -m "feat(byodb): add Phase 8 SIGKILL crash-consistency harness, independent verifier, benchmark, and lock count gate"
```
