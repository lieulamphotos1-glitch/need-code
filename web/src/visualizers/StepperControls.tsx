import { useEffect, useState } from "react";
import { ChevronLeft, ChevronRight, Pause, Play, RotateCcw } from "lucide-react";

interface StepperControlsProps {
  title: string;
  stepCount: number;
  stepIndex: number;
  stepLabel?: string;
  stepDescription?: string;
  onStepChange: (nextIndex: number) => void;
}

export function StepperControls({
  title,
  stepCount,
  stepIndex,
  stepLabel,
  stepDescription,
  onStepChange,
}: StepperControlsProps) {
  const [playing, setPlaying] = useState(false);

  useEffect(() => {
    if (!playing || stepCount <= 1) return;
    const id = window.setInterval(() => {
      onStepChange(stepIndex + 1 >= stepCount ? 0 : stepIndex + 1);
    }, 1100);
    return () => window.clearInterval(id);
  }, [playing, stepCount, stepIndex, onStepChange]);

  const btnStyle: React.CSSProperties = {
    display: "inline-flex",
    alignItems: "center",
    gap: "4px",
    padding: "4px 8px",
    borderRadius: "5px",
    border: "1px solid var(--border-hairline)",
    background: "var(--bg-surface)",
    color: "var(--text-primary)",
    fontSize: "12px",
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "8px", marginBottom: "10px" }}>
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          gap: "8px",
          flexWrap: "wrap",
        }}
      >
        <div style={{ fontWeight: 600, fontSize: "13.5px" }}>{title}</div>
        {stepCount > 1 && (
          <div style={{ display: "flex", alignItems: "center", gap: "6px" }}>
            <button
              type="button"
              onClick={() => {
                setPlaying(false);
                onStepChange(0);
              }}
              aria-label="Về bước đầu"
              style={btnStyle}
            >
              <RotateCcw size={12} />
            </button>
            <button
              type="button"
              disabled={stepIndex <= 0}
              onClick={() => {
                setPlaying(false);
                onStepChange(Math.max(0, stepIndex - 1));
              }}
              aria-label="Bước trước"
              style={btnStyle}
            >
              <ChevronLeft size={13} />
              <span>Trước</span>
            </button>
            <button
              type="button"
              onClick={() => setPlaying((p) => !p)}
              style={btnStyle}
            >
              {playing ? <Pause size={12} /> : <Play size={12} />}
              <span>{playing ? "Dừng" : "Chạy"}</span>
            </button>
            <button
              type="button"
              disabled={stepIndex >= stepCount - 1}
              onClick={() => {
                setPlaying(false);
                onStepChange(Math.min(stepCount - 1, stepIndex + 1));
              }}
              aria-label="Bước tiếp"
              style={btnStyle}
            >
              <span>Tiếp</span>
              <ChevronRight size={13} />
            </button>
            <span className="font-mono" style={{ fontSize: "11.5px", color: "var(--text-muted)" }}>
              {stepIndex + 1}/{stepCount}
            </span>
          </div>
        )}
      </div>

      {(stepLabel || stepDescription) && (
        <div
          style={{
            padding: "8px 10px",
            borderRadius: "6px",
            background: "var(--bg-surface)",
            border: "1px solid var(--border-hairline)",
            fontSize: "12.5px",
          }}
        >
          {stepLabel && <div style={{ fontWeight: 600 }}>{stepLabel}</div>}
          {stepDescription && (
            <div style={{ color: "var(--text-secondary)", marginTop: "2px" }}>{stepDescription}</div>
          )}
        </div>
      )}
    </div>
  );
}
