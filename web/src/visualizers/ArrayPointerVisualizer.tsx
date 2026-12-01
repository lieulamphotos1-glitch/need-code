import { resolveToneColor, resolveToneFill, type ArrayPointerState } from "./types";

interface Props {
  state: ArrayPointerState;
}

export function ArrayPointerVisualizer({ state }: Props) {
  const items = state.items ?? [];
  const cellW = 58;
  const cellH = 42;
  const gap = 8;
  const padX = 16;
  const boxY = 34;
  const svgW = Math.max(260, padX * 2 + items.length * (cellW + gap));
  const svgH = 128;

  const pointersByIndex = new Map<number, { name: string; color?: string }[]>();
  for (const p of state.pointers ?? []) {
    const arr = pointersByIndex.get(p.index) ?? [];
    arr.push({ name: p.name, color: p.color });
    pointersByIndex.set(p.index, arr);
  }

  return (
    <div style={{ overflowX: "auto" }}>
      <svg
        viewBox={`0 0 ${svgW} ${svgH}`}
        width={svgW}
        height={svgH}
        role="img"
        aria-label="Trực quan hóa mảng và con trỏ"
        style={{ display: "block", maxWidth: "100%" }}
      >
        {/* Cửa sổ trượt [L, R] */}
        {state.window && state.window[1] >= state.window[0] && items.length > 0 && (
          <rect
            x={padX + Math.max(0, state.window[0]) * (cellW + gap) - 4}
            y={boxY - 6}
            width={
              (Math.min(items.length - 1, state.window[1]) - Math.max(0, state.window[0]) + 1) *
                (cellW + gap) -
              gap +
              8
            }
            height={cellH + 12}
            rx={8}
            fill="var(--accent-soft)"
            stroke="var(--accent)"
            strokeDasharray="4 3"
            strokeWidth={1.5}
          />
        )}

        {items.map((val, i) => {
          const x = padX + i * (cellW + gap);
          const tone = state.highlights?.[String(i)];
          const stroke = resolveToneColor(tone);
          const fill = resolveToneFill(tone);
          const ptrs = pointersByIndex.get(i) ?? [];

          return (
            <g key={i}>
              <text
                x={x + cellW / 2}
                y={boxY - 12}
                textAnchor="middle"
                fill="var(--text-muted)"
                fontSize="10.5"
                fontFamily="var(--font-mono)"
              >
                {i}
              </text>
              <rect
                x={x}
                y={boxY}
                width={cellW}
                height={cellH}
                rx={6}
                fill={fill}
                stroke={stroke}
                strokeWidth={tone ? 1.8 : 1}
              />
              <text
                x={x + cellW / 2}
                y={boxY + cellH / 2 + 5}
                textAnchor="middle"
                fill="var(--text-primary)"
                fontSize="13.5"
                fontWeight="600"
                fontFamily="var(--font-mono)"
              >
                {val}
              </text>
              {ptrs.map((p, pIdx) => (
                <g key={p.name + pIdx} transform={`translate(${x + cellW / 2}, ${boxY + cellH + 16 + pIdx * 16})`}>
                  <text
                    textAnchor="middle"
                    fill={resolveToneColor(p.color || "accent")}
                    fontSize="11.5"
                    fontWeight="700"
                    fontFamily="var(--font-mono)"
                  >
                    ^ {p.name}
                  </text>
                </g>
              ))}
            </g>
          );
        })}
      </svg>
      {state.note && (
        <div
          className="font-mono"
          style={{ fontSize: "12px", color: "var(--text-secondary)", marginTop: "6px" }}
        >
          {state.note}
        </div>
      )}
    </div>
  );
}
