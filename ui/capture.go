package ui

import (
	"bytes"
	"regexp"
	"sync"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

type CaptureBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (c *CaptureBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.Write(p)
}

func (c *CaptureBuffer) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return StripANSI(c.buf.String())
}

func StripANSI(s string) string { return ansi.ReplaceAllString(s, "") }
