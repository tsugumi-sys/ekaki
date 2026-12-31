//go:build !darwin && !linux && !freebsd && !openbsd && !netbsd && !dragonfly

package kitty

import (
	"io"
	"os"
)

func Supported(*os.File, io.Writer) bool { return false }
