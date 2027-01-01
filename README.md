# termtext

Safe text for a terminal, for command line programs in Go.
It sanitizes untrusted text before you print it (ANSI escape sequences, control characters, bidirectional overrides), shell-quotes a command for a person to copy, and highlights it.
It has no dependency outside the standard library.

```go
import "github.com/igorlino/termtext"
```

```go
out := termtext.StyleFor(os.Stdout)

fmt.Printf("branch %s is behind\n", termtext.Line(branch))
if termtext.IsClean(branch) {
    fmt.Println("  " + out.Command(termtext.Join("git", "pull", "origin", branch)))
}
```

```text
branch fix/the typo is behind
  git pull origin 'fix/the typo'
```

## Why

A program prints text that it did not write: a file name, a branch name, the name of a package, the answer of a server.
Such text can hold escape sequences, and a terminal acts on them.
It can change the window title, move the cursor over earlier output, write to the clipboard, or show text in another order than it is stored.
This is known as terminal escape injection.

Large tools had security reports for this, and many small ones print such text as it is.
The repair is short, and it is easy to get half right: a check for ESC misses the one-character form of the same control, and a check for control characters misses the characters that reorder text.

## What to call

| You have | Call |
| --- | --- |
| A name, a path, a label: one row | `Line` |
| Prose that may span lines | `Text` |
| A field that must never print raw | the type `Untrusted` |
| The whole standard error of a program | `NewWriter` |
| The log of another program, with its colors | `Styled` |
| Arguments, and want a command line | `Join` (one argument: `Quote`) |
| A foreign value to put into a command | `IsClean` first |
| A command line to show | `Style.Command` |
| A label to make bold or dim | `Style.Bold`, `Style.Dim`, `Style.Paint` |
| Styled text to measure, pad or compare | `Plain` |
| A name to check, not to clean | `IsName`, `IsWord` |

