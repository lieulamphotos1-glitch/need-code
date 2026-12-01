import { Link } from "react-router-dom";
import type { RoadmapGroupDTO } from "../api/types";

interface RoadmapTreeSVGProps {
  groups: RoadmapGroupDTO[];
}

interface NodePos {
  x: number;
  y: number;
}

const NODE_W = 200;
const NODE_H = 66;

// Bố cục tọa độ DAG sạch cho 14 Pattern DSA (không cần ReactFlow/D3).
const PRESET_LAYOUT: Record<string, NodePos> = {
  "arrays-and-hashing": { x: 370, y: 24 },
  "two-pointers": { x: 170, y: 126 },
  "stack-monotonic-stack": { x: 400, y: 126 },
  intervals: { x: 640, y: 126 },
  "sliding-window": { x: 30, y: 230 },
  "binary-search": { x: 250, y: 230 },
  "linked-list": { x: 470, y: 230 },
  greedy: { x: 690, y: 230 },
  trees: { x: 360, y: 336 },
  "heap-priority-queue": { x: 60, y: 444 },
  backtracking: { x: 310, y: 444 },
  tries: { x: 600, y: 444 },
  graphs: { x: 180, y: 552 },
  "dynamic-programming": { x: 480, y: 552 },
};

export function RoadmapTreeSVG({ groups }: RoadmapTreeSVGProps) {
  const toolkit = groups.find((g) => g.slug === "go-toolkit");
  const patterns = groups.filter((g) => g.slug !== "go-toolkit");

  const positions = new Map<string, NodePos>();
  patterns.forEach((g, idx) => {
    const preset = PRESET_LAYOUT[g.slug];
    if (preset) {
      positions.set(g.slug, preset);
    } else {
      const col = idx % 4;
      const row = Math.floor(idx / 4);
      positions.set(g.slug, { x: 30 + col * 225, y: 24 + row * 108 });
    }
  });

  const maxY = Math.max(
    180,
    ...Array.from(positions.values()).map((p) => p.y + NODE_H + 36),
  );
  const svgWidth = 930;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "16px" }}>
      {toolkit && (
        <Link
          to={`/groups/${toolkit.slug}`}
          style={{
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            padding: "12px 16px",
            borderRadius: "8px",
            border: toolkit.recommended_next
              ? "1px solid var(--accent)"
              : "1px solid var(--border-hairline)",
            background: "var(--bg-surface)",
          }}
        >
          <div>
            <div style={{ fontSize: "11.5px", color: "var(--text-muted)", fontWeight: 500 }}>
              Chặng 0 — Khởi động Go
            </div>
            <div style={{ fontSize: "14.5px", fontWeight: 600 }}>{toolkit.title}</div>
          </div>
          <div style={{ display: "flex", alignItems: "center", gap: "12px" }}>
            {toolkit.recommended_next && (
              <span
                style={{
                  fontSize: "11.5px",
                  fontWeight: 600,
                  color: "var(--accent)",
                  background: "var(--accent-soft)",
                  padding: "2px 8px",
                  borderRadius: "4px",
                }}
              >
                Gợi ý tiếp theo
              </span>
            )}
            <span className="font-mono" style={{ fontSize: "13px", color: "var(--text-secondary)" }}>
              {toolkit.solved_units}/{toolkit.total_units}
            </span>
          </div>
        </Link>
      )}

      <div
        style={{
          overflowX: "auto",
          border: "1px solid var(--border-hairline)",
          borderRadius: "10px",
          background: "var(--bg-surface)",
          padding: "12px",
        }}
      >
        <div style={{ fontSize: "12px", color: "var(--text-muted)", marginBottom: "8px" }}>
          Đồ thị 14 Pattern chỉ gợi ý thứ tự học — bạn có thể bấm vào bất kỳ nút nào để mở trang mô hình tư duy và danh sách bài.
        </div>

        <svg
          viewBox={`0 0 ${svgWidth} ${maxY}`}
          width="100%"
          style={{ minWidth: "780px", height: "auto", display: "block" }}
          role="img"
          aria-label="Cây lộ trình 14 Pattern DSA"
        >
          <defs>
            <marker
              id="nc-dag-arrow"
              markerWidth="8"
              markerHeight="8"
              refX="7"
              refY="4"
              orient="auto"
            >
              <path d="M0,1 L7,4 L0,7" fill="none" stroke="var(--svg-stroke)" strokeWidth="1.2" />
            </marker>
          </defs>

          {/* Cạnh phụ thuộc */}
          {patterns.map((g) => {
            const dst = positions.get(g.slug);
            if (!dst) return null;
            return g.depends_on.map((dep) => {
              const src = positions.get(dep);
              if (!src) return null;
              const x1 = src.x + NODE_W / 2;
              const y1 = src.y + NODE_H;
              const x2 = dst.x + NODE_W / 2;
              const y2 = dst.y;
              const midY = (y1 + y2) / 2;
              return (
                <path
                  key={`${dep}->${g.slug}`}
                  d={`M ${x1} ${y1} C ${x1} ${midY}, ${x2} ${midY}, ${x2} ${y2 - 2}`}
                  fill="none"
                  stroke="var(--svg-stroke)"
                  strokeWidth="1.5"
                  markerEnd="url(#nc-dag-arrow)"
                />
              );
            });
          })}

          {/* Nút Pattern */}
          {patterns.map((g) => {
            const pos = positions.get(g.slug);
            if (!pos) return null;
            const pct = g.total_units > 0 ? g.solved_units / g.total_units : 0;
            const complete = g.total_units > 0 && g.solved_units === g.total_units;
            const strokeColor = g.recommended_next
              ? "var(--accent)"
              : complete
                ? "var(--status-ok)"
                : "var(--border-hairline)";

            return (
              <g key={g.slug} transform={`translate(${pos.x}, ${pos.y})`}>
                <a href={`/groups/${g.slug}`}>
                  <rect
                    width={NODE_W}
                    height={NODE_H}
                    rx={8}
                    fill="var(--bg-elevated)"
                    stroke={strokeColor}
                    strokeWidth={g.recommended_next ? 2 : 1}
                  />
                  <text
                    x={12}
                    y={23}
                    fill="var(--text-primary)"
                    fontSize="12.5"
                    fontWeight="600"
                    fontFamily="var(--font-sans)"
                  >
                    {g.title.length > 24 ? `${g.title.slice(0, 23)}…` : g.title}
                  </text>
                  <text
                    x={12}
                    y={41}
                    fill="var(--text-secondary)"
                    fontSize="11"
                    fontFamily="var(--font-mono)"
                  >
                    {g.solved_units}/{g.total_units} bài
                    {g.interview_ac_units > 0 ? ` · ${g.interview_ac_units} IAC` : ""}
                  </text>
                  {/* Thanh tiến độ mảnh */}
                  <rect
                    x={12}
                    y={52}
                    width={NODE_W - 24}
                    height={4}
                    rx={2}
                    fill="var(--border-hairline)"
                  />
                  <rect
                    x={12}
                    y={52}
                    width={Math.round((NODE_W - 24) * pct)}
                    height={4}
                    rx={2}
                    fill={complete ? "var(--status-ok)" : "var(--accent)"}
                  />
                </a>
              </g>
            );
          })}
        </svg>
      </div>
    </div>
  );
}
