# NeedCode — Bản thiết kế Phòng tập Go cá nhân (DSA & Build Your Own Database — Private Linux Docker)

- **Ngày:** 2026-12-01 (Bản v4.1 — Khôi phục trọn vẹn Phụ lục Content & UX Contract, hoàn tất toàn bộ điểm rà soát lần 2)
- **Trạng thái:** Chờ phê duyệt cuối trước khi thực thi (Pending Final Sign-off)
- **Người dùng mục tiêu:** 1 người dùng duy nhất (`DAU = 1`), triển khai private trên **Docker Linux** (`golang:1.27-bookworm` + `gcc` cho `-race` + `gopls@v0.24.0` + `TZ=Asia/Ho_Chi_Minh` + `init: true`, volume `/data` bền vững; chạy trực tiếp tương đương trên máy dev).

---

## 1. Mục đích, Bối cảnh và Nguyên tắc cốt lõi

### Vấn đề cần giải quyết
Người dùng xây dựng một "phòng tập Go" cá nhân miễn phí, chất lượng cao để vừa ôn luyện DSA phỏng vấn vừa tự xây dựng hệ thống thật bằng Golang (bắt đầu từ cuốn *Tự xây dựng cơ sở dữ liệu từ đầu bằng Go*), đồng thời khắc phục 2 rào cản lớn:
1. **Dễ bị stress và hoảng khi bí bài:** Không đồng hồ đếm ngược đỏ, không streak phạt tâm lý, không báo quá hạn hàng chục bài; thay bằng lộ trình có thứ tự rõ ràng, gợi ý mở dần 4 tầng và cổng nạp Baseline có sao lưu cho các mốc hệ thống.
2. **Từ chối học vẹt ("LeetCode monkey"):** Ép nắm *dấu hiệu nhận diện Pattern*, *nút thắt Brute Force*, *bất biến (Invariant)*, kiểm tra hiệu năng bằng test thực, chốt tư duy 30 giây + Spaced Repetition (SRS), và **trực quan hóa trực tiếp dữ liệu từ chính code người dùng viết** (Tree, Linked List, Graph, trang 4KB `BNode []byte` và cây B+Tree sống).

### Mục tiêu (Goals)
- **Siêu nhẹ, 100% offline, 0 đồng:** Một binary Go 1.27 nhúng giao diện SPA (`-tags embedweb`) và nested Go module `content/` (0 dependency ngoài), SQLite thuần Go, font chữ nhúng cục bộ (`@fontsource`), ép `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOWORK=off`, pre-warm `GOCACHE=/opt/needcode/gocache` trong Docker image (ngoài volume `/data`).
- **An toàn trên Localhost & Private Docker Linux:** Chặn triệt để browser RCE (`no-cors` CSRF, DNS rebinding, cross-origin WebSocket) và **bắt buộc `ACCESS_TOKEN` bất cứ khi nào `BIND_ADDR` không phải loopback hoặc `ALLOWED_HOSTS` có host không phải loopback**.
- **Trải nghiệm gõ code Go đẳng cấp:** CodeMirror 6 + `@codemirror/lsp-client` nối 1:1 tới `gopls@v0.24.0` local (1 tiến trình/WS session; bật/tắt **Practice / Interview Mode** kín kẽ, Vim mode, `gofmt`, đa file tự hiện tab khi `>1` file).
- **Bố cục đa Track thống nhất:** Toàn bộ nội dung nằm dưới một cấu trúc duy nhất `content/tracks/<id>/{groups,units}` (v1 gồm track `dsa` với nhóm `go-toolkit` + 14 Pattern / 81 bài, và track `byo-db` với 8 Giai đoạn / 15 Mốc bám sát sách theo mô hình **overlay**; sau này thêm track `concurrency` chỉ cần thêm 1 thư mục `content/tracks/concurrency/`).
- **100% Tiếng Việt tự nhiên & UI Editorial Minimal (WCAG AA `>= 4.5:1`):** Tuyệt đối không emoji, không gradient AI slop, Dark/Light mode đầy đủ.

### Phạm vi không làm ở v1 (Non-Goals)
- Đa người dùng, đồng bộ đám mây, bảng xếp hạng, gamification/streak.
- Ngôn ngữ lập trình khác ngoài Golang; AI Chatbot/LLM Tutor; đồng bộ hai chiều với IDE ngoài.
- Track Concurrency Labs (để v2 — kiến trúc v1 giữ 4 hợp đồng tối giản để cắm thẳng vào sau).

---

## 2. Kiến trúc tổng thể & Bố cục đa Track thống nhất

### 2.1. Hướng kiến trúc đã chọn
- **Single Go 1.27 Binary + Embedded Vite/React/TS SPA + SQLite + Nested Go Module `content/` (0 external deps)** chạy trong **Docker Linux (`golang:1.27-bookworm`)** với volume `/data`.
- Loại bỏ Templ/HTMX (kém mượt cho editor/visualizer nhiều trạng thái) và Wails/Tauri (thừa phức tạp khi người dùng triển khai private Docker Linux).

### 2.2. Một cấu trúc nội dung duy nhất cho mọi Track (`content/`)
`content/` là nested Go module độc lập (`module needcode/content`, `go 1.27`, 0 dependency ngoài). Root `go.mod` dùng `require needcode/content v0.0.0` + `replace needcode/content => ./content`. Mỗi track có package validator riêng trong thư mục của nó để Plan 2 và Plan 3 chạy song song không đụng tên helper.

