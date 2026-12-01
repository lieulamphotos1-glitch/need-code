package runner

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// CompileError biểu diễn một lỗi biên dịch Go kèm file, dòng, cột và thông báo.
type CompileError struct {
	File    string
	Line    int
	Column  int
	Message string
}

var (
	reCompileLineCol = regexp.MustCompile(`^([^:\s]+\.go):(\d+):(\d+):\s*(.+)$`)
	reCompileLine    = regexp.MustCompile(`^([^:\s]+\.go):(\d+):\s*(.+)$`)
)

// ParseCompileErrors trích xuất danh sách lỗi biên dịch từ đầu ra của go test -c.
func ParseCompileErrors(output string) []CompileError {
	lines := strings.Split(output, "\n")
	var errs []CompileError
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "FAIL") {
			continue
		}
		if m := reCompileLineCol.FindStringSubmatch(line); m != nil {
			ln, _ := strconv.Atoi(m[2])
			col, _ := strconv.Atoi(m[3])
			errs = append(errs, CompileError{
				File:    filepath.Base(m[1]),
				Line:    ln,
				Column:  col,
				Message: strings.TrimSpace(m[4]),
			})
			continue
		}
		if m := reCompileLine.FindStringSubmatch(line); m != nil {
			ln, _ := strconv.Atoi(m[2])
			errs = append(errs, CompileError{
				File:    filepath.Base(m[1]),
				Line:    ln,
				Column:  1,
				Message: strings.TrimSpace(m[3]),
			})
		}
	}
	return errs
}
