//go:build linux || darwin

package termtext

import (
	"os"
	"syscall"
	"unsafe"
)

// isTerminal asks the terminal driver for the settings of f. Only a terminal
// has them: the null device and other character devices do not.
func isTerminal(f *os.File) bool {
	var settings syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), getSettings, uintptr(unsafe.Pointer(&settings)))
	return errno == 0
}
