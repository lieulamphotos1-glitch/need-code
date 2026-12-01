//go:build ignore

package byodb

import (
	"errors"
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

// RunKVBenchmark thực thi pha ghi bền vững (writes giao dịch KVTX) và pha đọc snapshot (reads lượt)
// trên tệp cơ sở dữ liệu tại dbPath, trả về số liệu BenchStats cho từng pha.
func RunKVBenchmark(dbPath string, writes, reads int) (setStats, getStats BenchStats, err error) {
	return BenchStats{}, BenchStats{}, errors.New("chưa cài đặt RunKVBenchmark")
}
