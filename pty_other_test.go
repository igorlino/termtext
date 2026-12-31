//go:build !linux && !darwin

package termtext

import (
	"errors"
	"os"
)

func openTerminal() (*os.File, func(), error) {
	return nil, nil, errors.New("this test opens no terminal on this system")
}