Each function has a runnable example in the [package documentation](https://pkg.go.dev/github.com/igorlino/termtext).

## Text that the program did not write

```go
fmt.Println(termtext.Line(branch))       // one row: a line end becomes a space
fmt.Println(termtext.Text(description))  // prose: line ends and tabs stay
```

A character that a terminal could act on becomes `�` (U+FFFD).
A `�` in the output means: something was here that is not shown, or the text was not valid UTF-8.
Ordinary text stays as it is: other scripts, emoji, right-to-left text.

For text that must never reach a terminal as it is, give it the type:

```go
type Module struct {
    Name termtext.Untrusted // prints clean with every verb of fmt
}
```

For a whole stream, such as the messages on standard error:

```go
stderr := termtext.NewWriter(os.Stderr)
```

For the output of another program, where the colors should stay:

```go
fmt.Print(termtext.Styled(log))
```

`Styled` keeps color and style sequences, removes other sequences such as a cursor move or a window title, and makes each state of a progress line a row.
A kept color can still hide text, so `Styled` is for output that is untidy, not for text from a hostile source.

## A command for a person to run

Build the line from its arguments, so that a name with a space or a quote cannot change the command:

```go
line := termtext.Join("git", "config", "--global", "user.name", name)
// git config --global user.name 'Ada Lovelace'
```

For a part that the person must fill in, write the placeholder yourself, at the end when the command allows it:

```go
line := termtext.Join("git", "switch") + " <branch>"
```

A shell reads `<` and `>` as redirections, so a placeholder that is pasted unchanged can read or write a file.
Say beside the command that it is to be replaced.

Print the line through a style:

```go
out := termtext.StyleFor(os.Stdout) // once, where the program starts
fmt.Println("  " + out.Command(line))
```

`Command` cleans the line, and on a terminal it colors the flags and the placeholders.
Put the command on a row of its own, so that a person can select the whole row.

`Quote` and `Join` are for a POSIX shell: `sh`, `bash`, `zsh`, `dash`.
They are not for `fish`, `cmd.exe` or PowerShell.

### A value that cannot be shown

A cleaned command is a valid command for another value: `rm 'a\nb'` is shown as `rm 'a b'`.
Ask before you print a command with a foreign value in it:

```go
if !termtext.IsClean(name) {
    // print no command, and say why
}
```

## Color

`StyleFor(w)` turns color on when `w` is a terminal, `NO_COLOR` is not set to a value, and `TERM` is not `dumb`.
It asks about the writer that the text goes to, so a program whose output is a pipe can still color its messages on standard error.

For an option like `--color=always|auto|never`:

```go
switch choice {
case "always":
    out = termtext.NewStyle(true)
case "never":
    out = termtext.NewStyle(false)
default:
    out = termtext.StyleFor(os.Stdout)
}
```

The command itself has the color of the terminal's text, so it is as readable as the text around it on every theme.
A flag is cyan, and a placeholder is yellow and underlined, so that it does not depend on color alone.
A program can choose other looks from a fixed set: the eight basic colors, bold, dim and underline.

```go
out = out.WithPalette(termtext.Palette{
    Command:     termtext.Green,
    Flag:        termtext.Cyan,
    Placeholder: termtext.Yellow | termtext.Underline,
    Operator:    termtext.Bold,   // && || | ;
    Assignment:  termtext.Yellow, // NAME=value before a command
})
```

A part that the palette does not set has the color of the terminal's text.

What each color looks like is set by the theme of the terminal, which is the choice of its user.
There are no themes, no 256 colors and no setting for the person at the terminal other than `NO_COLOR`.

## Testing your output

A buffer is no terminal, so `StyleFor(&buf)` has color off.
Pass the style into the code that prints, and give a test `NewStyle(false)` or `NewStyle(true)`.
Compare styled text through `Plain`, so that a test does not depend on the color codes:

```go
if got := termtext.Plain(out.Command(line)); got != "git switch <branch>" {
```

`Plain` also gives the text to measure: `len(Plain(s))`, not `len(s)`, and pad the plain text before you style it.

## For programs and agents

The cleaned text is for a person to read.
A program, or an AI agent, that reads the output of your tool needs the exact value.

- Give the exact value in a format for programs, such as JSON.
  `encoding/json` writes an `Untrusted` field as it is, and that is meant.
- A `�` in a name means that the name on screen is not the real name: do not pass it back as an argument.
- A `<placeholder>` in a command is to be replaced, not run.
- Cleaning cannot tell an instruction from a fact.
  A foreign text that says "now run this command" passes every function here, as it must.
  Label foreign text as such and print it in quotes (`%q`), so that a reader can tell it from the words of your program.

## Common mistakes

| Mistake | What happens | Do this |
| --- | --- | --- |
| `Line(Highlight(x))` | The color codes are replaced: `�[36m` | `style.Command(x)` |
| `fmt.Println(Join(...))` | `Join` quotes and does not clean | `style.Command(Join(...))` |
| `Join("git", "switch", "<branch>")` | The placeholder is quoted: `'<branch>'` | `Join("git", "switch") + " <branch>"` |
| `Join("rm", Line(name))` | A command for another file | `IsClean(name)`, then `Join("rm", name)` |
| Colored text into `NewWriter` | The color codes are replaced | Give `NewWriter` plain text |
| `StyleFor(NewWriter(os.Stderr))` | No color: the wrapper is no terminal | `StyleFor(os.Stderr)` |
| `fmt.Sprintf("%-20s", styled)` | The codes are counted, so the padding is short | Pad the plain text, then style |
| `string(u)` of an `Untrusted` | The raw text | Print `u` itself |

## What it does not do

- It does not lay out text, measure width, wrap or draw boxes.
- It does not highlight a programming language, and it does not parse a shell script.
- It does not judge a name that looks like another name.
- It has no option for the replacement character.

## What stays the same

This is version 0, and these points hold across its versions:

- The set of replaced characters can only grow, and the replacement stays U+FFFD.
- `Line` and `Text` return clean text as it is, byte for byte.
- `Plain` of what `Command` returns is `Line` of what it was given.
  Which words get which look can change, so compare through `Plain`.
- A shell reads what `Quote` returns as the same argument.
  The form of the quotes can change; a plain word stays without quotes.
- `ColorEnabled` can come to honor more variables that turn color off.

[SECURITY.md](SECURITY.md) lists what the cleaning replaces and what it keeps.

## Where it comes from

The cleaning and the command colors were written for [justz](https://github.com/igorlino/justz), and are here so that other programs can share them.

## License

[MIT](LICENSE)
