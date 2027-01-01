package termtext

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The cleaning in this file started as the package textsafe of justz
// (github.com/igorlino/justz, internal/textsafe, commit 8da0177), by the same
// author.

const replacement = '�'

// Text is for prose that may span lines. Newlines and tabs stay; a CRLF pair
// becomes a newline; every other dangerous character becomes U+FFFD.
func Text(s string) string {
	return clean(s, false)
}

// Line is for text that sits in one row: names, labels, descriptions, paths.
// Like Text, but a newline or a tab becomes one space, so a value cannot start
// a forged row.
//
// The result is for a person to read. It is not the value any more: a name
// with a line end and a name with a space look the same. Give a program the
// value that was not cleaned, such as in JSON, and see IsClean.
func Line(s string) string {
	return clean(s, true)
}

// IsClean reports whether Line returns s as it is: s has nothing that a
// terminal acts on, no line end and no tab.
//
// Use it before you print a command that holds a foreign value. A command
// with a cleaned value is a valid command for another value, so when
// IsClean is false, print no command and say why.
func IsClean(s string) bool {
	return !needsWork(s, true)
}

// Untrusted is text that the program did not write. It prints as Line does,
// with every verb of package fmt, so a value of this type does not reach a
// terminal as it is through fmt, with the exceptions below.
//
// Four ways around it stay open, because a type cannot close them:
// a conversion (string(u), also in a concatenation), a struct that is printed
// as a whole and has an unexported field that is or holds this type, an error
// that wraps the raw text, and the verb %p, which is wrong for a string and which
// fmt answers itself. NewWriter covers a whole stream.
//
// Package encoding/json writes the value and not the cleaned one. That is
// meant: JSON is for a program, which needs the real name. Bytes that are not
// UTF-8 become U+FFFD there, as for every Go string.
//
// The verb %+q shows the cleaned text too. For the exact value, give it
// string(u).
type Untrusted string

// String returns the text as Line gives it.
func (u Untrusted) String() string { return Line(string(u)) }

// GoString returns the cleaned text in quotes, for the %#v verb.
func (u Untrusted) GoString() string { return strconv.Quote(Line(string(u))) }

// Format prints the cleaned text with the verb and the flags that were given,
// as fmt prints a string. A verb that is wrong for a string shows the cleaned
// text in the note of fmt.
func (u Untrusted) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), Line(string(u)))
}

const (
	esc      = "\x1b"
	sgrReset = "\x1b[0m"
	// The longest sequence that Styled reads as one. A color for the text
	// and one for the background, both with 24 bits, take less than 40 bytes.
	maxSeq = 96
	// The longest operating system command (title, link) that Styled drops.
	maxOSC = 2048
)

