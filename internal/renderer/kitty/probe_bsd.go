//go:build darwin || freebsd || openbsd || netbsd || dragonfly

package kitty

import "golang.org/x/sys/unix"

const (
	getState = unix.TIOCGETA
	setState = unix.TIOCSETA
)
