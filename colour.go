package termtext

import (
	"io"
	"os"
)

// Enabled reports whether text for w should have colour: w is a terminal, the
// environment variable NO_COLOR is not set to a value (https://no-color.org),
// and TERM is not "dumb". A file, a pipe and a buffer get none.
//
// It asks about the writer that the text goes to, so a program whose standard
// output is a pipe can still colour what it writes to standard error.
//
// The check for a terminal is the one of the standard library: w is an
// *os.File that is a character device. It does not turn on the escape
// sequences of an old Windows console; a program for such a console needs
// more than this.
func Enabled(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
