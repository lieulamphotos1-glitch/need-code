import { useState, type ReactNode } from "react";
import { Play } from "lucide-react";
import type { RunResultDTO, SubmissionSummaryDTO } from "../api/types";
import { StructurePreview } from "../visualizers/StructurePreview";

interface TestConsoleProps {
  result: RunResultDTO | null;
  submissions: SubmissionSummaryDTO[];
  sampleCustomInput: string;
  supportsCustom: boolean;
  running: boolean;
  onRunCustom: (customInput: string) => void;
  liveTraceSlot?: ReactNode;
}

function formatBytes(b: number): string {
  if (!b) return "0 B";
  if (b < 1024) return `${b} B`;
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB`;
  return `${(b / (1024 * 1024)).toFixed(2)} MB`;
}

export function TestConsole({
  result,
  submissions,
  sampleCustomInput,
  supportsCustom,
  running,
  onRunCustom,
  liveTraceSlot,
}: TestConsoleProps) {
  const [tab, setTab] = useState<"result" | "custom" | "trace" | "history">("result");
  const [customInput, setCustomInput] = useState(sampleCustomInput || "");
  const [selectedCaseId, setSelectedCaseId] = useState<string>("");

  const traceCount = result?.trace_frames?.length ?? 0;
  const activeCase =
    result?.cases.find((c) => c.case_id === selectedCaseId) ?? result?.cases[0] ?? null;

  const tabBtn = (
    id: "result" | "custom" | "trace" | "history",
    label: string,
    visible = true,
  ) => {
    if (!visible) return null;
    const active = tab === id;
    return (
      <button
        key={id}
        type="button"
        onClick={() => setTab(id)}
        style={{
          padding: "7px 11px",
          border: "none",
          borderBottom: active ? "2px solid var(--accent)" : "2px solid transparent",
          background: "transparent",
          color: active ? "var(--text-primary)" : "var(--text-secondary)",
          fontSize: "12.5px",
          fontWeight: active ? 600 : 500,
        }}
      >
        {label}
      </button>
    );
  };

  return (
    <div
      style={{
        height: "250px",
        flexShrink: 0,
        display: "flex",
        flexDirection: "column",
        borderTop: "1px solid var(--border-hairline)",
        background: "var(--bg-surface)",
      }}
    >
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          padding: "0 10px",
          borderBottom: "1px solid var(--border-hairline)",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: "4px" }}>
          {tabBtn("result", "Kết quả")}
          {tabBtn("custom", "Test tùy chỉnh", supportsCustom)}
          {tabBtn(
            "trace",
            traceCount > 0 ? `Trực quan sống (${traceCount})` : "Trực quan sống",
          )}
          {tabBtn("history", `Lịch sử nộp (${submissions.length})`)}
        </div>

        {result && (
          <div style={{ display: "flex", alignItems: "center", gap: "10px", fontSize: "12px" }}>
            <span
              style={{
                fontWeight: 600,
                color: result.passed ? "var(--status-ok)" : "var(--status-err)",
              }}
            >
              {result.passed
                ? `Đạt ${result.passed_count}/${result.total_count}`
                : result.compile_errors.length > 0
                  ? `Lỗi biên dịch (${result.compile_errors.length})`
                  : result.timed_out
                    ? `Quá thời gian (${result.passed_count}/${result.total_count})`
                    : `Chưa đạt (${result.passed_count}/${result.total_count})`}
            </span>
            <span className="font-mono" style={{ color: "var(--text-muted)" }}>
              {result.runtime_ms.toFixed(1)} ms · {formatBytes(result.alloc_bytes)}
            </span>
          </div>
        )}
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "10px 12px" }}>
        {tab === "result" && (
          <>
            {!result ? (
              <div style={{ color: "var(--text-muted)", fontSize: "13px" }}>
                Nhấn <strong>Chạy thử</strong> (Cmd/Ctrl+Enter) hoặc <strong>Nộp bài</strong>{" "}
                (Cmd/Ctrl+Shift+Enter) để xem kết quả kiểm thử.
              </div>
            ) : result.compile_errors.length > 0 ? (
              <div style={{ display: "flex", flexDirection: "column", gap: "6px" }}>
                {result.compile_errors.map((ce, i) => (
                  <div
                    key={i}
                    className="font-mono"
                    style={{
                      padding: "8px 10px",
                      borderRadius: "6px",
                      background: "var(--status-err-soft)",
                      color: "var(--status-err)",
                      fontSize: "12px",
                    }}
                  >
                    {ce.file}:{ce.line}:{ce.column}: {ce.message}
                  </div>
                ))}
              </div>
            ) : result.cases.length === 0 ? (
              <pre
                className="font-mono"
                style={{
                  margin: 0,
                  fontSize: "12px",
                  color: "var(--status-err)",
                  whiteSpace: "pre-wrap",
                }}
              >
                {result.raw_output || "Không có test case nào được chạy."}
              </pre>
            ) : (
              <div style={{ display: "flex", flexDirection: "column", gap: "10px" }}>
                <div style={{ display: "flex", flexWrap: "wrap", gap: "6px" }}>
                  {result.cases.map((c) => {
                    const active = activeCase?.case_id === c.case_id;
                    const color =
                      c.status === "pass"
                        ? "var(--status-ok)"
                        : c.status === "tle"
                          ? "var(--status-warn)"
                          : "var(--status-err)";
                    return (
                      <button
                        key={c.case_id}
                        type="button"
                        onClick={() => setSelectedCaseId(c.case_id)}
                        style={{
                          padding: "4px 9px",
                          borderRadius: "5px",
                          border: active
                            ? `1px solid ${color}`
                            : "1px solid var(--border-hairline)",
                          background: active ? "var(--bg-elevated)" : "transparent",
                          color,
                          fontSize: "12px",
                          fontWeight: 500,
                        }}
                      >
                        {c.name} ({c.status.toUpperCase()})
                      </button>
                    );
                  })}
                </div>

                {activeCase && (
                  <div
                    style={{
                      display: "grid",
                      gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))",
                      gap: "8px",
                      fontSize: "12.5px",
                    }}
                  >
                    {activeCase.input_display && (
                      <div
                        style={{
                          padding: "8px 10px",
                          borderRadius: "6px",
                          background: "var(--bg-elevated)",
                          border: "1px solid var(--border-hairline)",
                        }}
                      >
                        <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "3px" }}>
                          Đầu vào
                        </div>
                        <div className="font-mono" style={{ wordBreak: "break-word" }}>
                          {activeCase.input_display}
                        </div>
                      </div>
                    )}
                    {activeCase.expected_display && (
                      <div
                        style={{
                          padding: "8px 10px",
                          borderRadius: "6px",
                          background: "var(--bg-elevated)",
                          border: "1px solid var(--border-hairline)",
                        }}
                      >
                        <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "3px" }}>
                          Kỳ vọng
                        </div>
                        <div className="font-mono" style={{ wordBreak: "break-word" }}>
                          {activeCase.expected_display}
                        </div>
                      </div>
                    )}
                    {activeCase.actual_display && (
                      <div
                        style={{
                          padding: "8px 10px",
                          borderRadius: "6px",
                          background: "var(--bg-elevated)",
                          border: "1px solid var(--border-hairline)",
                        }}
                      >
                        <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "3px" }}>
                          Thực tế ({activeCase.duration_ms.toFixed(2)} ms)
                        </div>
                        <div className="font-mono" style={{ wordBreak: "break-word" }}>
                          {activeCase.actual_display}
                        </div>
                      </div>
                    )}
                  </div>
                )}

                {activeCase &&
                  activeCase.render_hint &&
                  activeCase.render_hint !== "default" && (
                    <StructurePreview
                      renderHint={activeCase.render_hint}
                      expectedDisplay={activeCase.expected_display}
                      actualDisplay={activeCase.actual_display}
                    />
                  )}

                {activeCase?.error && (
                  <div
                    className="font-mono"
                    style={{
                      padding: "8px 10px",
                      borderRadius: "6px",
                      background: "var(--status-err-soft)",
                      color: "var(--status-err)",
                      fontSize: "12px",
                      whiteSpace: "pre-wrap",
                    }}
                  >
                    {activeCase.error}
                  </div>
                )}

                {activeCase?.stdout && (
                  <div
                    style={{
                      padding: "8px 10px",
                      borderRadius: "6px",
                      background: "var(--bg-elevated)",
                      border: "1px solid var(--border-hairline)",
                    }}
                  >
                    <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "3px" }}>
                      Stdout
                    </div>
                    <pre className="font-mono" style={{ margin: 0, fontSize: "12px", whiteSpace: "pre-wrap" }}>
                      {activeCase.stdout}
                    </pre>
                  </div>
                )}
              </div>
            )}
          </>
        )}

        {tab === "custom" && supportsCustom && (
          <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
            <label
              htmlFor="nc-custom-input"
              style={{ fontSize: "12px", color: "var(--text-secondary)" }}
            >
              Đầu vào JSON cho TestCustom (hệ thống tự chạy lời giải chuẩn làm oracle đối chiếu):
            </label>
            <textarea
              id="nc-custom-input"
              value={customInput}
              onChange={(e) => setCustomInput(e.target.value)}
              rows={5}
              className="font-mono"
              style={{
                width: "100%",
                padding: "8px 10px",
                borderRadius: "6px",
                border: "1px solid var(--border-hairline)",
                background: "var(--bg-elevated)",
                color: "var(--text-primary)",
                fontSize: "12.5px",
                resize: "vertical",
              }}
            />
            <div>
              <button
                type="button"
                disabled={running}
                onClick={() => {
                  setTab("result");
                  onRunCustom(customInput);
                }}
                style={{
                  display: "inline-flex",
                  alignItems: "center",
                  gap: "6px",
                  padding: "6px 12px",
                  borderRadius: "6px",
                  border: "none",
                  background: "var(--accent)",
                  color: "var(--accent-text)",
                  fontSize: "12.5px",
                  fontWeight: 600,
                }}
              >
                <Play size={12} />
                <span>Chạy Test tùy chỉnh</span>
              </button>
            </div>
          </div>
        )}

        {tab === "trace" && (
          <div>
            {liveTraceSlot ?? (
              <div style={{ color: "var(--text-muted)", fontSize: "13px" }}>
                {traceCount > 0
                  ? `Đã ghi nhận ${traceCount} frame trực quan sống.`
                  : "Chưa có frame trace từ lượt chạy gần nhất."}
              </div>
            )}
          </div>
        )}

        {tab === "history" && (
          <div>
            {submissions.length === 0 ? (
              <div style={{ color: "var(--text-muted)", fontSize: "13px" }}>
                Chưa có lượt nộp bài nào cho đơn vị này.
              </div>
            ) : (
              <table style={{ width: "100%", borderCollapse: "collapse", fontSize: "12.5px" }}>
                <thead>
                  <tr style={{ textAlign: "left", color: "var(--text-muted)" }}>
                    <th style={{ padding: "4px 6px" }}>Kết quả</th>
                    <th style={{ padding: "4px 6px" }}>Số case</th>
                    <th style={{ padding: "4px 6px" }}>Thời gian</th>
                    <th style={{ padding: "4px 6px" }}>Chế độ</th>
                    <th style={{ padding: "4px 6px" }}>Thời điểm</th>
                  </tr>
                </thead>
                <tbody>
                  {submissions.map((s) => (
                    <tr
                      key={s.id}
                      style={{ borderTop: "1px solid var(--border-hairline)" }}
                    >
                      <td
                        style={{
                          padding: "6px",
                          fontWeight: 600,
                          color: s.passed ? "var(--status-ok)" : "var(--status-err)",
                        }}
                      >
                        {s.passed ? "Đạt" : "Chưa đạt"}
                      </td>
                      <td className="font-mono" style={{ padding: "6px" }}>
                        {s.passed_count}/{s.total_count}
                      </td>
                      <td className="font-mono" style={{ padding: "6px" }}>
                        {s.runtime_ms.toFixed(1)} ms
                      </td>
                      <td style={{ padding: "6px", color: "var(--text-secondary)" }}>
                        {s.interview_mode ? "Interview" : "Practice"}
                      </td>
                      <td className="font-mono" style={{ padding: "6px", color: "var(--text-muted)" }}>
                        {s.created_at.replace("T", " ").slice(0, 19)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
