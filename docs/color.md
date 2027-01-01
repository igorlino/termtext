# Color

When the output has color, how to choose the looks, and how to test it.

## When it is on

`StyleFor(w)` turns color on when all of these are true:

- `w` is a terminal;
- `NO_COLOR` is not set to a value;
- `TERM` is not `dumb`.

It asks about the writer that the text goes to.
A program whose output is a pipe can still color its messages on standard error.

On Windows it also turns on the escape sequences of the console.
CI builds that code, and nobody has tried it on a real console yet.

For an option like `--color=always|auto|never`:

```go
switch choice {
case "always":
	out = termtext.NewStyle(true)
case "never":
	out = termtext.NewStyle(false)
case "auto":
	out = termtext.StyleFor(os.Stdout)
default:
	// not a value of this option: report it
}
```

## The looks of a command

| Part | Example | Default |
| --- | --- | --- |
| `Command` | `git switch` | the color of the terminal's text |
| `Flag` | `-c`, `--name` | cyan |
| `Placeholder` | `<branch>` | yellow and underlined |
| `Operator` | `&&`, `\|\|`, `\|`, `;` | the color of the terminal's text |
| `Assignment` | `NAME=value` before a command | the color of the terminal's text |

The command is as readable as the text around it on every theme, and a placeholder does not depend on color alone.

To choose other looks, give the style a palette.
Name the fields, because a later version can add one:

```go
out = out.WithPalette(termtext.Palette{
	Command:     termtext.Green,
	Flag:        termtext.Cyan,
	Placeholder: termtext.Yellow | termtext.Underline,
	Operator:    termtext.Bold,
	Assignment:  termtext.Yellow,
})
```

A part that the palette does not set has the color of the terminal's text.

The looks come from a fixed set: the eight basic colors, bold, dim and underline.
The theme of the terminal sets what each color looks like, and that is the choice of its user.
There are no themes, no 256 colors, and no setting for the person at the terminal other than `NO_COLOR`.

## Test the output

A buffer is no terminal, so `StyleFor(&buf)` has color off.
Pass the style into the code that prints, and give a test `NewStyle(false)` or `NewStyle(true)`.
Compare styled text through `Plain`, so that a test does not depend on the color codes:

```go
if got := termtext.Plain(out.Command(line)); got != "git switch <branch>" {
	t.Errorf("got %q", got)
}
```

## Pad and measure

Pad the plain text before you style it, because the color codes count as characters.
`Plain` removes the codes from a text that has them.

It does not measure.
`len` counts bytes and `%-20s` counts characters, and a terminal shows some characters two columns wide.
For columns that line up with any text, give `Plain(s)` to a width library.

Next: [Output for programs and agents](for-agents.md) · [All guides](../README.md#documentation)
