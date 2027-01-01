package termtext

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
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
		{"line separators", "a\u2028b\u2029c", "a�b�c", "a�b�c"},
		{"bidi override", "a\u202eb", "a�b", "a�b"},
		{"bidi isolate", "a\u2066b\u2069", "a�b�", "a�b�"},
		{"deprecated format", "a\u206ab", "a�b", "a�b"},
		{"tag characters", "a\U000e0041b", "a�b", "a�b"},
		{"invalid utf-8", "a\xffb", "a�b", "a�b"},
		{"interlinear annotation", "a\ufff9b\ufffac\ufffbd", "a�b�c�d", "a�b�c�d"},
		{"a row of variation selectors", "a\ufe0f\ufe0f\U000e0100\U000e0101b", "a\ufe0f���b", "a\ufe0f���b"},
		{"one ideographic variation selector kept", "葛\U000e0100飾", "葛\U000e0100飾", "葛\U000e0100飾"},
		// Text that must survive.
		{"cjk and emoji", "日本語 🚀", "日本語 🚀", "日本語 🚀"},
		{"zwj emoji", "👩\u200d💻", "👩\u200d💻", "👩\u200d💻"},
		{"zero width and bom kept", "a\u200bb\u200cc\u2060d\ufeffe", "a\u200bb\u200cc\u2060d\ufeffe", "a\u200bb\u200cc\u2060d\ufeffe"},
		{"rtl marks kept", "a\u200eb\u200fc\u061cd", "a\u200eb\u200fc\u061cd", "a\u200eb\u200fc\u061cd"},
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
			r >= 0xfff9 && r <= 0xfffb,
			r >= 0xe0000 && r <= 0xe007f:
			t.Fatalf("U+%04X is still in the output", r)
		}
	}
}

// The list of what must be gone is written out a second time above. This test
// checks the other half: nothing that people write is replaced.
func TestOrdinaryTextIsNotReplaced(t *testing.T) {
	var b strings.Builder
	for r := rune(0x20); r < 0x30000; r++ {
		if r >= 0x7f && r <= 0x9f || r >= 0xd800 && r <= 0xdfff || r == 0xfffd || !unicode.IsPrint(r) {
			continue
		}
		b.WriteRune(r)
		b.WriteByte(' ')
	}
	in := b.String()
	if out := Line(in); out != in {
		for i, r := range []rune(out) {
			if r == 0xfffd {
				t.Fatalf("U+%04X is replaced", []rune(in)[i])
			}
		}
	}
}

func TestIsClean(t *testing.T) {
	for _, s := range []string{"", "main", "fix/typo", "two words", "日本語 🚀", "it's"} {
		if !IsClean(s) {
			t.Errorf("IsClean(%q) = false", s)
		}
	}
	for _, s := range []string{"a\nb", "a\tb", "a\x1bb", "a\u202eb", "a\xffb", "a\r"} {
		if IsClean(s) {
			t.Errorf("IsClean(%q) = true", s)
		}
	}
}

type chunks []string

func (c *chunks) Write(p []byte) (int, error) { *c = append(*c, string(p)); return len(p), nil }

func TestWriter(t *testing.T) {
	tests := []struct {
		name   string
		writes []string
		want   string
	}{
		{"one write", []string{"path \x1b]0;T\x07 ok\r\nnext\n"}, "path �]0;T� ok\nnext\n"},
		{"character split in two", []string{"caf\xc3", "\xa9 ok"}, "café ok"},
		{"character split in three", []string{"a\xf0\x9f", "\x9a", "\x80b"}, "a🚀b"},
		{"crlf split", []string{"a\r", "\nb"}, "a\nb"},
		{"carriage return alone", []string{"a\r", "b"}, "a�b"},
		{"unfinished character, then other text", []string{"a\xc3", "b"}, "a�b"},
		{"invalid byte is not held", []string{"a\xff", "b"}, "a�b"},
		{"empty write", []string{"a", "", "b"}, "ab"},
	}
	for _, tt := range tests {
		var got chunks
		w := NewWriter(&got)
		for _, in := range tt.writes {
			if n, err := w.Write([]byte(in)); err != nil || n != len(in) {
				t.Fatalf("%s: Write(%q) = %d, %v", tt.name, in, n, err)
			}
		}
		if out := strings.Join(got, ""); out != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, out, tt.want)
		}
	}
}

