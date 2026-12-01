import { resolveToneColor, resolveToneFill, type LinkedListState } from "./types";

interface Props {
  state: LinkedListState;
}

export function LinkedListVisualizer({ state }: Props) {
  const nodes = state.nodes ?? [];
  const nodeW = 64;
  const nodeH = 38;
  const stepX = 96;
  const padX = 20;
  const nodeY = 44;
  const svgW = Math.max(280, padX * 2 + Math.max(nodes.length, 1) * stepX);
  const svgH = state.cycle_to_id ? 132 : 108;

  const indexById = new Map<string, number>();
  nodes.forEach((n, idx) => indexById.set(n.id, idx));

  const ptrsByTarget = new Map<string, { name: string; color?: string }[]>();
  for (const p of state.pointers ?? []) {
    const arr = ptrsByTarget.get(p.target_id) ?? [];
    arr.push({ name: p.name, color: p.color });
    ptrsByTarget.set(p.target_id, arr);
  }

  return (
    <div style={{ overflowX: "auto" }}>
      <svg
        viewBox={`0 0 ${svgW} ${svgH}`}
        width={svgW}
        height={svgH}
        role="img"
        aria-label="Trực quan hóa danh sách liên kết"
        style={{ display: "block", maxWidth: "100%" }}
      >
        <defs>
          <marker id="nc-ll-arrow" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto">
            <path d="M0,1 L7,4 L0,7" fill="none" stroke="var(--svg-stroke)" strokeWidth="1.4" />
          </marker>
        </defs>

        {nodes.map((n, i) => {
          const x = padX + i * stepX;
          const nextIdx = n.next_id ? indexById.get(n.next_id) : undefined;
          const ptrs = ptrsByTarget.get(n.id) ?? [];

          return (
            <g key={n.id}>
              {/* Mũi tên sang nút kế */}
              {nextIdx !== undefined && nextIdx === i + 1 && (
                <line
                  x1={x + nodeW}
                  y1={nodeY + nodeH / 2}
                  x2={padX + nextIdx * stepX - 3}
                  y2={nodeY + nodeH / 2}
                  stroke="var(--svg-stroke)"
                  strokeWidth={1.6}
                  markerEnd="url(#nc-ll-arrow)"
                />
              )}

              {/* Mũi tên đảo chiều (prev <- cur) */}
              {nextIdx !== undefined && nextIdx === i - 1 && (
                <path
                  d={`M ${x} ${nodeY + nodeH / 2 + 8} Q ${x - 16} ${nodeY + nodeH + 18}, ${padX + nextIdx * stepX + nodeW} ${nodeY + nodeH / 2 + 8}`}
                  fill="none"
                  stroke="var(--accent)"
                  strokeWidth={1.6}
                  markerEnd="url(#nc-ll-arrow)"
                />
              )}

              <rect
                x={x}
                y={nodeY}
                width={nodeW}
                height={nodeH}
                rx={6}
                fill={resolveToneFill(n.highlight)}
                stroke={resolveToneColor(n.highlight)}
                strokeWidth={n.highlight ? 1.8 : 1}
              />
              <text
                x={x + nodeW / 2}
                y={nodeY + nodeH / 2 + 5}
                textAnchor="middle"
                fill="var(--text-primary)"
                fontSize="13"
                fontWeight="600"
                fontFamily="var(--font-mono)"
              >
                {n.label}
              </text>

              {ptrs.map((p, idx) => (
                <text
                  key={p.name + idx}
                  x={x + nodeW / 2}
                  y={nodeY - 10 - idx * 14}
                  textAnchor="middle"
                  fill={resolveToneColor(p.color || "accent")}
                  fontSize="11"
                  fontWeight="700"
                  fontFamily="var(--font-mono)"
                >
                  {p.name}
                </text>
              ))}
            </g>
          );
        })}

        {/* Cạnh quay lại tạo chu trình */}
        {state.cycle_to_id && nodes.length > 0 && indexById.has(state.cycle_to_id) && (() => {
          const fromX = padX + (nodes.length - 1) * stepX + nodeW / 2;
          const toX = padX + (indexById.get(state.cycle_to_id) ?? 0) * stepX + nodeW / 2;
          const yBottom = nodeY + nodeH;
          return (
            <path
              d={`M ${fromX} ${yBottom} C ${fromX} ${yBottom + 36}, ${toX} ${yBottom + 36}, ${toX} ${yBottom + 2}`}
              fill="none"
              stroke="var(--status-warn)"
              strokeDasharray="4 3"
              strokeWidth={1.6}
              markerEnd="url(#nc-ll-arrow)"
            />
          );
        })()}
      </svg>
      {state.note && (
        <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-secondary)", marginTop: "6px" }}>
          {state.note}
        </div>
      )}
    </div>
  );
}
