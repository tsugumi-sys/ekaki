//go:build darwin || linux || freebsd || openbsd || netbsd || dragonfly

package kitty

import (
	"io"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// Supported probes only a shared, interactive input/output terminal. Never
// put query bytes in redirected output or read from a pipe.
func Supported(in *os.File, out io.Writer) bool {
	f, ok := out.(*os.File)
	if !ok || os.Getenv("TERM") == "dumb" {
		return false
	}
	input, err := in.Stat()
	if err != nil || input.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	output, err := f.Stat()
	if err != nil || !os.SameFile(input, output) {
		return false
	}
	fd := int(in.Fd())
	state, err := unix.IoctlGetTermios(fd, getState)
	if err != nil {
		return false
	}
	// Keep signal processing on so Ctrl-C still reaches the application.
	temp := *state
	temp.Lflag &^= unix.ECHO | unix.ECHONL | unix.ICANON
	temp.Cc[unix.VMIN], temp.Cc[unix.VTIME] = 1, 0
	if unix.IoctlSetTermios(fd, setState, &temp) != nil {
		return false
	}
	defer unix.IoctlSetTermios(fd, setState, state)
	poll := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	if n, err := unix.Poll(poll, 0); err != nil || n != 0 {
		return false // Input already queued by the user.
	}
	if _, err := io.WriteString(out, query); err != nil {
		return false
	}
	deadline := time.Now().Add(200 * time.Millisecond)
	var buf [1024]byte
	var supported, done bool
	for size := 0; size < len(buf); {
		timeout := time.Until(deadline).Milliseconds()
		if timeout <= 0 {
			break
		}
		n, err := unix.Poll(poll, int(timeout))
		if err == unix.EINTR {
			continue
		}
		if err != nil || n == 0 || poll[0].Revents&unix.POLLIN == 0 {
			break
		}
		n, err = unix.Read(fd, buf[size:])
		if err != nil || n == 0 {
			break
		}
		size += n
		supported, done = parseReply(buf[:size])
		if done {
			break
		}
	}
	return supported
}