// A second variation selector is replaced also when something that does not
// reach the output, or a write, is between the two.
func TestSplitVariationSelectors(t *testing.T) {
	const one, two = "\ufe0f", "\ufe0e"
	var got strings.Builder
	w := NewWriter(&got)
	for _, in := range []string{"a" + one, "", two, two[:1], two[1:] + "b" + one, "c" + two} {
		if _, err := w.Write([]byte(in)); err != nil {
			t.Fatal(err)
		}
	}
	if want := "a" + one + "��b" + one + "c" + two; got.String() != want {
		t.Errorf("NewWriter: got %+q, want %+q", got.String(), want)
	}
	for in, want := range map[string]string{
		"a" + one + "\x1b[2K" + two:             "a" + one + "�",
		"a" + one + "\x1b[1m" + two + "\x1b[0m": "a" + one + "\x1b[1m�\x1b[0m",
		"a" + one + "\x1b[2Kb" + two:            "a" + one + "b" + two,
		"a" + one + "\x1b" + two:                "a" + one + "�" + two,
	} {
		if got := Styled(in); got != want {
			t.Errorf("Styled(%+q) = %+q, want %+q", in, got, want)
		}
	}
}

// JSON is for a program, so it is not cleaned. docs/for-agents.md names the
// two limits that this shows.
func TestUntrustedInJSON(t *testing.T) {
	got, err := json.Marshal(Untrusted("a\u202e\x1b\xffb"))
	if want := "\"a\u202e\\u001b\\ufffdb\""; err != nil || strings.ReplaceAll(string(got), "�", "\\ufffd") != want {
		t.Errorf("got %+q, %v; want %+q", got, err, want)
	}
}

type failing struct{}

func (failing) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestWriterReportsTheErrorBelow(t *testing.T) {
	if n, err := NewWriter(failing{}).Write([]byte("abc")); n != 0 || err == nil {
		t.Errorf("Write = %d, %v; want 0 and an error", n, err)
	}
}

func TestIsNameAndIsWord(t *testing.T) {
	for _, ok := range []string{"git", "tool", "my-deploy", "a_b", "v1.2", "_x", "A9"} {
		if !IsName(ok) {
			t.Errorf("IsName(%q) = false", ok)
		}
	}
	for _, bad := range []string{"", "-x", ".x", "a b", "a;b", "a\x1b[31m", "manifest [n]", "a/b", "日本", "a\nb", "$(x)", "a|b"} {
		if IsName(bad) {
			t.Errorf("IsName(%q) = true", bad)
		}
	}
	for _, ok := range []string{"a", "prod-1", "v1.2.3", "a/b", "k=v", "a,b", "10%", "x:y", "u@h", "+1"} {
		if !IsWord(ok) || Quote(ok) != ok {
			t.Errorf("IsWord(%q) = %v, Quote = %q", ok, IsWord(ok), Quote(ok))
		}
	}
	for _, bad := range []string{"", "a b", "a;b", "$(id)", "`x`", "a|b", "a\nb", "a\"b", "a'b", "a&b", "a>b", "*", "日本", "a\x1b", "~x", "a=~", "=ls"} {
		if IsWord(bad) {
			t.Errorf("IsWord(%q) = true", bad)
		}
	}
}

func TestUntrustedPrintsClean(t *testing.T) {
	u := Untrusted("a\x1b[31mb\nc\u202e")
	const want = "a\ufffd[31mb c\ufffd"
	for verb, w := range map[string]string{
		"%s": want, "%v": want, "%+v": want, "%q": strconv.Quote(want), "%#v": strconv.Quote(want),
		"%30s": fmt.Sprintf("%30s", want), "%-30s|": fmt.Sprintf("%-30s|", want), "%.3s": "a\ufffd[",
		"%x": fmt.Sprintf("%x", want), "%d": "%!d(string=" + want + ")", "%c": "%!c(string=" + want + ")",
	} {
		if got := fmt.Sprintf(verb, u); got != w {
			t.Errorf("Sprintf(%q) = %q, want %q", verb, got, w)
		}
	}
	for _, verb := range []string{"%s", "%v", "%q", "%d", "%c", "%U", "%t", "%b", "%e", "%o", "%#v", "%+v", "%5.2s", "%08d"} {
		for name, value := range map[string]any{"value": u, "pointer": &u, "slice": []Untrusted{u}, "map": map[string]Untrusted{"k": u}, "field": struct{ Name Untrusted }{u}} {
			if got := fmt.Sprintf(verb, value); hasDangerous(got) {
				t.Errorf("Sprintf(%q, %s) keeps a dangerous character: %q", verb, name, got)
			}
		}
	}
	// Package fmt handles %p itself and does not ask the type. The doc of
	// Untrusted names this; the test fails when a later Go closes it.
	if got := fmt.Sprintf("%p", u); !hasDangerous(got) {
		t.Errorf("%%p is clean now, so the doc of Untrusted is out of date: %q", got)
	}
	if got := fmt.Sprint(u) + fmt.Sprintln(u); got != want+want+"\n" {
		t.Errorf("Sprint, Sprintln = %q", got)
	}
}

