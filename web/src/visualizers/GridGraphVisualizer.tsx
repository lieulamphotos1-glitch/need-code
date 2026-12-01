import { resolveToneColor, resolveToneFill, type GridGraphState } from "./types";

interface Props {
  state: GridGraphState;
}

export function GridGraphVisualizer({ state }: Props) {
  if (state.mode === "grid" || (state.grid && state.grid.length > 0)) {
    const grid = state.grid ?? [];
    const rows = grid.length;
    const cols = grid[0]?.length ?? 0;
    const cell = 38;
    const pad = 12;
    const svgW = Math.max(180, pad * 2 + cols * cell);
    const svgH = Math.max(100, pad * 2 + rows * cell);

    return (
      <div style={{ overflowX: "auto" }}>
        <svg
          viewBox={`0 0 ${svgW} ${svgH}`}
          width={svgW}
          height={svgH}
          role="img"
          aria-label="Trực quan hóa lưới 2D"
          style={{ display: "block", maxWidth: "100%" }}
        >
          {grid.map((row, r) =>
            row.map((c, col) => {
              const x = pad + col * cell;
              const y = pad + r * cell;
              return (
                <g key={`${r}-${col}`}>
                  <rect
                    x={x + 1}
                    y={y + 1}
                    width={cell - 2}
                    height={cell - 2}
                    rx={4}
                    fill={resolveToneFill(c.state)}
                    stroke={resolveToneColor(c.state)}
                    strokeWidth={c.state ? 1.6 : 1}
                  />
                  <text
                    x={x + cell / 2}
                    y={y + cell / 2 + 5}
                    textAnchor="middle"
                    fill="var(--text-primary)"
                    fontSize="12.5"
                    fontWeight="600"
                    fontFamily="var(--font-mono)"
                  >
                    {c.value}
                  </text>
                </g>
              );
            }),
          )}
        </svg>
        {state.note && (
          <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-secondary)", marginTop: "6px" }}>
            {state.note}
          </div>
        )}
      </div>
    );
  }

  // Graph mode
  const nodes = state.nodes ?? [];
  const edges = state.edges ?? [];
  const byId = new Map(nodes.map((n) => [n.id, n]));
  const maxX = Math.max(300, ...nodes.map((n) => n.x + 48));
  const maxY = Math.max(180, ...nodes.map((n) => n.y + 48));

  return (
    <div style={{ overflowX: "auto" }}>
      <svg
        viewBox={`0 0 ${maxX} ${maxY}`}
        width={maxX}
        height={maxY}
        role="img"
        aria-label="Trực quan hóa đồ thị"
        style={{ display: "block", maxWidth: "100%" }}
      >
        <defs>
          <marker id="nc-g-arrow" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto">
            <path d="M0,1 L7,4 L0,7" fill="none" stroke="var(--svg-stroke)" strokeWidth="1.4" />
          </marker>
        </defs>

        {edges.map((e, i) => {
          const a = byId.get(e.from);
          const b = byId.get(e.to);
          if (!a || !b) return null;
          const dx = b.x - a.x;
          const dy = b.y - a.y;
          const dist = Math.hypot(dx, dy) || 1;
          const r = 19;
          const x1 = a.x + (dx / dist) * r;
          const y1 = a.y + (dy / dist) * r;
          const x2 = b.x - (dx / dist) * (r + (e.directed ? 3 : 0));
          const y2 = b.y - (dy / dist) * (r + (e.directed ? 3 : 0));
          return (
            <g key={i}>
              <line
                x1={x1}
                y1={y1}
                x2={x2}
                y2={y2}
                stroke={e.highlight ? resolveToneColor(e.highlight) : "var(--svg-stroke)"}
                strokeWidth={e.highlight ? 2 : 1.4}
                markerEnd={e.directed ? "url(#nc-g-arrow)" : undefined}
              />
              {e.weight && (
                <text
                  x={(x1 + x2) / 2}
                  y={(y1 + y2) / 2 - 4}
                  textAnchor="middle"
                  fill="var(--text-muted)"
                  fontSize="10.5"
                  fontFamily="var(--font-mono)"
                >
                  {e.weight}
                </text>
              )}
            </g>
          );
        })}

        {nodes.map((n) => (
          <g key={n.id} transform={`translate(${n.x}, ${n.y})`}>
            <circle
              r={18}
              fill={resolveToneFill(n.state)}
              stroke={resolveToneColor(n.state)}
              strokeWidth={n.state ? 1.8 : 1.2}
            />
            <text
              y={4}
              textAnchor="middle"
              fill="var(--text-primary)"
              fontSize="12"
              fontWeight="600"
              fontFamily="var(--font-mono)"
            >
              {n.label}
            </text>
          </g>
        ))}
      </svg>
      {state.note && (
        <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-secondary)", marginTop: "6px" }}>
          {state.note}
        </div>
      )}
    </div>
  );
}
