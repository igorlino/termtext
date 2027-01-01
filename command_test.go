package termtext

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// posixShells are the shells of this machine that Quote is for. On Windows
// the command line of a process is passed in another way, so the tests that
// start a shell do not run there.
func posixShells() []string {
	if runtime.GOOS == "windows" {
		return nil
	}
	var found []string
	for _, name := range []string{"sh", "bash", "zsh", "dash"} {
		if path, err := exec.LookPath(name); err == nil {
			found = append(found, path)
		}
	}
	return found
}

func TestQuote(t *testing.T) {
	for in, want := range map[string]string{
		"":             "''",
		"git":          "git",
		"--name=value": "--name=value",
		"a/b.c,d:e@f":  "a/b.c,d:e@f",
		"x~y":          "'x~y'",
		"a=~/x":        "'a=~/x'",
		"/a:~/b":       "'/a:~/b'",
		"=ls":          "'=ls'",
		"a=b":          "a=b",
		"a==ls":        "'a==ls'",
		"a=x:=ls":      "'a=x:=ls'",
		"a=b=c":        "a=b=c",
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

// Every shell of this machine must read a joined line as the arguments it was
// built from.
func TestJoinGoesThroughAShell(t *testing.T) {
	shells := posixShells()
	if len(shells) == 0 {
		t.Skip("no POSIX shell on this machine")
	}
	args := []string{"", "plain", "two words", "it's", `"q"`, "$HOME", "`id`", "$(id)", "a;b", "a&&b", "*", "~", "~/x", "<in>", "a>b", "#c", "a\\b", "\\", "a\nb", "a\tb", "!x", "{a,b}", "-n", "日本 語", "'", "''", "a'b'c",
		"=ls", "=nothing-of-that-name", "a=~/x", "PATH=/a:~/b", "a=b:~", "x=~root/a", "--prefix=~/x", "x~y", "%1", "a,b", "@x", "+x", "^x", "a^b", "[a]", "a?", "k=v"}
	script := `for a in "$@"; do printf '%s\0' "$a"; done`
	for _, sh := range shells {
		out, err := exec.Command(sh, "-c", "set -- "+Join(args...)+"; "+script).Output()
		if err != nil {
			t.Fatalf("%s: %v", sh, err)
		}
		got := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
		if len(got) != len(args) {
			t.Fatalf("%s read %d arguments, want %d: %q", sh, len(got), len(args), got)
		}
		for i := range args {
			if got[i] != args[i] {
				t.Errorf("argument %d: %s read %q, want %q", i, sh, got[i], args[i])
			}
		}
	}
}

// After export and its kind, a shell reads an argument as an assignment, and
// expands more in its value: zsh reads "=ls" there as the path of ls, at the
// start and after a colon.
func TestQuoteInTheValueOfAnExport(t *testing.T) {
	shells := posixShells()
	if len(shells) == 0 {
		t.Skip("no POSIX shell on this machine")
	}
	parts := []string{"", "=", ":", "~", "ls", ",", "+", "-", "%", "@", "/", "."}
	var values []string
	for _, a := range parts {
		for _, b := range parts {
			for _, c := range parts {
				values = append(values, a+b+c+"ls")
			}
		}
	}
	var script strings.Builder
	for _, v := range values {
		script.WriteString(Join("export", "A="+v) + "; printf '%s\\n' \"$A\"\n")
	}
	for _, sh := range shells {
		cmd := exec.Command(sh)
		cmd.Stdin = strings.NewReader(script.String())
		out, err := cmd.Output()
		if err != nil {
			t.Errorf("%s: %v", sh, err)
		}
		got := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
		if len(got) != len(values) {
			t.Errorf("%s printed %d values, want %d", sh, len(got), len(values))
			continue
		}
		for i, v := range values {
			if got[i] != v {
				t.Errorf("%s read %q for %s", sh, got[i], Join("export", "A="+v))
			}
		}
	}
}

func FuzzQuote(f *testing.F) {
	shells := posixShells()
	if len(shells) == 0 {
		f.Skip("no POSIX shell on this machine")
	}
	for _, seed := range []string{"", "a b", "it's", "$x", "~", "\\", "a\nb", "=ls", "a=~", "a:~/b", "^", "!"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if strings.ContainsRune(s, 0) {
			t.Skip("an argument cannot hold a NUL")
		}
		for _, sh := range shells {
			out, err := exec.Command(sh, "-c", "printf %s "+Quote(s)).Output()
			if err != nil || string(out) != s {
				t.Fatalf("%s read %q for Quote(%q) = %q (%v)", sh, out, s, Quote(s), err)
			}
		}
	})
}

func TestCommand(t *testing.T) {
	const (
		flag, flagOff = "\x1b[36m", "\x1b[39m"
		ph, phOff     = "\x1b[4;33m", "\x1b[24;39m"
	)
	f := func(s string) string { return flag + s + flagOff }
	p := func(s string) string { return ph + s + phOff }
	tests := []struct{ name, in, want string }{
		{"plain flags", "dm run -v --level", "dm run " + f("-v") + " " + f("--level")},
		{"of a flag with a value only the name", "--level=high", f("--level") + "=high"},
		{"placeholder", "dm run <file>", "dm run " + p("<file>")},
		{"placeholder as the value of a flag", "dm --out=<dir>", "dm " + f("--out") + "=" + p("<dir>")},
		{"placeholder inside a word", "git push origin <branch>:main", "git push origin " + p("<branch>") + ":main"},
		{"quoted text stays plain", `dm say "hello -x <y>"`, `dm say "hello -x <y>"`},
		{"negative number is no flag", "dm add -5", "dm add -5"},
		{"redirection is no placeholder", "dm run > out.txt < in.txt", "dm run > out.txt < in.txt"},
		{"nothing is a flag after two dashes", "rm -f -- -rf", "rm " + f("-f") + " -- -rf"},
		{"tab becomes a space", "dm\t-v", "dm " + f("-v")},
		{"open quote keeps the rest plain", "dm 'a -v", "dm 'a -v"},
		{"escape sequences are replaced", "dm \x1b[31m-v", "dm \ufffd[31m-v"},
		{"line end cannot start a row", "dm\n-v", "dm " + f("-v")},
		{"empty", "", ""},
	}
	on := NewStyle(true)
	for _, tt := range tests {
		if got := on.Command(tt.in); got != tt.want {
			t.Errorf("%s: Command(%q)\n got %q\nwant %q", tt.name, tt.in, got, tt.want)
		}
		if got := Highlight(tt.in); got != tt.want {
			t.Errorf("%s: Highlight differs from the style with color on: %q", tt.name, got)
		}
		for _, off := range []Style{{}, NewStyle(false)} {
			if got := off.Command(tt.in); got != Line(tt.in) {
				t.Errorf("%s: without color Command(%q) = %q", tt.name, tt.in, got)
			}
		}
	}
}

func TestPalette(t *testing.T) {
	green := NewStyle(true).WithPalette(Palette{Command: Green, Flag: Cyan, Placeholder: Yellow})
	got := green.Command("dm run -v <file>")
	want := "\x1b[32mdm run\x1b[39m \x1b[36m-v\x1b[39m \x1b[33m<file>\x1b[39m"
	if got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	same := NewStyle(true).WithPalette(Palette{Command: Bold, Flag: Bold, Placeholder: Bold})
	if got, want := same.Command("dm -v <x>"), "\x1b[1mdm -v <x>\x1b[22m"; got != want {
		t.Errorf("one look for all: got %q, want %q", got, want)
	}
}

// Each part has its own mark here: [command] {flag} (placeholder) /operator/ _assignment_.
func TestCommandParts(t *testing.T) {
	style := NewStyle(true).WithPalette(Palette{Command: Green, Flag: Cyan, Placeholder: Yellow, Operator: Red, Assignment: Blue})
	marks := strings.NewReplacer("[", "\x1b[32m", "{", "\x1b[36m", "(", "\x1b[33m", "/", "\x1b[31m", "_", "\x1b[34m", "!", "\x1b[39m")
	for in, want := range map[string]string{
		"brew update && brew upgrade x": "[brew update! /&&! [brew upgrade x!",
		"a || b | c ; d":                "[a! /||! [b! /|! [c! /;! [d!",
		"a; b -v;":                      "[a!/;! [b! {-v!/;!",
		"A=1 B=2 dm x=y":                "_A=1! _B=2! [dm x=y!",
		"a && A=1 b":                    "[a! /&&! _A=1! [b!",
		"A=<n> dm":                      "_A=!(<n>! [dm!",
		`A="x && <y>" dm`:               `_A="x && <y>"! [dm!`,
		`dm "a && b" 'c;' ';'`:          `[dm "a && b" 'c;' ';'!`,
		`dm "a b"; A=1 c`:               `[dm "a b"!/;! _A=1! [c!`,
		`"A=1" dm`:                      `["A=1" dm!`,
		`find . -name x \;`:             `[find .! {-name! [x \;!`,
		"rm -- -x && dm -v":             "[rm -- -x! /&&! [dm! {-v!",
		"dm --a=1 1A=2":                 "[dm! {--a![=1 1A=2!",
		"dm a&&b 'open; A=1":            "[dm a&&b 'open; A=1!",
		"  dm  -v  ":                    "  [dm!  {-v!  ",
		"&& ;; =x":                      "/&&! /;!/;! [=x!",
	} {
		if got := style.Command(in); got != marks.Replace(want) {
			t.Errorf("Command(%q)\n got %q\nwant %q", in, got, marks.Replace(want))
		}
	}
	// A part that a palette does not set is plain, also in the default one.
	old := NewStyle(true).WithPalette(Palette{Command: Green})
	if got, want := old.Command("A=1 a && b"), marks.Replace("A=1 [a! && [b!"); got != want {
		t.Errorf("parts that are not set: got %q, want %q", got, want)
	}
	if got := Highlight("A=1 a && b; c"); got != "A=1 a && b; c" {
		t.Errorf("the default palette changed: %q", got)
	}
}

func TestPaint(t *testing.T) {
	on := NewStyle(true)
	for _, tt := range []struct {
		a    Attr
		want string
	}{
		{0, "x"},
		{Bold, "\x1b[1mx\x1b[22m"},
		{Dim, "\x1b[2mx\x1b[22m"},
		{Bold | Dim, "\x1b[1;2mx\x1b[22m"},
		{Underline, "\x1b[4mx\x1b[24m"},
		{Black, "\x1b[30mx\x1b[39m"},
		{White, "\x1b[37mx\x1b[39m"},
		{Red | Bold | Underline, "\x1b[1;4;31mx\x1b[22;24;39m"},
		{Attr(9), "x"},
		{Attr(15), "x"},
		{Attr(0x80), "x"},
	} {
		if got := on.Paint(tt.a, "x"); got != tt.want {
			t.Errorf("Paint(%#x) = %q, want %q", uint8(tt.a), got, tt.want)
		}
	}
	if got := on.Bold("x") + on.Dim("y") + on.Paint(Red, ""); got != "\x1b[1mx\x1b[22m\x1b[2my\x1b[22m" {
		t.Errorf("Bold, Dim, empty text: %q", got)
	}
	var off Style
	if off.Color() || !on.Color() || off.Paint(Red|Bold, "x") != "x" || off.Bold("x") != "x" || off.Dim("x") != "x" {
		t.Error("a style without color styles")
	}
	// Every look that a caller can pass gives style sequences only.
	for a := 0; a < 256; a++ {
		if got := on.Paint(Attr(a), "x"); Plain(got) != "x" || escapesOutsideStyles(got) != 0 {
			t.Fatalf("Paint(%#x) = %q", a, got)
		}
	}
}

func FuzzCommand(f *testing.F) {
	for _, seed := range []string{"", "git config --global user.name <name>", "a 'b c' -x", "\x1b[31m", "a\nb", "--x=\x1b]0;t\x07", "-- -x <a>", "<a><b>", "--f=<a>'<b>", "A=1 a && b; c", "A='x'; ;;"} {
		f.Add(seed)
	}
	styles := []Style{NewStyle(true), NewStyle(true).WithPalette(Palette{Command: Green | Bold, Flag: Cyan, Placeholder: Yellow | Underline | Dim, Operator: Red, Assignment: Blue})}
	f.Fuzz(func(t *testing.T, s string) {
		for _, style := range styles {
			got := style.Command(s)
			if Plain(got) != Line(s) || styleSequence.ReplaceAllString(got, "") != Line(s) {
				t.Fatalf("Command(%q) without its styles is %q, want %q", s, Plain(got), Line(s))
			}
		}
	})
}

func TestColorWanted(t *testing.T) {
	for _, tt := range []struct {
		noColor, term string
		want          bool
	}{
		{"", "xterm-256color", true},
		{"", "", true},
		{"1", "xterm", false},
		{"0", "xterm", false},
		{"", "dumb", false},
	} {
		env := map[string]string{"NO_COLOR": tt.noColor, "TERM": tt.term}
		if got := colorWanted(func(k string) string { return env[k] }); got != tt.want {
			t.Errorf("NO_COLOR=%q TERM=%q: %v, want %v", tt.noColor, tt.term, got, tt.want)
		}
	}
}

func TestColorEnabled(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm")
	if ColorEnabled(&strings.Builder{}) {
		t.Error("a buffer gets color")
	}
	file, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	for name, f := range map[string]*os.File{"a file": file, "a pipe": w, "the null device": null} {
		if ColorEnabled(f) || isTerminal(f) || charDevice(f) || StyleFor(f).Color() {
			t.Errorf("%s gets color", name)
		}
	}
	if ColorEnabled(NewWriter(os.Stderr)) {
		t.Error("a writer around a file is taken for a terminal")
	}
	tty, closeAll, err := openTerminal()
	if err != nil {
		if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
			t.Fatalf("no terminal for the test: %v", err)
		}
		t.Skipf("the case of a terminal did not run: %v", err)
	}
	defer closeAll()
	if !isTerminal(tty) || !ColorEnabled(tty) || !StyleFor(tty).Color() {
		t.Error("a terminal gets no color")
	}
	t.Setenv("NO_COLOR", "1")
	if ColorEnabled(tty) {
		t.Error("NO_COLOR does not turn color off")
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if ColorEnabled(tty) {
		t.Error("TERM=dumb does not turn color off")
	}
}