```text
content/
  go.mod                                  # module needcode/content; go 1.27 (0 external deps)
  embed.go                                # //go:embed go.mod tracks.json manifest ds testkit trace tracks
  tracks.json                             # Đăng ký tracks: "dsa" (timeout_s: 5, srs: true), "byo-db" (timeout_s: 20, srs: false)
  manifest/schema.go                      # Bộ struct duy nhất cho Track, Group, Unit (chốt xong ở Plan 1 Task 1)
  ds/                                     # ListNode, TreeNode, GraphNode, BuildCyclicList, GraphsEqualDeep
  testkit/                                # RunCase, RunPerfCase (có goroutine deadline budget*5 -> os.Exit(1)), EqualUnordered, EqualUnorderedNested, debug.SetMaxStack(64MB)
  trace/                                  # schema.go (10 engine contracts) + file ghi 20 frame đầu append + 180 slot đuôi WriteAt vòng (64KB/frame, case_id) + BNode []byte decoder
  tracks/
    dsa/
      validate_test.go                    # Validator riêng của Track DSA (package dsa_test)
      groups/                             # go-toolkit.json (order: 0, srs: false, hints: false) + 14 pattern JSON (order: 1..14)
      units/<slug>/                       # 6 bài Go Toolkit + 81 bài DSA
        unit.json                         # Manifest chuẩn dùng chung
        starter.go                        # //go:build ignore
        solution.go                       # Lời giải chuẩn (compile trực tiếp khi chạy go -C content test)
        brute.go                          # //go:build ignore (ở 42 bài có perf — kiểm bằng NEEDCODE_CALIBRATE=1)
        unit_test.go                      # Shared checker + TestSample + TestAll (gọi runPerf(t) ở cuối) + TestCustom
        perf_test.go                      # //go:build !race — định nghĩa runPerf(t)
        perf_race_test.go                 # //go:build race — định nghĩa runPerf(t) rỗng
    byo-db/
      validate_test.go                    # Validator riêng của Track byo-db (package byodb_test)
      groups/byodb-phase-01..08.json      # 8 Giai đoạn + BTreePageVisualizer & MVCCSnapshotVisualizer JSON
      units/db-01..db-15/
        unit.json                         # previous_unit, touched_files, priority (core|optional), race (db-12), timeout_s (db-15: 60)
        starter/                          # Các file mới hoặc sửa ở mốc này (//go:build ignore)
        solution/                         # Overlay của mốc này (//go:build ignore); snapshot(k) = snapshot(k-1) + overlay(k)
        milestone_test.go                 # //go:build ignore — TestSample & TestAll dùng testkit.RunCase + trace.BNode/BTree
```

**Phân giải `content/` khi khởi động:**
1. `CONTENT_DIR` tường minh -> dùng trực tiếp.
2. Có `./content/go.mod` ở cwd -> dùng trực tiếp `./content`.
3. Binary chạy độc lập ngoài repo -> giải nén lười một lần kèm hash từ `content.FS` ra `<DATA_DIR>/content/<hash>/`.

---

## 3. Track 1 — DSA Golang (Go Toolkit + 14 Pattern / 81 Bài)

### 3.1. Nhóm `go-toolkit` (Stage 0 — Gộp thành nhóm bài thường của Track `dsa`)
Không xây bảng/API/page riêng song song. `go-toolkit` là nhóm `order: 0` trong track `dsa` với `srs_enabled: false`, `hints_enabled: false`, gồm 6 bài (`go-slices-and-capacity`, `go-maps-and-sets`, `go-strings-runes-bytes`, `go-sorting-and-slices-pkg`, `go-stack-queue-deque`, `go-container-heap`), có link tắt `Go Toolkit` trên thanh điều hướng (`/groups/go-toolkit`) và nút `"Bỏ qua sang Chặng 1"` (`skip_toolkit`) trên Trang chủ.

### 3.2. Cây lộ trình 14 Pattern (81 bài) & Checker
- **Tag 3 lớp:** `frequency` (`must-know | high | medium`), `lists` (`foundation`, `blind-75`, `grind-75`, `neetcode-150` — mọi bài `blind-75` bắt buộc kèm `neetcode-150`), `group` (Pattern) + `signals`. Danh sách tag đầy đủ của từng bài nằm tại **Phụ lục A.2**.
- **DAG chỉ gợi ý thứ tự (không khóa cứng):** 14 Pattern theo thứ tự topo `1 -> 14`, **không có cạnh `Heap -> Intervals`**. Bảng cạnh `depends_on` chính xác nằm tại **Phụ lục A.1**.
- **Quy tắc chọn "Bài tiếp theo":** Duyệt tất định `go-toolkit` (trừ khi bật `skip_toolkit`) -> Pattern `1..14` -> thứ tự bài trong Pattern, bỏ qua cả `solved`, `needs_review` lẫn các unit `priority: optional`.
- **Checker chuẩn:** `unordered` (chỉ sort mảng ngoài) cho `two-sum`, `top-k-frequent-elements`, `k-closest-points-to-origin`, `permutations`, `generate-parentheses`, `pacific-atlantic-water-flow`, `word-search-ii`; `unordered_nested` (sort mảng con và mảng ngoài) chỉ cho tập hợp của tập hợp (`group-anagrams`, `three-sum`, `subsets`, `combination-sum`); `custom` cho `clone-graph` (`ds.GraphsEqualDeep`).
- **Phân loại Perf:** 42 bài có `perf_test.go` + `brute.go` (hiệu chỉnh máy: optimal `<= 15ms`, brute `>= 1000ms` bị cắt bởi deadline nội bộ `budget * 5 = 1000ms` trong `RunPerfCase`); 39 bài `no_perf` (gồm cả `kth-smallest-element-in-bst` và `subtree-of-another-tree`).

---

## 4. Track 2 — Tự xây dựng Cơ sở dữ liệu từ đầu bằng Go (`byo-db`, Mô hình Overlay bám sát sách)

Chuyển thể 1:1 từ `docs/references/Build-Your-Own-Database-From-Scratch-in-Go.vi.epub` (chương 00–14) theo 8 Giai đoạn / 15 Mốc:

