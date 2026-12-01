package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"needcode/content/manifest"
	"needcode/content/trace"
)

// RunRequest chứa toàn bộ tham số cho một lượt chạy kiểm thử bằng go test -overlay.
type RunRequest struct {
	WorkspaceKey     string
	Mode             string // "sample" | "all" | "custom"
	CustomInput      string
	Race             bool
	CaptureTrace     bool
	Timeout          time.Duration
	Files            []FileContent
	TestOverlayFiles map[string]string // filename (vd: unit_test.go) -> đường dẫn file gốc trên đĩa
	ReferencePkgDir  string            // đường dẫn package lời giải chuẩn cho oracle test custom
}

// RunResult tổng hợp kết quả biên dịch, thực thi từng case và frame trực quan hóa sống.
type RunResult struct {
	Passed        bool
	PassedCount   int
	TotalCount    int
	TLECount      int
	RuntimeMS     float64
	AllocBytes    uint64
	TimedOut      bool
	Cases         []CaseResult
	CompileErrors []CompileError
	TraceFrames   []trace.TraceFrame
	RawOutput     string
}

func (s *Service) getWorkspaceLock(key string) *workspaceRunLock {
	s.mu.Lock()
	defer s.mu.Unlock()
	lk, ok := s.keyLocks[key]
	if !ok {
		lk = &workspaceRunLock{}
		s.keyLocks[key] = lk
	}
	return lk
}

func cleanGoEnv(base []string, extras ...string) []string {
	filtered := make([]string, 0, len(base)+len(extras)+3)
	for _, kv := range base {
		if strings.HasPrefix(kv, "GOTOOLCHAIN=") ||
			strings.HasPrefix(kv, "GOPROXY=") ||
			strings.HasPrefix(kv, "GOWORK=") {
			continue
		}
		filtered = append(filtered, kv)
	}
	filtered = append(filtered,
		"GOTOOLCHAIN=local",
		"GOPROXY=off",
		"GOWORK=off",
	)
	filtered = append(filtered, extras...)
	return filtered
}

func configureProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil
	}
	cmd.WaitDelay = 2 * time.Second
}