// Styled is Text for the output of another program, such as the log of an
// installer. It differs from Text in three points:
//
//   - A color or style sequence (ESC [ numbers m) stays.
//   - Another complete sequence that starts with ESC [ or ESC ], such as a
//     cursor move, a cleared line, a window title or a link, is removed
//     without a mark.
//   - A carriage return alone becomes a line end, so each state of a progress
//     line is a row.
//
// Everything else that Text replaces is replaced. When a style is still open
// at the end, Styled closes it, before the line ends that end the text.
//
// A kept sequence can hide text, with the conceal style or with the same
// color for text and background, so use Text when the source is hostile and
// not only untidy. The closing reset also ends a style of the caller, and a
// color that is open at a line end runs into the next row: to indent a log,
// split it into lines and pass each line to Styled.
//
// Styled keeps the colors whatever the output is. When Style.Color is false,
// pass the result through Plain.
func Styled(s string) string {
	if !strings.Contains(s, esc) && !strings.Contains(s, "\r") {
		return Text(s)
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var b strings.Builder
	open, selector := false, false
	for {
		i := strings.Index(s, esc)
		if i < 0 {
			break
		}
		b.WriteString(textAfter(s[:i], &selector))
		s = s[i:]
		n, keep := sequence(s)
		switch {
		case n == 0:
			// Not a complete sequence: the ESC is replaced like any other.
			b.WriteRune(replacement)
			n, selector = 1, false
		case keep:
			b.WriteString(s[:n])
			open = s[:n] != sgrReset && s[:n] != "\x1b[m"
		}
		s = s[n:]
	}
	b.WriteString(textAfter(s, &selector))
	out := b.String()
	if !open {
		return out
	}
	body := strings.TrimRight(out, "\n")
	return body + sgrReset + out[len(body):]
}

// sequence reads the control sequence at the start of s, which starts with
// ESC. It returns its length, or 0 when s does not start with a complete
// sequence, and whether it is a color or style sequence, which Styled keeps.
func sequence(s string) (n int, style bool) {
	if len(s) < 2 {
		return 0, false
	}
	switch s[1] {
	case '[':
		return csi(s)
	case ']':
		return osc(s), false
	}
	return 0, false
}

// csi reads ESC [ parameters intermediates final. It is a style when the
// final byte is "m" and there is nothing but digits, ";" and ":" before it.
func csi(s string) (n int, style bool) {
	i := 2
	style = true
	for ; i < len(s) && i < maxSeq && s[i] >= 0x30 && s[i] <= 0x3f; i++ {
		if c := s[i]; !(c >= '0' && c <= '9' || c == ';' || c == ':') {
			style = false
		}
	}
	for ; i < len(s) && i < maxSeq && s[i] >= 0x20 && s[i] <= 0x2f; i++ {
		style = false
	}
	if i >= len(s) || i >= maxSeq || s[i] < 0x40 || s[i] > 0x7e {
		return 0, false
	}
	return i + 1, style && s[i] == 'm'
}

// osc reads ESC ] text, ended by BEL or by ESC \. Another control character
// in the text makes it no sequence.
func osc(s string) int {
	for i := 2; i < len(s) && i < maxOSC; i++ {
		switch c := s[i]; {
		case c == 0x07:
			return i + 1
		case c == 0x1b:
			if i+1 < len(s) && s[i+1] == '\\' {
				return i + 2
			}
			return 0
		case c < 0x20 || c == 0x7f:
			return 0
		}
	}
	return 0
}

// sgrLen is the length of the color or style sequence at the start of s, or 0.
func sgrLen(s string) int {
	if !strings.HasPrefix(s, "\x1b[") {
		return 0
	}
	if n, style := csi(s); style {
		return n
	}
	return 0
}

// Plain returns s without the color and style sequences in it: the text of
// what Styled, Highlight or a Style returned. Use it before you measure or pad
// such a text (len counts bytes, not columns), and to compare it in a test. It
// removes nothing else, so it does not make a foreign text safe; that is what
// Text and Line are for.
func Plain(s string) string {
	if !strings.Contains(s, "\x1b[") {
		return s
	}
	var b strings.Builder
	for {
		i := strings.Index(s, "\x1b[")
		if i < 0 {
			break
		}
		b.WriteString(s[:i])
		s = s[i:]
		n := sgrLen(s)
		if n == 0 {
			b.WriteString(s[:2])
			n = 2
		}
		s = s[n:]
	}
	b.WriteString(s)
	return b.String()
}

// textAfter is Text for the next piece of a text that is cleaned in pieces.
// *selector says whether the piece before ended in a variation selector, and
// textAfter sets it for the next piece. An empty piece changes nothing.
func textAfter(s string, selector *bool) string {
	if s == "" {
		return ""
	}
	out := Text(s)
	if first, size := utf8.DecodeRuneInString(s); *selector && variationSelector(first) {
		out = string(replacement) + out[size:]
	}
	last, _ := utf8.DecodeLastRuneInString(s)
	*selector = variationSelector(last)
	return out
}

func clean(s string, oneLine bool) string {
	if !needsWork(s, oneLine) {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	var b strings.Builder
	b.Grow(len(s))
	afterSelector := false
	for _, r := range s {
		selector := variationSelector(r)
		switch {
		case r == '\n' || r == '\t':
			if oneLine {
				b.WriteByte(' ')
			} else {
				b.WriteRune(r)
			}
		case dangerous(r), selector && afterSelector:
			b.WriteRune(replacement)
		default:
			b.WriteRune(r)
		}
		afterSelector = selector
	}
	return b.String()
}

// needsWork is the fast path: clean text comes back unchanged and without a
// copy. A newline or tab only needs work in a line.
func needsWork(s string, oneLine bool) bool {
	afterSelector := false
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			afterSelector = false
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
		selector := variationSelector(r)
		if dangerous(r) || selector && afterSelector {
			return true
		}
		afterSelector = selector
		i += size
	}
	return false
}

// variationSelector reports whether r chooses the form of the character
// before it. One is ordinary text: an emoji in color, a variant of an
// ideograph. A second one in a row has no meaning, and a row of them can
// carry a hidden text, so every one after the first is replaced.
func variationSelector(r rune) bool {
	return r >= 0xfe00 && r <= 0xfe0f || r >= 0xe0100 && r <= 0xe01ef
}

// dangerous reports whether a terminal could act on r, or whether r reorders
// or hides the text around it. A newline and a tab are not in this set; the
// caller decides about them.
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
	case r >= 0xfff9 && r <= 0xfffb: // interlinear annotation: text that is not shown
		return true
	case r >= 0xe0000 && r <= 0xe007f: // tag characters: invisible text
		return true
	}
	return false
}