### 4.1. Mô hình Overlay & Workspace dùng file trên đĩa làm chuẩn
- **Mô hình Overlay:** `snapshot(k) = snapshot(k-1) + overlay(k)`. Mỗi mốc `db-03..db-15` lưu trong `solution/` chỉ các file tạo mới hoặc sửa ở chương đó.
- **Một nguồn sự thật duy nhất (Disk-as-Truth):** Với các mốc dùng chung `workspace_group: "byo-db"`, thư mục `<DATA_DIR>/workspaces/byo-db/` là nguồn sự thật duy nhất (không dùng bảng `code_drafts` theo slug).
- **Quy tắc seed, tab đối chiếu & Baseline an toàn:**
  - Khi mở mốc `k`, chỉ seed starter cho file thuộc `touched_files` **chưa tồn tại** trên đĩa; nếu thiếu file nền từ mốc trước, API trả về `missing_prerequisites` để UI gợi ý Baseline.
  - Với file thuộc `touched_files` **đã tồn tại** trên đĩa (ví dụ `kv.go` khi sang `db-07`), editor hiển thị thêm một tab chỉ đọc **"Khung chương này"** chứa bản starter để người học đối chiếu trực tiếp những struct/hàm cần nâng cấp, đồng thời guide liệt kê rõ các field/hook mới và nhắc rằng lỗi compile lúc mới chuyển mốc là bình thường.
  - Trước khi Baseline (`POST /api/units/{slug}/baseline`) ghi đè, backend **bắt buộc sao lưu toàn bộ workspace hiện tại sang `<DATA_DIR>/backups/byo-db-<YYYYMMDD-HHMMSS>/`**.
- **Luật "Khác với sách" tường minh trên từng mốc:** Bất kỳ tên hàm, chữ ký hay test hook nào khác với bản in gốc của sách (ví dụ dùng `os.OpenFile` + `File.WriteAt` + `File.Sync` thay `unix.Pwritev`/`Openat`, `DB_SIG` phân biệt theo chương, `fsyncFn`/`writeAtFn`/`mmapInitSize`/`onPageWrite`, wrapper `ParseSQL`/`ExecSQL` gọi `Parser`/`pStmt`, lỗi `ErrTxConflict` bọc `detectConflicts() bool`) **phải được giải thích rõ trong khối "Khác với sách" ngay trong `statement_md` của mốc đó**.

### 4.2. Lộ trình 8 Giai đoạn / 15 Mốc

| GĐ | Mốc (`slug`) | Chương | Trọng tâm theo sách & Kiểm thử | Ưu tiên |
|---|---|---|---|---|
| 1 | `db-01-atomic-file` | Ch 00–01 | `SaveData2` (temp -> `Sync` -> `Rename` -> `Sync` dir), Append-only log phục hồi đuôi cắt cụt (isolated) | `core` |
| 1 | `db-02-index-tradeoffs` | Ch 02 | So sánh Hashtable / Sorted Array / B+Tree / LSM-Tree; lab tìm kiếm & range scan mảng sắp xếp (isolated) | `core` |
| 2 | `db-03-bnode-format` | Ch 03–04a | `BNode []byte` 4KB: `HEADER=4`, `BTREE_PAGE_SIZE=4096`, `btype`, `nkeys`, `getPtr/setPtr`, `getOffset/setOffset`, `kvPos`, `getKey/getVal`, `nbytes`, `nodeAppendKV`, `nodeAppendRange` + `BTreePageVisualizer` sống | `core` |
| 2 | `db-04-btree-insert-split` | Ch 04b | `BTree{root, get, new, del}`, `nodeLookupLE`, `leafInsert`, `leafUpdate`, `nodeSplit2`, `nodeSplit3`, `treeInsert`, `Insert(key, val []byte)`, `Get(key []byte)` | `core` |
| 2 | `db-05-btree-delete-merge` | Ch 05 | `leafDelete`, `shouldMerge`, `nodeMerge`, `nodeReplace2Kid`, `treeDelete`, `Delete(key []byte) bool` + property test vs `map` oracle | `core` |
| 3 | `db-06-kv-mmap-meta` | Ch 06 | `KV` (`file *os.File` duy nhất, `mmap{total, chunks}`, `var mmapInitSize = 64 << 20`, `page{flushed, temp}`, `DB_SIG = "BuildYourOwnDB06"` 32B, `Open/Close/Get/Set/Del/updateOrRevert`) + hook `writeAtFn` & `fsyncFn` kiểm đúng thứ tự `writeData -> fsync -> writeMeta -> fsync` | `core` |
| 3 | `db-07-freelist-reuse` | Ch 07 | Overlay `kv.go` (`page.nappend`, `page.updates`, `pageAlloc`, `pageWrite`, 64B meta, `free FreeList`) + `freelist.go` (`LNode`, `FREE_LIST_CAP=(4096-8)/8`, `PopHead`, `PushTail`, `SetMaxSeq`) + test ~300 commit & hook `onPageWrite` kiểm không ghi đè trang thuộc root cũ (loại trừ node FreeList) | `core` |
| 4 | `db-08-tables-crud` | Ch 08 | `UpdateReq` (`MODE_UPSERT/UPDATE_ONLY/INSERT_ONLY`, `Added`); `table.go` (`TYPE_BYTES`, `TYPE_INT64`, `Value`, `Record`, `TableDef{Name, Types, Cols, PKeys, Prefix}`, `TDEF_META`, `TDEF_TABLE`, `DB` CRUD) | `core` |
| 4 | `db-09-range-scan` | Ch 09 | `BIter` (`SeekLE`, `Seek`, `CMP_GE/GT/LT/LE`, `Next`, `Prev`, `Deref`, `Valid`), `encode.go` bảo toàn thứ tự (`int64` XOR bit dấu, escape `\x00`/`\x01`), `Scanner`, `DB.Scan` | `core` |
| 4 | `db-10-secondary-index` | Ch 10 | Overlay `TableDef` (`Indexes [][]string` với `Indexes[0]` là PK, `Prefixes []uint32`), `UpdateReq` (`Updated`, `Old`), `encodeKeyPartial`, cập nhật `dbUpdate` & `dbScan` | `core` |
| 5 | `db-11-atomic-tx` | Ch 11 | `DeleteReq`; `tx.go` (`KVTX{db, meta}`, `KV.Begin/Commit/Abort`, `DBTX{kv, db}`, `DB.Begin/Commit/Abort`) | `core` |
| 6 | `db-12-mvcc-occ` | Ch 12 | Overlay `freelist.go` **item 16 byte `{ptr, version}`** (`FREE_LIST_CAP=(4096-8)/16`, `maxVer`, `curVer`); overlay `KV` (`version`, `ongoing []uint64`, `history []CommittedTX`, `mutex`); overlay `KVTX` (`snapshot`, `pending`, `CombinedIter`, `reads []KeyRange`), `detectConflicts`. Bật `race: true` + assert giá trị + `MVCCSnapshotVisualizer` | `core` |
| 7 | `db-13-sql-parser` | Ch 13 | Bộ phân tích Recursive Descent: `Parser`, `pStmt`, `QLNode`, `QLSelect`, `QLUpdate`, `QLDelete`, `QLScan` | `optional` |
| 7 | `db-14-sql-interpreter` | Ch 14 | `QLEvalContex`, `qlEval`, `qlScanInit`, `RecordIter`, `qlSelectIter`, `qlScanIter` | `optional` |
| 8 | `db-15-crash-kill9-bench` | Tổng hợp | `previous_unit: "db-12-mvcc-occ"`, `timeout_s: 60`; **Kiểm chứng tính nhất quán khi Process Crash (`SIGKILL` / `kill -9`)** 20 chu kỳ (`<= 1.5s/chu kỳ`), bộ `verifyDBIntegrity` nằm trong `milestone_test.go`, benchmark cố định `500` ghi / `5,000` đọc + khung Design Doc | `core` |

