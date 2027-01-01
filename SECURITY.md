# Security

## What this package promises

`Text`, `Line`, `Untrusted` and `NewWriter` replace with U+FFFD every character that a terminal could act on, and every character that reorders or hides the text around it:

- the C0 controls but newline and tab, and DEL;
- the C1 controls, which include the one-character form of the CSI;
- the line and paragraph separators;
- the bidirectional embeddings, overrides and isolates;
- the deprecated format controls, the interlinear annotation characters and the tag characters;
- every variation selector that follows another one;
- bytes that are not UTF-8.

`Line` also turns a newline and a tab into a space.

`Styled` keeps color and style sequences on purpose, and removes other complete `ESC [` and `ESC ]` sequences.
A kept sequence can hide text, so `Styled` is for output that is untidy, not hostile.

`Quote` and `Join` promise that `sh`, `bash`, `zsh` and `dash` read the result as the arguments that were given.
The first word is an exception: a shell reads `name=value` as an assignment there, and a word such as `if` as its own.
They do not clean the text: print the result through `Line` or a `Style`.

`Style.Command` and `Highlight` clean the line first, so the only escape sequences in the result are the styles that they add.

## What stays in the text

These characters are part of ordinary text in some language or in an emoji, so they stay.
Some of them have no width, and some can be used to make one name look like another.

- zero width space, joiner and non-joiner, word joiner, and the byte order mark;
- the left-to-right, right-to-left and Arabic letter marks;
- the soft hyphen and the invisible mathematical operators;
- one variation selector after a character;
- combining marks, in any number;
- filler characters such as the Hangul fillers.

## What it does not promise

- A terminal can have a fault of its own that plain text reaches.
- Characters that look like other characters stay as they are: this package does not judge a name.
- A cleaned command is a valid command for another value; `IsClean` says when that is so.
- `Untrusted` has four ways around it, which its documentation names: a conversion, a struct with an unexported field that is or holds the type, a wrapped error, and the verb `%p`.
- `encoding/json` writes an `Untrusted` value without cleaning it.
  JSON is for a program; do not print it on a terminal for a person without cleaning.
- `Quote` is not for `fish`, `cmd.exe` or PowerShell.
- Text that is a readable instruction for an AI agent is still readable after cleaning.
- The Windows console code of `ColorEnabled` is built and vetted in CI, and it has not been tried on a real console.

## Reporting

Report a fault through "Report a vulnerability" on the Security page of the repository on GitHub.
Do not open a public issue for it.
A character that passes `Line` and that a terminal acts on is a vulnerability; say which terminal.
An argument that a named shell reads differently from what `Quote` was given is one too.
