package kitty

import (
	"bytes"
	"regexp"
)

// A 1x1 query has no visible placement. The subsequent primary device
// attributes response marks the end of the terminal's replies.
const query = "\x1b_Gi=31,s=1,v=1,a=q,t=d,f=24;AAAA\x1b\\\x1b[c"

var (
	ack              = []byte("\x1b_Gi=31;OK\x1b\\")
	deviceAttributes = regexp.MustCompile("\\x1b\\[\\??[0-9;]*c")
)

func parseReply(data []byte) (supported, done bool) {
	if end := deviceAttributes.FindIndex(data); end != nil {
		data = data[:end[0]]
		done = true
	}
	return bytes.Contains(data, ack), done
}
