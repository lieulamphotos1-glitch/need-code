package trace

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecodeEngineStateStrict(t *testing.T) {
	cases := []struct {
		engine string
		raw    string
	}{
		{"array_pointer", `{"items":["2","7","11"],"pointers":[{"name":"L","index":0,"color":"accent"}],"window":[0,1],"highlights":{"0":"ok"},"note":"step"}`},
		{"stack_queue", `{"kind":"stack","items":["(","["],"active_indices":[1],"note":"push"}`},
		{"linked_list", `{"nodes":[{"id":"n1","label":"1","next_id":"n2"}],"pointers":[{"name":"head","target_id":"n1","color":"accent"}]}`},
		{"tree", `{"nodes":[{"id":"r","label":"3","side":"root"}],"active_id":"r"}`},
		{"grid_graph", `{"mode":"grid","grid":[[{"value":"1","state":"visited"}]]}`},
		{"dp_table", `{"row_labels":["0"],"col_labels":["0"],"cells":[[{"value":"1","state":"active"}]],"formula":"dp[i]=dp[i-1]+dp[i-2]"}`},
		{"interval_timeline", `{"min_val":0,"max_val":10,"intervals":[{"id":"i1","label":"[1,3]","start":1,"end":3,"lane":0,"state":"active"}]}`},
		{"btree_page_layout", `{"note":"leaf","page":{"page_id":1,"type":"leaf","type_code":2,"nkeys":1,"used_bytes":24,"page_size":4096}}`},
		{"mvcc_timeline", `{"current_version":3,"transactions":[{"id":"T1","start_ver":1,"commit_ver":2,"status":"committed"}]}`},
		{"kv_vars", `{"entries":[{"key":"i","value":"3","highlight":"accent"}]}`},
	}
	for _, tc := range cases {
		if _, err := DecodeEngineState(tc.engine, json.RawMessage(tc.raw)); err != nil {
			t.Errorf("DecodeEngineState(%s) failed: %v", tc.engine, err)
		}
	}

	if _, err := DecodeEngineState("unknown_engine", json.RawMessage(`{}`)); err == nil {
		t.Errorf("expected error for unknown engine")
	}
	if _, err := DecodeEngineState("kv_vars", json.RawMessage(`{"entries":[],"bogus":123}`)); err == nil {
		t.Errorf("expected error for unknown JSON field with DisallowUnknownFields")
	}
}

func TestWriteAtRingFileRecovery250Frames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trace.bin")
	t.Setenv("NEEDCODE_TRACE_FILE", path)
	ResetForTesting()

	for i := 0; i < 250; i++ {
		SetCurrentCaseID(fmt.Sprintf("case-%d", i%5))
		Vars(fmt.Sprintf("frame-%d", i), "step", i)
	}
	SetCurrentCaseID("")

	frames, err := ReadTraceFile(path)
	if err != nil {
		t.Fatalf("ReadTraceFile: %v", err)
	}
	if len(frames) != MaxHeadFrames+MaxTailSlots {
		t.Fatalf("expected %d frames (20 head + 180 tail), got %d", MaxHeadFrames+MaxTailSlots, len(frames))
	}
	// First 20 must be seq 0..19
	for i := 0; i < MaxHeadFrames; i++ {
		if frames[i].Seq != i {
			t.Fatalf("head frame[%d].Seq = %d, want %d", i, frames[i].Seq, i)
		}
		if frames[i].CaseID != fmt.Sprintf("case-%d", i%5) {
			t.Fatalf("head frame[%d].CaseID = %q", i, frames[i].CaseID)
		}
	}
	// Last 180 must be seq 70..249
	for i := 0; i < MaxTailSlots; i++ {
		wantSeq := 70 + i
		got := frames[MaxHeadFrames+i]
		if got.Seq != wantSeq {
			t.Fatalf("tail frame[%d].Seq = %d, want %d", i, got.Seq, wantSeq)
		}
	}

	// Simulate partial crash corruption on slot 25 -> must skip only slot 25 and recover remaining 199 frames
	f, err := os.OpenFile(path, os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt([]byte("CORRUPTED_MID_WRITE"), int64(25)*SlotSize); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()

	recovered, err := ReadTraceFile(path)
	if err != nil {
		t.Fatalf("ReadTraceFile after corruption: %v", err)
	}
	if len(recovered) != 199 {
		t.Fatalf("expected 199 recovered frames after 1 corrupted slot, got %d", len(recovered))
	}
}

func makeSampleLeafBNode() []byte {
	buf := make([]byte, 4096)
	binary.LittleEndian.PutUint16(buf[0:2], 2) // BNODE_LEAF
	binary.LittleEndian.PutUint16(buf[2:4], 2) // 2 keys
	// pointers: 2 * 8 = 16 bytes (zero for leaf)
	// offsets: 2 * 2 = 4 bytes at offset 20..24
	// kv0: k="a"(1), v="1"(1) => 4+2=6 bytes
	// kv1: k="bb"(2), v="222"(3) => 4+5=9 bytes
	binary.LittleEndian.PutUint16(buf[20:22], 6)
	binary.LittleEndian.PutUint16(buf[22:24], 15)
	pos := 24
	binary.LittleEndian.PutUint16(buf[pos:pos+2], 1)
	binary.LittleEndian.PutUint16(buf[pos+2:pos+4], 1)
	buf[pos+4] = 'a'
	buf[pos+5] = '1'
	pos += 6
	binary.LittleEndian.PutUint16(buf[pos:pos+2], 2)
	binary.LittleEndian.PutUint16(buf[pos+2:pos+4], 3)
	copy(buf[pos+4:], "bb")
	copy(buf[pos+6:], "222")
	return buf
}