func (s *Service) runCustomOracle(ctx context.Context, refDir, customInPath, customExpPath string) (string, error) {
	oracleCtx, cancel := context.WithTimeout(ctx, s.compileTimeout+5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(oracleCtx, "go", "test", "-run", "^TestCustom$", ".")
	cmd.Dir = refDir
	cmd.Env = cleanGoEnv(os.Environ(),
		"NEEDCODE_CUSTOM_INPUT_FILE="+customInPath,
		"NEEDCODE_CUSTOM_EXPECTED_FILE="+customExpPath,
		"NEEDCODE_CUSTOM_ORACLE=1",
	)
	configureProcessGroup(cmd)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Run biên dịch bằng go test -c -overlay (không ghi file test vào workspace) rồi thực thi binary tách biệt timeout.
func (s *Service) Run(ctx context.Context, req RunRequest) (RunResult, error) {
	wsDir, err := s.WorkspaceDir(req.WorkspaceKey)
	if err != nil {
		return RunResult{}, err
	}
	for _, f := range req.Files {
		if err := manifest.ValidateFilename(f.Name); err != nil {
			return RunResult{}, err
		}
	}
	if req.Timeout <= 0 {
		req.Timeout = 5 * time.Second
	}

	// Hủy lượt chạy cũ trên cùng workspace key và tuần tự hóa bằng mutex theo key.
	lk := s.getWorkspaceLock(req.WorkspaceKey)
	runCtx, runCancel := context.WithCancel(ctx)
	lk.mu.Lock()
	if lk.cancel != nil {
		lk.cancel()
	}
	lk.cancel = runCancel
	lk.mu.Unlock()

	lk.runMu.Lock()
	defer func() {
		lk.runMu.Unlock()
		runCancel()
		lk.mu.Lock()
		// Chỉ dọn khi không bị lượt chạy mới ghi đè.
		lk.mu.Unlock()
	}()

	if err := runCtx.Err(); err != nil {
		return RunResult{Passed: false, RawOutput: "Lượt chạy đã bị hủy do có lượt chạy mới hơn."}, nil
	}

	if err := s.WriteWorkspaceFiles(req.WorkspaceKey, req.Files); err != nil {
		return RunResult{}, err
	}

	runTmp, err := os.MkdirTemp("", "needcode-run-*")
	if err != nil {
		return RunResult{}, err
	}
	defer os.RemoveAll(runTmp)

	var extraEnv []string
	resPath := filepath.Join(runTmp, "results.jsonl")
	extraEnv = append(extraEnv, "NEEDCODE_RESULT_FILE="+resPath)

	tracePath := ""
	if req.CaptureTrace {
		tracePath = filepath.Join(runTmp, "trace.bin")
		extraEnv = append(extraEnv, "NEEDCODE_TRACE_FILE="+tracePath)
	}

	// Nếu chạy custom test: ghi input ra file và chạy lời giải chuẩn (oracle) để sinh expected.
	if req.Mode == "custom" {
		customInPath := filepath.Join(runTmp, "custom_input.json")
		customExpPath := filepath.Join(runTmp, "custom_expected.json")
		if err := os.WriteFile(customInPath, []byte(req.CustomInput), 0o600); err != nil {
			return RunResult{}, err
		}
		extraEnv = append(extraEnv,
			"NEEDCODE_CUSTOM_INPUT_FILE="+customInPath,
			"NEEDCODE_CUSTOM_EXPECTED_FILE="+customExpPath,
		)
		if req.ReferencePkgDir != "" {
			oracleOut, oracleErr := s.runCustomOracle(runCtx, req.ReferencePkgDir, customInPath, customExpPath)
			if oracleErr != nil {
				return RunResult{
					Passed:     false,
					TotalCount: 1,
					Cases: []CaseResult{{
						CaseID:       "custom-input",
						Name:         "Dữ liệu đầu vào tùy chỉnh",
						Kind:         "custom",
						Status:       "fail",
						InputDisplay: req.CustomInput,
						Error:        fmt.Sprintf("Đầu vào tùy chỉnh không hợp lệ hoặc oracle lỗi: %s", trimCrashExcerpt(oracleOut)),
						RenderHint:   "default",
					}},
					RawOutput: oracleOut,
				}, nil
			}
		}
	}

	// Xây dựng overlay JSON sao cho TUYỆT ĐỐI không ghi file *_test.go nào vào thư mục workspace.
	replaceMap := make(map[string]string, len(req.TestOverlayFiles))
	for testName, srcPath := range req.TestOverlayFiles {
		rawTest, err := os.ReadFile(srcPath)
		if err != nil {
			return RunResult{}, fmt.Errorf("không đọc được file test %s: %w", srcPath, err)
		}
		stripped := manifest.StripBuildIgnore(string(rawTest))
		dstTmp := filepath.Join(runTmp, "overlay_"+filepath.Base(testName))
		if err := os.WriteFile(dstTmp, []byte(stripped), 0o600); err != nil {
			return RunResult{}, err
		}
		replaceMap[filepath.Join(wsDir, filepath.Base(testName))] = dstTmp
	}

	overlayJSONPath := filepath.Join(runTmp, "overlay.json")
	ovPayload, err := json.Marshal(struct {
		Replace map[string]string `json:"Replace"`
	}{Replace: replaceMap})
	if err != nil {
		return RunResult{}, err
	}
	if err := os.WriteFile(overlayJSONPath, ovPayload, 0o600); err != nil {
		return RunResult{}, err
	}

	// Bước 1: Biên dịch test binary tách biệt với timeout thực thi.
	testBin := filepath.Join(runTmp, "unit.test")
	compileArgs := []string{"test", "-c", "-overlay", overlayJSONPath, "-o", testBin}
	if req.Race {
		compileArgs = append(compileArgs, "-race")
	}
	compileArgs = append(compileArgs, ".")

	compileCtx, compileCancel := context.WithTimeout(runCtx, s.compileTimeout)
	defer compileCancel()

	compileCmd := exec.CommandContext(compileCtx, "go", compileArgs...)
	compileCmd.Dir = wsDir
	compileCmd.Env = cleanGoEnv(os.Environ())
	configureProcessGroup(compileCmd)

	var compileBuf bytes.Buffer
	compileCmd.Stdout = &compileBuf
	compileCmd.Stderr = &compileBuf
	if err := compileCmd.Run(); err != nil {
		outStr := compileBuf.String()
		if errors.Is(compileCtx.Err(), context.DeadlineExceeded) {
			outStr = "Quá thời gian biên dịch Go.\n" + outStr
		}
		return RunResult{
			Passed:        false,
			CompileErrors: ParseCompileErrors(outStr),
			RawOutput:     outStr,
		}, nil
	}

	// Bước 2: Chạy binary kiểm thử dưới req.Timeout riêng biệt.
	testPattern := "^TestAll$"
	switch req.Mode {
	case "sample":
		testPattern = "^TestSample$"
	case "custom":
		testPattern = "^TestCustom$"
	case "all", "":
		testPattern = "^TestAll$"
	}

	execCtx, execCancel := context.WithTimeout(runCtx, req.Timeout)
	defer execCancel()

	execCmd := exec.CommandContext(execCtx, testBin, "-test.v", "-test.run", testPattern)
	execCmd.Dir = wsDir
	execCmd.Env = cleanGoEnv(os.Environ(), extraEnv...)
	configureProcessGroup(execCmd)

	var execBuf bytes.Buffer
	execCmd.Stdout = &execBuf
	execCmd.Stderr = &execBuf

	execStart := time.Now()
	execErr := execCmd.Run()
	wallMS := float64(time.Since(execStart).Nanoseconds()) / 1e6

	timedOut := errors.Is(execCtx.Err(), context.DeadlineExceeded)
	exitCode := 0
	if execErr != nil {
		var ee *exec.ExitError
		if errors.As(execErr, &ee) {
			exitCode = ee.ExitCode()
		} else {
			exitCode = 1
		}
	}

	rawOut := execBuf.String()
	cases := parseResultEvents(resPath, timedOut, rawOut)

	var frames []trace.TraceFrame
	if tracePath != "" {
		frames, _ = trace.ReadTraceFile(tracePath)
	}

	passedCount := 0
	failedCount := 0
	tleCount := 0
	totalRuntime := 0.0
	var totalAlloc uint64
	for _, c := range cases {
		totalRuntime += c.DurationMS
		totalAlloc += c.AllocBytes
		switch c.Status {
		case "pass":
			passedCount++
		case "tle":
			tleCount++
		default:
			failedCount++
		}
	}
	if totalRuntime == 0 {
		totalRuntime = wallMS
	}

	// Hợp đồng kiểm thử chung: Passed = (exitCode == 0) && (len(cases) > 0) && (failed == 0) && (tle == 0) && !timedOut.
	passed := exitCode == 0 && len(cases) > 0 && failedCount == 0 && tleCount == 0 && !timedOut
	if len(cases) == 0 && exitCode == 0 {
		rawOut = strings.TrimSpace(rawOut + "\nKhông có test case nào được ghi nhận (vi phạm hợp đồng testkit.RunCase).")
	}

	return RunResult{
		Passed:      passed,
		PassedCount: passedCount,
		TotalCount:  len(cases),
		TLECount:    tleCount,
		RuntimeMS:   totalRuntime,
		AllocBytes:  totalAlloc,
		TimedOut:    timedOut || tleCount > 0,
		Cases:       cases,
		TraceFrames: frames,
		RawOutput:   rawOut,
	}, nil
}
