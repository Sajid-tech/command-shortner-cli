package engine

import (
	"bytes"
	"io"
	"sync"

	"github.com/Sajid-tech/command-shortner-cli/ui"
)

var prefixColors = []func(string) string{
	func(s string) string { return ui.Cyan.Render(s) },
	func(s string) string { return ui.Magenta.Render(s) },
	func(s string) string { return ui.Yellow.Render(s) },
	func(s string) string { return ui.Green.Render(s) },
}

type PrefixWriter struct {
	w      io.Writer
	prefix string
	mu     *sync.Mutex
	buf    []byte
}

func NewPrefixWriter(w io.Writer, name string, color int, mu *sync.Mutex) *PrefixWriter {
	label := "[" + name + "] "
	if color >= 0 {
		label = prefixColors[color%len(prefixColors)](label)
	}
	return &PrefixWriter{w: w, prefix: label, mu: mu}
}

func (p *PrefixWriter) Write(b []byte) (int, error) {
	p.buf = append(p.buf, b...)
	for {
		i := bytes.IndexByte(p.buf, '\n')
		if i < 0 {
			break
		}
		p.emit(p.buf[:i+1])
		p.buf = p.buf[i+1:]
	}
	return len(b), nil
}

func (p *PrefixWriter) emit(line []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	io.WriteString(p.w, p.prefix)
	p.w.Write(append(bytes.TrimRight(line, "\r\n"), '\n'))
}

func (p *PrefixWriter) Flush() {
	if len(p.buf) > 0 {
		p.emit(append(p.buf, '\n'))
		p.buf = nil
	}
}
