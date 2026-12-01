import type { VisualizerSpec } from "../api/types";

interface VisualizerRegistryProps {
  spec: VisualizerSpec;
}

export function VisualizerRegistry({ spec }: VisualizerRegistryProps) {
  return (
    <div
      style={{
        padding: "14px",
        borderRadius: "8px",
        border: "1px solid var(--border-hairline)",
        background: "var(--bg-elevated)",
      }}
    >
      <div style={{ fontWeight: 600, fontSize: "13.5px", marginBottom: "4px" }}>
        {spec.title}
      </div>
      <div style={{ fontSize: "12px", color: "var(--text-secondary)" }}>
        Engine: <span className="font-mono">{spec.engine}</span> ({spec.steps.length} bước)
      </div>
    </div>
  );
}
