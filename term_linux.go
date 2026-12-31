//go:build linux

package termtext

import "syscall"

const getSettings = syscall.TCGETS
