# stringhelper
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/stringhelper.svg)](https://pkg.go.dev/github.com/solsw/stringhelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/stringhelper)

Helpers for Go's [string](https://go.dev/ref/spec#String_types).

## Installation

```sh
go get github.com/solsw/stringhelper
```

```go
import "github.com/solsw/stringhelper"
```

## API

### Manipulation

#### `Insert(s string, i int, ss ...string) string`

Inserts `ss` in order at rune index `i`. Index zero prepends, and an index equal to the rune count appends. Any index outside that range causes a panic.
Each invalid UTF-8 byte counts as one rune. The result preserves the original bytes on both sides of the insertion.

```go
stringhelper.Insert("acd", 1, "b")       // "abcd"
stringhelper.Insert("éa", 1, "X", "Y")   // "éXYa"
stringhelper.Insert("a\xffb", 2, "X")    // "a\xffXb"
```

#### `SkipAny(s, chars string) string`

Returns a copy of `s` with all Unicode code points contained in `chars` removed.
For matching, each invalid UTF-8 byte in either argument counts as the replacement rune U+FFFD. Retained bytes are copied verbatim.

```go
stringhelper.SkipAny("a,b;c", ",;")          // "abc"
stringhelper.SkipAny("a\xff,b", ",")         // "a\xffb"
stringhelper.SkipAny("a\xff\uFFFDb", "�")    // "ab"
```

#### `ReplaceNewLines(s, repl string) string`

Replaces end-of-line markers (`\r\n` and `\n`, see [`bufio.ScanLines`](https://pkg.go.dev/bufio#ScanLines)) within `s` with `repl`.
CRLF markers are matched before LF, so they are consumed whole and never corrupted into `\r` + `repl`.

```go
stringhelper.ReplaceNewLines("a\r\nb\nc", " ")  // "a b c"
```

### Joining

#### `JoinSkip(elems []string, sep string, skip func(string) bool) string`

Like [`strings.Join`](https://pkg.go.dev/strings#Join), but skips the elements for which `skip` returns true.
If `skip` is `nil`, behaves exactly like `strings.Join`.

```go
notEmpty := func(s string) bool { return s == "" }
stringhelper.JoinSkip([]string{"a", "", "b"}, "-", notEmpty)  // "a-b"
```

### Splitting

#### `StringToStrings(s string) []string`

Slices `s` into all substrings separated by end-of-line markers (see [`bufio.ScanLines`](https://pkg.go.dev/bufio#ScanLines)).
If `s` is empty, a slice with a single empty-string element is returned.

```go
stringhelper.StringToStrings("a\r\nb\nc")  // []string{"a", "b", "c"}
```

### Predicates

#### `IsEmptyOrWhite(s string) bool`

Reports whether `s` is empty or contains only white spaces, as defined by Unicode.

```go
stringhelper.IsEmptyOrWhite("")      // true
stringhelper.IsEmptyOrWhite("  \t")  // true
stringhelper.IsEmptyOrWhite("a")     // false
```

#### `IsUpper(s string) bool`

Reports whether every cased rune in `s` is uppercase. A titlecase rune makes both `IsUpper` and `IsLower` return false.
Both predicates return true for the empty string and for strings containing only uncased runes, such as digits.

```go
stringhelper.IsUpper("ABC")  // true
stringhelper.IsUpper("123")  // true
stringhelper.IsUpper("Abc")  // false
stringhelper.IsUpper("ℂ")    // true
stringhelper.IsUpper("ß")    // false
```

#### `IsLower(s string) bool`

Reports whether every cased rune in `s` is lowercase. As with `IsUpper`, uncased runes are ignored and a titlecase rune makes the result false.

```go
stringhelper.IsLower("abc")  // true
stringhelper.IsLower("123")  // true
stringhelper.IsLower("Abc")  // false
stringhelper.IsLower("ß")    // true
stringhelper.IsLower("ℂ")    // false
```
