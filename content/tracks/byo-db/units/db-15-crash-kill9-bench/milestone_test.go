//go:build ignore

package byodb

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"needcode/content/testkit"
)

func crashPayload(seq uint64) []byte {
	return fmt.Appendf(nil, "crash-payload-seq-%08d-%s", seq, strings.Repeat("ab", 80))
}

func crashMainKey(seq uint64) []byte {
	return fmt.Appendf(nil, "k:%08d", seq)
}

func crashMirrorKey(seq uint64) []byte {
	return fmt.Appendf(nil, "mirror:%08d", seq)
}

// verifyDBIntegrity nằm hoàn toàn trong milestone_test.go (độc lập với mã người học).
// Hàm duyệt toàn bộ B+Tree và FreeList 16 byte trên tệp đã mở để đảm bảo không có bất kỳ hỏng hóc nào.
func verifyDBIntegrity(kv *KV) error {
	if kv.page.flushed < 2 {
		return fmt.Errorf("page.flushed không hợp lệ: %d", kv.page.flushed)
	}
	if kv.tree.root != 0 && (kv.tree.root < 1 || kv.tree.root >= kv.page.flushed) {
		return fmt.Errorf("con trỏ root %d ngoài biên [1, %d)", kv.tree.root, kv.page.flushed)
	}
	if kv.free.headPage < 1 || kv.free.headPage >= kv.page.flushed {
		return fmt.Errorf("free.headPage %d ngoài biên [1, %d)", kv.free.headPage, kv.page.flushed)
	}
	if kv.free.tailPage < 1 || kv.free.tailPage >= kv.page.flushed {
		return fmt.Errorf("free.tailPage %d ngoài biên [1, %d)", kv.free.tailPage, kv.page.flushed)
	}
	if kv.free.headSeq > kv.free.tailSeq {
		return fmt.Errorf("free.headSeq (%d) > free.tailSeq (%d)", kv.free.headSeq, kv.free.tailSeq)
	}

	treePages := make(map[uint64]bool)
	leafDepth := -1

	var walk func(ptr uint64, depth int, expectedFirst []byte) (firstKey, lastKey []byte, err error)
	walk = func(ptr uint64, depth int, expectedFirst []byte) ([]byte, []byte, error) {
		if ptr < 1 || ptr >= kv.page.flushed {
			return nil, nil, fmt.Errorf("con trỏ trang B+Tree %d ngoài biên [1, %d)", ptr, kv.page.flushed)
		}
		if treePages[ptr] {
			return nil, nil, fmt.Errorf("phát hiện trùng lặp hoặc chu trình trang B+Tree tại %d", ptr)
		}
		treePages[ptr] = true

		raw := kv.pageReadFile(ptr)
		if len(raw) != BTREE_PAGE_SIZE {
			return nil, nil, fmt.Errorf("kích thước trang %d sai: %d", ptr, len(raw))
		}
		node := BNode(raw)
		btype := node.btype()
		if btype != BNODE_LEAF && btype != BNODE_NODE {
			return nil, nil, fmt.Errorf("trang %d có btype không hợp lệ: %d", ptr, btype)
		}
		n := node.nkeys()
		if n == 0 {
			return nil, nil, fmt.Errorf("trang %d rỗng (nkeys == 0)", ptr)
		}
		// Kiểm tra offset tăng đơn điệu trước khi truy cập khóa tránh panic trên trang lỗi.
		headerBytes := uint16(HEADER) + 10*n
		if headerBytes > BTREE_PAGE_SIZE {
			return nil, nil, fmt.Errorf("trang %d tràn bảng header (%d byte)", ptr, headerBytes)
		}
		prevOff := uint16(0)
		for i := uint16(1); i <= n; i++ {
			off := node.getOffset(i)
			if off < prevOff || int(headerBytes)+int(off) > BTREE_PAGE_SIZE {
				return nil, nil, fmt.Errorf("trang %d có offset[%d]=%d không hợp lệ", ptr, i, off)
			}
			prevOff = off
		}
		if node.nbytes() > BTREE_PAGE_SIZE {
			return nil, nil, fmt.Errorf("trang %d vượt quá 4096 byte (%d)", ptr, node.nbytes())
		}

		first := node.getKey(0)
		if expectedFirst != nil && !bytes.Equal(first, expectedFirst) {
			return nil, nil, fmt.Errorf("trang %d có khóa đầu %q khác khóa phân cách cha %q", ptr, first, expectedFirst)
		}
		for i := uint16(1); i < n; i++ {
			if bytes.Compare(node.getKey(i-1), node.getKey(i)) >= 0 {
				return nil, nil, fmt.Errorf("trang %d mất thứ tự khóa tăng ngặt tại chỉ số %d", ptr, i)
			}
		}

		if btype == BNODE_LEAF {
			if leafDepth == -1 {
				leafDepth = depth
			} else if leafDepth != depth {
				return nil, nil, fmt.Errorf("B+Tree mất cân bằng: lá ở độ sâu %d != %d", depth, leafDepth)
			}
			return first, node.getKey(n - 1), nil
		}

		var last []byte
		for i := uint16(0); i < n; i++ {
			cFirst, cLast, err := walk(node.getPtr(i), depth+1, node.getKey(i))
			if err != nil {
				return nil, nil, err
			}
			if i == 0 {
				first = cFirst
			}
			if i+1 < n && bytes.Compare(cLast, node.getKey(i+1)) >= 0 {
				return nil, nil, fmt.Errorf("nút con %d của trang %d có khóa cuối %q >= phân cách kế tiếp %q",
					i, ptr, cLast, node.getKey(i+1))
			}
			last = cLast
		}
		return first, last, nil
	}

	if kv.tree.root != 0 {
		if _, _, err := walk(kv.tree.root, 0, []byte{}); err != nil {
			return err
		}
	}

	// Kiểm định chuỗi FreeList 16 byte: không chu trình, không giao với trang B+Tree sống.
	flNodePages := make(map[uint64]bool)
	cur := kv.free.headPage
	for steps := uint64(0); ; steps++ {
		if steps > kv.page.flushed {
			return fmt.Errorf("phát hiện chu trình trong chuỗi nút FreeList (vượt %d bước)", kv.page.flushed)
		}
		if cur < 1 || cur >= kv.page.flushed {
			return fmt.Errorf("nút FreeList %d ngoài biên [1, %d)", cur, kv.page.flushed)
		}
		if flNodePages[cur] {
			return fmt.Errorf("nút FreeList %d lặp lại (chu trình)", cur)
		}
		if treePages[cur] {
			return fmt.Errorf("nút FreeList %d trùng với trang B+Tree đang sống", cur)
		}
		flNodePages[cur] = true
		if cur == kv.free.tailPage {
			break
		}
		cur = LNode(kv.pageReadFile(cur)).getNext()
	}

	// Kiểm định từng mục 16 byte {ptr, ver} trong [headSeq, tailSeq).
	freeItems := make(map[uint64]bool)
	curPage := kv.free.headPage
	for seq := kv.free.headSeq; seq < kv.free.tailSeq; seq++ {
		node := LNode(kv.pageReadFile(curPage))
		idx := seq2idx(seq)
		ptr := node.getPtr(idx)
		ver := node.getVer(idx)
		if ptr < 1 || ptr >= kv.page.flushed {
			return fmt.Errorf("mục FreeList seq=%d chứa ptr=%d ngoài biên [1, %d)", seq, ptr, kv.page.flushed)
		}
		if treePages[ptr] {
			return fmt.Errorf("mục FreeList seq=%d trỏ tới trang B+Tree đang sống ptr=%d", seq, ptr)
		}
		if flNodePages[ptr] {
			return fmt.Errorf("mục FreeList seq=%d trỏ tới nút FreeList đang sống ptr=%d", seq, ptr)
		}
		if freeItems[ptr] {
			return fmt.Errorf("mục FreeList seq=%d lặp lại con trỏ trang trống ptr=%d", seq, ptr)
		}
		if ver > kv.version {
			return fmt.Errorf("mục FreeList seq=%d có ver=%d lớn hơn kv.version=%d", seq, ver, kv.version)
		}
		freeItems[ptr] = true
		if seq2idx(seq+1) == 0 {
			curPage = node.getNext()
			if !flNodePages[curPage] {
				return fmt.Errorf("con trỏ nút FreeList kế tiếp %d không thuộc chuỗi FreeList hợp lệ", curPage)
			}
		}
	}
	if curPage != kv.free.tailPage {
		return fmt.Errorf("duyệt hết FreeList dừng tại trang %d != tailPage %d", curPage, kv.free.tailPage)
	}
	return nil
}

