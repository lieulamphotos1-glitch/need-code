export interface PointerMarker {
  name: string;
  index: number;
  color?: string;
}

export interface ArrayPointerState {
  items: string[];
  pointers?: PointerMarker[];
  window?: [number, number];
  highlights?: Record<string, string>;
  note?: string;
}

export interface StackQueueState {
  kind: "stack" | "queue" | "heap" | string;
  items: string[];
  active_indices?: number[];
  auxiliary?: string[];
  auxiliary_label?: string;
  note?: string;
}

export interface LLNode {
  id: string;
  label: string;
  next_id?: string;
  highlight?: string;
}

export interface NamedTarget {
  name: string;
  target_id: string;
  color?: string;
}

export interface LinkedListState {
  nodes: LLNode[];
  pointers?: NamedTarget[];
  cycle_to_id?: string;
  note?: string;
}

export interface VizTreeNode {
  id: string;
  label: string;
  parent_id?: string;
  side?: string;
  highlight?: string;
  meta?: string;
}

export interface TreeState {
  nodes: VizTreeNode[];
  active_id?: string;
  queue_or_stack?: string[];
  note?: string;
}

export interface GridCell {
  value: string;
  state?: string;
}

export interface GraphVizNode {
  id: string;
  label: string;
  x: number;
  y: number;
  state?: string;
}

export interface GraphVizEdge {
  from: string;
  to: string;
  directed?: boolean;
  weight?: string;
  highlight?: string;
}

export interface GridGraphState {
  mode: "grid" | "graph" | string;
  grid?: GridCell[][];
  nodes?: GraphVizNode[];
  edges?: GraphVizEdge[];
  note?: string;
}

export interface DPCell {
  value: string;
  state?: string;
}

export interface DPTableState {
  row_labels?: string[];
  col_labels?: string[];
  cells: DPCell[][];
  dependencies?: [number, number][];
  active_cell?: [number, number];
  formula?: string;
  note?: string;
}

export interface TimelineInterval {
  id: string;
  label: string;
  start: number;
  end: number;
  lane: number;
  state?: string;
}

export interface IntervalTimelineState {
  min_val: number;
  max_val: number;
  intervals: TimelineInterval[];
  cursor?: number;
  note?: string;
}

export interface ByteRegion {
  name: string;
  kind: string;
  start: number;
  end: number;
  detail?: string;
}

export interface BNodeKVEntry {
  index: number;
  offset: number;
  key_len: number;
  val_len: number;
  key_hex: string;
  key_ascii: string;
  val_hex: string;
  val_ascii: string;
}

export interface BNodeDecoded {
  page_id: number;
  type: "leaf" | "internal" | "invalid" | string;
  type_code: number;
  nkeys: number;
  used_bytes: number;
  page_size: number;
  pointers?: number[];
  offsets?: number[];
  entries?: BNodeKVEntry[];
  regions?: ByteRegion[];
  raw_hex?: string;
  warnings?: string[];
}

export interface BTreePageSummary {
  page_id: number;
  type: string;
  nkeys: number;
  keys?: string[];
  children?: number[];
  used_bytes: number;
  capacity: number;
  warnings?: string[];
}

export interface BTreeSnapshot {
  root: number;
  pages: BTreePageSummary[];
  warnings?: string[];
}

export interface BTreePageLayoutState {
  tree?: BTreeSnapshot;
  page?: BNodeDecoded;
  note?: string;
}

export interface MVCCTransaction {
  id: string;
  start_ver: number;
  commit_ver?: number;
  status: string;
  read_ranges?: string[];
  write_keys?: string[];
  conflict_with?: string;
}

export interface FreeListSlot {
  page_id: number;
  version: number;
  reclaimable: boolean;
}

export interface MVCCTimelineState {
  current_version: number;
  transactions: MVCCTransaction[];
  free_list?: FreeListSlot[];
  note?: string;
}

export interface KVVarEntry {
  key: string;
  value: string;
  highlight?: string;
}

export interface KVVarsState {
  entries: KVVarEntry[];
  note?: string;
}

export function resolveToneColor(tone?: string): string {
  switch (tone) {
    case "accent":
    case "active":
      return "var(--accent)";
    case "ok":
    case "done":
    case "visited":
    case "committed":
      return "var(--status-ok)";
    case "warn":
    case "queued":
    case "merged":
      return "var(--status-warn)";
    case "err":
    case "conflict":
    case "aborted":
    case "mismatch":
      return "var(--status-err)";
    default:
      return "var(--border-hairline)";
  }
}

export function resolveToneFill(tone?: string): string {
  switch (tone) {
    case "accent":
    case "active":
      return "var(--accent-soft)";
    case "ok":
    case "done":
    case "visited":
    case "committed":
      return "var(--status-ok-soft)";
    case "warn":
    case "queued":
    case "merged":
      return "var(--status-warn-soft)";
    case "err":
    case "conflict":
    case "aborted":
    case "mismatch":
      return "var(--status-err-soft)";
    default:
      return "var(--bg-elevated)";
  }
}
