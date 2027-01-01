# Commands to paste

How to show a command line that a person can copy and run.

## Build it from its arguments

A name with a space or a quote then cannot change the command:

```go
line := termtext.Join("git", "config", "--global", "user.name", name)
// git config --global user.name 'Ada Lovelace'
```

`Quote` and `Join` are for a POSIX shell: `sh`, `bash`, `zsh`, `dash`.
They are not for `fish`, `cmd.exe` or PowerShell.
For those, name the program and its arguments in words, and do not offer a line to paste.

`Join` quotes, and does not judge.
A foreign value that starts with `-` is an option for the command, so put `--` before it when the command knows it:

```go
line := termtext.Join("git", "add", "--", name)
```

## Print it

```go
// Once, where the program starts.
out := termtext.StyleFor(os.Stdout)
fmt.Println("  " + out.Command(line))
```

`Command` cleans the line, and on a terminal it colors the flags and the placeholders.
Put the command on a row of its own, so that a person can select the whole row.

## A value that cannot be shown

A cleaned command is a valid command for another value: `rm 'a\nb'` is shown as `rm 'a b'`.
Ask before you print a command with a foreign value in it:

```go
if !termtext.IsClean(name) {
	// print no command, and say why
}
```

Tell the person three things: what is wrong, the exact name, and a way forward that needs no typing of that name.

```text
no command: the name has hidden or control characters
exact name: "invoice\u202efdp.exe"
Rename the file in a file manager, then run this again.
```

The reason matters most for a line end or a tab: the cleaned name has a space there and no `�`, so it looks like an ordinary name.
Print the exact name with `%+q`.

## A part that the person fills in

Write the placeholder yourself, at the end when the command allows it:

```go
line := termtext.Join("git", "switch") + " <branch>"
```

Inside `Join` it would be quoted.
A shell reads `<` and `>` as redirections, so a placeholder that is pasted unchanged can read or write a file.
Say beside the command that it is to be replaced, such as "with your own message:".

Next: [Color](color.md) · [All guides](../README.md#documentation)
