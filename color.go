package termtext

import (
	"io"
	"os"
	"strings"
)

// ColorEnabled reports whether text for w should have color: w is a terminal,
// the environment variable NO_COLOR is not set to a value
// (https://no-color.org), and TERM is not "dumb". A file, a pipe, a buffer
// and the null device get none.
//
// It asks about the writer that the text goes to, so a program whose standard
// output is a pipe can still color what it writes to standard error. The
// writer must be the *os.File itself: a writer around it, such as the one of
// NewWriter, is no terminal for this function.
//
// It reads no variable that forces color on. A program with an option like
// --color=always calls NewStyle(true) for it. More variables that turn color
// off may be honored in a later version.
//
// On Windows it also turns on the escape sequences of the console when they
// are off, and reports false when the console has none.
func ColorEnabled(w io.Writer) bool {
	if !colorWanted(os.Getenv) {
		return false
	}
	f, ok := w.(*os.File)
	return ok && isTerminal(f)
}

func colorWanted(getenv func(string) string) bool {
	return getenv("NO_COLOR") == "" && getenv("TERM") != "dumb"
}

// charDevice is the check for a system where this package cannot ask the
// terminal driver: a character device that is not the null device.
func charDevice(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

// Attr is the look of a piece of text: at most one color, and any of Bold,
// Dim and Underline, joined with "|". The zero value is the look that the
// terminal gives its text.
//
//	termtext.Yellow | termtext.Underline
type Attr uint8

// The colors are the eight that every terminal has. What each one looks like
// is set by the theme of the terminal, which is the choice of its user.
const (
	Black Attr = iota + 1
	Red
	Green
	Yellow
	Blue
	Magenta
	Cyan
	White

	Bold      Attr = 1 << 4
	Dim       Attr = 1 << 5
	Underline Attr = 1 << 6

	colorMask Attr = 0x0f
)

// paint returns text in the look a. It ends each part of the look by its own
// code and not by a reset, so a look around the text stays.
func paint(a Attr, text string) string {
	if text == "" {
		return ""
	}
	var on, off []string
	if a&Bold != 0 {
		on, off = append(on, "1"), append(off, "22")
	}
	if a&Dim != 0 {
		on = append(on, "2")
		if a&Bold == 0 {
			off = append(off, "22")
		}
	}
	if a&Underline != 0 {
		on, off = append(on, "4"), append(off, "24")
	}
	if c := a & colorMask; c >= Black && c <= White {
		on, off = append(on, string([]byte{'3', '0' + byte(c-Black)})), append(off, "39")
	}
	if len(on) == 0 {
		return text
	}
	return "\x1b[" + strings.Join(on, ";") + "m" + text + "\x1b[" + strings.Join(off, ";") + "m"
}

// Palette holds the looks of the parts of a command line. Name the fields when
// you build one: a later version can add a part. A part that is not set has
// the look that the terminal gives its text.
type Palette struct {
	Command     Attr // the command and its plain arguments
	Flag        Attr // -v, --name
	Placeholder Attr // <file>
	Operator    Attr // && || | ; between two commands
	Assignment  Attr // NAME=value before a command
}

// DefaultPalette leaves the command in the color of the terminal's text, so
// that it is as readable as the text around it on every theme. A flag is
// cyan. A placeholder is yellow and underlined, so that it does not depend on
// color alone.
func DefaultPalette() Palette {
	return Palette{Flag: Cyan, Placeholder: Yellow | Underline}
}

// Style decides once whether a program colors its text, and then styles it.
// The zero value has color off: its methods return the text without a style.
//
// Make one where the program starts, and pass it on:
//
//	out := termtext.StyleFor(os.Stdout)
//	fmt.Println("  " + out.Command(line))
type Style struct {
	on      bool
	palette Palette
}

// StyleFor returns the style for text that goes to w: color on when
// ColorEnabled(w) says so.
func StyleFor(w io.Writer) Style {
	return NewStyle(ColorEnabled(w))
}

// NewStyle returns a style with color on or off, whatever the output is: for
// an option like --color=always or --color=never, and for a test.
func NewStyle(color bool) Style {
	return Style{on: color, palette: DefaultPalette()}
}

// WithPalette returns the style with another palette for Command.
func (s Style) WithPalette(p Palette) Style {
	s.palette = p
	return s
}

// Color reports whether the style colors.
func (s Style) Color() bool { return s.on }

// Paint returns text in the look a, or as it is when color is off. It does
// not clean text: pass foreign text through Line or Text first.
func (s Style) Paint(a Attr, text string) string {
	if !s.on {
		return text
	}
	return paint(a, text)
}

// Bold is Paint(Bold, text).
func (s Style) Bold(text string) string { return s.Paint(Bold, text) }

// Dim is Paint(Dim, text).
func (s Style) Dim(text string) string { return s.Paint(Dim, text) }
