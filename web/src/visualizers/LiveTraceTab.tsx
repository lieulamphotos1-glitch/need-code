import { useMemo, useState } from "react";
import type { TraceFrameDTO } from "../api/types";
import { StepperControls } from "./StepperControls";
import { renderEngineVisual } from "./VisualizerRegistry";

interface LiveTraceTabProps {
  frames: TraceFrameDTO[];
}

export function LiveTraceTab({ frames }: LiveTraceTabProps) {
  const [selectedCase, setSelectedCase] = useState<string>("__all__");
  const [stepIdx, setStepIdx] = useState(0);

  const caseIds = useMemo(() => {
    const seen = new Set<string>();
    const out: string[] = [];
    for (const f of frames) {
      const id = f.case_id || "(chung)";
      if (!seen.has(id)) {
        seen.add(id);
        out.push(id);
      }
    }
    return out;
  }, [frames]);

  const filtered = useMemo(() => {
    if (selectedCase === "__all__") return frames;
    return frames.filter((f) => (f.case_id || "(chung)") === selectedCase);
  }, [frames, selectedCase]);

  if (frames.length === 0) {
    return (
      <div style={{ color: "var(--text-muted)", fontSize: "13px" }}>
        Chưa có dữ liệu trực quan sống từ lượt chạy này. Các mốc B+Tree/KV hoặc lời giải có gọi{" "}
        <code className="font-mono">trace.BNode</code> / <code className="font-mono">trace.BTree</code> /{" "}
        <code className="font-mono">trace.Vars</code> sẽ hiển thị từng bước trực tiếp tại đây.
      </div>
    );
  }

  const safeIdx = Math.min(stepIdx, Math.max(0, filtered.length - 1));
  const current = filtered[safeIdx];

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
      {caseIds.length > 1 && (
        <div style={{ display: "flex", alignItems: "center", gap: "8px", fontSize: "12px" }}>
          <span style={{ color: "var(--text-secondary)" }}>Lọc theo test case:</span>
          <select
            value={selectedCase}
            onChange={(e) => {
              setSelectedCase(e.target.value);
              setStepIdx(0);
            }}
            style={{
              padding: "4px 8px",
              borderRadius: "5px",
              border: "1px solid var(--border-hairline)",
              background: "var(--bg-elevated)",
              color: "var(--text-primary)",
              fontSize: "12px",
            }}
          >
            <option value="__all__">Tất cả ({frames.length} frame)</option>
            {caseIds.map((cid) => (
              <option key={cid} value={cid}>
                {cid}
              </option>
            ))}
          </select>
        </div>
      )}

      {current && (
        <>
          <StepperControls
            title={`Frame #${current.seq} · ${current.case_id || "runtime"}`}
            stepCount={filtered.length}
            stepIndex={safeIdx}
            stepLabel={current.label}
            onStepChange={setStepIdx}
          />
          <div
            style={{
              padding: "10px",
              borderRadius: "6px",
              background: "var(--bg-elevated)",
              border: "1px solid var(--border-hairline)",
            }}
          >
            {renderEngineVisual(current.engine, current.state)}
          </div>
        </>
      )}
    </div>
  );
}