---

## 5. Vòng lặp học, SRS, Vòng đời hoàn thành & Trực quan hóa sống

### 5.1. Vòng đời hoàn thành & Công thức SRS chính xác
- **Track có SRS (`dsa`, trừ `go-toolkit`):**
  - Thang gợi ý 4 tầng (`POST /api/units/{slug}/hints`) lưu bền vững trong `active_attempts`. Mở lời giải Go chuẩn trước khi pass `TestAll` (`passed_in_attempt == 0`) đánh dấu `peeked_solution = 1` bền vững; mở sau khi pass không bị tính `peeked`.
  - **Tự động lên lịch ngay khi Submit pass (chống bỏ sót khi đóng bảng Chốt tư duy):** Ngay khi `POST /api/units/{slug}/submit` pass `TestAll`, backend tự đánh dấu `passed_in_attempt = 1` (và `interview_mode_clean = 1` nếu `interview_mode == true && max_hint_level == 0 && peeked_solution == 0`), **áp luôn lịch SRS mặc định theo `SuggestAutonomy(attempt)`** vào `problem_progress` để kể cả khi người dùng đóng bảng Chốt tư duy thì bài vẫn được lên lịch ôn!
  - Khi người dùng gửi `POST /api/units/{slug}/reflect`: server kiểm tra `passed_in_attempt == 1`, chỉ cho phép người dùng **giữ nguyên hoặc hạ mức tự chủ** (ví dụ `solo -> light_hint`, không bao giờ được nâng lên trên `SuggestAutonomy(attempt)` — ví dụ đã `peeked` thì không thể chọn `solo`), tính lại SRS từ trạng thái trước lần nộp, lưu ghi chú/Big-O, rồi reset `active_attempts`.
  - **Công thức SRS chi tiết (`ease_factor` khởi điểm `2.5`, biên `[1.3, 3.0]`, trần `180` ngày; `next_review_date` dạng ngày lịch địa phương `YYYY-MM-DD`, truy vấn đến hạn `next_review_date <> '' AND next_review_date <= todayLocal`):**
    - *Lần đầu hoặc ôn đúng/quá hạn (`next_review_date == ""` hoặc `todayLocal >= next_review_date`):*
      - `peeked`: `status = needs_review`, `repetitions = 0`, `interval_days = 1`, `ease = max(1.3, ease - 0.20)`.
      - `heavy_hint`: `status = needs_review`, `repetitions = 0`, `interval_days = max(1, min(3, round(prev_interval * 0.5)))` (lần đầu = `1`), `ease = max(1.3, ease - 0.15)`.
      - `light_hint`: `status = solved`; **`repetitions == 0` -> `interval = 1`; `repetitions == 1` -> `interval = 3`**; `repetitions >= 2` -> `min(180, max(prev_interval + 1, round(prev_interval * max(1.2, ease * 0.85))))`; `repetitions++`; `ease` giữ nguyên.
      - `solo`: `status = solved`; **`repetitions == 0` -> `interval = 2`; `repetitions == 1` -> `interval = 5`**; `repetitions >= 2` -> `min(180, max(prev_interval + 1, round(prev_interval * ease)))`; `ease = min(3.0, ease + 0.10)`; `repetitions++`.
    - *Làm lại sớm (`todayLocal < next_review_date`):* `solo`/`light_hint` giữ nguyên lịch ôn cũ (vẫn cập nhật ghi chú & `interview_ac`); `heavy_hint`/`peeked` rút ngắn về `needs_review`.
    - *Thoát `needs_review`:* chỉ chuyển sang `solved` khi pass `TestAll` ở mức `solo` hoặc `light_hint`. `Interview AC` gắn cờ `interview_ac = 1` và giữ chung nhịp `solo`.
