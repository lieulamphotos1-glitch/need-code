//go:build !race

package lrucache

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		capacity = 16000
		steps    = 26000
	)
	// Tổng cộng: 16,000 lệnh Put nạp đầy + 26,000 * 4 lệnh (3 Get + 1 Put) = 120,000 thao tác.
	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-120k-ops",
		Name:            "Hiệu năng: 120,000 thao tác Put/Get (capacity = 16,000)",
		Kind:            "perf",
		InputDisplay:    "capacity = 16,000; 120,000 lệnh Put/Get liên tục gây đuổi LRU",
		ExpectedDisplay: "Tất cả kết quả Get khớp chính xác trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		cache := Constructor(capacity)
		for i := 0; i < capacity; i++ {
			cache.Put(i, i*2+7)
		}
		for k := 0; k < steps; k++ {
			nk := capacity + k
			wantHit := (nk-1)*2 + 7
			if got := cache.Get(nk - 1); got != wantHit {
				return fmt.Errorf("bước %d: Get(%d) nhận %d, kỳ vọng %d", k, nk-1, got, wantHit)
			}
			if got := cache.Get(k - 1); got != -1 {
				return fmt.Errorf("bước %d: Get(%d) khóa đã bị loại nhưng nhận %d, kỳ vọng -1", k, k-1, got)
			}
			if got := cache.Get(1000000 + k); got != -1 {
				return fmt.Errorf("bước %d: Get(%d) khóa không tồn tại nhưng nhận %d, kỳ vọng -1", k, 1000000+k, got)
			}
			cache.Put(nk, nk*2+7)
		}
		if got := cache.Get(steps - 1); got != -1 {
			return fmt.Errorf("kiểm tra cuối: Get(%d) nhận %d, kỳ vọng -1", steps-1, got)
		}
		if got := cache.Get(steps); got != steps*2+7 {
			return fmt.Errorf("kiểm tra cuối: Get(%d) nhận %d, kỳ vọng %d", steps, got, steps*2+7)
		}
		return nil
	})
}
