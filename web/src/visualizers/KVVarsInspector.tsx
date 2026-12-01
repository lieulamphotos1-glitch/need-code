import { resolveToneColor, resolveToneFill, type KVVarsState } from "./types";

interface Props {
  state: KVVarsState;
}

export function KVVarsInspector({ state }: Props) {
  const entries = state.entries ?? [];
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
      <div style={{ display: "flex", flexWrap: "wrap", gap: "8px" }}>
        {entries.map((entry, idx) => (
          <div
            key={`${entry.key}-${idx}`}
            className="font-mono"
            style={{
              padding: "6px 10px",
              borderRadius: "6px",
              border: `1px solid ${resolveToneColor(entry.highlight)}`,
              background: resolveToneFill(entry.highlight),
              fontSize: "12px",
            }}
          >
            <span style={{ color: "var(--text-muted)" }}>{entry.key} = </span>
            <strong style={{ color: "var(--text-primary)" }}>{entry.value}</strong>
          </div>
        ))}
      </div>
      {state.note && (
        <div style={{ fontSize: "12px", color: "var(--text-secondary)" }}>{state.note}</div>
      )}
    </div>
  );
}