- **Track / Nhóm không dùng SRS (`go-toolkit`, `byo-db`):**
  - Pass `TestAll` tự chuyển `status = 'solved'` + `last_solved_at = nowUTC`. UI mở thẻ **Checkpoint** để lưu ghi chú (`POST /reflect` lưu ghi chú và reset `active_attempts`).

### 5.2. Trực quan hóa Pattern & Trực quan hóa sống bền vững khi Crash (`content/trace`)
- **Schema dùng chung duy nhất (`content/trace/schema.go`):** 9 engine visualizer (`array_pointer`, `stack_queue`, `linked_list`, `tree`, `grid_graph`, `dp_table`, `interval_timeline`, `btree_page_layout`, `mvcc_timeline`) + `kv_vars` inspector; validator decode chặt bằng `DisallowUnknownFields()`, `web/src/visualizers/types.ts` phản chiếu 1:1.
- **Định dạng file trace cố định chịu Crash/SIGKILL (không giữ trong RAM):**
  - 20 frame đầu ghi append ngay xuống file khi phát sinh;
  - 180 slot đuôi ghi vòng trực tiếp xuống file bằng **`WriteAt(offset = headerRegion + (tailSeq % 180) * slotSize)`** (kích thước mỗi slot cố định **64KB**; frame vượt 64KB như `trace.BTree` quá lớn sẽ tự cắt bớt kèm cảnh báo, không làm hỏng file).
  - Mỗi frame bắt buộc mang trường **`case_id`** để UI ghép đúng vào từng test case. Nhờ ghi trực tiếp bằng `WriteAt`, kể cả khi tiến trình bị `SIGKILL` hoặc stack overflow (`fatal error`), toàn bộ 20 frame đầu và tối đa 180 frame cuối sát thời điểm chết vẫn còn nguyên vẹn!

---

## 6. Bảo mật Private Docker Linux, Editor `gopls` & Bộ chạy `go test`

### 6.1. Phòng thủ bảo mật Localhost & Private Docker Linux
1. **Một biến địa chỉ duy nhất `BIND_ADDR`** (mặc định `127.0.0.1:3333` cục bộ, `0.0.0.0:3333` trong Docker). `ALLOWED_HOSTS` mặc định suy từ cổng của `BIND_ADDR` (`localhost:<port>,127.0.0.1:<port>`).
2. **Bắt buộc `ACCESS_TOKEN` khi không phải loopback:** Server **từ chối khởi động** nếu `BIND_ADDR` không phải loopback (`!= 127.0.0.1`, `!= [::1]`, `!= localhost`) **HOẶC** `ALLOWED_HOSTS` chứa bất kỳ host nào không phải loopback mà `ACCESS_TOKEN` rỗng! (Trong Docker với `BIND_ADDR=0.0.0.0:3333`, luôn bắt buộc đặt `ACCESS_TOKEN`; người dùng chỉ cần nhập 1 lần mỗi trình duyệt trên `UnlockGate.tsx` để lấy cookie `HttpOnly; SameSite=Strict` so sánh bằng `subtle.ConstantTimeCompare` -> chặn tuyệt đối RCE từ LAN ngay cả khi map cổng ra ngoài!).
3. **Host check (`403`), CSRF/no-cors check (`Content-Type: application/json` -> `415`, so khớp `Origin` bỏ qua scheme tương thích Tailscale HTTPS + `Sec-Fetch-Site`), `coder/websocket` Origin check chặt, validate `slug`/`filename` chống path traversal.**
4. **Docker Linux (`Dockerfile` + `docker-compose.yml`):**
   - Stage 3 dùng cố định `FROM golang:1.27-bookworm` (có sẵn Go 1.27 + `gcc`/`libc6-dev` cho `-race` + `gopls@v0.24.0`), `ENV TZ=Asia/Ho_Chi_Minh`, `ENV GOCACHE=/opt/needcode/gocache` (nằm ngoài volume `/data` để mỗi lần rebuild image luôn có cache mới nhất!).
   - `docker-compose.yml`: **`init: true`**, non-root UID 1000, volume `/data`, `mem_limit: 1g`, `pids_limit: 256`, `ACCESS_TOKEN=${NEEDCODE_TOKEN:?...}`.

### 6.2. Editor CodeMirror 6 + 1 `gopls` / WebSocket Session
- Dùng **`@codemirror/lsp-client`** chính chủ, tự chọn `wss://` hay `ws://` theo `location.protocol`.
- **1 tiến trình `gopls@v0.24.0` cho mỗi kết nối `WS /api/lsp`**, kill ngay khi đóng WS.
- **Interview Mode kín kẽ:** Ngắt toàn bộ LSP + snippet của `@codemirror/lang-go`, khóa tab Gợi ý sau xác nhận, gửi `interview_mode: true` khi Submit.

