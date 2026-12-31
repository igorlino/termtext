//go:build darwin

package termtext

import "syscall"

const getSettings = syscall.TIOCGETA
