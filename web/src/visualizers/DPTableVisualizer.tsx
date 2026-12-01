import { resolveToneColor, resolveToneFill, type DPTableState } from "./types";

interface Props {
  state: DPTableState;
}

export function DPTableVisualizer({ state }: Props) {
  const cells = state.cells ?? [];
  const rows = cells.length;
  const cols = cells[0]?.length ?? 0;
  const cellW = 54;
  const cellH = 36;
  const rowLabelW = state.row_labels && state.row_labels.length > 0 ? 46 : 12;
  const colLabelH = state.col_labels && state.col_labels.length > 0 ? 28 : 12;
  const svgW = Math.max(220, rowLabelW + cols * cellW + 16);
  const svgH = Math.max(90, colLabelH + rows * cellH + 16);

  const depSet = new Set((state.dependencies ?? []).map(([r, c]) => `${r}:${c}`));

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
      {state.formula && (
        <div
          className="font-mono"
          style={{
            padding: "6px 10px",
            borderRadius: "6px",
            background: "var(--bg-surface)",
            border: "1px solid var(--border-hairline)",
            fontSize: "12px",
            color: "var(--accent)",
          }}
        >
          {state.formula}
        </div>
      )}

      <div style={{ overflowX: "auto" }}>
        <svg
          viewBox={`0 0 ${svgW} ${svgH}`}
          width={svgW}
          height={svgH}
          role="img"
          aria-label="Trực quan hóa bảng Quy hoạch động"
          style={{ display: "block", maxWidth: "100%" }}
        >
          {(state.col_labels ?? []).map((lbl, c) => (
            <text
              key={`cl-${c}`}
              x={rowLabelW + c * cellW + cellW / 2}
              y={18}
              textAnchor="middle"
              fill="var(--text-muted)"
              fontSize="11"
              fontFamily="var(--font-mono)"
            >
              {lbl}
            </text>
          ))}

          {cells.map((row, r) => (
            <g key={`r-${r}`}>
              {state.row_labels?.[r] !== undefined && (
                <text
                  x={rowLabelW - 8}
                  y={colLabelH + r * cellH + cellH / 2 + 4}
                  textAnchor="end"
                  fill="var(--text-muted)"
                  fontSize="11"
                  fontFamily="var(--font-mono)"
                >
                  {state.row_labels[r]}
                </text>
              )}
              {row.map((cell, c) => {
                const isActive =
                  state.active_cell && state.active_cell[0] === r && state.active_cell[1] === c;
                const isDep = depSet.has(`${r}:${c}`);
                const tone = isActive ? "accent" : isDep ? "warn" : cell.state;
                const x = rowLabelW + c * cellW;
                const y = colLabelH + r * cellH;
                return (
                  <g key={`c-${r}-${c}`}>
                    <rect
                      x={x + 1}
                      y={y + 1}
                      width={cellW - 2}
                      height={cellH - 2}
                      rx={4}
                      fill={resolveToneFill(tone)}
                      stroke={resolveToneColor(tone)}
                      strokeWidth={tone ? 1.8 : 1}
                    />
                    <text
                      x={x + cellW / 2}
                      y={y + cellH / 2 + 4}
                      textAnchor="middle"
                      fill="var(--text-primary)"
                      fontSize="12.5"
                      fontWeight={isActive ? "700" : "500"}
                      fontFamily="var(--font-mono)"
                    >
                      {cell.value}
                    </text>
                  </g>
                );
              })}
            </g>
          ))}
        </svg>
      </div>

      {state.note && (
        <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-secondary)" }}>
          {state.note}
        </div>
      )}
    </div>
  );
}