// IsName reports whether s is a plain name, such as the name of a command or
// a group: letters, digits, underscore, dot and dash, and not a dot or a dash
// at the start. Such a name needs no cleaning and no quotes.
func IsName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '_':
		case (c == '.' || c == '-') && i > 0:
		default:
			return false
		}
	}
	return true
}

// IsWord reports whether a shell reads s as one word that stands for itself,
// so that Quote returns it as it is. It is false for the empty string.
func IsWord(s string) bool {
	return s != "" && plainWord(s)
}

type writer struct {
	w    io.Writer
	tail []byte // the start of a character that the last write ended in
	cr   bool   // the last write ended in a carriage return
	// the text so far ends in a variation selector
	selector bool
}

// NewWriter returns a writer that passes everything through Text, for the
// messages a program prints on its own standard error, where an echoed path or
// name can carry a control character.
//
// A character or a CRLF pair that is split across two writes is put together:
// the writer holds an unfinished character, and a carriage return at the end
// of a write, until the next write. It reports the length of what it was
// given, and 0 with the error when the writer below fails.
//
// What is held at the end of the program is never written: there is no flush.
// The writer is not safe for concurrent use. Package log and the handlers of
// log/slog lock around their writes; calls of fmt.Fprintf do not.
//
// Do not write colored text to it: the color codes are escape sequences, and
// they are replaced too. A progress line that returns with a carriage return
// is replaced as well; Styled is for such output.
func NewWriter(w io.Writer) io.Writer { return &writer{w: w} }

func (x *writer) Write(p []byte) (int, error) {
	data := make([]byte, 0, len(x.tail)+len(p)+1)
	if x.cr {
		data = append(data, '\r')
	}
	data = append(data, x.tail...)
	data = append(data, p...)
	x.cr, x.tail = false, x.tail[:0]
	if n := len(data); n > 0 && data[n-1] == '\r' {
		x.cr, data = true, data[:n-1]
	}
	// An unfinished character is in the last three bytes at most.
	for i := len(data) - 1; i >= 0 && i >= len(data)-3; i-- {
		if utf8.RuneStart(data[i]) {
			if !utf8.FullRune(data[i:]) {
				x.tail = append(x.tail, data[i:]...)
				data = data[:i]
			}
			break
		}
	}
	if len(data) == 0 {
		return len(p), nil
	}
	if _, err := io.WriteString(x.w, textAfter(string(data), &x.selector)); err != nil {
		return 0, err
	}
	return len(p), nil
}
