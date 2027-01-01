# termtext

<!-- rumdl-disable-next-line MD033 -->
<a href="https://igorlino.github.io/termtext/"><picture><source media="(max-width: 700px)" srcset="docs/assets/banner-narrow.svg"><img src="docs/assets/banner.svg" alt="termtext banner. A terminal runs an example that lists three files. release notes.txt gets the command git add -- 'release notes.txt'. The names of the other two hold a text direction override and escape sequences: each of those characters is shown as a replacement character, and instead of a command there is the reason and the exact name. Links to the termtext website."></picture></a>

**Print text that your program did not write, without letting it control the terminal.**
`termtext` is a Go package for command line programs.
It makes foreign text safe to print, quotes a command so that a person can paste it, and colors that command.
It has no dependency outside the standard library.

[Try it in your browser](https://igorlino.github.io/termtext/) · [Package documentation](https://pkg.go.dev/github.com/igorlino/termtext) · [Guides](#documentation) · [Security](SECURITY.md)

## Quickstart

```sh
go get github.com/igorlino/termtext
```

It needs Go 1.22 or later.

```go
package main

import (
	"fmt"
	"os"

	"github.com/igorlino/termtext"
)

func main() {
	// Color only when stdout is a terminal.
	out := termtext.StyleFor(os.Stdout)

	for _, name := range []string{"release notes.txt", "invoice\u202efdp.exe"} {
		fmt.Println(termtext.Line(name))
		if termtext.IsClean(name) {
			fmt.Println("  " + out.Command(termtext.Join("git", "add", "--", name)))
		} else {
			fmt.Println("  no command: the name has hidden or control characters")
			fmt.Printf("  exact name: %+q\n", name)
		}
	}
}
```

```text
release notes.txt
  git add -- 'release notes.txt'
invoice�fdp.exe
  no command: the name has hidden or control characters
  exact name: "invoice\u202efdp.exe"
```

Printed as it is, the second name can read `invoiceexe.pdf`: U+202E reverses the text after it.

The program in the banner is [`examples/untracked`](examples/untracked/main.go).
In a clone of this repository, run it with `go run ./examples/untracked`.

## Why

A program prints text that it did not write: a file name, a commit message, the name of a package, the answer of a server.
Such text can hold escape sequences, and a terminal acts on them.
It can change the window title, move the cursor over earlier output, write to the clipboard, or show text in another order than it is stored.

This is terminal escape injection, and large tools had it: `kubectl` ([CVE-2021-25743](https://nvd.nist.gov/vuln/detail/CVE-2021-25743)) and `git` ([CVE-2024-52005](https://nvd.nist.gov/vuln/detail/CVE-2024-52005)).

The repair is short, and it is easy to get half right:

- A check for ESC misses U+009B, the one-character form of `ESC [`.
- A check for control characters misses the characters that reorder or hide text.
- A cleaned name in a command is a valid command for another file: a name with a line end is shown with a space.

### Instead of

- **[`stripansi`](https://github.com/acarl005/stripansi) or [`x/ansi`](https://github.com/charmbracelet/x/tree/main/ansi)** remove escape sequences, to measure or store styled text.
  `termtext` also replaces carriage returns, backspaces and direction overrides, and leaves a mark where something was.
- **`%q` or `strconv.Quote`** show the exact value, in Go syntax.
  `termtext` gives text that reads as text, without quotes and `\n`.
- **[`shellescape`](https://github.com/alessio/shellescape)** quotes for a shell.
  `termtext` adds cleaning that leaves a mark, color, and quotes around a leading `=`, which zsh expands.

To show the exact value of a name, `%+q` is the right tool, as in the example above.
For an `Untrusted`, give it `string(u)`.
For layout, tables or a full-screen program, use a terminal UI library and clean the text before you give it to that library.

## What to call

| You have | Call |
| --- | --- |
| A name, a path, a label: one row | `Line` |
| Prose that may span lines | `Text` |
| A field that must never print raw | the type `Untrusted` |
| The whole standard error of a program | `NewWriter` |
| The log of another program, with its colors | `Styled` |
| Arguments, and want a command line | `Join` (one argument: `Quote`) |
| A foreign value to put into a command | `IsClean`, and `Join` only when it is true |
| An error that may quote a foreign name | `Line` of `err.Error()` |
| A program that colors its output | `StyleFor`, or `NewStyle` for an option or a test |
| A command line to show | `Style.Command` |
| A label to make bold or dim | `Style.Bold`, `Style.Dim`, `Style.Paint` |
| Styled text to measure, pad or compare | `Plain` |
| A name to check, not to clean | `IsName`, `IsWord` |

Clean first, then style: a cleaner replaces the color codes too.
`Style.Command` does both in the right order.

## Documentation

| Read this | When you want to |
| --- | --- |
| [Foreign text](docs/foreign-text.md) | clean a name, a field, a stream or a log |
| [Commands to paste](docs/commands.md) | show a command line, with a placeholder or a foreign value |
| [Color](docs/color.md) | follow `NO_COLOR`, add a `--color` option, choose a palette, test the output |
| [Output for programs and agents](docs/for-agents.md) | have a script or an AI agent read the output of your tool |
| [Common mistakes](docs/mistakes.md) | find out why you see `�[36m` or a wrong command |
| [What stays the same](docs/stability.md) | know what an update can change |
| [Package documentation](https://pkg.go.dev/github.com/igorlino/termtext) | look up a function; most have an example that you can run |

## What it does not do

- It does not lay out text, measure width, wrap or draw boxes.
- It does not highlight a programming language, and it does not parse a shell script.
- It does not quote for `fish`, `cmd.exe` or PowerShell.
- It does not judge a name that looks like another name.
- It has no option for the replacement character.

[SECURITY.md](SECURITY.md) lists each character that is replaced, what stays in the text, and how to report a fault.

## Status

Version 0, in early development, and maintained by one person.
The API can still change; [What stays the same](docs/stability.md) lists the points that hold, and the [changelog](CHANGELOG.md) lists each break.
CI runs the tests on Linux, macOS and Windows, with Go 1.22 and the newest Go.

The code started in [justz](https://github.com/igorlino/justz), which uses this package.
To take part, read [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
