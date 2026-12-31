package termtext

import (
	"regexp"
	"strings"
)

// Quote returns s as one word for a POSIX shell (sh, bash, zsh, dash): as it
// is when every character is safe there, and in single quotes when not. The
// empty string becomes two single quotes.
//
// Quote does not clean s: a control character inside the quotes is still one.
// Print the result through Line or a Style, and see IsClean for a value that
// Line would change.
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
// itself: letters, digits and _ @ % + = : , . / - only, and "=" not at the
// start, where zsh reads =name as the path of a command. A "~" is never
// plain: a shell expands it at the start of a word, and bash also after "="
// and ":".
func plainWord(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '=' && i == 0:
			return false
		case strings.IndexByte("_@%+=:,./-", c) >= 0:
		default:
			return false
		}
	}
	return true
}

// Join builds a command line from its arguments, each through Quote, with one
// space between them. A shell that reads the line gets the arguments back.
//
// Join quotes; it does not judge. Three things stay with the caller:
//
//   - A first argument like name=value is an assignment for a shell, and a
//     first argument like "if" is a reserved word.
//   - An argument that starts with "-" is an option for the command. Put "--"
//     before a foreign value when the command knows it.
//   - An argument with a control character or a line end does not survive
//     Line: the printed command is then a valid command for another value.
//     Ask IsClean for each foreign value, and print no command when it says
//     no.
//
// Every argument is quoted when it needs it, a <placeholder> too. For a
// command that a person must complete, write the placeholder into the line
// yourself, at the end when the command allows it:
//
//	Join("git", "switch") + " <branch>"
//
// A shell reads < and > as redirections, so say beside the command that the
// placeholder is to be replaced.
func Join(args ...string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = Quote(a)
	}
	return strings.Join(quoted, " ")
}

var (
	flagToken   = regexp.MustCompile(`^--?[A-Za-z][A-Za-z0-9-]*(=.*)?$`)
	placeholder = regexp.MustCompile(`<[^<>]+>`)
)

// Highlight returns one command line with the colors of DefaultPalette,
// always. It is NewStyle(true).Command(line); most programs want
// StyleFor(w).Command(line), which colors only when w should get color.
func Highlight(line string) string {
	return NewStyle(true).Command(line)
}

// Command returns one command line for a person to read and copy. The line
// goes through Line first. With color on, a flag and a <placeholder> get the
// looks of the palette, and the rest the look of Command.
//
// What is a flag: a word that starts with one or two dashes and a letter,
// before a "--" that stands alone. Of --name=value only the name is a flag.
// What is a placeholder: text in angle brackets inside one word, such as
// <file> or --out=<dir>. Nothing inside quotes is a flag or a placeholder.
//
// The only escape sequences in the result are the styles that Command adds,
// and Plain of the result is Line(line).
func (s Style) Command(line string) string {
	line = Line(line)
	if !s.on || line == "" {
		return line
	}
	var out, plain, tok strings.Builder
	var quote rune
	quoted, flags := false, true
	flushPlain := func() {
		out.WriteString(paint(s.palette.Command, plain.String()))
		plain.Reset()
	}
	piece := func(a Attr, text string) {
		if a == s.palette.Command {
			plain.WriteString(text)
			return
		}
		flushPlain()
		out.WriteString(paint(a, text))
	}
	flush := func() {
		t := tok.String()
		tok.Reset()
		switch {
		case t == "":
		case quoted:
			plain.WriteString(t)
		case t == "--":
			flags = false
			plain.WriteString(t)
		default:
			if flags && flagToken.MatchString(t) {
				name := t
				if i := strings.IndexByte(t, '='); i >= 0 {
					name = t[:i]
				}
				piece(s.palette.Flag, name)
				t = t[len(name):]
			}
			for {
				at := placeholder.FindStringIndex(t)
				if at == nil {
					break
				}
				plain.WriteString(t[:at[0]])
				piece(s.palette.Placeholder, t[at[0]:at[1]])
				t = t[at[1]:]
			}
			plain.WriteString(t)
		}
		quoted = false
	}
	for _, c := range line {
		switch {
		case quote != 0:
			tok.WriteRune(c)
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote, quoted = c, true
			tok.WriteRune(c)
		case c == ' ':
			flush()
			plain.WriteRune(c)
		default:
			tok.WriteRune(c)
		}
	}
	flush()
	flushPlain()
	return out.String()
}
