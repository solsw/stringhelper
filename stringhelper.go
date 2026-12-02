package stringhelper

import (
	"strings"
	"unicode/utf8"
)

// Insert inserts the values 'ss' into 's' at rune index 'i', returning the modified string.
// Each invalid UTF-8 byte counts as one rune and is preserved.
// Insert panics if 'i' is out of range.
func Insert(s string, i int, ss ...string) string {
	offset := 0
	for i > 0 && offset < len(s) {
		_, size := utf8.DecodeRuneInString(s[offset:])
		offset += size
		i--
	}
	if i != 0 {
		panic("stringhelper.Insert: rune index out of range")
	}
	return s[:offset] + strings.Join(ss, "") + s[offset:]
}

// SkipAny returns a copy of 's' with all Unicode code points contained in 'chars' removed.
// Invalid UTF-8 bytes match the replacement rune U+FFFD and are otherwise preserved.
func SkipAny(s, chars string) string {
	var b strings.Builder
	start := 0
	for i, r := range s {
		if strings.ContainsRune(chars, r) {
			b.WriteString(s[start:i])
			_, size := utf8.DecodeRuneInString(s[i:])
			start = i + size
		}
	}
	if start == 0 {
		return s
	}
	b.WriteString(s[start:])
	return b.String()
}

// JoinSkip is like [strings.Join], but skips the elements for which 'skip' (if provided) returns true.
func JoinSkip(elems []string, sep string, skip func(string) bool) string {
	if skip == nil {
		return strings.Join(elems, sep)
	}
	var b strings.Builder
	first := true
	for _, elem := range elems {
		if skip(elem) {
			continue
		}
		if !first {
			b.WriteString(sep)
		}
		b.WriteString(elem)
		first = false
	}
	return b.String()
}

// ReplaceNewLines replaces end-of-line markers (see [bufio.ScanLines]) within 's' with 'repl'.
func ReplaceNewLines(s, repl string) string {
	// "\r\n" must be matched before "\n" so existing CRLF markers are
	// consumed whole and not corrupted into "\r" + repl.
	return strings.NewReplacer("\r\n", repl, "\n", repl).Replace(s)
}

// StringToStrings slices 's' into all substrings separated by end-of-line markers (see [bufio.ScanLines]).
// If 's' is empty, a slice with a single element - an empty string - is returned.
func StringToStrings(s string) []string {
	return strings.Split(ReplaceNewLines(s, "\n"), "\n")
}
