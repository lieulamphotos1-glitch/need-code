import { describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { ArrayPointerVisualizer } from "../ArrayPointerVisualizer";
import { DPTableVisualizer } from "../DPTableVisualizer";
import { GridGraphVisualizer } from "../GridGraphVisualizer";
import { IntervalTimelineVisualizer } from "../IntervalTimelineVisualizer";
import { LinkedListVisualizer } from "../LinkedListVisualizer";
import { StackQueueVisualizer } from "../StackQueueVisualizer";
import { StructurePreview } from "../StructurePreview";
import { TreeVisualizer } from "../TreeVisualizer";
import { VisualizerRegistry } from "../VisualizerRegistry";

describe("7 DSA Pure-SVG Visualizers & StructurePreview", () => {
  it("renders ArrayPointerVisualizer with window and pointers", () => {
    const html = renderToStaticMarkup(
      <ArrayPointerVisualizer
        state={{
          items: ["2", "7", "11", "15"],
          pointers: [{ name: "L", index: 0, color: "accent" }, { name: "R", index: 3, color: "ok" }],
          window: [0, 1],
          highlights: { "0": "ok" },
          note: "target = 9",
        }}
      />,
    );
    expect(html).toContain("<svg");
    expect(html).toContain("^ L");
    expect(html).toContain("target = 9");
  });

  it("renders StackQueueVisualizer for stack and heap", () => {
    const html = renderToStaticMarkup(
      <StackQueueVisualizer
        state={{
          kind: "stack",
          items: ["(", "["],
          active_indices: [1],
          auxiliary: ["(", "[", "]", ")"],
          auxiliary_label: "Đầu vào",
        }}
      />,
    );
    expect(html).toContain("<svg");
    expect(html).toContain("Ngăn xếp");
    expect(html).toContain("top");
  });

  it("renders LinkedListVisualizer including cycle edge", () => {
    const html = renderToStaticMarkup(
      <LinkedListVisualizer
        state={{
          nodes: [
            { id: "n1", label: "3", next_id: "n2" },
            { id: "n2", label: "2", next_id: "n3", highlight: "accent" },
            { id: "n3", label: "-4" },
          ],
          pointers: [{ name: "slow", target_id: "n2" }],
          cycle_to_id: "n2",
        }}
      />,
    );
    expect(html).toContain("<svg");
    expect(html).toContain("slow");
    expect(html).toContain("stroke-dasharray");
  });

  it("renders TreeVisualizer hierarchical SVG", () => {
    const html = renderToStaticMarkup(
      <TreeVisualizer
        state={{
          nodes: [
            { id: "r", label: "3", side: "root" },
            { id: "l", label: "9", parent_id: "r", side: "left" },
            { id: "ri", label: "20", parent_id: "r", side: "right", highlight: "ok" },
          ],
          active_id: "r",
          queue_or_stack: ["9", "20"],
        }}
      />,
    );
    expect(html).toContain("<svg");
    expect(html).toContain("<circle");
    expect(html).toContain("20");
  });

  it("renders GridGraphVisualizer in both grid and graph modes", () => {
    const gridHtml = renderToStaticMarkup(
      <GridGraphVisualizer
        state={{
          mode: "grid",
          grid: [
            [{ value: "1", state: "visited" }, { value: "0" }],
            [{ value: "1", state: "active" }, { value: "1" }],
          ],
        }}
      />,
    );
    expect(gridHtml).toContain("<svg");
    expect(gridHtml).toContain("var(--status-ok)");

    const graphHtml = renderToStaticMarkup(
      <GridGraphVisualizer
        state={{
          mode: "graph",
          nodes: [
            { id: "1", label: "A", x: 50, y: 50, state: "active" },
            { id: "2", label: "B", x: 160, y: 50 },
          ],
          edges: [{ from: "1", to: "2", directed: true, weight: "3" }],
        }}
      />,
    );
    expect(graphHtml).toContain("<svg");
    expect(graphHtml).toContain("A");
    expect(graphHtml).toContain("B");
  });

  it("renders DPTableVisualizer with formula and active cell", () => {
    const html = renderToStaticMarkup(
      <DPTableVisualizer
        state={{
          row_labels: ["0", "1"],
          col_labels: ["0", "1"],
          cells: [
            [{ value: "1", state: "done" }, { value: "1", state: "done" }],
            [{ value: "1" }, { value: "2", state: "active" }],
          ],
          dependencies: [[0, 1], [1, 0]],
          active_cell: [1, 1],
          formula: "dp[r][c] = dp[r-1][c] + dp[r][c-1]",
        }}
      />,
    );
    expect(html).toContain("<svg");
    expect(html).toContain("dp[r][c] = dp[r-1][c] + dp[r][c-1]");
  });

  it("renders IntervalTimelineVisualizer with lanes and cursor", () => {
    const html = renderToStaticMarkup(
      <IntervalTimelineVisualizer
        state={{
          min_val: 0,
          max_val: 10,
          intervals: [
            { id: "i1", label: "[1,3]", start: 1, end: 3, lane: 0, state: "ok" },
            { id: "i2", label: "[2,6]", start: 2, end: 6, lane: 1, state: "warn" },
          ],
          cursor: 2,
        }}
      />,
    );
    expect(html).toContain("<svg");
    expect(html).toContain("[1,3]");
    expect(html).toContain("[2,6]");
  });

  it("renders StructurePreview with coral mismatch highlighting for linked_list and binary_tree", () => {
    const llHtml = renderToStaticMarkup(
      <StructurePreview
        renderHint="linked_list"
        expectedDisplay="[1,2,3]"
        actualDisplay="[1,9,3]"
      />,
    );
    expect(llHtml).toContain("var(--status-err)");

    const treeHtml = renderToStaticMarkup(
      <StructurePreview
        renderHint="binary_tree"
        expectedDisplay="[3,9,20,null,null,15,7]"
        actualDisplay="[3,9,99,null,null,15,7]"
      />,
    );
    expect(treeHtml).toContain("var(--status-err)");
    expect(treeHtml).toContain("99");
  });

  it("dispatches steps through VisualizerRegistry", () => {
    const html = renderToStaticMarkup(
      <VisualizerRegistry
        spec={{
          engine: "array_pointer",
          title: "Two Sum Demo",
          steps: [
            {
              label: "Bước 1",
              description: "Duyệt phần tử đầu tiên",
              state: { items: ["2", "7"], pointers: [{ name: "i", index: 0 }] },
            },
          ],
        }}
      />,
    );
    expect(html).toContain("Two Sum Demo");
    expect(html).toContain("Bước 1");
  });
});