### 6.3. Bộ chạy `go test` (`internal/runner`)
- **Hợp đồng test chung:** Mọi đơn vị có `TestSample` và `TestAll` (và `TestCustom` cho DSA), mọi assert qua `testkit.RunCase`. `Passed = (exitCode == 0) && (len(cases) > 0) && (failed == 0) && (tle == 0)`.
- **`go test -overlay`:** Không ghi/xóa file test trong workspace.
- **Tách bước biên dịch khỏi timeout chạy:** `go test -c -overlay <ov> -o <bin>` (15s) -> chạy `<bin>` dưới `unit.TimeoutS` (nếu > 0) hoặc `track.TimeoutS` (`5s` DSA / `20s` `byo-db`, `60s` cho `db-15`) với `Setpgid: true`, `SIGKILL(-pid)`, `WaitDelay: 2s`, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOWORK=off`.
- **`RunPerfCase` có deadline nội bộ trong process:** Chạy `fn` trong goroutine + `select` với `time.After(budget * 5)` (tức **1.0s** cho ngân sách `200ms`); hết giờ ghi `case_end{status:"tle"}`, `Sync()`, rồi `os.Exit(1)` -> bước hiệu chỉnh `NEEDCODE_CALIBRATE=1` với `brute.go` (kể cả đệ quy mũ) kết thúc trong đúng 1 giây, không bao giờ treo! Ngưỡng hiệu chỉnh: optimal `<= 15ms`, brute `>= 1000ms` (`>= 5x` ngân sách).
- **Custom test qua file:** `NEEDCODE_CUSTOM_INPUT_FILE` + `NEEDCODE_CUSTOM_EXPECTED_FILE`.

---

## 7. CSDL SQLite, API & Token màu WCAG AA

- **5 bảng SQLite (`<DATA_DIR>/needcode.db`, tự backup trước migration):** `problem_progress`, `active_attempts`, `code_drafts`, `submissions`, `user_preferences` (+ `schema_migrations`).
- **API thống nhất:** `/api/health`, `/api/auth/{status,unlock}`, `/api/tracks`, `/api/today`, `/api/roadmap`, `/api/groups/{slug}`, `/api/units`, `/api/units/{slug}`, `/api/units/{slug}/{hints,draft,baseline,format,run,submit,reflect}`, `/api/preferences`, `WS /api/lsp`.
- **Token màu WCAG AA (`>= 4.5:1`):**
  - Dark: Canvas `#0D0E11`, Surface `#14161B`, Elevated `#1B1E25`, Hairline `#252932`, SVG Stroke `#3A4050`, Text `#ECEEF2` / `#A0A8B8` / `#7E8698`, Accent `#38BDF8` (Text `#0B1117`), OK `#34D399`, Warn `#FBBF24`, Err/Coral `#F87171`.
  - Light: Canvas `#FAF9F7`, Surface `#FFFFFF`, Elevated `#F2F0EC`, Hairline `#DDDAD2`, SVG Stroke `#9CA3AF`, Text `#17181C` / `#525866` / `#666C7A`, Accent `#0F766E` (Text `#FFFFFF`), OK `#047857`, Warn `#9A3412`, Err/Coral `#B91C1C`.
- **Frontend nhúng sạch không bẩn git:** Dùng build tag `//go:build embedweb` cho `web/embed_prod.go` (nhúng `web/dist` khi `make build`/`Dockerfile`) và `//go:build !embedweb` cho `web/embed_dev.go` (trả placeholder trong RAM khi `go test ./...`), không commit file sinh ra trong `web/dist/`.

---

## Phụ lục A: Content & UX Contract (Bắt buộc cho các Agent triển khai)

### A.1. Bảng cạnh phụ thuộc DAG 14 Pattern DSA (`depends_on`)

| Order | Slug | Tên hiển thị | Stage | `depends_on` | Visualizer Engine |
|---|---|---|---|---|---|
| 0 | `go-toolkit` | Go DSA Toolkit (Nền tảng Go) | 0 | `[]` | *(không)* |
| 1 | `arrays-and-hashing` | Arrays & Hashing | 1 | `[]` | `array_pointer` |
| 2 | `two-pointers` | Two Pointers | 1 | `["arrays-and-hashing"]` | `array_pointer` |
| 3 | `sliding-window` | Sliding Window | 1 | `["two-pointers"]` | `array_pointer` |
| 4 | `stack-monotonic-stack` | Stack & Monotonic Stack | 1 | `["arrays-and-hashing"]` | `stack_queue` |
| 5 | `binary-search` | Binary Search | 1 | `["two-pointers"]` | `array_pointer` |
| 6 | `linked-list` | Linked List | 2 | `["two-pointers"]` | `linked_list` |
| 7 | `trees` | Trees — DFS & BFS | 2 | `["linked-list", "stack-monotonic-stack"]` | `tree` |
| 8 | `heap-priority-queue` | Heap / Priority Queue | 2 | `["trees"]` | `stack_queue` |
| 9 | `backtracking` | Backtracking | 2 | `["trees"]` | `tree` |
| 10 | `graphs` | Graphs — BFS, DFS, Topo, Union-Find | 2 | `["trees", "backtracking"]` | `grid_graph` |
| 11 | `tries` | Tries — Prefix Tree | 3 | `["trees"]` | `tree` |
| 12 | `intervals` | Intervals | 3 | `["arrays-and-hashing"]` | `interval_timeline` |
| 13 | `greedy` | Greedy | 3 | `["arrays-and-hashing", "intervals"]` | `array_pointer` |
| 14 | `dynamic-programming` | Dynamic Programming — 1D & 2D | 3 | `["backtracking"]` | `dp_table` |

### A.2. Danh sách Tag chuẩn cho trọn bộ 81 bài DSA (Khôi phục nguyên trạng từ v3.1 + đồng bộ `neetcode-150` cho mọi bài `blind-75`)

**Chặng 1 (29 bài):**
1. **Arrays & Hashing (7):**
   - `contains-duplicate`: `easy`, `must-know`, `["foundation", "blind-75", "neetcode-150"]`
   - `valid-anagram`: `easy`, `must-know`, `["foundation", "blind-75", "neetcode-150"]`
   - `two-sum`: `easy`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`, `compare: unordered`
   - `group-anagrams`: `medium`, `must-know`, `["blind-75", "neetcode-150"]`, `compare: unordered_nested`
   - `top-k-frequent-elements`: `medium`, `must-know`, `["blind-75", "neetcode-150"]`, `compare: unordered`
   - `product-of-array-except-self`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
   - `longest-consecutive-sequence`: `medium`, `high`, `["blind-75", "neetcode-150"]`
2. **Two Pointers (6):**
   - `reverse-string`: `easy`, `medium`, `["foundation"]`, `io_style: inplace`
   - `valid-palindrome`: `easy`, `must-know`, `["foundation", "blind-75", "neetcode-150"]`
   - `two-sum-ii-sorted`: `medium`, `must-know`, `["neetcode-150"]`
   - `three-sum`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`, `compare: unordered_nested`
   - `container-with-most-water`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
   - `trapping-rain-water`: `hard`, `high`, `["grind-75", "neetcode-150"]`
