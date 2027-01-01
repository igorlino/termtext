# Common mistakes

## `Line(style.Command(x))`

The color codes are replaced: `�[36m`.

**Do this:** `style.Command(x)`.

## `fmt.Println(Join(...))`

`Join` quotes and does not clean.

**Do this:** `style.Command(Join(...))`.

## `Join("git", "switch", "<branch>")`

The placeholder is quoted: `'<branch>'`.

**Do this:** `Join("git", "switch") + " <branch>"`.

## `Join("rm", Line(name))`

A command for another file.

**Do this:** `IsClean(name)`, then `Join("rm", "--", name)`.

## `Join("rm", name)`

A name such as `-rf` is an option.

**Do this:** `Join("rm", "--", name)`.

## Colored text into `NewWriter`

The color codes are replaced.

**Do this:** Give `NewWriter` plain text.

## `StyleFor(NewWriter(os.Stderr))`

No color: the wrapper is no terminal.

**Do this:** `StyleFor(os.Stderr)`.

## `fmt.Sprintf("%-20s", styled)`

The codes are counted, so the padding is short.

**Do this:** Pad the plain text, then style.

## Print `string(u)` of an `Untrusted`

The raw text.

**Do this:** Print `u` itself.

## `%+q` of an `Untrusted`

The cleaned name in quotes, not the exact one.

**Do this:** `%+q` of `string(u)`.

## `Styled(log)` with `--color=never`

The log still has color.

**Do this:** `Plain(Styled(log))` when `style.Color()` is false.

## `len(Plain(s))` for a column

Bytes are counted, so `é` counts as two.

**Do this:** A width library.

The guides give the reasons: [Foreign text](foreign-text.md), [Commands to paste](commands.md), [Color](color.md).
