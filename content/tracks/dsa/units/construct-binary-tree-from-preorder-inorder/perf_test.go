//go:build !race

package constructbinarytreefrompreorderinorder

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 70000
	preorder := make([]int, n)
	inorder := make([]int, n)
	for i := 0; i < n; i++ {
		preorder[i] = n - i
		inorder[i] = i + 1
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-70k",
		Name:            "Hiệu năng: n = 70,000 (cây lệch trái, quét tuyến tính O(n^2) sẽ TLE)",
		Kind:            "perf",
		InputDisplay:    "n = 70,000, cây lệch trái preorder=[70000..1], inorder=[1..70000]",
		ExpectedDisplay: "Cây lệch trái 70,000 nút hợp lệ trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := buildTree(preorder, inorder)
		cur := got
		for expected := n; expected >= 1; expected-- {
			if cur == nil {
				return fmt.Errorf("cây thiếu nút ở giá trị kỳ vọng %d", expected)
			}
			if cur.Val != expected {
				return fmt.Errorf("giá trị nút không khớp: nhận %d, kỳ vọng %d", cur.Val, expected)
			}
			if cur.Right != nil {
				return fmt.Errorf("nút %d không được có nhánh phải trên cây lệch trái", expected)
			}
			cur = cur.Left
		}
		if cur != nil {
			return fmt.Errorf("cây thừa nút sau nút lá 1")
		}
		return nil
	})
}
