package content

import "embed"

// FS nhúng toàn bộ module nội dung Go 1.27 gồm cả các track để giải nén khi chạy binary độc lập.
//
//go:embed go.mod tracks.json manifest ds testkit trace tracks
var FS embed.FS
