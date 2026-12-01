package trace

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// TraceFrame la mot khung hinh truc quan hoa song duoc ghi vao file trace.
type TraceFrame struct {
	Seq    int             `json:"seq"`
	CaseID string          `json:"case_id"`
	Engine string          `json:"engine"`
	Label  string          `json:"label"`
	State  json.RawMessage `json:"state"`
}

// PointerMarker danh dau vi tri mot con tro tren mang.
type PointerMarker struct {
	Name  string `json:"name"`
	Index int    `json:"index"`
	Color string `json:"color,omitempty"`
}

// ArrayPointerState mo ta trang thai cho engine array_pointer.
type ArrayPointerState struct {
	Items      []string          `json:"items"`
	Pointers   []PointerMarker   `json:"pointers,omitempty"`
	Window     *[2]int           `json:"window,omitempty"`
	Highlights map[string]string `json:"highlights,omitempty"`
	Note       string            `json:"note,omitempty"`
}

// StackQueueState mo ta trang thai cho engine stack_queue (stack, queue, heap).
type StackQueueState struct {
	Kind           string   `json:"kind"`
	Items          []string `json:"items"`
	ActiveIndices  []int    `json:"active_indices,omitempty"`
	Auxiliary      []string `json:"auxiliary,omitempty"`
	AuxiliaryLabel string   `json:"auxiliary_label,omitempty"`
	Note           string   `json:"note,omitempty"`
}

// LLNode la mot nut trong linked_list visualizer.
type LLNode struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	NextID    string `json:"next_id,omitempty"`
	Highlight string `json:"highlight,omitempty"`
}

// NamedTarget la nhan con tro gan vao mot nut cu the.
type NamedTarget struct {
	Name     string `json:"name"`
	TargetID string `json:"target_id"`
	Color    string `json:"color,omitempty"`
}

// LinkedListState mo ta trang thai cho engine linked_list.
type LinkedListState struct {
	Nodes     []LLNode      `json:"nodes"`
	Pointers  []NamedTarget `json:"pointers,omitempty"`
	CycleToID string        `json:"cycle_to_id,omitempty"`
	Note      string        `json:"note,omitempty"`
}

// VizTreeNode la mot nut trong tree visualizer (BST, Binary Tree, Trie, Backtracking).
type VizTreeNode struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	ParentID  string `json:"parent_id,omitempty"`
	Side      string `json:"side,omitempty"`
	Highlight string `json:"highlight,omitempty"`
	Meta      string `json:"meta,omitempty"`
}

// TreeState mo ta trang thai cho engine tree.
type TreeState struct {
	Nodes        []VizTreeNode `json:"nodes"`
	ActiveID     string        `json:"active_id,omitempty"`
	QueueOrStack []string      `json:"queue_or_stack,omitempty"`
	Note         string        `json:"note,omitempty"`
}

// GridCell la mot o trong luoi 2D cua grid_graph.
type GridCell struct {
	Value string `json:"value"`
	State string `json:"state,omitempty"`
}

// GraphVizNode la mot dinh trong do thi cua grid_graph.
type GraphVizNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	State string `json:"state,omitempty"`
}

// GraphVizEdge la mot canh trong do thi cua grid_graph.
type GraphVizEdge struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Directed  bool   `json:"directed,omitempty"`
	Weight    string `json:"weight,omitempty"`
	Highlight string `json:"highlight,omitempty"`
}

// GridGraphState mo ta trang thai cho engine grid_graph.
type GridGraphState struct {
	Mode  string         `json:"mode"`
	Grid  [][]GridCell   `json:"grid,omitempty"`
	Nodes []GraphVizNode `json:"nodes,omitempty"`
	Edges []GraphVizEdge `json:"edges,omitempty"`
	Note  string         `json:"note,omitempty"`
}

// DPCell la mot o trong bang quy hoach dong.
type DPCell struct {
	Value string `json:"value"`
	State string `json:"state,omitempty"`
}

// DPTableState mo ta trang thai cho engine dp_table.
type DPTableState struct {
	RowLabels    []string   `json:"row_labels,omitempty"`
	ColLabels    []string   `json:"col_labels,omitempty"`
	Cells        [][]DPCell `json:"cells"`
	Dependencies [][2]int   `json:"dependencies,omitempty"`
	ActiveCell   *[2]int    `json:"active_cell,omitempty"`
	Formula      string     `json:"formula,omitempty"`
	Note         string     `json:"note,omitempty"`
}

// TimelineInterval la mot khoang thoi gian tren truc toa do.
type TimelineInterval struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	Lane  int    `json:"lane"`
	State string `json:"state,omitempty"`
}

// IntervalTimelineState mo ta trang thai cho engine interval_timeline.
type IntervalTimelineState struct {
	MinVal    int                `json:"min_val"`
	MaxVal    int                `json:"max_val"`
	Intervals []TimelineInterval `json:"intervals"`
	Cursor    *int               `json:"cursor,omitempty"`
	Note      string             `json:"note,omitempty"`
}

// ByteRegion bieu dien mot vung byte trong trang 4KB BNode.
type ByteRegion struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Start  int    `json:"start"`
	End    int    `json:"end"`
	Detail string `json:"detail,omitempty"`
}

