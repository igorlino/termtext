package termtext_test

import (
	"fmt"

	"github.com/igorlino/termtext"
)

func ExampleLine() {
	branch := "fix/typo\x1b]0;a new title\x07\nand a forged row"
	fmt.Println(termtext.Line(branch))
	// Output: fix/typo�]0;a new title� and a forged row
}

func ExampleJoin() {
	fmt.Println(termtext.Join("git", "config", "--global", "user.name", "Ada Lovelace"))
	fmt.Println(termtext.Join("git", "switch") + " <branch>")
	// Output:
	// git config --global user.name 'Ada Lovelace'
	// git switch <branch>
}

func ExampleUntrusted() {
	name := termtext.Untrusted("pkg\x1b[2J")
	fmt.Printf("installed %s\n", name)
	// Output: installed pkg�[2J
}
