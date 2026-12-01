import { useState } from "react";
import type { VisualizerSpec } from "../api/types";
import { ArrayPointerVisualizer } from "./ArrayPointerVisualizer";
import { BTreePageVisualizer } from "./BTreePageVisualizer";
import { DPTableVisualizer } from "./DPTableVisualizer";
import { GridGraphVisualizer } from "./GridGraphVisualizer";
import { IntervalTimelineVisualizer } from "./IntervalTimelineVisualizer";
import { KVVarsInspector } from "./KVVarsInspector";
import { LinkedListVisualizer } from "./LinkedListVisualizer";
import { MVCCSnapshotVisualizer } from "./MVCCSnapshotVisualizer";
import { StackQueueVisualizer } from "./StackQueueVisualizer";
import { StepperControls } from "./StepperControls";
import { TreeVisualizer } from "./TreeVisualizer";
import type {
  ArrayPointerState,
  BTreePageLayoutState,
  DPTableState,
  GridGraphState,
  IntervalTimelineState,
  KVVarsState,
  LinkedListState,
  MVCCTimelineState,
  StackQueueState,
  TreeState,
} from "./types";

export function renderEngineVisual(engine: string, state: unknown) {
  switch (engine) {
    case "array_pointer":
      return <ArrayPointerVisualizer state={state as ArrayPointerState} />;
    case "stack_queue":
      return <StackQueueVisualizer state={state as StackQueueState} />;
    case "linked_list":
      return <LinkedListVisualizer state={state as LinkedListState} />;
    case "tree":
      return <TreeVisualizer state={state as TreeState} />;
    case "grid_graph":
      return <GridGraphVisualizer state={state as GridGraphState} />;
    case "dp_table":
      return <DPTableVisualizer state={state as DPTableState} />;
    case "interval_timeline":
      return <IntervalTimelineVisualizer state={state as IntervalTimelineState} />;
    case "btree_page_layout":
      return <BTreePageVisualizer state={state as BTreePageLayoutState} />;
    case "mvcc_timeline":
      return <MVCCSnapshotVisualizer state={state as MVCCTimelineState} />;
    case "kv_vars":
      return <KVVarsInspector state={state as KVVarsState} />;
    default:
      return (
        <pre
          className="font-mono"
          style={{ margin: 0, fontSize: "12px", color: "var(--text-secondary)", overflowX: "auto" }}
        >
          {JSON.stringify(state, null, 2)}
        </pre>
      );
  }
}

interface VisualizerRegistryProps {
  spec: VisualizerSpec;
}

export function VisualizerRegistry({ spec }: VisualizerRegistryProps) {
  const [stepIndex, setStepIndex] = useState(0);
  const steps = spec.steps ?? [];
  const safeIndex = Math.min(stepIndex, Math.max(0, steps.length - 1));
  const current = steps[safeIndex];

  return (
    <div
      style={{
        padding: "14px",
        borderRadius: "8px",
        border: "1px solid var(--border-hairline)",
        background: "var(--bg-elevated)",
      }}
    >
      <StepperControls
        title={spec.title}
        stepCount={steps.length}
        stepIndex={safeIndex}
        stepLabel={current?.label}
        stepDescription={current?.description}
        onStepChange={setStepIndex}
      />

      {current ? (
        <div
          style={{
            padding: "10px",
            borderRadius: "6px",
            background: "var(--bg-surface)",
            border: "1px solid var(--border-hairline)",
          }}
        >
          {renderEngineVisual(spec.engine, current.state)}
        </div>
      ) : (
        <div style={{ fontSize: "12.5px", color: "var(--text-muted)" }}>
          Chưa có bước dữ liệu nào cho bộ trực quan hóa này.
        </div>
      )}
    </div>
  );
}
