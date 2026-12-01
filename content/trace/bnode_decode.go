package trace

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	bnodeHeaderSize = 4
	bnodePageSize   = 4096
	bnodeTypeNode   = 1
	bnodeTypeLeaf   = 2
)

func safeASCII(b []byte, limit int) string {
	if len(b) > limit {
		b = b[:limit]
	}
	var sb strings.Builder
	for _, c := range b {
		if c >= 32 && c <= 126 {
			sb.WriteByte(c)
		} else {
			sb.WriteByte('.')
		}
	}
	return sb.String()
}

func boundedHex(b []byte, limit int) string {
	if len(b) > limit {
		return hex.EncodeToString(b[:limit]) + "..."
	}
	return hex.EncodeToString(b)
}

// DecodeBNode giai ma an toan mot trang 4KB BNode []byte theo bo cuc Ch04, khong bao gio panic.
func DecodeBNode(pageID uint64, raw []byte) BNodeDecoded {
	out := BNodeDecoded{
		PageID:   pageID,
		Type:     "invalid",
		PageSize: len(raw),
	}
	if len(raw) == 0 {
		out.Warnings = append(out.Warnings, "Trang rỗng (0 byte).")
		return out
	}
	if len(raw) < bnodeHeaderSize {
		out.Warnings = append(out.Warnings, fmt.Sprintf("Header thiếu byte (%d < 4).", len(raw)))
		out.RawHex = boundedHex(raw, 256)
		return out
	}

	btype := binary.LittleEndian.Uint16(raw[0:2])
	nkeys := binary.LittleEndian.Uint16(raw[2:4])
	out.TypeCode = btype
	out.NKeys = nkeys
	switch btype {
	case bnodeTypeNode:
		out.Type = "internal"
	case bnodeTypeLeaf:
		out.Type = "leaf"
	default:
		out.Type = "invalid"
		out.Warnings = append(out.Warnings, fmt.Sprintf("btype không hợp lệ: %d (chỉ nhận 1=internal hoặc 2=leaf).", btype))
	}

	out.Regions = append(out.Regions, ByteRegion{
		Name:   "Header",
		Kind:   "header",
		Start:  0,
		End:    bnodeHeaderSize,
		Detail: fmt.Sprintf("btype=%d (%s), nkeys=%d", btype, out.Type, nkeys),
	})

	ptrStart := bnodeHeaderSize
	ptrEnd := ptrStart + int(nkeys)*8
	offStart := ptrEnd
	offEnd := offStart + int(nkeys)*2
	if offEnd > len(raw) {
		out.Warnings = append(out.Warnings, fmt.Sprintf("nkeys=%d vượt kích thước trang %d byte (cần ít nhất %d byte cho pointers+offsets).", nkeys, len(raw), offEnd))
		out.UsedBytes = len(raw)
		out.RawHex = boundedHex(raw, 256)
		return out
	}

	out.Pointers = make([]uint64, nkeys)
	for i := 0; i < int(nkeys); i++ {
		p := ptrStart + i*8
		out.Pointers[i] = binary.LittleEndian.Uint64(raw[p : p+8])
	}
	if ptrEnd > ptrStart {
		out.Regions = append(out.Regions, ByteRegion{
			Name:   "Pointers",
			Kind:   "pointers",
			Start:  ptrStart,
			End:    ptrEnd,
			Detail: fmt.Sprintf("%d con trỏ 8 byte", nkeys),
		})
	}

	out.Offsets = make([]uint16, nkeys)
	for i := 0; i < int(nkeys); i++ {
		p := offStart + i*2
		out.Offsets[i] = binary.LittleEndian.Uint16(raw[p : p+2])
	}
	if offEnd > offStart {
		out.Regions = append(out.Regions, ByteRegion{
			Name:   "Offsets",
			Kind:   "offsets",
			Start:  offStart,
			End:    offEnd,
			Detail: fmt.Sprintf("%d offset 2 byte", nkeys),
		})
	}

	kvBase := offEnd
	maxEnd := kvBase
	for i := 0; i < int(nkeys); i++ {
		rel := 0
		if i > 0 {
			rel = int(out.Offsets[i-1])
		}
		pos := kvBase + rel
		if pos+4 > len(raw) {
			out.Warnings = append(out.Warnings, fmt.Sprintf("KV[%d] có offset %d vượt biên trang %d byte.", i, pos, len(raw)))
			break
		}
		klen := int(binary.LittleEndian.Uint16(raw[pos : pos+2]))
		vlen := int(binary.LittleEndian.Uint16(raw[pos+2 : pos+4]))
		entryEnd := pos + 4 + klen + vlen
		if entryEnd > len(raw) {
			out.Warnings = append(out.Warnings, fmt.Sprintf("KV[%d] có klen=%d, vlen=%d vượt biên trang %d byte.", i, klen, vlen, len(raw)))
			break
		}
		keyBytes := raw[pos+4 : pos+4+klen]
		valBytes := raw[pos+4+klen : entryEnd]
		out.Entries = append(out.Entries, BNodeKVEntry{
			Index:    i,
			Offset:   pos,
			KeyLen:   klen,
			ValLen:   vlen,
			KeyHex:   boundedHex(keyBytes, 32),
			KeyASCII: safeASCII(keyBytes, 48),
			ValHex:   boundedHex(valBytes, 32),
			ValASCII: safeASCII(valBytes, 48),
		})
		out.Regions = append(out.Regions, ByteRegion{
			Name:   fmt.Sprintf("KV[%d]", i),
			Kind:   "kv",
			Start:  pos,
			End:    entryEnd,
			Detail: fmt.Sprintf("k=%q (%dB), v=%q (%dB)", safeASCII(keyBytes, 24), klen, safeASCII(valBytes, 24), vlen),
		})
		if entryEnd > maxEnd {
			maxEnd = entryEnd
		}
	}

	if nkeys > 0 {
		declaredEnd := kvBase + int(out.Offsets[nkeys-1])
		if declaredEnd > len(raw) {
			out.Warnings = append(out.Warnings, fmt.Sprintf("Tổng kích thước khai báo (%d byte) vượt biên trang (%d byte).", declaredEnd, len(raw)))
		} else if declaredEnd > maxEnd {
			maxEnd = declaredEnd
		}
	}
	out.UsedBytes = maxEnd
	if maxEnd < len(raw) {
		out.Regions = append(out.Regions, ByteRegion{
			Name:   "Vùng trống",
			Kind:   "free",
			Start:  maxEnd,
			End:    len(raw),
			Detail: fmt.Sprintf("Còn trống %d byte", len(raw)-maxEnd),
		})
	}
	previewLen := maxEnd
	if previewLen < 64 {
		previewLen = 64
	}
	if previewLen > 512 {
		previewLen = 512
	}
	if previewLen > len(raw) {
		previewLen = len(raw)
	}
	out.RawHex = hex.EncodeToString(raw[:previewLen])
	return out
}

