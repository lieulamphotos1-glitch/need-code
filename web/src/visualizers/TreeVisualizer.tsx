import { resolveToneColor, resolveToneFill, type TreeState, type VizTreeNode } from "./types";

interface Props {
  state: TreeState;
}

interface PositionedNode {
  node: VizTreeNode;
  x: number;
  y: number;
}

function layoutTree(nodes: VizTreeNode[]): { placed: PositionedNode[]; width: number; height: number } {
  if (nodes.length === 0) return { placed: [], width: 260, height: 100 };

  const childrenByParent = new Map<string, VizTreeNode[]>();
  const idSet = new Set(nodes.map((n) => n.id));
  const roots: VizTreeNode[] = [];

  for (const n of nodes) {
    if (!n.parent_id || !idSet.has(n.parent_id)) {
      roots.push(n);
    } else {
      const arr = childrenByParent.get(n.parent_id) ?? [];
      arr.push(n);
      childrenByParent.set(n.parent_id, arr);
    }
  }

  const placed: PositionedNode[] = [];
  let leafCounter = 0;
  let maxDepth = 0;
  const xUnit = 74;
  const yUnit = 66;

  const visit = (n: VizTreeNode, depth: number): number => {
    if (depth > maxDepth) maxDepth = depth;
    const kids = childrenByParent.get(n.id) ?? [];
    if (kids.length === 0) {
      const x = 44 + leafCounter * xUnit;
      leafCounter++;
      placed.push({ node: n, x, y: 34 + depth * yUnit });
      return x;
    }
    const xs = kids.map((k) => visit(k, depth + 1));
    const midX = (xs[0] + xs[xs.length - 1]) / 2;
    placed.push({ node: n, x: midX, y: 34 + depth * yUnit });
    return midX;
  };

  for (const r of roots) {
    visit(r, 0);
  }

  const maxX = Math.max(240, ...placed.map((p) => p.x + 48));
  const height = Math.max(110, (maxDepth + 1) * yUnit + 32);
  return { placed, width: maxX, height };
}

export function TreeVisualizer({ state }: Props) {
  const { placed, width, height } = layoutTree(state.nodes ?? []);
  const posById = new Map(placed.map((p) => [p.node.id, p]));

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
      <div style={{ overflowX: "auto" }}>
        <svg
          viewBox={`0 0 ${width} ${height}`}
          width={width}
          height={height}
          role="img"
          aria-label="Trực quan hóa cấu trúc cây"
          style={{ display: "block", maxWidth: "100%" }}
        >
          {/* Cạnh cha -> con */}
          {placed.map((p) => {
            if (!p.node.parent_id) return null;
            const parent = posById.get(p.node.parent_id);
            if (!parent) return null;
            return (
              <line
                key={`e-${parent.node.id}-${p.node.id}`}
                x1={parent.x}
                y1={parent.y + 18}
                x2={p.x}
                y2={p.y - 18}
                stroke="var(--svg-stroke)"
                strokeWidth={1.4}
              />
            );
          })}

          {/* Nút */}
          {placed.map((p) => {
            const isActive = state.active_id === p.node.id;
            const tone = isActive ? "accent" : p.node.highlight;
            return (
              <g key={p.node.id} transform={`translate(${p.x}, ${p.y})`}>
                <circle
                  r={18}
                  fill={resolveToneFill(tone)}
                  stroke={resolveToneColor(tone)}
                  strokeWidth={tone ? 2 : 1.2}
                />
                <text
                  y={4}
                  textAnchor="middle"
                  fill="var(--text-primary)"
                  fontSize="12"
                  fontWeight="600"
                  fontFamily="var(--font-mono)"
                >
                  {p.node.label}
                </text>
                {p.node.meta && (
                  <text
                    y={31}
                    textAnchor="middle"
                    fill="var(--text-muted)"
                    fontSize="10"
                    fontFamily="var(--font-mono)"
                  >
                    {p.node.meta}
                  </text>
                )}
              </g>
            );
          })}
        </svg>
      </div>

      {state.queue_or_stack && state.queue_or_stack.length > 0 && (
        <div className="font-mono" style={{ fontSize: "12px", color: "var(--text-secondary)" }}>
          Hàng đợi / Ngăn xếp: [{state.queue_or_stack.join(", ")}]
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
