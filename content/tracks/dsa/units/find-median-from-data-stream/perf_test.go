//go:build !race

package findmedianfromdatastream

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		pairs  = 8000 // 16,000 thao tác AddNum + FindMedian đối xứng hướng tâm
		middle = 9000 // 9,000 thao tác AddNum + FindMedian tăng dần ở vùng giữa -> tổng 25,000 cặp thao tác
	)

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-25k-stream",
		Name:            "Hiệu năng: 25,000 cặp thao tác AddNum và FindMedian liên tục",
		Kind:            "perf",
		InputDisplay:    "25,000 lệnh AddNum xen kẽ 25,000 lệnh FindMedian (hướng tâm + vùng giữa)",
		ExpectedDisplay: "Mọi giá trị trung vị chính xác trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		mf := Constructor()

		// Pha 1: chèn các cặp (20000-i, -(20000-i)) khiến mọi phần tử đều đẩy tới sát hai gốc Heap.
		for i := 0; i < pairs; i++ {
			v := 20000 - i
			mf.AddNum(v)
			if err := checkMedianValue(mf.FindMedian(), float64(v)); err != nil {
				return fmt.Errorf("pha 1 bước %d (lẻ): %w", i, err)
			}
			mf.AddNum(-v)
			if err := checkMedianValue(mf.FindMedian(), 0.0); err != nil {
				return fmt.Errorf("pha 1 bước %d (chẵn): %w", i, err)
			}
		}

		// Pha 2: hai bên đã đối xứng [-20000..-12001] và [12001..20000]; chèn 1..9000 nằm hoàn toàn ở giữa.
		for k := 1; k <= middle; k++ {
			mf.AddNum(k)
			want := float64(k+1) / 2.0
			if err := checkMedianValue(mf.FindMedian(), want); err != nil {
				return fmt.Errorf("pha 2 bước %d: %w", k, err)
			}
		}
		return nil
	})
}
