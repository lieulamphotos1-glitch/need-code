//go:build ignore

package byodb

func init() {
	tableEncodeKey = encodeKey
	tableEncodeValues = encodeValues
	tableDecodeValues = decodeValues
}

func escapeString(in []byte) []byte {
	return in
}

func encodeValues(out []byte, vals []Value) []byte {
	return out
}

func decodeValues(in []byte, out []Value) {
}

func encodeKey(out []byte, prefix uint32, vals []Value) []byte {
	return out
}