// BNodeKVEntry la mot cap key-value giai ma tu BNode []byte.
type BNodeKVEntry struct {
	Index    int    `json:"index"`
	Offset   int    `json:"offset"`
	KeyLen   int    `json:"key_len"`
	ValLen   int    `json:"val_len"`
	KeyHex   string `json:"key_hex"`
	KeyASCII string `json:"key_ascii"`
	ValHex   string `json:"val_hex"`
	ValASCII string `json:"val_ascii"`
}

// BNodeDecoded la ket qua giai ma an toan mot trang 4KB BNode []byte.
type BNodeDecoded struct {
	PageID    uint64         `json:"page_id"`
	Type      string         `json:"type"`
	TypeCode  uint16         `json:"type_code"`
	NKeys     uint16         `json:"nkeys"`
	UsedBytes int            `json:"used_bytes"`
	PageSize  int            `json:"page_size"`
	Pointers  []uint64       `json:"pointers,omitempty"`
	Offsets   []uint16       `json:"offsets,omitempty"`
	Entries   []BNodeKVEntry `json:"entries,omitempty"`
	Regions   []ByteRegion   `json:"regions,omitempty"`
	RawHex    string         `json:"raw_hex,omitempty"`
	Warnings  []string       `json:"warnings,omitempty"`
}

// BTreePageSummary la tom tat mot trang trong cay B+Tree da tang.
type BTreePageSummary struct {
	PageID    uint64   `json:"page_id"`
	Type      string   `json:"type"`
	NKeys     uint16   `json:"nkeys"`
	Keys      []string `json:"keys,omitempty"`
	Children  []uint64 `json:"children,omitempty"`
	UsedBytes int      `json:"used_bytes"`
	Capacity  int      `json:"capacity"`
	Warnings  []string `json:"warnings,omitempty"`
}

// BTreeSnapshot la anh chup tong quan cay B+Tree nhieu tang.
type BTreeSnapshot struct {
	Root     uint64             `json:"root"`
	Pages    []BTreePageSummary `json:"pages"`
	Warnings []string           `json:"warnings,omitempty"`
}

// BTreePageLayoutState mo ta trang thai cho engine btree_page_layout.
type BTreePageLayoutState struct {
	Tree *BTreeSnapshot `json:"tree,omitempty"`
	Page *BNodeDecoded  `json:"page,omitempty"`
	Note string         `json:"note,omitempty"`
}

// MVCCTransaction mo ta mot giao dich trong MVCC + OCC timeline.
type MVCCTransaction struct {
	ID           string   `json:"id"`
	StartVer     uint64   `json:"start_ver"`
	CommitVer    uint64   `json:"commit_ver,omitempty"`
	Status       string   `json:"status"`
	ReadRanges   []string `json:"read_ranges,omitempty"`
	WriteKeys    []string `json:"write_keys,omitempty"`
	ConflictWith string   `json:"conflict_with,omitempty"`
}

// FreeListSlot mo ta mot trang cho thu hoi gan phien ban trong FreeList Ch12.
type FreeListSlot struct {
	PageID      uint64 `json:"page_id"`
	Version     uint64 `json:"version"`
	Reclaimable bool   `json:"reclaimable"`
}

// MVCCTimelineState mo ta trang thai cho engine mvcc_timeline.
type MVCCTimelineState struct {
	CurrentVersion uint64            `json:"current_version"`
	Transactions   []MVCCTransaction `json:"transactions"`
	FreeList       []FreeListSlot    `json:"free_list,omitempty"`
	Note           string            `json:"note,omitempty"`
}

// KVVarEntry la mot bien khoa-gia tri trong inspector kv_vars.
type KVVarEntry struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Highlight string `json:"highlight,omitempty"`
}

// KVVarsState mo ta trang thai cho engine kv_vars.
type KVVarsState struct {
	Entries []KVVarEntry `json:"entries"`
	Note    string       `json:"note,omitempty"`
}

func decodeStrict(raw json.RawMessage, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("du lieu JSON du thua: %w", err)
	}
	return fmt.Errorf("du lieu JSON du thua")
}

// DecodeEngineState giai ma nghiem ngat JSON trang thai theo 10 engine hop dong chuan.
func DecodeEngineState(engine string, raw json.RawMessage) (any, error) {
	switch engine {
	case "array_pointer":
		var s ArrayPointerState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine array_pointer: %w", err)
		}
		return s, nil
	case "stack_queue":
		var s StackQueueState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine stack_queue: %w", err)
		}
		return s, nil
	case "linked_list":
		var s LinkedListState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine linked_list: %w", err)
		}
		return s, nil
	case "tree":
		var s TreeState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine tree: %w", err)
		}
		return s, nil
	case "grid_graph":
		var s GridGraphState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine grid_graph: %w", err)
		}
		return s, nil
	case "dp_table":
		var s DPTableState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine dp_table: %w", err)
		}
		return s, nil
	case "interval_timeline":
		var s IntervalTimelineState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine interval_timeline: %w", err)
		}
		return s, nil
	case "btree_page_layout":
		var s BTreePageLayoutState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine btree_page_layout: %w", err)
		}
		return s, nil
	case "mvcc_timeline":
		var s MVCCTimelineState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine mvcc_timeline: %w", err)
		}
		return s, nil
	case "kv_vars":
		var s KVVarsState
		if err := decodeStrict(raw, &s); err != nil {
			return nil, fmt.Errorf("engine kv_vars: %w", err)
		}
		return s, nil
	default:
		return nil, fmt.Errorf("engine truc quan hoa khong hop le: %q", engine)
	}
}