// BNode phát một frame btree_page_layout giải mã trực tiếp trang BNode 4KB của người học.
func BNode(label string, pageID uint64, raw []byte) {
	decoded := DecodeBNode(pageID, raw)
	Emit("btree_page_layout", label, BTreePageLayoutState{
		Page: &decoded,
		Note: label,
	})
}

// BTree duyệt cây B+Tree từ root (có chống chu trình và cắt gọn dưới 64KB) để trực quan hóa sống.
func BTree(label string, root uint64, getPage func(uint64) []byte) {
	if root == 0 || getPage == nil {
		Emit("btree_page_layout", label, BTreePageLayoutState{
			Tree: &BTreeSnapshot{Root: root, Pages: []BTreePageSummary{}},
			Note: "Cây rỗng (root = 0).",
		})
		return
	}

	const maxWalkPages = 48
	visited := make(map[uint64]bool)
	queue := []uint64{root}
	snap := &BTreeSnapshot{
		Root:  root,
		Pages: make([]BTreePageSummary, 0, 16),
	}
	var rootDecoded *BNodeDecoded

	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]
		if visited[pid] {
			snap.Warnings = append(snap.Warnings, fmt.Sprintf("Phát hiện chu trình tham chiếu tới trang %d.", pid))
			continue
		}
		if len(snap.Pages) >= maxWalkPages {
			snap.Warnings = append(snap.Warnings, fmt.Sprintf("Cây có nhiều hơn %d trang; đã cắt gọn để giữ frame dưới 64KB.", maxWalkPages))
			break
		}
		visited[pid] = true

		raw := getPage(pid)
		dec := DecodeBNode(pid, raw)
		if pid == root {
			cp := dec
			rootDecoded = &cp
		}

		keys := make([]string, 0, len(dec.Entries))
		for i, e := range dec.Entries {
			if i >= 12 {
				keys = append(keys, fmt.Sprintf("(+%d khóa nữa)", len(dec.Entries)-i))
				break
			}
			keys = append(keys, safeASCII([]byte(e.KeyASCII), 24))
		}
		var children []uint64
		if dec.Type == "internal" {
			children = make([]uint64, 0, len(dec.Pointers))
			for _, child := range dec.Pointers {
				if child == 0 {
					continue
				}
				children = append(children, child)
				if visited[child] {
					snap.Warnings = append(snap.Warnings, fmt.Sprintf("Phát hiện chu trình từ trang %d tới trang %d.", pid, child))
					continue
				}
				queue = append(queue, child)
			}
		}

		capBytes := dec.PageSize
		if capBytes == 0 {
			capBytes = bnodePageSize
		}
		snap.Pages = append(snap.Pages, BTreePageSummary{
			PageID:    pid,
			Type:      dec.Type,
			NKeys:     dec.NKeys,
			Keys:      keys,
			Children:  children,
			UsedBytes: dec.UsedBytes,
			Capacity:  capBytes,
			Warnings:  dec.Warnings,
		})
	}

	state := BTreePageLayoutState{
		Tree: snap,
		Page: rootDecoded,
		Note: label,
	}

	// Bảo đảm payload nằm gọn dưới giới hạn 64KB của slot trace.
	for {
		b, err := json.Marshal(state)
		if err == nil && len(b) < MaxFramePayload-1024 {
			break
		}
		if state.Page != nil && len(state.Page.RawHex) > 0 {
			state.Page.RawHex = ""
			state.Page.Entries = nil
			state.Page.Regions = nil
			snap.Warnings = append(snap.Warnings, "Đã lược chi tiết hex trang gốc để vừa hạn mức 64KB.")
			continue
		}
		if len(snap.Pages) > 8 {
			snap.Pages = snap.Pages[:len(snap.Pages)/2]
			snap.Warnings = append(snap.Warnings, "Đã giảm số trang hiển thị trong BTree snapshot để vừa hạn mức 64KB.")
			continue
		}
		break
	}

	Emit("btree_page_layout", label, state)
}
