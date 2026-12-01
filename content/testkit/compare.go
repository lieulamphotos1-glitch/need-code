package testkit

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
)

func canonicalizeValue(v reflect.Value) string {
	if !v.IsValid() {
		return "null"
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return "null"
		}
		return canonicalizeValue(v.Elem())
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return "[]"
		}
		var sb strings.Builder
		sb.WriteByte('[')
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(canonicalizeValue(v.Index(i)))
		}
		sb.WriteByte(']')
		return sb.String()
	default:
		b, err := json.Marshal(v.Interface())
		if err != nil {
			return fmt.Sprintf("%#v", v.Interface())
		}
		return string(b)
	}
}

// EqualUnordered so sanh hai mang nhu tap da phan tu (chi sap xep mang ngoai, giu nguyen thu tu ben trong moi phan tu).
func EqualUnordered[T any](got, want []T) bool {
	if len(got) != len(want) {
		return false
	}
	gk := make([]string, len(got))
	wk := make([]string, len(want))
	for i := range got {
		gk[i] = canonicalizeValue(reflect.ValueOf(got[i]))
	}
	for i := range want {
		wk[i] = canonicalizeValue(reflect.ValueOf(want[i]))
	}
	slices.Sort(gk)
	slices.Sort(wk)
	return slices.Equal(gk, wk)
}

// EqualUnorderedNested so sanh tap hop cua cac tap hop (sap xep ca mang con lan mang ngoai).
func EqualUnorderedNested[T cmp.Ordered](got, want [][]T) bool {
	if len(got) != len(want) {
		return false
	}
	norm := func(xs [][]T) []string {
		keys := make([]string, len(xs))
		for i, inner := range xs {
			cp := slices.Clone(inner)
			slices.Sort(cp)
			keys[i] = canonicalizeValue(reflect.ValueOf(cp))
		}
		slices.Sort(keys)
		return keys
	}
	return slices.Equal(norm(got), norm(want))
}

// CustomInputJSON doc du lieu JSON dau vao tuy chinh tu bien moi truong NEEDCODE_CUSTOM_INPUT_FILE.
func CustomInputJSON(dst any) error {
	path := os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE")
	if path == "" {
		return fmt.Errorf("khong tim thay NEEDCODE_CUSTOM_INPUT_FILE")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("khong doc duoc file custom input: %w", err)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("dau vao JSON khong hop le: %w", err)
	}
	return nil
}

// WriteCustomExpected ghi ket qua chuan cua oracle ra NEEDCODE_CUSTOM_EXPECTED_FILE.
func WriteCustomExpected(v any) error {
	path := os.Getenv("NEEDCODE_CUSTOM_EXPECTED_FILE")
	if path == "" {
		return fmt.Errorf("khong tim thay NEEDCODE_CUSTOM_EXPECTED_FILE")
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("khong ma hoa duoc ket qua chuan: %w", err)
	}
	return os.WriteFile(path, raw, 0o600)
}

// ReadCustomExpected doc ket qua chuan cua oracle tu NEEDCODE_CUSTOM_EXPECTED_FILE.
func ReadCustomExpected(dst any) error {
	path := os.Getenv("NEEDCODE_CUSTOM_EXPECTED_FILE")
	if path == "" {
		return fmt.Errorf("khong tim thay NEEDCODE_CUSTOM_EXPECTED_FILE")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("khong doc duoc file ket qua chuan: %w", err)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("ket qua chuan JSON khong hop le: %w", err)
	}
	return nil
}

// MustJSON chuyen gia tri thanh chuoi JSON gon de hien thi trong test console.
func MustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}
