package trace

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sort"
	"sync"
)

const (
	// MaxHeadFrames la so frame dau duoc giu co dinh khong bi ghi de.
	MaxHeadFrames = 20
	// MaxTailSlots la so slot duoi ghi vong truc tiep bang WriteAt.
	MaxTailSlots = 180
	// TotalSlots la tong so slot co dinh trong file trace.
	TotalSlots = MaxHeadFrames + MaxTailSlots
	// SlotSize la kich thuoc co dinh moi slot (64KB).
	SlotSize = 65536
	// slotHeaderSize: magic(4) + seq(8) + payloadLen(4) + crc32(4) = 20 byte.
	slotHeaderSize = 20
	// MaxFramePayload la dung luong JSON toi da trong moi slot.
	MaxFramePayload = SlotSize - slotHeaderSize
)

var slotMagic = [4]byte{'N', 'F', 'R', 'M'}

var (
	writerMu      sync.Mutex
	activeFile    *os.File
	activePath    string
	nextSeq       int
	currentCaseID string
)

// SetCurrentCaseID gan case_id hien tai cho cac frame sap phat sinh.
func SetCurrentCaseID(id string) {
	writerMu.Lock()
	defer writerMu.Unlock()
	currentCaseID = id
}

// CurrentCaseID tra ve case_id hien tai.
func CurrentCaseID() string {
	writerMu.Lock()
	defer writerMu.Unlock()
	return currentCaseID
}

// ResetForTesting dong file trace hien tai va dat lai bo dem (phuc vu unit test).
func ResetForTesting() {
	writerMu.Lock()
	defer writerMu.Unlock()
	if activeFile != nil {
		_ = activeFile.Close()
		activeFile = nil
	}
	activePath = ""
	nextSeq = 0
	currentCaseID = ""
}

func ensureTraceFileLocked() (*os.File, error) {
	path := os.Getenv("NEEDCODE_TRACE_FILE")
	if path == "" {
		return nil, nil
	}
	if activeFile != nil && activePath == path {
		return activeFile, nil
	}
	if activeFile != nil {
		_ = activeFile.Close()
		activeFile = nil
		activePath = ""
		nextSeq = 0
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	activeFile = f
	activePath = path
	nextSeq = 0
	return f, nil
}

// Emit ghi ngay mot TraceFrame xuong file trace bang WriteAt de chiu duoc SIGKILL va stack overflow.
func Emit(engine, label string, state any) {
	writerMu.Lock()
	defer writerMu.Unlock()

	f, err := ensureTraceFileLocked()
	if err != nil || f == nil {
		return
	}

	stateBytes, err := json.Marshal(state)
	if err != nil {
		return
	}

	seq := nextSeq
	frame := TraceFrame{
		Seq:    seq,
		CaseID: currentCaseID,
		Engine: engine,
		Label:  label,
		State:  json.RawMessage(stateBytes),
	}

	payload, err := json.Marshal(frame)
	if err != nil {
		return
	}
	if len(payload) > MaxFramePayload {
		// Cat bot an toan thanh khung canh bao de khong lam hong slot 64KB.
		fallbackState, _ := json.Marshal(KVVarsState{
			Entries: []KVVarEntry{{
				Key:       "canh_bao",
				Value:     fmt.Sprintf("Frame %q (%s) vượt giới hạn 64KB (%d byte), đã cắt gọn để bảo toàn trace.", label, engine, len(payload)),
				Highlight: "warn",
			}},
			Note: "Dữ liệu trực quan hóa bị cắt gọn do vượt 64KB/frame.",
		})
		frame.Engine = "kv_vars"
		frame.State = fallbackState
		payload, err = json.Marshal(frame)
		if err != nil || len(payload) > MaxFramePayload {
			return
		}
	}

	slotIdx := seq
	if seq >= MaxHeadFrames {
		slotIdx = MaxHeadFrames + ((seq - MaxHeadFrames) % MaxTailSlots)
	}

	record := make([]byte, slotHeaderSize+len(payload))
	copy(record[0:4], slotMagic[:])
	binary.LittleEndian.PutUint64(record[4:12], uint64(seq))
	binary.LittleEndian.PutUint32(record[12:16], uint32(len(payload)))
	binary.LittleEndian.PutUint32(record[16:20], crc32.ChecksumIEEE(payload))
	copy(record[slotHeaderSize:], payload)

	offset := int64(slotIdx) * SlotSize
	if _, err := f.WriteAt(record, offset); err != nil {
		return
	}
	nextSeq++
}

// Vars phat nhanh mot frame kv_vars tu cac cap key, value.
func Vars(label string, kvs ...any) {
	entries := make([]KVVarEntry, 0, len(kvs)/2)
	for i := 0; i+1 < len(kvs); i += 2 {
		entries = append(entries, KVVarEntry{
			Key:   fmt.Sprint(kvs[i]),
			Value: fmt.Sprint(kvs[i+1]),
		})
	}
	Emit("kv_vars", label, KVVarsState{Entries: entries})
}

// ReadTraceFile doc lai toan bo frame hop le (20 dau + toi da 180 duoi) sap xep tang dan theo Seq.
func ReadTraceFile(path string) ([]TraceFrame, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := info.Size()
	if size <= 0 {
		return nil, nil
	}

	nSlots := int((size + SlotSize - 1) / SlotSize)
	if nSlots > TotalSlots {
		nSlots = TotalSlots
	}

	hdr := make([]byte, slotHeaderSize)
	frames := make([]TraceFrame, 0, nSlots)
	for slot := 0; slot < nSlots; slot++ {
		offset := int64(slot) * SlotSize
		if offset+slotHeaderSize > size {
			continue
		}
		if _, err := f.ReadAt(hdr, offset); err != nil && !errors.Is(err, io.EOF) {
			continue
		}
		if hdr[0] != slotMagic[0] || hdr[1] != slotMagic[1] || hdr[2] != slotMagic[2] || hdr[3] != slotMagic[3] {
			continue
		}
		seq := binary.LittleEndian.Uint64(hdr[4:12])
		plen := binary.LittleEndian.Uint32(hdr[12:16])
		wantCRC := binary.LittleEndian.Uint32(hdr[16:20])
		if plen == 0 || plen > MaxFramePayload || offset+slotHeaderSize+int64(plen) > size {
			continue
		}
		payload := make([]byte, plen)
		n, err := f.ReadAt(payload, offset+slotHeaderSize)
		if (err != nil && !errors.Is(err, io.EOF)) || n != int(plen) {
			continue
		}
		if crc32.ChecksumIEEE(payload) != wantCRC {
			continue
		}
		var frame TraceFrame
		if err := json.Unmarshal(payload, &frame); err != nil {
			continue
		}
		frame.Seq = int(seq)
		frames = append(frames, frame)
	}

	sort.Slice(frames, func(i, j int) bool {
		return frames[i].Seq < frames[j].Seq
	})
	return frames, nil
}
