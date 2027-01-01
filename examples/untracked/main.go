// Command untracked is a small program that uses termtext: it lists files that
// are not in git, and offers a command for each name that can be shown.
//
//	go run ./examples/untracked
//
// The names are fixed, so that the output is the same on every machine. The
// banner of the README shows it, and the test of this package fails when the
// two differ.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/igorlino/termtext"
)

// A file name can hold every byte but "/" and NUL. The second one reads
// "invoiceexe.pdf" on a terminal that reorders text, and the third one clears
// its line and moves the cursor up.
var files = []string{
	"release notes.txt",
	"invoice\u202efdp.exe",
	"build\x1b[2K\x1b[1A.log",
}

func main() {
	list(os.Stdout, termtext.StyleFor(os.Stdout), files)
}

func list(w io.Writer, out termtext.Style, names []string) {
	for _, name := range names {
		fmt.Fprintln(w, out.Bold(termtext.Line(name)))
		if termtext.IsClean(name) {
			fmt.Fprintln(w, "  "+out.Command(termtext.Join("git", "add", "--", name)))
		} else {
			fmt.Fprintln(w, "  "+out.Paint(termtext.Red, "no command: the name has hidden or control characters"))
			fmt.Fprintf(w, "  exact name: %+q\n", name)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w, "Then, with your own message: "+out.Command("git commit -m <message>"))
}
