# Common mistakes

| Mistake | What happens | Do this |
| --- | --- | --- |
| `Line(style.Command(x))` | The color codes are replaced: `�[36m` | `style.Command(x)` |
| `fmt.Println(Join(...))` | `Join` quotes and does not clean | `style.Command(Join(...))` |
| `Join("git", "switch", "<branch>")` | The placeholder is quoted: `'<branch>'` | `Join("git", "switch") + " <branch>"` |
| `Join("rm", Line(name))` | A command for another file | `IsClean(name)`, then `Join("rm", "--", name)` |
| `Join("rm", name)` | A name such as `-rf` is an option | `Join("rm", "--", name)` |
| Colored text into `NewWriter` | The color codes are replaced | Give `NewWriter` plain text |
| `StyleFor(NewWriter(os.Stderr))` | No color: the wrapper is no terminal | `StyleFor(os.Stderr)` |
| `fmt.Sprintf("%-20s", styled)` | The codes are counted, so the padding is short | Pad the plain text, then style |
| Print `string(u)` of an `Untrusted` | The raw text | Print `u` itself |
| `%+q` of an `Untrusted` | The cleaned name in quotes, not the exact one | `%+q` of `string(u)` |
| `Styled(log)` with `--color=never` | The log still has color | `Plain(Styled(log))` when `style.Color()` is false |
| `len(Plain(s))` for a column | Bytes are counted, so `é` counts as two | A width library |

The guides give the reasons: [Foreign text](foreign-text.md), [Commands to paste](commands.md), [Color](color.md).
