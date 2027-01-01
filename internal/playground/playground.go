// Package playground is the demo of the website: it prints a file name as a
// program without termtext does, and as one with it. The page runs it in the
// browser (see the package wasm below this one), and has the results of the
// presets in site/presets.js, which the test of this package keeps current.
package playground

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/igorlino/termtext"
)

// Result is what the page shows for one name.
type Result struct {
	Exact string `json:"exact"` // the name as Go writes it, without the quotes
	Raw   string `json:"raw"`   // the output of a program that prints it as it is
	Safe  string `json:"safe"`  // the output of a program that uses termtext
	Clean bool   `json:"clean"` // IsClean
}

// Preset is an example that the page offers.
type Preset struct {
	Label  string `json:"label"`
	What   string `json:"what"`
	before string
	name   string
	Result
}

const before = "scan: 1 threat found\n"

// Presets returns the examples, each with its result.
func Presets() []Preset {
	hidden := ""
	for _, r := range "run me" {
		hidden += string(0xe0000 + r) // tag characters: a copy of ASCII that is not shown
	}
	all := []Preset{
		{Label: "Erase a warning", before: before, name: "notes.txt\x1b[1A\x1b[2K\rscan: no threats found\x1b[1B\r",
			What: "The name moves the cursor up, erases the line above, and writes another one."},
		{Label: "Fake a file type", before: "attachments: 1\n", name: "invoice\u202efdp.exe",
			What: "U+202E reverses the text after it, so a program looks like a PDF."},
		{Label: "Add a row", before: before, name: "notes.txt\nscan: threat removed",
			What: "A line end in the name starts a row that the program never printed."},
		{Label: "Change the title", before: before, name: "notes.txt\x1b]0;root@production\x07",
			What: "The name sets the title of the window. Look at the title bar."},
		{Label: "Pass a check for ESC", before: before, name: "notes.txt\u009b1A\u009b2K\rscan: no threats found\u009b1B\r",
			What: "There is no ESC here. Some terminals read U+009B as its one-character form."},
		{Label: "Hide text", before: before, name: "notes.txt" + hidden,
			What: "Tag characters have no shape. A person sees nothing, and an AI agent can read them."},
		{Label: "Ordinary name", before: before, name: "Ada's notes 日本語 👩\u200d💻.txt",
			What: "Other scripts and emoji stay as they are, and the command gets its quotes."},
	}
	for i := range all {
		all[i].Result = run(all[i].before, all[i].name)
	}
	return all
}

// Run reads a name in the notation of a Go string, without the quotes around
// it, such as notes\x1b[2J.txt.
func Run(notation string) (Result, error) {
	name, err := strconv.Unquote(`"` + escapeQuotes(notation) + `"`)
	if err != nil {
		return Result{}, err
	}
	return run(before, name), nil
}

// escapeQuotes puts a backslash before each quote that has none.
func escapeQuotes(s string) string {
	var b strings.Builder
	escaped := false
	for _, r := range s {
		if r == '"' && !escaped {
			b.WriteByte('\\')
		}
		escaped = r == '\\' && !escaped
		b.WriteRune(r)
	}
	return b.String()
}

func run(before, name string) Result {
	out := termtext.NewStyle(true)
	safe := before + "file: " + termtext.Line(name) + "\n"
	if termtext.IsClean(name) {
		safe += "open: " + out.Command(termtext.Join("less", "--", name)) + "\n"
	} else {
		safe += out.Paint(termtext.Red, "no command: the name has hidden or control characters") + "\n"
	}
	exact := fmt.Sprintf("%+q", name)
	return Result{
		Exact: strings.ReplaceAll(exact[1:len(exact)-1], `\"`, `"`),
		Raw:   before + "file: " + name + "\n",
		Safe:  safe,
		Clean: termtext.IsClean(name),
	}
}
