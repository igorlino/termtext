package termtext

import (
	"regexp"
	"strings"
)

// Quote returns s as one word for a POSIX shell (sh, bash, zsh): as it is when
// every character is safe there, and in single quotes when not. The empty
// string becomes ”. Quote does not clean s: a control character inside the
// quotes is still one, so print the result through Line or Highlight.
func Quote(s string) string {
	if s == "" {
		return "''"
	}
	if plainWord(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// plainWord reports whether a shell reads s as one word that stands for
// itself: letters, digits and _ @ % + = : , . / - only, and "~" not at the
// start, where a shell expands it.
func plainWord(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.IndexByte("_@%+=:,./-", c) >= 0:
		case c == '~' && i > 0:
		default:
			return false
		}
	}
	return true
}

// Join builds a command line from its arguments, each through Quote, with one
// space between them. A shell that reads the line gets the arguments back.
//
// Every argument is quoted when it needs it, a <placeholder> too. For a
// command that a person must complete, write the placeholder into the line
// yourself: Join("git", "switch") + " <branch>".
func Join(args ...string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = Quote(a)
	}
	return strings.Join(quoted, " ")
}

// The colours of Highlight. Each piece ends with the code for the default
// text colour alone, so a bold or an underline around the command stays.
const (
	green   = "\x1b[32m"
	cyan    = "\x1b[36m"
	yellow  = "\x1b[33m"
	noColor = "\x1b[39m"
)

var (
	flagToken        = regexp.MustCompile(`^--?[A-Za-z][A-Za-z0-9-]*(=.*)?$`)
	placeholderToken = regexp.MustCompile(`^<[^<>'"]*>$`)
)

// Highlight returns one command line with colour for a terminal: the command
// in green, a flag in cyan and a <placeholder> in yellow. Of --name=value only
// the name is a flag. It splits on blanks outside quotes, so quoted text is
// one green piece, and a negative number is not a flag.
//
// The line goes through Line first, so the only escape sequences in the result
// are the colours that Highlight adds. The result with those removed is
// Line(line). Call it when Enabled says so, and print Line(line) when not.
func Highlight(line string) string {
	line = Line(line)
	if line == "" {
		return ""
	}
	var out, tok strings.Builder
	var quote rune
	flush := func() {
		if tok.Len() == 0 {
			return
		}
		out.WriteString(colourToken(tok.String()))
		tok.Reset()
	}
	for _, c := range line {
		switch {
		case quote != 0:
			tok.WriteRune(c)
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
			tok.WriteRune(c)
		case c == ' ':
			flush()
			out.WriteRune(c)
		default:
			tok.WriteRune(c)
		}
	}
	flush()
	return green + out.String() + noColor
}

func colourToken(t string) string {
	switch {
	case flagToken.MatchString(t):
		name, rest := t, ""
		if i := strings.Index(t, "="); i >= 0 {
			name, rest = t[:i], t[i:]
		}
		return cyan + name + green + rest
	case placeholderToken.MatchString(t):
		return yellow + t + green
	}
	return t
}