// TestCrashWorkerHelper đóng vai trò tiến trình con độc lập bị gửi SIGKILL thật trong kiểm thử crash.
func TestCrashWorkerHelper(t *testing.T) {
	if os.Getenv("NEEDCODE_CRASH_WORKER") != "1" {
		return
	}
	dbPath := os.Getenv("NEEDCODE_CRASH_DB_PATH")
	startSeq, err := strconv.ParseUint(os.Getenv("NEEDCODE_CRASH_START_SEQ"), 10, 64)
	if err != nil || dbPath == "" || startSeq == 0 {
		fmt.Fprintf(os.Stderr, "tham số worker không hợp lệ: path=%q seq=%q\n", dbPath, os.Getenv("NEEDCODE_CRASH_START_SEQ"))
		os.Exit(2)
	}

	mmapInitSize = 64 << 10
	kv := KV{Path: dbPath}
	if err := kv.Open(); err != nil {
		fmt.Fprintf(os.Stderr, "worker mở DB thất bại: %v\n", err)
		os.Exit(3)
	}

	for seq := startSeq; ; seq++ {
		payload := crashPayload(seq)
		var tx KVTX
		kv.Begin(&tx)
		tx.Update(&UpdateReq{Key: crashMainKey(seq), Val: payload, Mode: MODE_UPSERT})
		tx.Update(&UpdateReq{Key: crashMirrorKey(seq), Val: payload, Mode: MODE_UPSERT})
		// Ghi đè thêm khóa xoay vòng để tạo áp lực giải phóng và tái sử dụng trang FreeList 16 byte.
		hotKey := fmt.Appendf(nil, "hot:%02d", seq%8)
		tx.Update(&UpdateReq{Key: hotKey, Val: payload, Mode: MODE_UPSERT})
		if err := kv.Commit(&tx); err != nil {
			kv.Abort(&tx)
			fmt.Fprintf(os.Stderr, "worker commit seq=%d thất bại: %v\n", seq, err)
			os.Exit(4)
		}
		// Chỉ phát ACK sau khi Commit() trả về nil hoàn toàn.
		fmt.Fprintf(os.Stdout, "ACK:%d\n", seq)
	}
}