3. **Sliding Window (5):**
   - `max-sum-subarray-k`: `easy`, `high`, `["foundation"]`
   - `best-time-to-buy-and-sell-stock`: `easy`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
   - `longest-substring-without-repeating`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
   - `longest-repeating-character-replacement`: `medium`, `high`, `["blind-75", "neetcode-150"]`
   - `minimum-window-substring`: `hard`, `high`, `["blind-75", "grind-75", "neetcode-150"]`
4. **Stack & Monotonic Stack (5):**
   - `valid-parentheses`: `easy`, `must-know`, `["foundation", "blind-75", "grind-75", "neetcode-150"]`
   - `min-stack`: `medium`, `must-know`, `["grind-75", "neetcode-150"]`, `io_style: design`
   - `evaluate-reverse-polish-notation`: `medium`, `high`, `["grind-75", "neetcode-150"]`
   - `daily-temperatures`: `medium`, `must-know`, `["grind-75", "neetcode-150"]`
   - `largest-rectangle-in-histogram`: `hard`, `medium`, `["grind-75", "neetcode-150"]`
5. **Binary Search (6):**
   - `binary-search-classic`: `easy`, `must-know`, `["foundation", "grind-75", "neetcode-150"]`
   - `search-insert-position`: `easy`, `high`, `["foundation"]`
   - `search-a-2d-matrix`: `medium`, `high`, `["neetcode-150"]`
   - `koko-eating-bananas`: `medium`, `must-know`, `["neetcode-150"]`
   - `find-minimum-in-rotated-sorted-array`: `medium`, `must-know`, `["blind-75", "neetcode-150"]`
   - `search-in-rotated-sorted-array`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`

**Chặng 2 (32 bài):**
6. **Linked List (7):**
   - `middle-of-linked-list`: `easy`, `high`, `["foundation", "grind-75"]`, `render_hint: linked_list`
   - `reverse-linked-list`: `easy`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`, `render_hint: linked_list`
   - `merge-two-sorted-lists`: `easy`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`, `render_hint: linked_list`
   - `linked-list-cycle`: `easy`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`, `io_style: cyclic_list`, `render_hint: linked_list`
   - `remove-nth-node-from-end`: `medium`, `must-know`, `["blind-75", "neetcode-150"]`, `render_hint: linked_list`
   - `reorder-list`: `medium`, `high`, `["blind-75", "neetcode-150"]`, `io_style: inplace`, `render_hint: linked_list`
   - `lru-cache`: `medium`, `must-know`, `["grind-75", "neetcode-150"]`, `io_style: design`
7. **Trees — DFS & BFS (9, tất cả `render_hint: binary_tree`):**
   - `max-depth-binary-tree`: `easy`, `must-know`, `["foundation", "blind-75", "neetcode-150"]`
   - `invert-binary-tree`: `easy`, `must-know`, `["foundation", "blind-75", "neetcode-150"]`
   - `same-tree`: `easy`, `high`, `["foundation", "blind-75", "neetcode-150"]`
   - `subtree-of-another-tree`: `easy`, `high`, `["blind-75", "neetcode-150"]`, `no_perf: true`
   - `binary-tree-level-order-traversal`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
   - `validate-binary-search-tree`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
   - `lowest-common-ancestor-of-bst`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
   - `kth-smallest-element-in-bst`: `medium`, `high`, `["blind-75", "neetcode-150"]`, `no_perf: true`
   - `construct-binary-tree-from-preorder-inorder`: `medium`, `high`, `["blind-75", "grind-75", "neetcode-150"]`
8. **Heap / Priority Queue (4):**
   - `last-stone-weight`: `easy`, `medium`, `["foundation", "neetcode-150"]`
   - `kth-largest-element-in-array`: `medium`, `must-know`, `["neetcode-150"]`
   - `k-closest-points-to-origin`: `medium`, `high`, `["grind-75", "neetcode-150"]`, `compare: unordered`
   - `find-median-from-data-stream`: `hard`, `high`, `["blind-75", "grind-75", "neetcode-150"]`, `io_style: design`
9. **Backtracking (5):**
   - `subsets`: `medium`, `must-know`, `["foundation", "grind-75", "neetcode-150"]`, `compare: unordered_nested`
   - `combination-sum`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`, `compare: unordered_nested`
   - `permutations`: `medium`, `must-know`, `["grind-75", "neetcode-150"]`, `compare: unordered`
   - `generate-parentheses`: `medium`, `high`, `["neetcode-150"]`, `compare: unordered`
   - `word-search`: `medium`, `high`, `["blind-75", "grind-75", "neetcode-150"]`
10. **Graphs (7):**
    - `flood-fill`: `easy`, `high`, `["foundation", "grind-75"]`
    - `number-of-islands`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
    - `clone-graph`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`, `compare: custom`, `render_hint: graph`
    - `rotting-oranges`: `medium`, `must-know`, `["grind-75", "neetcode-150"]`
    - `pacific-atlantic-water-flow`: `medium`, `high`, `["blind-75", "neetcode-150"]`, `compare: unordered`
    - `course-schedule`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
    - `number-of-connected-components`: `medium`, `high`, `["blind-75", "neetcode-150"]`

