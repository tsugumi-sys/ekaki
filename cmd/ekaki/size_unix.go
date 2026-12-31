//go:build darwin || linux || freebsd || openbsd || netbsd || dragonfly

package main

import (
	"io"
	"os"

	"golang.org/x/sys/unix"
)

func terminalSize(w io.Writer) (cols, rows int) {
	if f, ok := w.(*os.File); ok {
		if s, err := unix.IoctlGetWinsize(int(f.Fd()), unix.TIOCGWINSZ); err == nil {
			return int(s.Col), int(s.Row)
		}
	}
	return 0, 0
}
