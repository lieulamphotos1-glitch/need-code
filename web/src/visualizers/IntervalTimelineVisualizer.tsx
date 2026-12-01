import { resolveToneColor, resolveToneFill, type IntervalTimelineState } from "./types";

interface Props {
  state: IntervalTimelineState;
}

export function IntervalTimelineVisualizer({ state }: Props) {
  const intervals = state.intervals ?? [];
  const minVal = state.min_val ?? 0;
  const maxVal = Math.max(minVal + 1, state.max_val ?? 10);
  const maxLane = Math.max(0, ...intervals.map((iv) => iv.lane));
  const padX = 24;
  const trackW = 460;
  const laneH = 34;
  const topY = 26;
  const svgW = padX * 2 + trackW;
  const svgH = topY + (maxLane + 1) * laneH + 34;

  const toX = (val: number) => padX + ((val - minVal) / (maxVal - minVal)) * trackW;
  const ticks: number[] = [];
  const step = Math.max(1, Math.ceil((maxVal - minVal) / 10));
  for (let v = minVal; v <= maxVal; v += step) {
    ticks.push(v);
  }

  return (
    <div style={{ overflowX: "auto" }}>
      <svg
        viewBox={`0 0 ${svgW} ${svgH}`}
        width={svgW}
        height={svgH}
        role="img"
        aria-label="Trực quan hóa trục khoảng thời gian"
        style={{ display: "block", maxWidth: "100%" }}
      >
        {/* Trục hoành và các vạch chia */}
        <line
          x1={padX}
          y1={svgH - 22}
          x2={padX + trackW}
          y2={svgH - 22}
          stroke="var(--svg-stroke)"
          strokeWidth={1.2}
        />
        {ticks.map((v) => {
          const x = toX(v);
          return (
            <g key={v}>
              <line x1={x} y1={svgH - 26} x2={x} y2={svgH - 18} stroke="var(--svg-stroke)" />
              <text
                x={x}
                y={svgH - 6}
                textAnchor="middle"
                fill="var(--text-muted)"
                fontSize="10.5"
                fontFamily="var(--font-mono)"
              >
                {v}
              </text>
            </g>
          );
        })}

        {/* Đường quét con trỏ nếu có */}
        {state.cursor !== undefined && (
          <line
            x1={toX(state.cursor)}
            y1={10}
            x2={toX(state.cursor)}
            y2={svgH - 22}
            stroke="var(--accent)"
            strokeDasharray="4 3"
            strokeWidth={1.5}
          />
        )}

        {/* Các thanh khoảng */}
        {intervals.map((iv) => {
          const x1 = toX(iv.start);
          const x2 = Math.max(x1 + 14, toX(iv.end));
          const y = topY + iv.lane * laneH;
          return (
            <g key={iv.id}>
              <rect
                x={x1}
                y={y}
                width={x2 - x1}
                height={24}
                rx={5}
                fill={resolveToneFill(iv.state)}
                stroke={resolveToneColor(iv.state)}
                strokeWidth={iv.state ? 1.8 : 1.2}
              />
              <text
                x={(x1 + x2) / 2}
                y={y + 16}
                textAnchor="middle"
                fill="var(--text-primary)"
                fontSize="11.5"
                fontWeight="600"
                fontFamily="var(--font-mono)"
              >
                {iv.label}
              </text>
            </g>
          );
        })}
      </svg>
      {state.note && (
        <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-secondary)", marginTop: "6px" }}>
          {state.note}
        </div>
      )}
    </div>
  );
}