**Chặng 3 (20 bài):**
11. **Tries (3):**
    - `implement-trie`: `medium`, `must-know`, `["foundation", "blind-75", "grind-75", "neetcode-150"]`, `io_style: design`
    - `design-add-and-search-words`: `medium`, `high`, `["blind-75", "neetcode-150"]`, `io_style: design`
    - `word-search-ii`: `hard`, `medium`, `["blind-75", "neetcode-150"]`, `compare: unordered`
12. **Intervals (5):**
    - `meeting-rooms`: `easy`, `high`, `["foundation", "blind-75", "neetcode-150"]`
    - `insert-interval`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
    - `merge-intervals`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
    - `non-overlapping-intervals`: `medium`, `high`, `["blind-75", "neetcode-150"]`
    - `meeting-rooms-ii`: `medium`, `must-know`, `["blind-75", "neetcode-150"]`
13. **Greedy (5):**
    - `assign-cookies`: `easy`, `medium`, `["foundation"]`
    - `maximum-subarray`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
    - `jump-game`: `medium`, `must-know`, `["blind-75", "neetcode-150"]`
    - `jump-game-ii`: `medium`, `high`, `["neetcode-150"]`
    - `gas-station`: `medium`, `high`, `["grind-75", "neetcode-150"]`
14. **Dynamic Programming 1D & 2D (7):**
    - `climbing-stairs`: `easy`, `must-know`, `["foundation", "blind-75", "grind-75", "neetcode-150"]`
    - `house-robber`: `medium`, `must-know`, `["blind-75", "neetcode-150"]`
    - `house-robber-ii`: `medium`, `high`, `["blind-75", "neetcode-150"]`
    - `coin-change`: `medium`, `must-know`, `["blind-75", "grind-75", "neetcode-150"]`
    - `longest-increasing-subsequence`: `medium`, `must-know`, `["blind-75", "neetcode-150"]`
    - `unique-paths`: `medium`, `high`, `["blind-75", "grind-75", "neetcode-150"]`
    - `longest-common-subsequence`: `medium`, `must-know`, `["blind-75", "neetcode-150"]`

### A.3. Khung sư phạm 4 tầng gợi ý & Trang Pattern Mental Model
- **Ý nghĩa cố định của 4 tầng gợi ý (`hints[0..3]` — cấm chứa `func ` Go):**
  1. **Tầng 1 — Tín hiệu nhận diện:** Chỉ ra chi tiết trong đề gợi mở hướng tư duy / Pattern.
  2. **Tầng 2 — Cách thô & Nút thắt:** Cách Brute Force chạy tốn ở đâu, tính toán nào đang bị lặp thừa.
  3. **Tầng 3 — Ý tưởng cốt lõi & Bất biến:** Cấu trúc dữ liệu / bất biến dùng để khử nút thắt đó.
  4. **Tầng 4 — Khung thuật toán (Pseudocode):** Từng bước logic rõ ràng, không đưa cú pháp Go hoàn chỉnh.
- **Nội dung bắt buộc của trang Pattern Mental Model (`/groups/:slug`):**
  1. *Khi nào nghĩ tới Pattern này?* (`when_to_use`) + bảng `signals` nhận diện.
  2. *Bất biến cốt lõi (Core Invariant)* (`invariant` — 1 câu sắc gọn).
  3. *Bộ trực quan hóa từng bước tương tác* (`visualizer`).
  4. *Khung mẫu Go* (`go_template`) và *3 bẫy hay gặp nhất trong Go* (`pitfalls`).
  5. Danh sách bài thuộc Pattern xếp theo thứ tự tăng dần (`Foundation -> Must-Know -> High/Medium`).

### A.4. Hợp đồng UX màn hình chính, Phím tắt & Thứ tự ưu tiên Today
- **Thứ tự ưu tiên hàng đợi `Học hôm nay` (Today Queue, soft cap mặc định 3 bài + dòng mở rộng trung tính *"Còn thêm N bài khác"*):**
  1. `status == "needs_review"` trước `status == "solved"`.
  2. `frequency == "must-know"` -> `"high"` -> `"medium"`.
  3. `next_review_date` cũ nhất (quá hạn lâu nhất) trước; hòa thì theo `slug`.
- **Thanh điều hướng đỉnh 48px:** Logo `needcode`, bộ chọn Track (`DSA | Build Your Own DB`), 3 tab `Hôm nay`, `Lộ trình`, `Go Toolkit` (`/groups/go-toolkit`), nút `Tìm nhanh (Cmd+K)`, nút đổi `Dark/Light`.
- **Cột trái Workspace (`42%` kéo thả):** 4 tab chữ gạch chân gọn: `Đề bài` | `Gợi ý (x/4)` | `Trực quan & Lời giải` *(khối trên: Pattern Visualizer luôn mở không phạt `peeked`; khối dưới: Lời giải Go chuẩn khóa sau `<dialog>` xác nhận)* | `Ghi chú`.
- **Thanh công cụ Editor (`36px`):** tên file (`solution.go` khi 1 file; tự hiện tab đa file khi `>1` file; tab chỉ đọc **"Khung chương này"** khi sửa file cũ của `byo-db`), nút gạt `Practice / Interview`, nút `Vim`, `Format`, `Reset`, nút `Nạp khung chuẩn` (với `byo-db`), **đồng hồ bấm xuôi ẩn mặc định** (bấm để bật/tạm dừng, tuyệt đối không đếm ngược đỏ), `Chạy thử`, `Nộp bài`.
- **Phím tắt cố định:** `Cmd/Ctrl + Enter` (Chạy thử), `Cmd/Ctrl + Shift + Enter` (Nộp bài), `Cmd/Ctrl + S` (`gofmt` + lưu nháp), `Cmd/Ctrl + K` (Command Palette native `<dialog>`).
