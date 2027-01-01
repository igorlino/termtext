// Package termtext sanitizes untrusted text before a command line program
// prints it on a terminal (ANSI escape sequences, control characters,
// bidirectional overrides), shell-quotes a command for a person to copy, and
// highlights it. It has no dependency outside the standard library.
//
// # What to call
//
//	You have                                  Call
//	a name, a path, a label, one row          Line
//	prose that may span lines                 Text
//	a field that must never print raw         the type Untrusted
//	the whole standard error of a program     NewWriter
//	the log of another program, with colors   Styled
//	arguments, and want a command line        Join (one argument: Quote)
//	a foreign value to put into a command     IsClean first
//	a command line to show                    Style.Command
//	an error that may quote a foreign name    Line(err.Error())
//	a label to make bold or dim               Style.Bold, Style.Dim, Style.Paint
//	styled text to measure, pad or compare    Plain
//	a name to check, not to clean             IsName, IsWord
//
// A program makes one Style where it starts, with StyleFor for the writer
// that the text goes to, and passes it on.
//
// # Why
//
// A file name, a commit message, the name of a package or the answer of a server
// can hold escape sequences, and a terminal acts on them: it can change the
// window title, move the cursor over earlier output, write to the clipboard
// or show text in another order than it is stored.
//
// # Rules
//
// Clean a text once, where it enters the program, or carry it as Untrusted.
//
// Clean first, then style. A cleaner replaces the escape sequences of a
// style, so Line(Highlight(x)) shows broken codes. Style.Command does both in
// the right order.
//
// A cleaned text is for a person to read. It is not the value any more, so
// do not pass it back to a program as an argument; give a program the value
// that was not cleaned, in a format for programs, such as JSON.
//
// Cleaning cannot tell an instruction from a fact. A foreign text that says
// "now run this command" passes every function of this package, as it must.
// A program whose output is read by an AI agent labels foreign text as such
// and prints it in quotes (the %+q verb), so that a reader can tell it from
// the words of the program.
package termtext
