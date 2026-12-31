//go:build !darwin && !linux && !freebsd && !openbsd && !netbsd && !dragonfly

package main

import "io"

func terminalSize(io.Writer) (cols, rows int) { return 0, 0 }
