// Package termtext is for the text that a command line program prints on a
// terminal. It has no dependency outside the standard library.
//
// It has three parts.
//
// Text that the program did not write: Text, Line, Styled, Untrusted and
// NewWriter make it safe to print. A file name, a branch name, the name of a
// package or the answer of a server can hold escape sequences, and a terminal
// acts on them: it can change the window title, move the cursor over earlier
// output, write to the clipboard or reorder what is shown.
//
// A command for a person to run: Quote and Join build a command line that a
// shell reads as the arguments it was built from, and Highlight colours one.
//
// Colour on or off: Enabled says whether a writer should get colour.
//
// Clean a text once, where it enters the program, or print it through
// Untrusted. Highlight cleans its input itself.
package termtext
