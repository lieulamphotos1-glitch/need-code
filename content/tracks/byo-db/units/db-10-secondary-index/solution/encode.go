//go:build ignore

package byodb

import "encoding/binary"

// escapeString bảo toàn thứ tự byte cho chuỗi kết thúc bằng 0x00:
// 0x00 -> 0x01 0x01, 0x01 -> 0x01 0x02.
func escapeString(in []byte) []byte {
	zeros := 0
	ones := 0
	for _, b := range in {
		if b == 0 {
			zeros++
		} else if b == 1 {
			ones++
		}
	}
	if zeros+ones == 0 {
		return in
	}
	out := make([]byte, len(in)+zeros+ones)
	pos := 0
	for _, b := range in {
		if b <= 1 {
			out[pos] = 0x01
			out[pos+1] = b + 1
			pos += 2
		} else {
			out[pos] = b
			pos++
		}
	}
	return out
}

func unescapeString(in []byte) ([]byte, int) {
	out := make([]byte, 0, len(in))
	for i := 0; i < len(in); i++ {
		if in[i] == 0x00 {
			return out, i + 1
		}
		if in[i] == 0x01 {
			assert(i+1 < len(in))
			i++
			assert(in[i] == 0x01 || in[i] == 0x02)
			out = append(out, in[i]-1)
		} else {
			out = append(out, in[i])
		}
	}
	panic("chuỗi mã hóa thiếu byte kết thúc 0x00")
}

// encodeValues (Ch10): gắn byte tag kiểu dữ liệu đầu mỗi cột để không bao giờ bắt đầu bằng 0xff.
func encodeValues(out []byte, vals []Value) []byte {
	for _, v := range vals {
		out = append(out, byte(v.Type))
		switch v.Type {
		case TYPE_INT64:
			var buf [8]byte
			u := uint64(v.I64) + (1 << 63)
			binary.BigEndian.PutUint64(buf[:], u)
			out = append(out, buf[:]...)
		case TYPE_BYTES:
			out = append(out, escapeString(v.Str)...)
			out = append(out, 0x00)
		default:
			panic("kiểu giá trị không hợp lệ")
		}
	}
	return out
}

// decodeValues (Ch10): đọc byte tag kiểu dữ liệu rồi giải mã giá trị tương ứng.
func decodeValues(in []byte, out []Value) {
	pos := 0
	for i := range out {
		assert(pos < len(in))
		tag := uint32(in[pos])
		pos++
		assert(tag == out[i].Type)
		switch out[i].Type {
		case TYPE_INT64:
			assert(pos+8 <= len(in))
			u := binary.BigEndian.Uint64(in[pos : pos+8])
			out[i].I64 = int64(u - (1 << 63))
			pos += 8
		case TYPE_BYTES:
			s, consumed := unescapeString(in[pos:])
			out[i].Str = s
			pos += consumed
		default:
			panic("kiểu giá trị không hợp lệ")
		}
	}
}

// encodeKey ghép tiền tố 4 byte big-endian và các cột khóa.
func encodeKey(out []byte, prefix uint32, vals []Value) []byte {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], prefix)
	out = append(out, buf[:]...)
	return encodeValues(out, vals)
}

// encodeKeyPartial mã hóa khóa tiền tố cho range scan (0xff = +vô cực với CMP_GT/CMP_LE).
func encodeKeyPartial(out []byte, prefix uint32, vals []Value, cmp int) []byte {
	out = encodeKey(out, prefix, vals)
	if cmp == CMP_GT || cmp == CMP_LE {
		out = append(out, 0xff)
	}
	return out
}
