//go:build ignore

package byodb

func encodeValues(out []byte, vals []Value) []byte {
	return out
}

func decodeValues(in []byte, out []Value) {
}

func encodeKey(out []byte, prefix uint32, vals []Value) []byte {
	return out
}

// encodeKeyPartial (Ch10): nối 0xff (+vô cực) khi cmp là CMP_GT hoặc CMP_LE.
func encodeKeyPartial(out []byte, prefix uint32, vals []Value, cmp int) []byte {
	return out
}
