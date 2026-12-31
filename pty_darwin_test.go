//go:build darwin

package termtext

import (
	"bytes"
	"os"
	"syscall"
	"unsafe"
)

// openTerminal opens a new pseudo-terminal and returns the side that a
// program writes to, as a shell gives it to a program.
func openTerminal() (terminal *os.File, closeAll func(), err error) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}
	var name [128]byte
	for _, call := range []struct {
		request uintptr
		arg     uintptr
	}{{syscall.TIOCPTYGRANT, 0}, {syscall.TIOCPTYUNLK, 0}, {syscall.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0]))}} {
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), call.request, call.arg); errno != 0 {
			master.Close()
			return nil, nil, errno
		}
	}
	path := string(name[:bytes.IndexByte(name[:], 0)])
	terminal, err = os.OpenFile(path, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		master.Close()
		return nil, nil, err
	}
	return terminal, func() { terminal.Close(); master.Close() }, nil
}
