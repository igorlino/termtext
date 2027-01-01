# Changelog

Notable changes to `termtext`.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Unreleased

### Added

- A [website](https://igorlino.github.io/termtext/) that runs the package in the browser.

### Changed

- The README and the guides fit on a phone: no table has a column that is cut off.

## 0.3.1 - 2027-01-01

### Added

- `examples/untracked`, a small program that uses the package.
- A banner for the README, made from the output of that program.
- Pages in `docs/` for the parts of the README that are reference, `CONTRIBUTING.md` and `AGENTS.md`.

### Fixed

- `Quote` left a word with `==` or `:=` without quotes. zsh reads `=name` there as the path of a command, in the value of an argument of `export`.
- `NewWriter` and `Styled` let a second variation selector pass when the two were in different writes, or on two sides of an escape sequence.
- The examples of the package and of `Line` used branch names that git does not allow.
  They use file names.
- The documentation said that JSON gives the exact value of an `Untrusted`.
  Bytes that are not UTF-8 become U+FFFD there.
- The documentation of `Styled`, `NewWriter`, `Plain` and `Untrusted` names more limits.

## 0.3.0 - 2027-01-01

### Added

- `Palette` has two more parts: `Operator` for `&&`, `||`, `|` and `;`, and `Assignment` for `NAME=value` before a command.
  `DefaultPalette` sets neither, so both stay in the color of the text.

### Changed

- A palette that sets `Command` gives no look to an operator or an assignment until it sets `Operator` and `Assignment`.
- A space between two parts with different looks is outside the color codes.
  Before, it had the look of `Command`.
- After an operator a new command starts, so a flag is one again when a `--` stood before the operator.
- **Breaking:** A `Palette` that is built without field names no longer compiles.
  Name the fields.

## 0.2.0 - 2026-12-31

Version 0.1.0 is retracted: use this one.
Three reviews of 0.1.0 found the faults below.

### Changed

- **Breaking:** `Enabled` is now `ColorEnabled`.
- **Breaking:** `Highlight` has new looks.
  The command has the color of the terminal's text, a flag is cyan, and a placeholder is yellow and underlined.
  Each piece ends with the code of its own look and not with a reset.
- `Styled` removes complete control sequences that are no style, such as a cursor move or a window title, without a mark.
  A carriage return alone becomes a line end, so a progress line is readable.
- `NewWriter` puts together a character or a CRLF pair that is split across two writes.

### Added

- `Style` decides once whether a program colors: `StyleFor(w)`, `NewStyle(bool)`, and the methods `Command`, `Paint`, `Bold`, `Dim` and `Color`.
- `Palette`, `DefaultPalette` and `Style.WithPalette` choose the looks of a command line from a fixed set: eight colors, `Bold`, `Dim` and `Underline`.
- `IsClean` says whether `Line` would change a text, so that a program prints no command for a value that cannot be shown.
- `Plain` removes color and style sequences, to measure, pad and compare styled text.
- `IsName` and `IsWord` check a plain name and a word that needs no quotes.
- An example for every function, and a table "What to call" in the README and the package documentation.

### Fixed

- `Quote` left a word that starts with `=` without quotes, and zsh reads `=name` as the path of a command.
- `Quote` left a `~` inside a word without quotes, and bash expands it after `=` and `:`.
- `Untrusted` printed the raw text with a verb that is wrong for a string, such as `%d`.
- `ColorEnabled` was true for the null device.
  It now asks the terminal driver on Linux and macOS, and the console on Windows.
- `Styled` replaced a sequence that sets the colors of text and background with 24 bits each, because it was longer than 32 bytes.
- `Styled` put its closing reset after the last line end, and added one when the text had closed its styles itself.
- `Highlight` gave a placeholder inside a word no look (`--out=<dir>`), and took a word after `--` for a flag.
- A row of variation selectors, which can carry hidden text, and the interlinear annotation characters passed `Line` and `Text`.
  One variation selector after a character still stays.
- The tests ran `Quote` through `sh` only, and no test reached a terminal.
  They now run through every POSIX shell of the machine and open a pseudo-terminal.

## 0.1.0 - 2026-12-31

### Added

- `Text` and `Line` make text that the program did not write safe to print on a terminal, and `NewWriter` does it for a whole stream.
- `Untrusted` is a type for such text that prints clean with every verb of `fmt`.
- `Styled` is for the output of another program: it keeps colour and style sequences and replaces the rest.
- `Quote` and `Join` build a command line that a POSIX shell reads as the arguments it was built from.
- `Highlight` colours one command line: the command, its flags and its `<placeholders>`.
- `Enabled` says whether a writer should get colour.
