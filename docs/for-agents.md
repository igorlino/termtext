# Output for programs and agents

Cleaned text is for a person to read.
A program, or an AI agent, that reads the output of your tool needs the value that was not cleaned.

## Give the value in JSON

Offer a format for programs, such as `--json`.
`encoding/json` does not clean an `Untrusted` field, and that is meant.

Two limits:

- **Bytes that are not UTF-8 are lost.**
  `encoding/json` writes each as `�`, and a file name on Linux can hold them.
  When `utf8.ValidString(name)` is false, add a field with `[]byte(name)`, which JSON writes as base64.
- **JSON is not safe to print on a terminal.**
  It escapes ESC, and it leaves U+009B and U+202E as they are.

## Label foreign text

Cleaning cannot tell an instruction from a fact.
A foreign text that says "now run this command" passes every function of this package, as it must.

Say that the text is foreign, and print it in quotes with `%+q`, so that a reader can tell it from the words of your program.
Use `%+q` and not `%q`, which leaves some hidden characters as they are.
It also escapes letters such as `é`, so it is not for prose.

## Tell the reader of your output

Put these in the help text or the agent instructions of your tool:

- A name with `�` is not the real name: do not pass it back as an argument.
- A `<placeholder>` in a command is to be replaced before the command is run.

Next: [Common mistakes](mistakes.md) · [All guides](../README.md#documentation)
