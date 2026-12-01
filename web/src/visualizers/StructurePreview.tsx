import { GridGraphVisualizer } from "./GridGraphVisualizer";
import { LinkedListVisualizer } from "./LinkedListVisualizer";
import { TreeVisualizer } from "./TreeVisualizer";
import type { GraphVizEdge, GraphVizNode, LLNode, VizTreeNode } from "./types";

interface StructurePreviewProps {
  renderHint: string;
  expectedDisplay: string;
  actualDisplay: string;
}

function tryParseJSON<T>(raw: string): T | null {
  try {
    return JSON.parse(raw) as T;
  } catch {
    return null;
  }
}

function buildLinkedListNodes(vals: number[], other: number[] | null): LLNode[] {
  return vals.map((v, i) => {
    const mismatch = other !== null && (i >= other.length || other[i] !== v);
    return {
      id: `n-${i}`,
      label: String(v),
      next_id: i + 1 < vals.length ? `n-${i + 1}` : undefined,
      highlight: mismatch ? "err" : undefined,
    };
  });
}

function buildTreeNodesFromLevelOrder(
  vals: (number | null)[],
  other: (number | null)[] | null,
): VizTreeNode[] {
  if (vals.length === 0 || vals[0] === null) return [];
  const out: VizTreeNode[] = [];
  const q: { id: string; arrIdx: number }[] = [];

  const rootMismatch = other !== null && other[0] !== vals[0];
  out.push({
    id: "t-0",
    label: String(vals[0]),
    side: "root",
    highlight: rootMismatch ? "err" : undefined,
  });
  q.push({ id: "t-0", arrIdx: 0 });

  let i = 1;
  while (q.length > 0 && i < vals.length) {
    const cur = q.shift()!;
    if (i < vals.length && vals[i] !== null) {
      const id = `t-${i}`;
      const mismatch = other !== null && other[i] !== vals[i];
      out.push({
        id,
        label: String(vals[i]),
        parent_id: cur.id,
        side: "left",
        highlight: mismatch ? "err" : undefined,
      });
      q.push({ id, arrIdx: i });
    }
    i++;
    if (i < vals.length && vals[i] !== null) {
      const id = `t-${i}`;
      const mismatch = other !== null && other[i] !== vals[i];
      out.push({
        id,
        label: String(vals[i]),
        parent_id: cur.id,
        side: "right",
        highlight: mismatch ? "err" : undefined,
      });
      q.push({ id, arrIdx: i });
    }
    i++;
  }
  return out;
}

function buildGraphPreview(adj: number[][], other: number[][] | null): { nodes: GraphVizNode[]; edges: GraphVizEdge[] } {
  const n = adj.length;
  const cx = 130;
  const cy = 95;
  const r = Math.min(72, 24 + n * 10);
  const nodes: GraphVizNode[] = adj.map((nbs, idx) => {
    const angle = (2 * Math.PI * idx) / Math.max(1, n) - Math.PI / 2;
    const otherNbs = other?.[idx] ?? null;
    const mismatch =
      other !== null &&
      (!otherNbs ||
        [...nbs].sort().join(",") !== [...otherNbs].sort().join(","));
    return {
      id: String(idx + 1),
      label: String(idx + 1),
      x: Math.round(cx + r * Math.cos(angle)),
      y: Math.round(cy + r * Math.sin(angle)),
      state: mismatch ? "err" : undefined,
    };
  });
  const seen = new Set<string>();
  const edges: GraphVizEdge[] = [];
  adj.forEach((nbs, idx) => {
    const u = idx + 1;
    for (const v of nbs) {
      const key = u < v ? `${u}-${v}` : `${v}-${u}`;
      if (!seen.has(key)) {
        seen.add(key);
        edges.push({ from: String(u), to: String(v) });
      }
    }
  });
  return { nodes, edges };
}

export function StructurePreview({
  renderHint,
  expectedDisplay,
  actualDisplay,
}: StructurePreviewProps) {
  if (renderHint === "linked_list") {
    const exp = tryParseJSON<number[]>(expectedDisplay);
    const act = tryParseJSON<number[]>(actualDisplay);
    if (!exp && !act) return null;
    return (
      <div
        data-testid="structure-preview-linked-list"
        style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(240px, 1fr))", gap: "10px" }}
      >
        {exp && (
          <div style={{ padding: "8px", borderRadius: "6px", border: "1px solid var(--border-hairline)", background: "var(--bg-elevated)" }}>
            <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "4px" }}>
              Cấu trúc kỳ vọng (Linked List)
            </div>
            <LinkedListVisualizer state={{ nodes: buildLinkedListNodes(exp, null) }} />
          </div>
        )}
        {act && (
          <div style={{ padding: "8px", borderRadius: "6px", border: "1px solid var(--border-hairline)", background: "var(--bg-elevated)" }}>
            <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "4px" }}>
              Cấu trúc thực tế (nút sai lệch tô đỏ san hô)
            </div>
            <LinkedListVisualizer state={{ nodes: buildLinkedListNodes(act, exp) }} />
          </div>
        )}
      </div>
    );
  }

  if (renderHint === "binary_tree") {
    const exp = tryParseJSON<(number | null)[]>(expectedDisplay);
    const act = tryParseJSON<(number | null)[]>(actualDisplay);
    if (!exp && !act) return null;
    return (
      <div
        data-testid="structure-preview-binary-tree"
        style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(240px, 1fr))", gap: "10px" }}
      >
        {exp && (
          <div style={{ padding: "8px", borderRadius: "6px", border: "1px solid var(--border-hairline)", background: "var(--bg-elevated)" }}>
            <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "4px" }}>
              Cây nhị phân kỳ vọng
            </div>
            <TreeVisualizer state={{ nodes: buildTreeNodesFromLevelOrder(exp, null) }} />
          </div>
        )}
        {act && (
          <div style={{ padding: "8px", borderRadius: "6px", border: "1px solid var(--border-hairline)", background: "var(--bg-elevated)" }}>
            <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "4px" }}>
              Cây nhị phân thực tế (nút sai lệch tô đỏ san hô)
            </div>
            <TreeVisualizer state={{ nodes: buildTreeNodesFromLevelOrder(act, exp) }} />
          </div>
        )}
      </div>
    );
  }

  if (renderHint === "graph") {
    const exp = tryParseJSON<number[][]>(expectedDisplay);
    const act = tryParseJSON<number[][]>(actualDisplay);
    if (!exp && !act) return null;
    return (
      <div
        data-testid="structure-preview-graph"
        style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(240px, 1fr))", gap: "10px" }}
      >
        {exp && (
          <div style={{ padding: "8px", borderRadius: "6px", border: "1px solid var(--border-hairline)", background: "var(--bg-elevated)" }}>
            <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "4px" }}>
              Đồ thị kỳ vọng
            </div>
            <GridGraphVisualizer state={{ mode: "graph", ...buildGraphPreview(exp, null) }} />
          </div>
        )}
        {act && (
          <div style={{ padding: "8px", borderRadius: "6px", border: "1px solid var(--border-hairline)", background: "var(--bg-elevated)" }}>
            <div style={{ fontSize: "11px", color: "var(--text-muted)", marginBottom: "4px" }}>
              Đồ thị thực tế
            </div>
            <GridGraphVisualizer state={{ mode: "graph", ...buildGraphPreview(act, exp) }} />
          </div>
        )}
      </div>
    );
  }

  return null;
}