func TestStyled(t *testing.T) {
	const off = "\x1b[0m"
	both := "\x1b[38;2;255;255;255;48;2;255;255;255m"
	tests := []struct{ name, in, want string }{
		{"plain", "ok\n", "ok\n"},
		{"a closed color gets no second reset", "\x1b[32mok\x1b[0m\n", "\x1b[32mok\x1b[0m\n"},
		{"an open color is closed before the line end", "\x1b[32mok\n\n", "\x1b[32mok" + off + "\n\n"},
		{"256 and true color", "\x1b[38;5;196ma\x1b[38:2::1:2:3mb", "\x1b[38;5;196ma\x1b[38:2::1:2:3mb" + off},
		{"text and background in 24 bits", both + "X", both + "X" + off},
		{"bare reset", "\x1b[mx", "\x1b[mx"},
		{"cursor move is removed", "a\x1b[2Ab", "ab"},
		{"cursor home is removed", "a\x1b[Hb", "ab"},
		{"clear line is removed", "\x1b[2Kx", "x"},
		{"private mode is removed", "\x1b[?25lx\x1b[?25h", "x"},
		{"a private parameter makes no style", "\x1b[?4mx", "x"},
		{"key modifier setting is removed", "\x1b[>4;2mx", "x"},
		{"cursor shape is removed", "\x1b[1 qx", "x"},
		{"title is removed", "\x1b]0;t\x07x", "x"},
		{"link is removed, its text stays", "\x1b]8;;http://x\x1b\\here\x1b]8;;\x1b\\", "here"},
		{"unfinished title", "\x1b]0;t", "\ufffd]0;t"},
		{"title with a control in it", "\x1b]0;a\nb\x07", "\ufffd]0;a\nb\ufffd"},
		{"unfinished", "a\x1b[31", "a\ufffd[31"},
		{"too long", "\x1b[" + strings.Repeat("1;", 60) + "m", "\ufffd[" + strings.Repeat("1;", 60) + "m"},
		{"other controls go", "\x1b[1ma\bb\u009bc", "\x1b[1ma\ufffdb\ufffdc" + off},
		{"lone escape", "a\x1bb", "a\ufffdb"},
		{"escape before a sequence", "\x1b\x1b[1mx", "\ufffd\x1b[1mx" + off},
		{"crlf", "\x1b[1ma\r\nb", "\x1b[1ma\nb" + off},
		{"progress line", "10%\r20%\r30%\n", "10%\n20%\n30%\n"},
	}
	for _, tt := range tests {
		got := Styled(tt.in)
		if got != tt.want {
			t.Errorf("%s: Styled(%q)\n got %q\nwant %q", tt.name, tt.in, got, tt.want)
		}
		if rest := escapesOutsideStyles(got); rest != 0 {
			t.Errorf("%s: %d escapes that are no style in %q", tt.name, rest, got)
		}
	}
}

func TestPlain(t *testing.T) {
	for in, want := range map[string]string{
		"":                          "",
		"plain":                     "plain",
		"\x1b[1;36m-v\x1b[22;39m x": "-v x",
		"a\x1b[2Jb":                 "a\x1b[2Jb",
		"a\x1b[":                    "a\x1b[",
	} {
		if got := Plain(in); got != want {
			t.Errorf("Plain(%q) = %q, want %q", in, got, want)
		}
	}
}

// styleSequence is written a second time here, apart from the code under
// test: ESC [, then digits, ";" and ":", then "m".
var styleSequence = regexp.MustCompile(`\x1b\[[0-9;:]*m`)

// escapesOutsideStyles counts the ESC bytes that are left when every style
// sequence is taken out.
func escapesOutsideStyles(s string) int {
	return strings.Count(styleSequence.ReplaceAllString(s, ""), "\x1b")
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
	for _, seed := range []string{"", "plain", "a\x1b[31mb\x1b[0m", "\x1b]0;t\x07", "a\r\nb\tc", "\xff\xfe", "a\u202eb", "\x1b[1;2;3", "\x1b[\x1b[1m", "\x1b]8;;u\x1b\\t", "a\ufe0f\ufe0f", "\x1b[2K\r"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		text, line, styled := Text(s), Line(s), Styled(s)
		bare := styleSequence.ReplaceAllString(styled, "")
		for name, out := range map[string]string{"Text": text, "Line": line, "Styled": bare} {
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
		if Plain(styled) != bare {
			t.Fatalf("Plain(Styled(%q)) = %q, want %q", s, Plain(styled), bare)
		}
		if IsClean(s) != (line == s) {
			t.Fatalf("IsClean(%q) = %v, and Line gives %q", s, IsClean(s), line)
		}
		if Text(text) != text || Line(line) != line {
			t.Fatalf("cleaning %q twice changes it", s)
		}
	})
}
