package gostringsrunesbytes

import "strings"

func ReverseRunes(s string) string {
	runes := []rune(s)
	for l, r := 0, len(runes)-1; l < r; l, r = l+1, r-1 {
		runes[l], runes[r] = runes[r], runes[l]
	}
	return string(runes)
}

func isASCIIAlnum(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func toASCIILower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func IsASCIIPalindrome(s string) bool {
	l, r := 0, len(s)-1
	for l < r {
		for l < r && !isASCIIAlnum(s[l]) {
			l++
		}
		for l < r && !isASCIIAlnum(s[r]) {
			r--
		}
		if toASCIILower(s[l]) != toASCIILower(s[r]) {
			return false
		}
		l++
		r--
	}
	return true
}

func JoinWithBuilder(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		return parts[0]
	}
	totalLen := len(sep) * (len(parts) - 1)
	for _, p := range parts {
		totalLen += len(p)
	}
	var b strings.Builder
	b.Grow(totalLen)
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		b.WriteString(sep)
		b.WriteString(p)
	}
	return b.String()
}
