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
// start or after "=" or ":". There zsh reads =name as the path of a command, in
// the value of an assignment and of an argument of export. A "~" is never
// plain: a shell expands it at the start of a word, and bash also after "="
// and ":".
func plainWord(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '=' && (i == 0 || s[i-1] == '=' || s[i-1] == ':'):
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
	assignment  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
)

// Highlight returns one command line with the colors of DefaultPalette,
// always. It is NewStyle(true).Command(line); most programs want
// StyleFor(w).Command(line), which colors only when w should get color.
func Highlight(line string) string {
	return NewStyle(true).Command(line)
}

// Command returns one command line for a person to read and copy. The line
// goes through Line first. With color on, each part gets its look of the
// palette, and the rest the look of Command.
//
// What is a flag: a word that starts with one or two dashes and a letter,
// before a "--" that stands alone. Of --name=value only the name is a flag.
// What is a placeholder: text in angle brackets inside one word, such as
// <file> or --out=<dir>. What is an operator: &&, ||, | or ; as a word, and a
// ; at the end of a word. A new command starts after it. What is an
// assignment: a word NAME=value before the name of a command; its value can
// have quotes. Nothing else that has quotes is one of these.
//
// A space between two parts with different looks has no look.
//
// The only escape sequences in the result are the styles that Command adds,
// and Plain of the result is Line(line).
func (s Style) Command(line string) string {
	line = Line(line)
	if !s.on || line == "" {
		return line
	}
	p := s.palette
	var out, run, tok strings.Builder
	spaces := "" // after run, and not yet part of it
	flushRun := func() {
		out.WriteString(paint(p.Command, run.String()))
		out.WriteString(spaces)
		run.Reset()
		spaces = ""
	}
	// piece adds text in the look a. Text in the look of Command is kept in
	// one run, with the spaces inside it.
	piece := func(a Attr, text string) {
		switch {
		case text == "":
		case a == p.Command:
			if run.Len() == 0 {
				flushRun()
			}
			run.WriteString(spaces)
			run.WriteString(text)
			spaces = ""
		default:
			flushRun()
			out.WriteString(paint(a, text))
		}
	}
	// word adds text in the look a, and each placeholder in its own.
	word := func(a Attr, text string) {
		for {
			at := placeholder.FindStringIndex(text)
			if at == nil {
				break
			}
			piece(a, text[:at[0]])
			piece(p.Placeholder, text[at[0]:at[1]])
			text = text[at[1]:]
		}
		piece(a, text)
	}
	var quote rune
	quoted := false
	// start: no name of a command yet. flags: no "--" yet.
	start, flags := true, true
	operator := func(t string) {
		piece(p.Operator, t)
		start, flags = true, true
	}
	flush := func() {
		t := tok.String()
		tok.Reset()
		end := ""
		if quote == 0 && len(t) > 1 && strings.HasSuffix(t, ";") && !strings.HasSuffix(t, `\;`) {
			t, end = t[:len(t)-1], ";"
		}
		switch {
		case t == "":
		case start && assignment.MatchString(t):
			if quoted {
				piece(p.Assignment, t)
			} else {
				word(p.Assignment, t)
			}
		case quoted:
			piece(p.Command, t)
			start = false
		case t == "&&" || t == "||" || t == "|" || t == ";":
			operator(t)
		case t == "--":
			piece(p.Command, t)
			start, flags = false, false
		default:
			start = false
			if flags && flagToken.MatchString(t) {
				name := t
				if i := strings.IndexByte(t, '='); i >= 0 {
					name = t[:i]
				}
				piece(p.Flag, name)
				t = t[len(name):]
			}
			word(p.Command, t)
		}
		if end != "" {
			operator(end)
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
			spaces += " "
		default:
			tok.WriteRune(c)
		}
	}
	flush()
	flushRun()
	return out.String()
}
