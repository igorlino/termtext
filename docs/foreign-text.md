# Foreign text

How to print text that your program did not write.
Clean it once, where it enters the program, or carry it as `Untrusted`.

## One row, or prose

```go
fmt.Println(termtext.Line(name))         // one row: a line end or a tab becomes a space
fmt.Println(termtext.Text(description))  // prose: line ends and tabs stay
```

A character that a terminal could act on becomes `�` (U+FFFD).
A `�` in the output means: something was here that is not shown, or the text was not valid UTF-8.
Ordinary text stays as it is: other scripts, emoji, right-to-left text.

[SECURITY.md](../SECURITY.md) lists what is replaced and what stays.

## A field that must never print raw

Give it the type `Untrusted`:

```go
type Module struct {
	Name termtext.Untrusted // prints clean with every verb of fmt
}
```

A type cannot close every way around it.
The raw text still gets out through:

- a conversion: `string(u)`;
- a struct that is printed as a whole and has an unexported field that is or holds this type;
- an error that wraps the raw text;
- the verb `%p`, which is wrong for a string.

For `IsClean`, `Join` and a call that opens the file, `string(u)` is right.
For printing it is not, with one exception: `%+q` of `string(u)` shows the exact value in quotes.

`encoding/json` also writes the value without cleaning it, and that is meant: see [Output for programs and agents](for-agents.md).

## An error, or a log record

An error often quotes the name that caused it, so clean its text:

```go
fmt.Fprintln(os.Stderr, termtext.Line(err.Error()))
```

In `log/slog`, a `TextHandler` prints an `Untrusted` clean.
A `JSONHandler` writes it without cleaning, like `encoding/json`.

## A whole stream

For the messages on standard error, where any of them can echo a path or a name:

```go
stderr := termtext.NewWriter(os.Stderr)
fmt.Fprintf(stderr, "cannot open %s\n", path)
```

- **Give it plain text.**
  The color codes are escape sequences, and they are replaced too.
- **Do not share it between goroutines without a lock.**
  `log` and the `log/slog` handlers lock around their writes; `fmt.Fprintf` does not.
- **End the output with a line end.**
  The writer holds an unfinished character or a final carriage return until the next write, and there is no flush.

## The log of another program

When the colors should stay:

```go
fmt.Print(termtext.Styled(log))
```

`Styled` does three things that `Text` does not:

- It keeps color and style sequences.
- It removes other complete `ESC [` and `ESC ]` sequences, such as a cursor move or a window title, without a mark.
  Any other escape leaves a `�`.
- It makes each state of a progress line a row.

`Styled` keeps the colors whatever the output is, also with `--color=never` or into a pipe.
Ask the [style](color.md) of your program:

```go
text := termtext.Styled(log)
if !out.Color() {
	text = termtext.Plain(text)
}
```

A kept color can still hide text.
Use `Styled` for output that is untidy, and `Text` for text from a hostile source.

To indent a log, split it into lines and pass each line to `Styled`: a color that is open at a line end runs into the next row.

Next: [Commands to paste](commands.md) · [All guides](../README.md#documentation)
