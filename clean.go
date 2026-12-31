package termtext

import (
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// This file is the package textsafe of justz (github.com/igorlino/justz,
// internal/textsafe, commit 8da0177), by the same author.

const replacement = '�'

// Text is for prose that may span lines. Newlines and tabs stay; a CRLF pair
// becomes a newline; every other dangerous character becomes U+FFFD.
func Text(s string) string {
	return clean(s, false)
}

// Line is for text that sits in one row: names, labels, descriptions, paths.
// Like Text, but a newline or a tab becomes one space, so a value cannot start
// a forged row.
func Line(s string) string {
	return clean(s, true)
}

// Untrusted is text that the program did not write. It prints as Line does,
// with every verb of package fmt that prints a string, so a value of this type
// cannot reach a terminal as it is. Convert with string(u) only for a use that
// is not a terminal, such as a file or a comparison.
type Untrusted string

// String returns the text as Line gives it.
func (u Untrusted) String() string { return Line(string(u)) }

// GoString returns the cleaned text in quotes, for the %#v verb.
func (u Untrusted) GoString() string { return strconv.Quote(Line(string(u))) }

// Styled is Text for the output of another program, such as a log: colour and
// style sequences (ESC [ numbers m) stay, and everything else that Text
// replaces is replaced. A kept sequence can still hide text, with the conceal
// style or with the same colour for text and background, so use Text when the
// source is hostile and not only untidy. Styled closes the styles at the end
// when the text has one.
func Styled(s string) string {
	if !strings.Contains(s, "\x1b[") {
		return Text(s)
	}
	var b strings.Builder
	styled := false
	for len(s) > 0 {
		i := strings.Index(s, "\x1b[")
		if i < 0 {
			break
		}
		n := sgrLen(s[i:])
		if n == 0 {
			// Not a style: the ESC goes to Text with what is before it.
			b.WriteString(Text(s[:i+1]))
			s = s[i+1:]
			continue
		}
		b.WriteString(Text(s[:i]))
		b.WriteString(s[i : i+n])
		styled = true
		s = s[i+n:]
	}
	b.WriteString(Text(s))
	if styled {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// sgrLen is the length of the style sequence at the start of s, which starts
// with ESC [, or 0 when it is none: only digits, ";" and ":" before the "m",
// and at most 32 bytes of them.
func sgrLen(s string) int {
	for i := 2; i < len(s) && i < 35; i++ {
		c := s[i]
		switch {
		case c == 'm':
			return i + 1
		case c >= '0' && c <= '9', c == ';', c == ':':
		default:
			return 0
		}
	}
	return 0
}

func clean(s string, oneLine bool) string {
	if !needsWork(s, oneLine) {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n' || r == '\t':
			if oneLine {
				b.WriteByte(' ')
			} else {
				b.WriteRune(r)
			}
		case dangerous(r):
			b.WriteRune(replacement)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// needsWork is the fast path: clean text comes back unchanged and without a
// copy. A newline or tab only needs work in a line.
func needsWork(s string, oneLine bool) bool {
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			if c == '\n' || c == '\t' {
				if oneLine {
					return true
				}
				i++
				continue
			}
			if c < 0x20 || c == 0x7f {
				return true
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return true
		}
		if dangerous(r) {
			return true
		}
		i += size
	}
	return false
}

// dangerous reports whether a terminal could act on r, or whether r changes
// how the text around it is displayed. A newline and a tab are not in this
// set; the caller decides about them.
func dangerous(r rune) bool {
	switch {
	case r < 0x20 && r != '\n' && r != '\t':
		return true
	case r == 0x7f:
		return true
	case r >= 0x80 && r <= 0x9f: // C1 controls, including U+009B (CSI) and U+0085
		return true
	case r == 0x2028 || r == 0x2029:
		return true
	case r >= 0x202a && r <= 0x202e: // bidirectional embeddings and overrides
		return true
	case r >= 0x2066 && r <= 0x2069: // bidirectional isolates
		return true
	case r >= 0x206a && r <= 0x206f: // deprecated format controls
		return true
	case r >= 0xe0000 && r <= 0xe007f: // tag characters: invisible text
		return true
	}
	return false
}

type writer struct{ w io.Writer }

// NewWriter returns a writer that passes everything through Text, for the
// messages a program prints on its own standard error, where an echoed path or
// name can carry a control character. Do not write coloured text to it: the
// colour codes are escape sequences, and they are replaced too. It reports the length of what it was
// given, so callers see no short write. A multi-byte character split across two
// writes is replaced; one Fprintf is one write.
func NewWriter(w io.Writer) io.Writer { return writer{w} }

func (x writer) Write(p []byte) (int, error) {
	if _, err := io.WriteString(x.w, Text(string(p))); err != nil {
		return 0, err
	}
	return len(p), nil
}
