package termtext

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// posixShell is the sh of this machine. Quote is for a POSIX shell, and on
// Windows the command line of a process is passed in another way, so the
// tests that start a shell do not run there.
func posixShell() (string, bool) {
	if runtime.GOOS == "windows" {
		return "", false
	}
	sh, err := exec.LookPath("sh")
	return sh, err == nil
}

func TestQuote(t *testing.T) {
	for in, want := range map[string]string{
		"":             "''",
		"git":          "git",
		"--name=value": "--name=value",
		"a/b.c,d:e@f":  "a/b.c,d:e@f",
		"x~y":          "x~y",
		"~/bin":        "'~/bin'",
		"two words":    "'two words'",
		"Your Name":    "'Your Name'",
		"it's":         `'it'\''s'`,
		"$HOME":        "'$HOME'",
		"a;rm -rf b":   "'a;rm -rf b'",
		"`id`":         "'`id`'",
		"<file>":       "'<file>'",
		"a\nb":         "'a\nb'",
		"*":            "'*'",
		"日本":           "'日本'",
		"#x":           "'#x'",
		"a\\b":         `'a\b'`,
	} {
		if got := Quote(in); got != want {
			t.Errorf("Quote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestJoin(t *testing.T) {
	got := Join("git", "config", "--global", "user.name", "Your Name")
	if want := "git config --global user.name 'Your Name'"; got != want {
		t.Errorf("Join = %q, want %q", got, want)
	}
	if got := Join(); got != "" {
		t.Errorf("Join() = %q", got)
	}
}

// A shell must read a joined line as the arguments it was built from.
func TestJoinGoesThroughAShell(t *testing.T) {
	sh, ok := posixShell()
	if !ok {
		t.Skip("no POSIX sh on this machine")
	}
	args := []string{"", "plain", "two words", "it's", `"q"`, "$HOME", "`id`", "$(id)", "a;b", "a&&b", "*", "~", "~/x", "<in>", "a>b", "#c", "a\\b", "\\", "a\nb", "a\tb", "!x", "{a,b}", "-n", "日本 語", "'", "''", "a'b'c"}
	script := `for a in "$@"; do printf '%s\0' "$a"; done`
	out, err := exec.Command(sh, "-c", "set -- "+Join(args...)+"; "+script).Output()
	if err != nil {
		t.Fatalf("sh: %v", err)
	}
	got := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	if len(got) != len(args) {
		t.Fatalf("sh read %d arguments, want %d: %q", len(got), len(args), got)
	}
	for i := range args {
		if got[i] != args[i] {
			t.Errorf("argument %d: sh read %q, want %q", i, got[i], args[i])
		}
	}
}

func FuzzQuote(f *testing.F) {
	sh, ok := posixShell()
	if !ok {
		f.Skip("no POSIX sh on this machine")
	}
	for _, seed := range []string{"", "a b", "it's", "$x", "~", "\\", "a\nb"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if strings.ContainsRune(s, 0) {
			t.Skip("an argument cannot hold a NUL")
		}
		out, err := exec.Command(sh, "-c", "printf %s "+Quote(s)).Output()
		if err != nil || string(out) != s {
			t.Fatalf("sh read %q for Quote(%q) = %q (%v)", out, s, Quote(s), err)
		}
	})
}

func TestHighlight(t *testing.T) {
	const g, c, y, r = green, cyan, yellow, noColor
	tests := []struct{ name, in, want string }{
		{"plain flags", "dm run -v --level", g + "dm run " + c + "-v" + g + " " + c + "--level" + g + r},
		{"flag with value colors only the name", "--level=high", g + c + "--level" + g + "=high" + r},
		{"placeholder", "dm run <file>", g + "dm run " + y + "<file>" + g + r},
		{"quoted text stays plain", `dm say "hello -x"`, g + `dm say "hello -x"` + r},
		{"negative number is not a flag", "dm add -5", g + "dm add -5" + r},
		{"redirect is not a placeholder", "dm run > out.txt", g + "dm run > out.txt" + r},
		{"tab becomes a space", "dm\t-v", g + "dm " + c + "-v" + g + r},
		{"open quote keeps the rest plain", "dm 'a -v", g + "dm 'a -v" + r},
		{"escape sequences are replaced", "dm \x1b[31m-v", g + "dm \ufffd[31m-v" + r},
		{"line end cannot start a row", "dm\n-v", g + "dm " + c + "-v" + g + r},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		if got := Highlight(tt.in); got != tt.want {
			t.Errorf("%s: Highlight(%q)\n got %q\nwant %q", tt.name, tt.in, got, tt.want)
		}
	}
}

func FuzzHighlight(f *testing.F) {
	for _, seed := range []string{"", "git config --global user.name <name>", "a 'b c' -x", "\x1b[31m", "a\nb", "--x=\x1b]0;t\x07"} {
		f.Add(seed)
	}
	strip := strings.NewReplacer(green, "", cyan, "", yellow, "", noColor, "")
	f.Fuzz(func(t *testing.T, s string) {
		got := Highlight(s)
		if plain := strip.Replace(got); plain != Line(s) {
			t.Fatalf("Highlight(%q) without its colours is %q, want %q", s, plain, Line(s))
		}
	})
}

func TestEnabled(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm")
	if Enabled(&strings.Builder{}) {
		t.Error("a buffer gets colour")
	}
	file, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if Enabled(file) {
		t.Error("a file gets colour")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if Enabled(w) {
		t.Error("a pipe gets colour")
	}
	// A terminal, when the test has one: colour unless NO_COLOR or a dumb TERM says no.
	tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	defer tty.Close()
	if !Enabled(tty) {
		t.Error("a terminal gets no colour")
	}
	t.Setenv("NO_COLOR", "1")
	if Enabled(tty) {
		t.Error("NO_COLOR does not turn colour off")
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if Enabled(tty) {
		t.Error("TERM=dumb does not turn colour off")
	}
}