func workerEnv(dbPath string, startSeq uint64) []string {
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "NEEDCODE_RESULT_FILE=") ||
			strings.HasPrefix(kv, "NEEDCODE_TRACE_FILE=") ||
			strings.HasPrefix(kv, "NEEDCODE_CRASH_WORKER=") ||
			strings.HasPrefix(kv, "NEEDCODE_CRASH_DB_PATH=") ||
			strings.HasPrefix(kv, "NEEDCODE_CRASH_START_SEQ=") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env,
		"NEEDCODE_CRASH_WORKER=1",
		"NEEDCODE_CRASH_DB_PATH="+dbPath,
		fmt.Sprintf("NEEDCODE_CRASH_START_SEQ=%d", startSeq),
	)
	return env
}

func runSIGKILLCycles(t *testing.T, cycles int) (totalAcked int, elapsed time.Duration, err error) {
	t.Helper()
	prevInit := mmapInitSize
	mmapInitSize = 64 << 10
	defer func() { mmapInitSize = prevInit }()

	dbPath := filepath.Join(t.TempDir(), "sigkill_crash.db")
	acked := make(map[uint64]bool)
	var maxAck uint64
	nextStart := uint64(1)
	startAll := time.Now()

	for cycle := 1; cycle <= cycles; cycle++ {
		targetAcks := 3 + (cycle % 4) // 3 đến 6 commit mỗi chu kỳ
		cmd := exec.Command(os.Args[0], "-test.run=^TestCrashWorkerHelper$")
		cmd.Env = workerEnv(dbPath, nextStart)

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return 0, 0, fmt.Errorf("chu kỳ %d tạo stdout pipe lỗi: %w", cycle, err)
		}
		var stderrBuf bytes.Buffer
		cmd.Stderr = &stderrBuf

		if err := cmd.Start(); err != nil {
			return 0, 0, fmt.Errorf("chu kỳ %d khởi chạy worker lỗi: %w", cycle, err)
		}

		ackCh := make(chan uint64, 64)
		go func() {
			defer close(ackCh)
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if strings.HasPrefix(line, "ACK:") {
					if seq, parseErr := strconv.ParseUint(strings.TrimPrefix(line, "ACK:"), 10, 64); parseErr == nil {
						ackCh <- seq
					}
				}
			}
		}()

		timer := time.NewTimer(1500 * time.Millisecond)
		cycleAcks := 0
	waitLoop:
		for cycleAcks < targetAcks {
			select {
			case seq, ok := <-ackCh:
				if !ok {
					break waitLoop
				}
				acked[seq] = true
				if seq > maxAck {
					maxAck = seq
				}
				cycleAcks++
			case <-timer.C:
				break waitLoop
			}
		}
		timer.Stop()

		// Trễ nhẹ 0..3ms để SIGKILL rơi vào giữa giao dịch kế tiếp đang ghi/fsync.
		if jitter := time.Duration(cycle%4) * time.Millisecond; jitter > 0 {
			time.Sleep(jitter)
		}
		_ = cmd.Process.Kill()
		_ = cmd.Wait()

		// Thu nốt mọi dòng ACK đã kịp xả ra pipe trước khi tiến trình dừng hẳn.
		for seq := range ackCh {
			acked[seq] = true
			if seq > maxAck {
				maxAck = seq
			}
			cycleAcks++
		}
		if cycleAcks == 0 {
			return 0, 0, fmt.Errorf("chu kỳ %d không ghi được commit ACK nào trước SIGKILL (stderr=%q)", cycle, stderrBuf.String())
		}

		// Mở lại DB sau SIGKILL và chạy bộ kiểm định toàn vẹn độc lập.
		kv := KV{Path: dbPath}
		if err := kv.Open(); err != nil {
			return 0, 0, fmt.Errorf("chu kỳ %d mở lại DB sau SIGKILL thất bại: %w", cycle, err)
		}
		if err := verifyDBIntegrity(&kv); err != nil {
			_ = kv.Close()
			return 0, 0, fmt.Errorf("chu kỳ %d hỏng cấu trúc DB sau SIGKILL: %w", cycle, err)
		}

		var rtx KVTX
		kv.Begin(&rtx)
		// 1. Mọi giao dịch đã ACK bắt buộc tồn tại đủ cả 2 khóa k:<seq> và mirror:<seq> khớp payload.
		for seq := range acked {
			want := crashPayload(seq)
			kVal, kOK := rtx.Get(crashMainKey(seq))
			mVal, mOK := rtx.Get(crashMirrorKey(seq))
			if !kOK || !mOK || !bytes.Equal(kVal, want) || !bytes.Equal(mVal, want) {
				kv.Abort(&rtx)
				_ = kv.Close()
				return 0, 0, fmt.Errorf("chu kỳ %d mất hoặc lệch dữ liệu giao dịch đã ACK seq=%d (kOK=%v mOK=%v)",
					cycle, seq, kOK, mOK)
			}
		}

		// 2. Biên giao dịch chưa ACK phải tuyệt đối tất-cả-hoặc-không-có-gì.
		for probe := maxAck + 1; probe <= maxAck+8; probe++ {
			kVal, kOK := rtx.Get(crashMainKey(probe))
			mVal, mOK := rtx.Get(crashMirrorKey(probe))
			if kOK != mOK {
				kv.Abort(&rtx)
				_ = kv.Close()
				return 0, 0, fmt.Errorf("chu kỳ %d vi phạm tính nguyên tử ở giao dịch chưa ACK seq=%d: kOK=%v != mOK=%v",
					cycle, probe, kOK, mOK)
			}
			if kOK && mOK {
				want := crashPayload(probe)
				if !bytes.Equal(kVal, want) || !bytes.Equal(mVal, want) {
					kv.Abort(&rtx)
					_ = kv.Close()
					return 0, 0, fmt.Errorf("chu kỳ %d dữ liệu bị xé rách tại giao dịch biên seq=%d", cycle, probe)
				}
				acked[probe] = true
				if probe > maxAck {
					maxAck = probe
				}
			}
		}
		kv.Abort(&rtx)
		if err := kv.Close(); err != nil {
			return 0, 0, fmt.Errorf("chu kỳ %d đóng DB sau kiểm tra lỗi: %w", cycle, err)
		}
		nextStart = maxAck + 1
	}

	return len(acked), time.Since(startAll), nil
}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sigkill-smoke-3-cycles",
		Name:            "Kiểm thử khói 3 chu kỳ SIGKILL (kill -9) + verifyDBIntegrity độc lập",
		Kind:            "sample",
		InputDisplay:    "3 chu kỳ subprocess ghi giao dịch 2 khóa rồi nhận SIGKILL đột ngột",
		ExpectedDisplay: "3/3 chu kỳ nguyên vẹn, B+Tree và FreeList 16B hợp lệ",
	}, func() (string, error) {
		nAck, elapsed, err := runSIGKILLCycles(t, 3)
		if err != nil {
			return "lỗi", err
		}
		return fmt.Sprintf("3/3 chu kỳ nguyên vẹn (%d giao dịch ACK trong %s)", nAck, elapsed.Round(time.Millisecond)), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "benchmark-smoke-50-200",
		Name:            "Đo hiệu năng mẫu 50 ghi / 200 đọc trả về OpsPerSec và P50/P95",
		Kind:            "sample",
		InputDisplay:    "RunKVBenchmark(dbPath, writes=50, reads=200)",
		ExpectedDisplay: "50 ghi, 200 đọc, OpsPerSec > 0, P95 >= P50 và DB nguyên vẹn",
	}, func() (string, error) {
		prevInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = prevInit }()

		dbPath := filepath.Join(t.TempDir(), "bench_smoke.db")
		setStats, getStats, err := RunKVBenchmark(dbPath, 50, 200)
		if err != nil {
			return "lỗi", err
		}
		if setStats.Ops != 50 || getStats.Ops != 200 {
			return fmt.Sprintf("ghi=%d đọc=%d", setStats.Ops, getStats.Ops),
				fmt.Errorf("số lượt ops không khớp: set=%d get=%d", setStats.Ops, getStats.Ops)
		}
		if setStats.OpsPerSec <= 0 || getStats.OpsPerSec <= 0 || setStats.P95 < setStats.P50 || getStats.P95 < getStats.P50 {
			return fmt.Sprintf("set=%.1f ops/s (P50=%s P95=%s), get=%.1f ops/s (P50=%s P95=%s)",
					setStats.OpsPerSec, setStats.P50, setStats.P95, getStats.OpsPerSec, getStats.P50, getStats.P95),
				fmt.Errorf("chỉ số benchmark không hợp lệ")
		}
		// Xác nhận file DB sau benchmark hoàn toàn nguyên vẹn.
		kv := KV{Path: dbPath}
		if err := kv.Open(); err != nil {
			return "lỗi mở lại DB", err
		}
		err = verifyDBIntegrity(&kv)
		_ = kv.Close()
		if err != nil {
			return "lỗi verifyDBIntegrity", err
		}
		return fmt.Sprintf("ghi=%.0f ops/s (P50=%s P95=%s) | đọc=%.0f ops/s (P50=%s P95=%s)",
			setStats.OpsPerSec, setStats.P50.Round(time.Microsecond), setStats.P95.Round(time.Microsecond),
			getStats.OpsPerSec, getStats.P50.Round(time.Microsecond), getStats.P95.Round(time.Microsecond)), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sigkill-20-cycles-consistency",
		Name:            "20 chu kỳ SIGKILL (kill -9) thật + verifyDBIntegrity độc lập (<= 30s)",
		Kind:            "hidden",
		InputDisplay:    "20 chu kỳ subprocess ghi cặp khóa (k:<seq>, mirror:<seq>) + SIGKILL (<= 1.5s/chu kỳ)",
		ExpectedDisplay: "20/20 chu kỳ nguyên vẹn, 100% ACK đủ 2 khóa, chưa ACK all-or-nothing, tổng <= 30s",
	}, func() (string, error) {
		nAck, elapsed, err := runSIGKILLCycles(t, 20)
		if err != nil {
			return "lỗi", err
		}
		if elapsed > 30*time.Second {
			return fmt.Sprintf("mất %s", elapsed),
				fmt.Errorf("20 chu kỳ SIGKILL vượt giới hạn 30s: %s", elapsed)
		}
		return fmt.Sprintf("20/20 chu kỳ sạch (%d giao dịch ACK, B+Tree + FreeList 16B hợp lệ trong %s)",
			nAck, elapsed.Round(time.Millisecond)), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "benchmark-fixed-500-5000",
		Name:            "Benchmark quy mô cố định 500 ghi / 5,000 đọc (< 8s) phát P50/P95/OpsPerSec",
		Kind:            "hidden",
		InputDisplay:    "RunKVBenchmark(dbPath, writes=500, reads=5000)",
		ExpectedDisplay: "500 ghi / 5000 đọc (< 8s), OpsPerSec > 0, P50 > 0, P95 >= P50 và DB nguyên vẹn",
	}, func() (string, error) {
		prevInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = prevInit }()

		dbPath := filepath.Join(t.TempDir(), "bench_full.db")
		start := time.Now()
		setStats, getStats, err := RunKVBenchmark(dbPath, 500, 5000)
		wall := time.Since(start)
		if err != nil {
			return "lỗi", err
		}
		if setStats.Ops != 500 || getStats.Ops != 5000 {
			return fmt.Sprintf("set=%d get=%d", setStats.Ops, getStats.Ops),
				fmt.Errorf("số lượt benchmark không khớp: set=%d get=%d", setStats.Ops, getStats.Ops)
		}
		if setStats.OpsPerSec <= 0 || getStats.OpsPerSec <= 0 || setStats.P50 <= 0 || getStats.P50 <= 0 ||
			setStats.P95 < setStats.P50 || getStats.P95 < getStats.P50 {
			return fmt.Sprintf("set=%.1f (P50=%s P95=%s), get=%.1f (P50=%s P95=%s)",
					setStats.OpsPerSec, setStats.P50, setStats.P95, getStats.OpsPerSec, getStats.P50, getStats.P95),
				fmt.Errorf("chỉ số thống kê không hợp lệ")
		}
		if wall > 8*time.Second {
			return fmt.Sprintf("mất %s", wall),
				fmt.Errorf("benchmark 500/5000 vượt giới hạn 8s: %s", wall)
		}
		kv := KV{Path: dbPath}
		if err := kv.Open(); err != nil {
			return "lỗi mở lại DB", err
		}
		err = verifyDBIntegrity(&kv)
		_ = kv.Close()
		if err != nil {
			return "lỗi verifyDBIntegrity", err
		}
		return fmt.Sprintf("ghi=%.0f ops/s (P50=%s P95=%s) | đọc=%.0f ops/s (P50=%s P95=%s) | tổng=%s",
			setStats.OpsPerSec, setStats.P50.Round(time.Microsecond), setStats.P95.Round(time.Microsecond),
			getStats.OpsPerSec, getStats.P50.Round(time.Microsecond), getStats.P95.Round(time.Microsecond),
			wall.Round(time.Millisecond)), nil
	})
}
