package termtext_test

import (
	"fmt"
	"os"

	"github.com/igorlino/termtext"
)

// A program that names a file and offers a command for it.
func Example() {
	name := "release notes.txt" // from the disk, so not written by this program
	out := termtext.StyleFor(os.Stdout)

	fmt.Printf("%s is not in git\n", termtext.Line(name))
	if termtext.IsClean(name) {
		fmt.Println("  " + out.Command(termtext.Join("git", "add", "--", name)))
	} else {
		fmt.Println("  its name has control characters, so no command is shown")
	}
	// Output:
	// release notes.txt is not in git
	//   git add -- 'release notes.txt'
}

func ExampleLine() {
	name := "notes.txt\x1b]0;a new title\x07\nand a forged row"
	fmt.Println(termtext.Line(name))
	// Output: notes.txt�]0;a new title� and a forged row
}

func ExampleText() {
	description := "First line.\r\nSecond line\x1b[2J."
	fmt.Println(termtext.Text(description))
	// Output:
	// First line.
	// Second line�[2J.
}

func ExampleIsClean() {
	for _, name := range []string{"notes.txt", "notes\n.txt"} {
		if termtext.IsClean(name) {
			fmt.Println(termtext.Join("rm", "--", name))
		} else {
			fmt.Printf("%s: the name has control characters, remove it by hand\n", termtext.Line(name))
		}
	}
	// Output:
	// rm -- notes.txt
	// notes .txt: the name has control characters, remove it by hand
}

func ExampleUntrusted() {
	name := termtext.Untrusted("pkg\x1b[2J")
	fmt.Printf("installed %s\n", name)
	// Output: installed pkg�[2J
}

func ExampleStyled() {
	log := "\x1b[32mdone\x1b[0m\x1b[2K\rnext\x1b]0;title\x07\n"
	fmt.Printf("%q\n", termtext.Styled(log))
	// Output: "\x1b[32mdone\x1b[0m\nnext\n"
}

func ExamplePlain() {
	colored := termtext.Highlight("git commit -m <message>")
	fmt.Println(termtext.Plain(colored))
	fmt.Println(len(termtext.Plain(colored)))
	// Output:
	// git commit -m <message>
	// 23
}

func ExampleNewWriter() {
	stderr := termtext.NewWriter(os.Stdout) // os.Stderr in a program
	fmt.Fprintf(stderr, "cannot open %s\n", "report\x1b[1A.txt")
	// Output: cannot open report�[1A.txt
}

func ExampleQuote() {
	for _, arg := range []string{"main", "two words", "it's", "~/notes", ""} {
		fmt.Println(termtext.Quote(arg))
	}
	// Output:
	// main
	// 'two words'
	// 'it'\''s'
	// '~/notes'
	// ''
}

func ExampleJoin() {
	fmt.Println(termtext.Join("git", "config", "--global", "user.name", "Ada Lovelace"))
	fmt.Println(termtext.Join("git", "switch") + " <branch>")
	// Output:
	// git config --global user.name 'Ada Lovelace'
	// git switch <branch>
}

func ExampleHighlight() {
	fmt.Printf("%q\n", termtext.Highlight("git switch -c <branch>"))
	// Output: "git switch \x1b[36m-c\x1b[39m \x1b[4;33m<branch>\x1b[24;39m"
}

// A program with an option --color=always|auto|never.
func ExampleNewStyle() {
	choice := "never" // the value of the option
	var out termtext.Style
	switch choice {
	case "always":
		out = termtext.NewStyle(true)
	case "never":
		out = termtext.NewStyle(false)
	default:
		out = termtext.StyleFor(os.Stdout)
	}
	fmt.Println(out.Bold("Next step") + ": " + out.Command("git push --force-with-lease"))
	// Output: Next step: git push --force-with-lease
}

func ExampleStyle_WithPalette() {
	out := termtext.NewStyle(true).WithPalette(termtext.Palette{
		Command:     termtext.Green,
		Flag:        termtext.Cyan,
		Placeholder: termtext.Yellow,
	})
	fmt.Println(termtext.Plain(out.Command("dm run -v <file>")))
	// Output: dm run -v <file>
}

func ExampleStyle_Paint() {
	out := termtext.NewStyle(true)
	fmt.Printf("%q\n", out.Paint(termtext.Red|termtext.Bold, "failed"))
	// Output: "\x1b[1;31mfailed\x1b[22;39m"
}
