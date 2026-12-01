//go:build !race

package longestcommonsubsequence

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const text1 = "ababababababababababxy"
	const text2 = "cdcdcdcdcdcdcdcdcdcdxy"
	const want = 2

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-len22",
		Name:            "Hiệu năng: hai chuỗi độ dài 22 (chặn đệ quy mũ O(2^(m+n)))",
		Kind:            "perf",
		InputDisplay:    "len(text1)=22, len(text2)=22",
		ExpectedDisplay: "2 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := longestCommonSubsequence(text1, text2)
		return checkLCS(got, want)
	})
}
