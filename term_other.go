//go:build !linux && !darwin && !windows

package termtext

import "os"

func isTerminal(f *os.File) bool { return charDevice(f) }
