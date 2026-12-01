import { useEffect, useState } from "react";
import { Clock, Play, RotateCcw, Send, Shield, Wand2 } from "lucide-react";
import type { EditorFileDTO } from "../api/types";

interface EditorToolbarProps {
  files: EditorFileDTO[];
  activeFileName: string;
  onSelectFile: (name: string) => void;
  interviewMode: boolean;
  onToggleInterviewMode: () => void;
  vimMode: boolean;
  onToggleVimMode: () => void;
  lspStatus: "off" | "connecting" | "connected" | "disconnected";
  showBaselineButton: boolean;
  onOpenBaseline: () => void;
  onFormat: () => void;
  onReset: () => void;
  onRun: () => void;
  onSubmit: () => void;
  running: boolean;
  savedLabel?: string;
}

function formatElapsed(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

export function EditorToolbar({
  files,
  activeFileName,
  onSelectFile,
  interviewMode,
  onToggleInterviewMode,
  vimMode,
  onToggleVimMode,
  lspStatus,
  showBaselineButton,
  onOpenBaseline,
  onFormat,
  onReset,
  onRun,
  onSubmit,
  running,
  savedLabel,
}: EditorToolbarProps) {
  // Đồng hồ bấm xuôi ẩn mặc định; người dùng bấm để bật/tạm dừng, tuyệt đối không đếm ngược đỏ.
  const [timerVisible, setTimerVisible] = useState(false);
  const [timerRunning, setTimerRunning] = useState(false);
  const [elapsedSec, setElapsedSec] = useState(0);

  useEffect(() => {
    if (!timerRunning) return;
    const id = window.setInterval(() => {
      setElapsedSec((prev) => prev + 1);
    }, 1000);
    return () => window.clearInterval(id);
  }, [timerRunning]);

  const showTabs = files.length > 1;
  const activeFile = files.find((f) => f.name === activeFileName) ?? files[0];

  const toolBtnStyle = (active = false): React.CSSProperties => ({
    display: "inline-flex",
    alignItems: "center",
    gap: "5px",
    padding: "3px 8px",
    borderRadius: "5px",
    border: "1px solid var(--border-hairline)",
    background: active ? "var(--accent-soft)" : "transparent",
    color: active ? "var(--accent)" : "var(--text-secondary)",
    fontSize: "12px",
    fontWeight: 500,
    whiteSpace: "nowrap",
  });

  return (
    <div style={{ flexShrink: 0, borderBottom: "1px solid var(--border-hairline)", background: "var(--bg-surface)" }}>
      {/* Thanh công cụ chính 36px */}
      <div
        style={{
          minHeight: "36px",
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          gap: "8px",
          padding: "4px 10px",
          flexWrap: "wrap",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: "8px", minWidth: 0 }}>
          {!showTabs && activeFile && (
            <span
              className="font-mono"
              style={{ fontSize: "12.5px", fontWeight: 500, color: "var(--text-primary)" }}
            >
              {activeFile.name}
            </span>
          )}

          <button
            type="button"
            id="nc-interview-toggle"
            onClick={onToggleInterviewMode}
            title="Chuyển giữa Practice (có gopls gợi ý) và Interview (tắt hoàn toàn LSP và snippet)"
            style={toolBtnStyle(interviewMode)}
          >
            <Shield size={13} />
            <span>{interviewMode ? "Interview" : "Practice"}</span>
          </button>

          {!interviewMode && (
            <span
              style={{
                fontSize: "11px",
                color:
                  lspStatus === "connected"
                    ? "var(--status-ok)"
                    : lspStatus === "connecting"
                      ? "var(--text-muted)"
                      : "var(--text-muted)",
              }}
            >
              {lspStatus === "connected"
                ? "gopls: sẵn sàng"
                : lspStatus === "connecting"
                  ? "gopls: đang nối..."
                  : "gopls: ngoại tuyến"}
            </span>
          )}

          <button type="button" onClick={onToggleVimMode} style={toolBtnStyle(vimMode)}>
            Vim
          </button>

          <button
            type="button"
            onClick={onFormat}
            disabled={activeFile?.is_reference}
            title="Định dạng Go (Cmd/Ctrl+S)"
            style={toolBtnStyle()}
          >
            <Wand2 size={12} />
            <span>Format</span>
          </button>

          <button
            type="button"
            onClick={onReset}
            title="Khôi phục mã nguồn khởi đầu của bài"
            style={toolBtnStyle()}
          >
            <RotateCcw size={12} />
            <span>Reset</span>
          </button>

          {showBaselineButton && (
            <button
              type="button"
              id="nc-baseline-btn"
              onClick={onOpenBaseline}
              style={toolBtnStyle()}
            >
              Nạp khung chuẩn
            </button>
          )}
        </div>

        <div style={{ display: "flex", alignItems: "center", gap: "6px" }}>
          {savedLabel && (
            <span style={{ fontSize: "11px", color: "var(--text-muted)" }}>{savedLabel}</span>
          )}

          <button
            type="button"
            onClick={() => {
              if (!timerVisible) {
                setTimerVisible(true);
                setTimerRunning(true);
              } else {
                setTimerRunning((r) => !r);
              }
            }}
            onDoubleClick={() => {
              setElapsedSec(0);
              setTimerRunning(false);
              setTimerVisible(false);
            }}
            title="Bấm để bật/tạm dừng đồng hồ bấm xuôi (nháy đúp để ẩn)"
            style={toolBtnStyle(timerRunning)}
          >
            <Clock size={12} />
            {timerVisible && <span className="font-mono">{formatElapsed(elapsedSec)}</span>}
          </button>

          <button
            type="button"
            id="nc-run-btn"
            disabled={running}
            onClick={onRun}
            title="Chạy test mẫu (Cmd/Ctrl+Enter)"
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: "5px",
              padding: "4px 10px",
              borderRadius: "5px",
              border: "1px solid var(--border-hairline)",
              background: "var(--bg-elevated)",
              color: "var(--text-primary)",
              fontSize: "12.5px",
              fontWeight: 500,
            }}
          >
            <Play size={12} />
            <span>{running ? "Đang chạy..." : "Chạy thử"}</span>
          </button>

          <button
            type="button"
            id="nc-submit-btn"
            disabled={running}
            onClick={onSubmit}
            title="Chạy toàn bộ bộ test & chấm bài (Cmd/Ctrl+Shift+Enter)"
            style={{
              display: "inline-flex",
              alignItems: "center",
              gap: "5px",
              padding: "4px 12px",
              borderRadius: "5px",
              border: "none",
              background: "var(--accent)",
              color: "var(--accent-text)",
              fontSize: "12.5px",
              fontWeight: 600,
            }}
          >
            <Send size={12} />
            <span>Nộp bài</span>
          </button>
        </div>
      </div>

      {/* Thanh tab đa file tự động hiện khi > 1 file */}
      {showTabs && (
        <div
          role="tablist"
          aria-label="Danh sách file mã nguồn"
          style={{
            display: "flex",
            alignItems: "center",
            gap: "2px",
            padding: "0 8px",
            borderTop: "1px solid var(--border-hairline)",
            overflowX: "auto",
            background: "var(--bg-canvas)",
          }}
        >
          {files.map((f) => {
            const active = f.name === activeFile?.name;
            return (
              <button
                key={f.name}
                type="button"
                role="tab"
                aria-selected={active}
                onClick={() => onSelectFile(f.name)}
                className="font-mono"
                style={{
                  padding: "6px 10px",
                  border: "none",
                  borderBottom: active ? "2px solid var(--accent)" : "2px solid transparent",
                  background: active ? "var(--bg-surface)" : "transparent",
                  color: active ? "var(--text-primary)" : "var(--text-secondary)",
                  fontSize: "12px",
                  display: "inline-flex",
                  alignItems: "center",
                  gap: "6px",
                  whiteSpace: "nowrap",
                }}
              >
                <span>{f.name}</span>
                {f.is_reference && (
                  <span
                    style={{
                      fontFamily: "var(--font-sans)",
                      fontSize: "10.5px",
                      padding: "0 5px",
                      borderRadius: "3px",
                      background: "var(--bg-elevated)",
                      color: "var(--text-muted)",
                      border: "1px solid var(--border-hairline)",
                    }}
                  >
                    Chỉ đọc
                  </span>
                )}
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
