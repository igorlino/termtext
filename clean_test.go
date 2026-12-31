package termtext

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTextAndLine(t *testing.T) {
	tests := []struct {
		name, in, text, line string
	}{
		{"plain", "Run the tests", "Run the tests", "Run the tests"},
		{"empty", "", "", ""},
		{"sgr", "a \x1b[31mRED\x1b[0m b", "a �[31mRED�[0m b", "a �[31mRED�[0m b"},
		{"osc title", "x\x1b]0;t\x07y", "x�]0;t�y", "x�]0;t�y"},
		{"nul and bell", "a\x00b\x07c", "a�b�c", "a�b�c"},
		{"backspace and form feed", "a\bb\fc\vd", "a�b�c�d", "a�b�c�d"},
		{"lone carriage return", "C\rX", "C�X", "C�X"},
		{"crlf", "one\r\ntwo", "one\ntwo", "one two"},
		{"newline and tab", "a\n b\tc", "a\n b\tc", "a  b c"},
		{"del", "D\x7f", "D�", "D�"},
		{"c1 csi", "x\u009by", "x�y", "x�y"},
		{"c1 nel", "x\u0085y", "x�y", "x�y"},
		{"line separators", "a b c", "a�b�c", "a�b�c"},
		{"bidi override", "a‮b", "a�b", "a�b"},
		{"bidi isolate", "a⁦b⁩", "a�b�", "a�b�"},
		{"deprecated format", "a⁪b", "a�b", "a�b"},
		{"tag characters", "a\U000e0041b", "a�b", "a�b"},
		{"invalid utf-8", "a\xffb", "a�b", "a�b"},
		// Text that must survive.
		{"cjk and emoji", "日本語 🚀", "日本語 🚀", "日本語 🚀"},
		{"zwj emoji", "👩‍💻", "👩‍💻", "👩‍💻"},
		{"zero width and bom kept", "a\u200bb\u200cc\u2060d\ufeffe", "a\u200bb\u200cc\u2060d\ufeffe", "a\u200bb\u200cc\u2060d\ufeffe"},
		{"rtl marks kept", "a‎b‏c؜d", "a‎b‏c؜d", "a‎b‏c؜d"},
		{"arabic and hebrew", "مرحبا שלום", "مرحبا שלום", "مرحبا שלום"},
		{"variation selector kept", "❤️", "❤️", "❤️"},
		{"em dash and quotes", "a — “b”", "a — “b”", "a — “b”"},
		{"combining mark", "é", "é", "é"},
	}
	for _, tt := range tests {
		if got := Text(tt.in); got != tt.text {
			t.Errorf("%s: Text(%q) = %q, want %q", tt.name, tt.in, got, tt.text)
		}
		if got := Line(tt.in); got != tt.line {
			t.Errorf("%s: Line(%q) = %q, want %q", tt.name, tt.in, got, tt.line)
		}
	}
}

func TestCleanTextIsReturnedWithoutACopy(t *testing.T) {
	s := "Run the tests, then the rest — 日本語"
	if allocs := testing.AllocsPerRun(100, func() { _ = Text(s) }); allocs != 0 {
		t.Errorf("Text allocates %v times on clean text", allocs)
	}
}

// TestOutputHasNothingDangerous checks every rune against ranges written out
// here, not against dangerous itself, so a rune dropped from the set fails.
func TestOutputHasNothingDangerous(t *testing.T) {
	var all []rune
	for r := rune(0); r < 0x110000; r++ {
		if r >= 0xd800 && r <= 0xdfff {
			continue
		}
		all = append(all, r)
	}
	out := Line(string(all))
	for _, r := range out {
		switch {
		case r == '\ufffd':
		case r < 0x20, r >= 0x7f && r <= 0x9f,
			r == 0x2028, r == 0x2029,
			r >= 0x202a && r <= 0x202e,
			r >= 0x2066 && r <= 0x2069,
			r >= 0x206a && r <= 0x206f,
			r >= 0xe0000 && r <= 0xe007f:
			t.Fatalf("U+%04X is still in the output", r)
		}
	}
}

