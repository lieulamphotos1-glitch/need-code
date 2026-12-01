import type { StackQueueState } from "./types";

interface Props {
  state: StackQueueState;
}

export function StackQueueVisualizer({ state }: Props) {
  const items = state.items ?? [];
  const activeSet = new Set(state.active_indices ?? []);
  const kindLabel =
    state.kind === "queue"
      ? "Hàng đợi (Queue)"
      : state.kind === "heap"
        ? "Heap / Priority Queue"
        : "Ngăn xếp (Stack)";

  const cellW = 72;
  const cellH = 38;
  const gap = 8;
  const pad = 16;
  const svgW = Math.max(280, pad * 2 + Math.max(items.length, 1) * (cellW + gap));
  const svgH = 92;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
      <div style={{ fontSize: "12px", fontWeight: 600, color: "var(--text-secondary)" }}>
        {kindLabel} ({items.length} phần tử)
      </div>
      <div style={{ overflowX: "auto" }}>
        <svg
          viewBox={`0 0 ${svgW} ${svgH}`}
          width={svgW}
          height={svgH}
          role="img"
          aria-label={`Trực quan hóa ${kindLabel}`}
          style={{ display: "block", maxWidth: "100%" }}
        >
          {items.length === 0 ? (
            <text
              x={pad}
              y={46}
              fill="var(--text-muted)"
              fontSize="12.5"
              fontFamily="var(--font-mono)"
            >
              [ rỗng ]
            </text>
          ) : (
            items.map((item, i) => {
              const x = pad + i * (cellW + gap);
              const isActive = activeSet.has(i);
              return (
                <g key={i}>
                  <rect
                    x={x}
                    y={24}
                    width={cellW}
                    height={cellH}
                    rx={6}
                    fill={isActive ? "var(--accent-soft)" : "var(--bg-surface)"}
                    stroke={isActive ? "var(--accent)" : "var(--border-hairline)"}
                    strokeWidth={isActive ? 1.8 : 1}
                  />
                  <text
                    x={x + cellW / 2}
                    y={48}
                    textAnchor="middle"
                    fill="var(--text-primary)"
                    fontSize="12.5"
                    fontWeight="600"
                    fontFamily="var(--font-mono)"
                  >
                    {item}
                  </text>
                  <text
                    x={x + cellW / 2}
                    y={78}
                    textAnchor="middle"
                    fill="var(--text-muted)"
                    fontSize="10.5"
                    fontFamily="var(--font-mono)"
                  >
                    {state.kind === "stack" && i === items.length - 1
                      ? "top"
                      : state.kind === "queue" && i === 0
                        ? "front"
                        : state.kind === "heap" && i === 0
                          ? "root"
                          : String(i)}
                  </text>
                </g>
              );
            })
          )}
        </svg>
      </div>

      {state.auxiliary && state.auxiliary.length > 0 && (
        <div style={{ fontSize: "12px", color: "var(--text-secondary)" }}>
          <span>{state.auxiliary_label || "Dữ liệu phụ"}: </span>
          <span className="font-mono" style={{ color: "var(--text-primary)" }}>
            [{state.auxiliary.join(", ")}]
          </span>
        </div>
      )}

      {state.note && (
        <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-secondary)" }}>
          {state.note}
        </div>
      )}
    </div>
  );
}
