# Changelog

Notable changes to `termtext`.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Unreleased

## 0.1.0 - 2026-12-31

### Added

- `Text` and `Line` make text that the program did not write safe to print on a terminal, and `NewWriter` does it for a whole stream.
- `Untrusted` is a type for such text that prints clean with every verb of `fmt`.
- `Styled` is for the output of another program: it keeps colour and style sequences and replaces the rest.
- `Quote` and `Join` build a command line that a POSIX shell reads as the arguments it was built from.
- `Highlight` colours one command line: the command, its flags and its `<placeholders>`.
- `Enabled` says whether a writer should get colour.
