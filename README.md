# termtext

Text for a terminal, for command line programs in Go: safe to print, with commands that a person can paste.
It has no dependency outside the standard library.

```go
import "github.com/igorlino/termtext"
```

## Why

A program prints text that it did not write: a file name, a branch name, the name of a package, the answer of a server.
Such text can hold escape sequences, and a terminal acts on them.
It can change the window title, move the cursor over earlier output, write to the clipboard, or show text in another order than it is stored.

Large tools had security reports for this, and many small ones print such text as it is.
The repair is short, and it is easy to get half right: a check for ESC misses the one-character form of the same control, and a check for control characters misses the characters that reorder text.

`termtext` holds that repair once, with a test that walks every Unicode code point.

## Text that the program did not write

```go
fmt.Println(termtext.Line(branch))       // one row: a line end becomes a space
fmt.Println(termtext.Text(description))  // prose: line ends and tabs stay
```

A character that a terminal could act on becomes `�` (U+FFFD), so a person sees that something was there.
Ordinary text stays as it is: other scripts, emoji, right-to-left text.

For text that must never reach a terminal as it is, give it the type:

```go
type Module struct {
    Name termtext.Untrusted // prints clean with %s, %v and %q
}
```

For a whole stream, such as the messages on standard error:

```go
stderr := termtext.NewWriter(os.Stderr)
```

For the output of another program, where the colours should stay:

```go
fmt.Print(termtext.Styled(log)) // colour sequences stay, everything else is replaced
```

A kept colour can still hide text, so `Styled` is for output that is untidy, not for text from a hostile source.

## A command for a person to run

Build the line from its arguments, so that a name with a space or a quote cannot change the command:

```go
line := termtext.Join("git", "config", "--global", "user.name", name)
// git config --global user.name 'Ada Lovelace'
```

For a part that the person must fill in, write the placeholder yourself:

```go
line := termtext.Join("git", "switch") + " <branch>"
```

Print it with colour on a terminal, and plain elsewhere:

```go
if termtext.Enabled(os.Stdout) {
    fmt.Println("  run:  " + termtext.Highlight(line))
} else {
    fmt.Println("  run:  " + termtext.Line(line))
}
```

`Highlight` shows the command in green, a flag in cyan and a `<placeholder>` in yellow.
It cleans the line first, so the only escape sequences in the result are its own colours.

`Quote` and `Join` are for a POSIX shell: `sh`, `bash`, `zsh`.
They are not for `cmd.exe` or PowerShell.

## Colour on or off

`Enabled(w)` is true when `w` is a terminal, `NO_COLOR` is not set to a value, and `TERM` is not `dumb`.
It asks about the writer that the text goes to, so a program whose output is a pipe can still colour its messages on standard error.

## Where to clean

- Clean a text once, where it enters the program, or carry it as `Untrusted`.
  A program that cleans at each print forgets one.
- Do not forget the side channels: a verbose log, an error message that repeats a name, a progress line.
  `NewWriter` covers a stream as a whole.
- Clean first, then add colour.
  `Highlight` does both in that order.

## What it does not do

- It does not lay out text, measure width or draw boxes.
- It does not highlight a programming language.
- It does not judge a name that looks like another name.

[SECURITY.md](SECURITY.md) lists what the cleaning promises.

## Where it comes from

The cleaning and the command colours were written for [justz](https://github.com/igorlino/justz), and are here so that other programs can share them.

## License

[MIT](LICENSE)
