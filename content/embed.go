package content

import "embed"

// FS nhung module noi dung Go 1.27 phuc vu giai nen khi chay binary doc lap.
//
//go:embed go.mod tracks.json manifest ds testkit trace
var FS embed.FS
