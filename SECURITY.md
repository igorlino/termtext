# Security

## What this package promises

`Text`, `Line`, `Untrusted` and `NewWriter` replace every character that a terminal could act on, or that changes how the text around it is shown, with U+FFFD:

- the C0 controls but newline and tab, and DEL;
- the C1 controls, which include the one-character form of the CSI;
- the line and paragraph separators;
- the bidirectional embeddings, overrides and isolates;
- the deprecated format controls and the tag characters;
- bytes that are not UTF-8.

`Styled` keeps colour and style sequences on purpose.
Such a sequence can hide text, so it is for output that is untidy, not hostile.

`Quote` and `Join` promise that a POSIX shell reads the result as the arguments that were given.
They do not clean the text: print the result through `Line` or `Highlight`.

## What it does not promise

- A terminal can have a fault of its own that plain text reaches.
- Characters that look like other characters stay as they are: this package does not judge a name.
- `Quote` is not for `cmd.exe` or PowerShell.

## Reporting

Report a fault through "Report a vulnerability" on the Security page of the repository on GitHub.
Do not open a public issue for it.
A character that passes `Line` and that a terminal acts on is a vulnerability; say which terminal.
