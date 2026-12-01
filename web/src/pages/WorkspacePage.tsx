import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { AlertTriangle, ArrowLeft, Lock } from "lucide-react";
import { api } from "../api/client";
import type {
  EditorFileDTO,
  PreferencesDTO,
  RunResultDTO,
  UnitWorkspaceResponse,
} from "../api/types";
import { HintLadder } from "../components/HintLadder";
import { MarkdownView } from "../components/MarkdownView";
import { ReflectionDrawer } from "../components/ReflectionDrawer";
import {
  DifficultyBadge,
  FrequencyBadge,
  InterviewACBadge,
  ListBadges,
  PriorityBadge,
  StatusBadge,
} from "../components/TagBadges";
import { TestConsole } from "../components/TestConsole";
import { EditorToolbar } from "../editor/EditorToolbar";
import { GoEditor } from "../editor/GoEditor";
import { useKeyboardShortcuts } from "../hooks/useKeyboardShortcuts";
import { VisualizerRegistry } from "../visualizers/VisualizerRegistry";

interface WorkspacePageProps {
  prefs: PreferencesDTO;
  onUpdatePrefs: (patch: Partial<PreferencesDTO>) => Promise<void>;
  onTrackLoaded?: (trackId: string) => void;
}

export function WorkspacePage({
  prefs,
  onUpdatePrefs,
  onTrackLoaded,
}: WorkspacePageProps) {
  const { slug = "" } = useParams();
  const [ws, setWs] = useState<UnitWorkspaceResponse | null>(null);
  const [files, setFiles] = useState<EditorFileDTO[]>([]);
  const [activeFileName, setActiveFileName] = useState("");
  const [leftTab, setLeftTab] = useState<"statement" | "hints" | "solution" | "notes">("statement");
  const [leftWidthPct, setLeftWidthPct] = useState(42);
  const [interviewMode, setInterviewMode] = useState(false);
  const [lspStatus, setLspStatus] = useState<"off" | "connecting" | "connected" | "disconnected">("off");
  const [running, setRunning] = useState(false);
  const [runResult, setRunResult] = useState<RunResultDTO | null>(null);
  const [reflectionOpen, setReflectionOpen] = useState(false);
  const [savedLabel, setSavedLabel] = useState("");
  const [backupNotice, setBackupNotice] = useState("");
  const [error, setError] = useState("");

  const solutionDialogRef = useRef<HTMLDialogElement | null>(null);
  const baselineDialogRef = useRef<HTMLDialogElement | null>(null);
  const splitRef = useRef<HTMLDivElement | null>(null);

  const loadUnit = useCallback(async () => {
    setError("");
    setRunResult(null);
    setReflectionOpen(false);
    setBackupNotice("");
    try {
      const res = await api.unitDetail(slug);
      setWs(res);
      setFiles(res.files);
      const firstEditable = res.files.find((f) => f.editable) ?? res.files[0];
      setActiveFileName(firstEditable?.name ?? "");
      onTrackLoaded?.(res.unit.track_id);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Không tải được bài học.");
    }
  }, [slug, onTrackLoaded]);

  useEffect(() => {
    loadUnit();
  }, [loadUnit]);

  const editableFilesPayload = useCallback(
    () =>
      files
        .filter((f) => f.editable && !f.is_reference)
        .map((f) => ({ name: f.name, content: f.content })),
    [files],
  );

  const activeFile = files.find((f) => f.name === activeFileName) ?? files[0] ?? null;

  const handleFileChange = useCallback(
    (nextContent: string) => {
      setFiles((prev) =>
        prev.map((f) => (f.name === activeFileName ? { ...f, content: nextContent } : f)),
      );
      setSavedLabel("");
    },
    [activeFileName],
  );

  const handleFormat = useCallback(async () => {
    if (!ws || !activeFile || !activeFile.editable) return;
    try {
      const res = await api.formatCode(ws.unit.slug, activeFile.name, activeFile.content);
      setFiles((prev) =>
        prev.map((f) => (f.name === activeFile.name ? { ...f, content: res.formatted } : f)),
      );
      setSavedLabel("Đã định dạng");
    } catch (err) {
      setSavedLabel(err instanceof Error ? err.message : "Lỗi format Go");
    }
  }, [ws, activeFile]);

  const handleSaveAndFormat = useCallback(async () => {
    if (!ws) return;
    let nextFiles = files;
    if (activeFile && activeFile.editable) {
      try {
        const res = await api.formatCode(ws.unit.slug, activeFile.name, activeFile.content);
        nextFiles = files.map((f) =>
          f.name === activeFile.name ? { ...f, content: res.formatted } : f,
        );
        setFiles(nextFiles);
      } catch {
        // Vẫn lưu nháp kể cả khi mã đang gõ dở có lỗi cú pháp.
      }
    }
    const payload = nextFiles
      .filter((f) => f.editable && !f.is_reference)
      .map((f) => ({ name: f.name, content: f.content }));
    try {
      await api.saveDraft(ws.unit.slug, payload);
      setSavedLabel("Đã lưu nháp");
    } catch {
      setSavedLabel("Lưu nháp thất bại");
    }
  }, [ws, files, activeFile]);

  const handleRunSample = useCallback(async () => {
    if (!ws || running) return;
    setRunning(true);
    try {
      const res = await api.runTests(ws.unit.slug, {
        mode: "sample",
        files: editableFilesPayload(),
      });
      setRunResult(res);
    } catch (err) {
      setSavedLabel(err instanceof Error ? err.message : "Lỗi chạy thử");
    } finally {
      setRunning(false);
    }
  }, [ws, running, editableFilesPayload]);

  const handleRunCustom = useCallback(
    async (customInput: string) => {
      if (!ws || running) return;
      setRunning(true);
      try {
        const res = await api.runTests(ws.unit.slug, {
          mode: "custom",
          custom_input: customInput,
          files: editableFilesPayload(),
        });
        setRunResult(res);
      } finally {
        setRunning(false);
      }
    },
    [ws, running, editableFilesPayload],
  );

  const handleSubmit = useCallback(async () => {
    if (!ws || running) return;
    setRunning(true);
    try {
      const res = await api.submitTests(ws.unit.slug, {
        interview_mode: interviewMode,
        files: editableFilesPayload(),
      });
      setRunResult(res.result);
      setWs((prev) =>
        prev
          ? {
              ...prev,
              active_attempt: res.active_attempt,
              progress: res.progress,
            }
          : prev,
      );
      if (res.result.passed) {
        setReflectionOpen(true);
      }
      // Làm mới lịch sử nộp bài
      api
        .unitDetail(ws.unit.slug)
        .then((fresh) => {
          setWs((prev) => (prev ? { ...prev, submissions: fresh.submissions } : prev));
        })
        .catch(() => {});
    } finally {
      setRunning(false);
    }
  }, [ws, running, interviewMode, editableFilesPayload]);

  const handleReset = useCallback(async () => {
    if (!ws) return;
    const res = await api.applyBaseline(ws.unit.slug);
    setFiles(res.files);
    const firstEditable = res.files.find((f) => f.editable) ?? res.files[0];
    if (firstEditable) setActiveFileName(firstEditable.name);
    if (res.backup_dir) {
      setBackupNotice(`Đã sao lưu bản cũ tại: ${res.backup_dir}`);
    }
  }, [ws]);

  useKeyboardShortcuts({
    onRun: handleRunSample,
    onSubmit: handleSubmit,
    onSave: handleSaveAndFormat,
  });

  const startResize = () => {
    const onMove = (ev: MouseEvent) => {
      const container = splitRef.current;
      if (!container) return;
      const rect = container.getBoundingClientRect();
      const pct = ((ev.clientX - rect.left) / rect.width) * 100;
      setLeftWidthPct(Math.max(26, Math.min(62, pct)));
    };
    const onUp = () => {
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("mouseup", onUp);
    };
    window.addEventListener("mousemove", onMove);
    window.addEventListener("mouseup", onUp);
  };

  if (error) {
    return (
      <main style={{ padding: "32px 20px", maxWidth: "800px", margin: "0 auto" }}>
        <p style={{ color: "var(--status-err)" }}>{error}</p>
        <Link to="/" style={{ color: "var(--accent)" }}>
          Quay về Trang chủ
        </Link>
      </main>
    );
  }

  if (!ws || !activeFile) {
    return (
      <main style={{ padding: "32px 20px", color: "var(--text-secondary)" }}>
        Đang tải không gian luyện tập...
      </main>
    );
  }

  const { unit, active_attempt: attempt, progress } = ws;

  const leftTabButton = (
    id: "statement" | "hints" | "solution" | "notes",
    label: string,
  ) => {
    const active = leftTab === id;
    return (
      <button
        key={id}
        type="button"
        onClick={() => setLeftTab(id)}
        style={{
          padding: "9px 12px",
          border: "none",
          borderBottom: active ? "2px solid var(--accent)" : "2px solid transparent",
          background: "transparent",
          color: active ? "var(--text-primary)" : "var(--text-secondary)",
          fontSize: "12.5px",
          fontWeight: active ? 600 : 500,
          whiteSpace: "nowrap",
        }}
      >
        {label}
      </button>
    );
  };

  return (
    <div
      ref={splitRef}
      style={{
        flex: 1,
        display: "flex",
        minHeight: 0,
        height: "calc(100vh - 48px)",
        overflow: "hidden",
      }}
    >
      {/* Cột trái 42% */}
      <aside
        style={{
          width: `${leftWidthPct}%`,
          minWidth: "300px",
          display: "flex",
          flexDirection: "column",
          borderRight: "1px solid var(--border-hairline)",
          background: "var(--bg-surface)",
          minHeight: 0,
        }}
      >
        {/* Header nhỏ của bài */}
        <div
          style={{
            padding: "10px 14px 6px",
            borderBottom: "1px solid var(--border-hairline)",
          }}
        >
          <div style={{ display: "flex", alignItems: "center", gap: "8px", marginBottom: "6px" }}>
            <Link
              to={`/groups/${unit.group_slug}`}
              style={{
                display: "inline-flex",
                alignItems: "center",
                gap: "4px",
                fontSize: "12px",
                color: "var(--text-secondary)",
              }}
            >
              <ArrowLeft size={13} />
              <span>{unit.group_slug}</span>
            </Link>
          </div>
          <h1 style={{ margin: "0 0 8px", fontSize: "16px", fontWeight: 600, letterSpacing: "-0.015em" }}>
            {unit.title}
          </h1>
          <div style={{ display: "flex", gap: "5px", flexWrap: "wrap", alignItems: "center" }}>
            <StatusBadge status={progress.status} />
            <FrequencyBadge frequency={unit.frequency} />
            <DifficultyBadge difficulty={unit.difficulty} />
            {unit.track_id === "byo-db" && <PriorityBadge priority={unit.priority} />}
            <InterviewACBadge active={progress.interview_ac} />
            <ListBadges lists={unit.lists} />
          </div>
        </div>

        {/* 4 tab chữ gạch chân gọn */}
        <div
          style={{
            display: "flex",
            alignItems: "center",
            padding: "0 8px",
            borderBottom: "1px solid var(--border-hairline)",
            overflowX: "auto",
            flexShrink: 0,
          }}
        >
          {leftTabButton("statement", "Đề bài")}
          {leftTabButton(
            "hints",
            unit.hints_enabled ? `Gợi ý (${attempt.max_hint_level}/${unit.hint_count})` : "Gợi ý",
          )}
          {leftTabButton("solution", "Trực quan & Lời giải")}
          {leftTabButton("notes", "Ghi chú")}
        </div>

        {/* Nội dung cột trái */}
        <div style={{ flex: 1, overflowY: "auto", padding: "14px 16px" }}>
          {leftTab === "statement" && (
            <div style={{ display: "flex", flexDirection: "column", gap: "14px" }}>
              {ws.missing_prerequisites.length > 0 && (
                <div
                  style={{
                    padding: "12px",
                    borderRadius: "8px",
                    border: "1px solid var(--status-warn)",
                    background: "var(--status-warn-soft)",
                    fontSize: "12.5px",
                  }}
                >
                  <div style={{ display: "flex", alignItems: "center", gap: "6px", fontWeight: 600, color: "var(--status-warn)", marginBottom: "4px" }}>
                    <AlertTriangle size={14} />
                    <span>Thiếu file nền từ mốc trước</span>
                  </div>
                  <p style={{ margin: "0 0 8px", color: "var(--text-primary)" }}>
                    Workspace hiện thiếu:{" "}
                    <code className="font-mono">{ws.missing_prerequisites.join(", ")}</code>. Bạn có
                    thể nạp khung chuẩn từ mốc trước (tự động sao lưu code hiện có vào thư mục backups).
                  </p>
                  <button
                    type="button"
                    onClick={() => baselineDialogRef.current?.showModal()}
                    style={{
                      padding: "5px 10px",
                      borderRadius: "5px",
                      border: "none",
                      background: "var(--accent)",
                      color: "var(--accent-text)",
                      fontSize: "12px",
                      fontWeight: 600,
                    }}
                  >
                    Nạp khung chuẩn (Baseline)
                  </button>
                </div>
              )}

              {backupNotice && (
                <div
                  style={{
                    padding: "8px 10px",
                    borderRadius: "6px",
                    background: "var(--status-ok-soft)",
                    color: "var(--status-ok)",
                    fontSize: "12px",
                  }}
                >
                  {backupNotice}
                </div>
              )}

              <MarkdownView content={unit.statement_md} />

              {unit.examples.length > 0 && (
                <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
                  <h3 style={{ margin: 0, fontSize: "13.5px", fontWeight: 600 }}>Ví dụ</h3>
                  {unit.examples.map((ex, i) => (
                    <div
                      key={i}
                      style={{
                        padding: "10px 12px",
                        borderRadius: "6px",
                        background: "var(--bg-elevated)",
                        border: "1px solid var(--border-hairline)",
                        fontSize: "12.5px",
                      }}
                    >
                      <div className="font-mono">
                        <strong>Đầu vào:</strong> {ex.input}
                      </div>
                      <div className="font-mono" style={{ marginTop: "3px" }}>
                        <strong>Đầu ra:</strong> {ex.output}
                      </div>
                      {ex.explanation && (
                        <div style={{ marginTop: "4px", color: "var(--text-secondary)" }}>
                          {ex.explanation}
                        </div>
                      )}
                    </div>
                  ))}
                </div>
              )}

              {unit.constraints.length > 0 && (
                <div>
                  <h3 style={{ margin: "0 0 6px", fontSize: "13.5px", fontWeight: 600 }}>Ràng buộc</h3>
                  <ul style={{ margin: 0, paddingLeft: "18px", fontSize: "13px", color: "var(--text-secondary)" }}>
                    {unit.constraints.map((c, i) => (
                      <li key={i} className="font-mono" style={{ marginBottom: "3px", fontSize: "12.5px" }}>
                        {c}
                      </li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          )}

          {leftTab === "hints" && (
            <HintLadder
              hintCount={unit.hint_count}
              hintsEnabled={unit.hints_enabled}
              attempt={attempt}
              interviewMode={interviewMode}
              onUnlockHint={async (level) => {
                const res = await api.unlockHint(unit.slug, level);
                setWs((prev) => (prev ? { ...prev, active_attempt: res.active_attempt } : prev));
              }}
              onExitInterviewAndUnlock={async (level) => {
                setInterviewMode(false);
                const res = await api.unlockHint(unit.slug, level);
                setWs((prev) => (prev ? { ...prev, active_attempt: res.active_attempt } : prev));
              }}
            />
          )}

          {leftTab === "solution" && (
            <div style={{ display: "flex", flexDirection: "column", gap: "18px" }}>
              {/* Khối trên: Pattern Visualizer luôn mở không phạt peeked */}
              {ws.group_visualizer && (
                <div>
                  <div style={{ fontSize: "12px", fontWeight: 600, color: "var(--accent)", marginBottom: "8px" }}>
                    TRỰC QUAN HÓA PATTERN (KHÔNG TÍNH PEEKED)
                  </div>
                  <VisualizerRegistry spec={ws.group_visualizer} />
                </div>
              )}

              {/* Khối dưới: Lời giải Go chuẩn khóa sau <dialog> xác nhận */}
              <div>
                <div style={{ fontSize: "12px", fontWeight: 600, color: "var(--text-secondary)", marginBottom: "8px" }}>
                  LỜI GIẢI GO CHUẨN & PHÂN TÍCH
                </div>
                {attempt.solution_unlocked ? (
                  <div style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
                    {attempt.explanation_md && <MarkdownView content={attempt.explanation_md} />}
                    {attempt.solution_files?.map((sf) => (
                      <div key={sf.name}>
                        <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-muted)", marginBottom: "4px" }}>
                          {sf.name}
                        </div>
                        <pre
                          className="font-mono"
                          style={{
                            margin: 0,
                            padding: "12px",
                            borderRadius: "8px",
                            background: "var(--bg-elevated)",
                            border: "1px solid var(--border-hairline)",
                            overflowX: "auto",
                            fontSize: "12px",
                          }}
                        >
                          {sf.content}
                        </pre>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div
                    style={{
                      padding: "16px",
                      borderRadius: "8px",
                      border: "1px solid var(--border-hairline)",
                      background: "var(--bg-elevated)",
                    }}
                  >
                    <div style={{ display: "flex", alignItems: "center", gap: "8px", fontWeight: 600, marginBottom: "6px" }}>
                      <Lock size={14} style={{ color: "var(--text-muted)" }} />
                      <span>Lời giải chuẩn đang được che</span>
                    </div>
                    <p style={{ margin: "0 0 12px", fontSize: "13px", color: "var(--text-secondary)" }}>
                      {attempt.passed_in_attempt
                        ? "Bạn đã vượt qua TestAll nên mở lời giải để đối chiếu không ảnh hưởng tới lịch ôn SRS."
                        : "Mở lời giải trước khi vượt qua TestAll sẽ đánh dấu bài là Cần ôn lại (peeked) để hệ thống nhắc bạn làm lại vào ngày mai."}
                    </p>
                    <button
                      type="button"
                      onClick={() => solutionDialogRef.current?.showModal()}
                      style={{
                        padding: "6px 12px",
                        borderRadius: "6px",
                        border: "1px solid var(--border-hairline)",
                        background: "var(--bg-surface)",
                        color: "var(--text-primary)",
                        fontSize: "12.5px",
                        fontWeight: 500,
                      }}
                    >
                      Mở lời giải Go chuẩn
                    </button>
                  </div>
                )}
              </div>
            </div>
          )}

          {leftTab === "notes" && (
            <div style={{ display: "flex", flexDirection: "column", gap: "12px" }}>
              <div style={{ fontSize: "13px", color: "var(--text-secondary)" }}>
                Ghi chú chốt tư duy cá nhân cho bài này:
              </div>
              {progress.complexity_time || progress.complexity_space ? (
                <div className="font-mono" style={{ fontSize: "12.5px", color: "var(--accent)" }}>
                  Time: {progress.complexity_time || "—"} · Space: {progress.complexity_space || "—"}
                </div>
              ) : null}
              <div
                style={{
                  padding: "12px",
                  borderRadius: "8px",
                  border: "1px solid var(--border-hairline)",
                  background: "var(--bg-elevated)",
                  whiteSpace: "pre-wrap",
                  fontSize: "13px",
                  minHeight: "80px",
                }}
              >
                {progress.reflection_note || "Chưa có ghi chú nào. Hãy nộp bài và lưu chốt tư duy."}
              </div>
              {attempt.passed_in_attempt && (
                <button
                  type="button"
                  onClick={() => setReflectionOpen(true)}
                  style={{
                    alignSelf: "flex-start",
                    padding: "6px 12px",
                    borderRadius: "6px",
                    border: "1px solid var(--border-hairline)",
                    background: "var(--bg-surface)",
                    color: "var(--text-primary)",
                    fontSize: "12.5px",
                  }}
                >
                  Cập nhật bảng Chốt tư duy
                </button>
              )}
            </div>
          )}
        </div>
      </aside>

      {/* Thanh kéo thay đổi kích thước 2 cột */}
      <div
        role="separator"
        aria-orientation="vertical"
        aria-label="Kéo để thay đổi kích thước khung đề bài và editor"
        onMouseDown={startResize}
        style={{
          width: "4px",
          cursor: "col-resize",
          background: "transparent",
          flexShrink: 0,
        }}
      />

      {/* Cột phải 58%: Toolbar + CodeMirror + Reflection + TestConsole */}
      <section style={{ flex: 1, display: "flex", flexDirection: "column", minWidth: 0, minHeight: 0 }}>
        <EditorToolbar
          files={files}
          activeFileName={activeFile.name}
          onSelectFile={setActiveFileName}
          interviewMode={interviewMode}
          onToggleInterviewMode={() => setInterviewMode((m) => !m)}
          vimMode={prefs.vim_mode}
          onToggleVimMode={() => onUpdatePrefs({ vim_mode: !prefs.vim_mode })}
          lspStatus={lspStatus}
          showBaselineButton={unit.workspace_group !== ""}
          onOpenBaseline={() => baselineDialogRef.current?.showModal()}
          onFormat={handleFormat}
          onReset={handleReset}
          onRun={handleRunSample}
          onSubmit={handleSubmit}
          running={running}
          savedLabel={savedLabel}
        />

        <GoEditor
          file={activeFile}
          theme={prefs.theme}
          fontSize={prefs.font_size}
          vimMode={prefs.vim_mode}
          interviewMode={interviewMode}
          compileErrors={runResult?.compile_errors ?? []}
          onChange={handleFileChange}
          onLspStatusChange={setLspStatus}
        />

        <ReflectionDrawer
          open={reflectionOpen}
          srsEnabled={unit.srs_enabled}
          attempt={attempt}
          progress={progress}
          complexityOptions={unit.complexity_options}
          onClose={() => setReflectionOpen(false)}
          onSubmit={async (payload) => {
            const res = await api.reflect(unit.slug, payload);
            setWs((prev) =>
              prev
                ? {
                    ...prev,
                    progress: res.progress,
                  }
                : prev,
            );
          }}
        />

        <TestConsole
          result={runResult}
          submissions={ws.submissions}
          sampleCustomInput={unit.sample_custom_input}
          supportsCustom={unit.track_id === "dsa" && unit.group_slug !== "go-toolkit"}
          running={running}
          onRunCustom={handleRunCustom}
        />
      </section>

      {/* Dialog xác nhận mở lời giải chuẩn */}
      <dialog ref={solutionDialogRef} className="nc-dialog">
        <div style={{ padding: "20px" }}>
          <h3 style={{ margin: "0 0 8px", fontSize: "15px", fontWeight: 600 }}>
            Xác nhận mở lời giải Go chuẩn
          </h3>
          <p style={{ margin: "0 0 16px", fontSize: "13px", color: "var(--text-secondary)" }}>
            {attempt.passed_in_attempt
              ? "Bạn đã vượt qua TestAll nên việc xem lời giải chuẩn sẽ không tính là peeked."
              : "Bạn chưa vượt qua TestAll. Mở lời giải ngay bây giờ sẽ ghi nhận trạng thái peeked bền vững cho lượt giải này và đặt lịch ôn lại vào ngày mai."}
          </p>
          <div style={{ display: "flex", justifyContent: "flex-end", gap: "8px" }}>
            <button
              type="button"
              onClick={() => solutionDialogRef.current?.close()}
              style={{
                padding: "7px 12px",
                borderRadius: "6px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-elevated)",
                color: "var(--text-primary)",
                fontSize: "13px",
              }}
            >
              Hủy
            </button>
            <button
              type="button"
              onClick={async () => {
                solutionDialogRef.current?.close();
                const res = await api.unlockSolution(unit.slug);
                setWs((prev) => (prev ? { ...prev, active_attempt: res.active_attempt } : prev));
              }}
              style={{
                padding: "7px 12px",
                borderRadius: "6px",
                border: "none",
                background: "var(--accent)",
                color: "var(--accent-text)",
                fontSize: "13px",
                fontWeight: 600,
              }}
            >
              Mở lời giải
            </button>
          </div>
        </div>
      </dialog>

      {/* Dialog xác nhận nạp Baseline có sao lưu */}
      <dialog ref={baselineDialogRef} className="nc-dialog">
        <div style={{ padding: "20px" }}>
          <h3 style={{ margin: "0 0 8px", fontSize: "15px", fontWeight: 600 }}>
            Nạp khung chuẩn (Baseline) có sao lưu?
          </h3>
          <p style={{ margin: "0 0 16px", fontSize: "13px", color: "var(--text-secondary)" }}>
            Hệ thống sẽ <strong>sao lưu toàn bộ mã nguồn hiện có</strong> vào thư mục{" "}
            <code className="font-mono">backups/</code> trước khi nạp trạng thái hoàn chỉnh của mốc
            trước cộng khung khởi đầu của mốc này.
          </p>
          <div style={{ display: "flex", justifyContent: "flex-end", gap: "8px" }}>
            <button
              type="button"
              onClick={() => baselineDialogRef.current?.close()}
              style={{
                padding: "7px 12px",
                borderRadius: "6px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-elevated)",
                color: "var(--text-primary)",
                fontSize: "13px",
              }}
            >
              Hủy
            </button>
            <button
              type="button"
              onClick={async () => {
                baselineDialogRef.current?.close();
                await handleReset();
                await loadUnit();
              }}
              style={{
                padding: "7px 12px",
                borderRadius: "6px",
                border: "none",
                background: "var(--accent)",
                color: "var(--accent-text)",
                fontSize: "13px",
                fontWeight: 600,
              }}
            >
              Sao lưu & Nạp khung chuẩn
            </button>
          </div>
        </div>
      </dialog>
    </div>
  );
}
