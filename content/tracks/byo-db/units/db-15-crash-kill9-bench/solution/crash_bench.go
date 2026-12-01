//go:build ignore

package byodb

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"time"
)

// BenchStats tổng hợp thông lượng và phân vị độ trễ P50/P95 cho một pha đo hiệu năng.
type BenchStats struct {
	Ops       int
	Elapsed   time.Duration
	OpsPerSec float64
	P50       time.Duration
	P95       time.Duration
}

func benchKey(i int) []byte {
	return fmt.Appendf(nil, "bench:k:%08d", i)
}

func benchVal(i int) []byte {
	return fmt.Appendf(nil, "bench:val:%08d:0123456789abcdef0123456789abcdef0123456789ab", i)
}

func percentileDuration(sorted []time.Duration, pct int) time.Duration {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	idx := (pct*n - 1) / 100
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	return sorted[idx]
}

func buildBenchStats(samples []time.Duration, elapsed time.Duration) BenchStats {
	if elapsed <= 0 {
		elapsed = time.Nanosecond
	}
	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	ops := len(samples)
	return BenchStats{
		Ops:       ops,
		Elapsed:   elapsed,
		OpsPerSec: float64(ops) / elapsed.Seconds(),
		P50:       percentileDuration(sorted, 50),
		P95:       percentileDuration(sorted, 95),
	}
}

// RunKVBenchmark thực thi pha ghi bền vững (writes giao dịch KVTX) và pha đọc snapshot (reads lượt)
// trên tệp cơ sở dữ liệu tại dbPath, trả về số liệu BenchStats cho từng pha.
func RunKVBenchmark(dbPath string, writes, reads int) (setStats, getStats BenchStats, err error) {
	if dbPath == "" {
		return BenchStats{}, BenchStats{}, errors.New("đường dẫn dbPath không được rỗng")
	}
	if writes <= 0 || reads <= 0 {
		return BenchStats{}, BenchStats{}, errors.New("số lượt writes và reads phải lớn hơn 0")
	}

	kv := KV{Path: dbPath}
	if err := kv.Open(); err != nil {
		return BenchStats{}, BenchStats{}, fmt.Errorf("mở DB benchmark thất bại: %w", err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = kv.Close()
		}
	}()

	keys := make([][]byte, writes)
	vals := make([][]byte, writes)
	for i := 0; i < writes; i++ {
		keys[i] = benchKey(i)
		vals[i] = benchVal(i)
	}

	writeLat := make([]time.Duration, writes)
	writeStart := time.Now()
	for i := 0; i < writes; i++ {
		opStart := time.Now()
		var tx KVTX
		kv.Begin(&tx)
		tx.Update(&UpdateReq{
			Key:  keys[i],
			Val:  vals[i],
			Mode: MODE_UPSERT,
		})
		if err := kv.Commit(&tx); err != nil {
			kv.Abort(&tx)
			return BenchStats{}, BenchStats{}, fmt.Errorf("commit lượt ghi %d thất bại: %w", i, err)
		}
		writeLat[i] = time.Since(opStart)
	}
	setStats = buildBenchStats(writeLat, time.Since(writeStart))

	readLat := make([]time.Duration, reads)
	readStart := time.Now()
	for i := 0; i < reads; i++ {
		idx := i % writes
		opStart := time.Now()
		var tx KVTX
		kv.Begin(&tx)
		got, ok := tx.Get(keys[idx])
		kv.Abort(&tx)
		if !ok || !bytes.Equal(got, vals[idx]) {
			return BenchStats{}, BenchStats{}, fmt.Errorf("đọc lượt %d (khóa %q) không khớp dữ liệu đã ghi", i, keys[idx])
		}
		readLat[i] = time.Since(opStart)
	}
	getStats = buildBenchStats(readLat, time.Since(readStart))

	closed = true
	if err := kv.Close(); err != nil {
		return BenchStats{}, BenchStats{}, fmt.Errorf("đóng DB benchmark thất bại: %w", err)
	}
	return setStats, getStats, nil
}