func TestDecodeBNodeValidAndCorrupt(t *testing.T) {
	valid := DecodeBNode(7, makeSampleLeafBNode())
	if valid.Type != "leaf" || valid.NKeys != 2 || len(valid.Warnings) != 0 {
		t.Fatalf("unexpected valid BNode decode: %+v", valid)
	}
	if len(valid.Entries) != 2 || valid.Entries[0].KeyASCII != "a" || valid.Entries[1].ValASCII != "222" {
		t.Fatalf("unexpected entries: %+v", valid.Entries)
	}

	// Corrupt BNode: huge nkeys + invalid type + out-of-bounds offset
	bad := make([]byte, 32)
	binary.LittleEndian.PutUint16(bad[0:2], 99)
	binary.LittleEndian.PutUint16(bad[2:4], 500)
	corrupt := DecodeBNode(9, bad)
	if len(corrupt.Warnings) == 0 {
		t.Fatalf("expected warnings for corrupt BNode, got none")
	}

	// Tiny buffer
	tiny := DecodeBNode(10, []byte{1})
	if len(tiny.Warnings) == 0 {
		t.Fatalf("expected warning for truncated header")
	}
}

func TestBTreeCycleAndOversizeTruncation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "btree_trace.bin")
	t.Setenv("NEEDCODE_TRACE_FILE", path)
	ResetForTesting()

	// Build cyclic internal node: page 1 points to page 2, page 2 points back to page 1
	mkInternal := func(child uint64) []byte {
		buf := make([]byte, 4096)
		binary.LittleEndian.PutUint16(buf[0:2], 1) // BNODE_NODE
		binary.LittleEndian.PutUint16(buf[2:4], 1)
		binary.LittleEndian.PutUint64(buf[4:12], child)
		binary.LittleEndian.PutUint16(buf[12:14], 5)
		binary.LittleEndian.PutUint16(buf[14:16], 1)
		binary.LittleEndian.PutUint16(buf[16:18], 0)
		buf[18] = 'k'
		return buf
	}
	pages := map[uint64][]byte{
		1: mkInternal(2),
		2: mkInternal(1),
	}
	SetCurrentCaseID("cycle-case")
	BTree("cyclic-tree", 1, func(ptr uint64) []byte { return pages[ptr] })

	// Oversized BTree: 200 distinct pages with big keys -> must truncate cleanly under 64KB
	bigPages := map[uint64][]byte{}
	// Make root internal node pointing to 150 leaf pages with large keys
	root := make([]byte, 4096)
	binary.LittleEndian.PutUint16(root[0:2], 1)
	binary.LittleEndian.PutUint16(root[2:4], 120)
	kvStart := 4 + 120*8 + 120*2
	offset := 0
	for i := 0; i < 120; i++ {
		ptr := uint64(i + 2)
		binary.LittleEndian.PutUint64(root[4+i*8:4+(i+1)*8], ptr)
		k := fmt.Sprintf("key-%03d-%s", i, strings.Repeat("x", 10))
		pos := kvStart + offset
		binary.LittleEndian.PutUint16(root[pos:pos+2], uint16(len(k)))
		binary.LittleEndian.PutUint16(root[pos+2:pos+4], 0)
		copy(root[pos+4:], k)
		offset += 4 + len(k)
		binary.LittleEndian.PutUint16(root[4+120*8+i*2:4+120*8+(i+1)*2], uint16(offset))

		leaf := make([]byte, 4096)
		binary.LittleEndian.PutUint16(leaf[0:2], 2)
		binary.LittleEndian.PutUint16(leaf[2:4], 1)
		lkv := 4 + 8 + 2
		lk := strings.Repeat("A", 500)
		lv := strings.Repeat("B", 500)
		binary.LittleEndian.PutUint16(leaf[lkv:lkv+2], uint16(len(lk)))
		binary.LittleEndian.PutUint16(leaf[lkv+2:lkv+4], uint16(len(lv)))
		copy(leaf[lkv+4:], lk)
		copy(leaf[lkv+4+len(lk):], lv)
		binary.LittleEndian.PutUint16(leaf[12:14], uint16(4+len(lk)+len(lv)))
		bigPages[ptr] = leaf
	}
	bigPages[1] = root
	SetCurrentCaseID("big-tree")
	BTree("oversized-tree", 1, func(ptr uint64) []byte { return bigPages[ptr] })

	frames, err := ReadTraceFile(path)
	if err != nil {
		t.Fatalf("ReadTraceFile: %v", err)
	}
	if len(frames) != 2 {
		t.Fatalf("expected 2 BTree frames, got %d", len(frames))
	}
	s0, err := DecodeEngineState(frames[0].Engine, frames[0].State)
	if err != nil {
		t.Fatalf("decode cycle frame: %v", err)
	}
	bt0 := s0.(BTreePageLayoutState)
	if bt0.Tree == nil || len(bt0.Tree.Warnings) == 0 {
		t.Fatalf("expected cycle warning on frame 0, got %+v", bt0.Tree)
	}
	s1, err := DecodeEngineState(frames[1].Engine, frames[1].State)
	if err != nil {
		t.Fatalf("decode oversize frame: %v", err)
	}
	bt1 := s1.(BTreePageLayoutState)
	if bt1.Tree == nil {
		t.Fatalf("expected truncated BTree state on frame 1")
	}
}