func TestWriterCleansWhatItPassesOn(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	in := "path \x1b]0;T\x07 ok\r\nnext\n"
	n, err := w.Write([]byte(in))
	if err != nil || n != len(in) {
		t.Fatalf("Write = %d, %v; want %d, nil", n, err, len(in))
	}
	if got, want := buf.String(), "path �]0;T� ok\nnext\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUntrustedPrintsClean(t *testing.T) {
	u := Untrusted("a\x1b[31mb\nc")
	const want = "a\ufffd[31mb c"
	for verb, w := range map[string]string{"%s": want, "%v": want, "%q": `"` + want + `"`, "%#v": `"` + want + `"`, "%5s": want} {
		if got := fmt.Sprintf(verb, u); got != w {
			t.Errorf("Sprintf(%q) = %q, want %q", verb, got, w)
		}
	}
	if got := fmt.Sprint(u); got != want {
		t.Errorf("Sprint = %q, want %q", got, want)
	}
	if got := fmt.Sprintf("%s", []Untrusted{u}); got != "["+want+"]" {
		t.Errorf("in a slice: %q", got)
	}
}

func TestStyled(t *testing.T) {
	const off = "\x1b[0m"
	tests := []struct{ name, in, want string }{
		{"plain", "ok\n", "ok\n"},
		{"colour stays and is closed", "\x1b[32mok\x1b[0m\n", "\x1b[32mok\x1b[0m\n" + off},
		{"256 and true colour", "\x1b[38;5;196ma\x1b[38:2::1:2:3mb", "\x1b[38;5;196ma\x1b[38:2::1:2:3mb" + off},
		{"bare reset", "\x1b[mx", "\x1b[mx" + off},
		{"cursor move goes", "a\x1b[2Ab", "a\ufffd[2Ab"},
		{"clear screen goes", "\x1b[2Jx", "\ufffd[2Jx"},
		{"title goes", "\x1b]0;t\x07x", "\ufffd]0;t\ufffdx"},
		{"private mode goes", "\x1b[?25l", "\ufffd[?25l"},
		{"unfinished", "a\x1b[31", "a\ufffd[31"},
		{"too long", "\x1b[" + strings.Repeat("1;", 40) + "m", "\ufffd[" + strings.Repeat("1;", 40) + "m"},
		{"other controls go", "\x1b[1ma\rb\u009bc", "\x1b[1ma\ufffdb\ufffdc" + off},
		{"lone escape", "a\x1bb", "a\ufffdb"},
		{"crlf", "\x1b[1ma\r\nb", "\x1b[1ma\nb" + off},
	}
	for _, tt := range tests {
		if got := Styled(tt.in); got != tt.want {
			t.Errorf("%s: Styled(%q)\n got %q\nwant %q", tt.name, tt.in, got, tt.want)
		}
	}
}

// stripStyles removes the sequences that Styled may keep, and nothing else.
func stripStyles(s string) string {
	var b strings.Builder
	for len(s) > 0 {
		if strings.HasPrefix(s, "\x1b[") {
			if n := sgrLen(s); n > 0 {
				s = s[n:]
				continue
			}
		}
		b.WriteByte(s[0])
		s = s[1:]
	}
	return b.String()
}

func hasDangerous(s string) bool {
	for _, r := range s {
		if dangerous(r) {
			return true
		}
	}
	return false
}

func FuzzClean(f *testing.F) {
	for _, seed := range []string{"", "plain", "a\x1b[31mb\x1b[0m", "\x1b]0;t\x07", "a\r\nb\tc", "\xff\xfe", "a\u202eb", "\x1b[1;2;3", "\x1b[\x1b[1m"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		text, line, styled := Text(s), Line(s), Styled(s)
		for name, out := range map[string]string{"Text": text, "Line": line, "Styled": stripStyles(styled)} {
			if !utf8.ValidString(out) {
				t.Fatalf("%s(%q) is not UTF-8: %q", name, s, out)
			}
			if hasDangerous(out) {
				t.Fatalf("%s(%q) keeps a dangerous character: %q", name, s, out)
			}
		}
		if strings.ContainsAny(line, "\n\t") {
			t.Fatalf("Line(%q) has a line end or a tab: %q", s, line)
		}
		if Text(text) != text || Line(line) != line {
			t.Fatalf("cleaning %q twice changes it", s)
		}
	})
}
