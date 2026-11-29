package ui

import (
	"fmt"
	"os"
	"time"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func Spinner(label string) func() {
	if !IsStdoutTTY() {
		return func() {}
	}
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		for i := 0; ; i++ {
			select {
			case <-done:
				fmt.Fprint(os.Stderr, "\r\033[K")
				close(finished)
				return
			case <-time.After(90 * time.Millisecond):
				fmt.Fprintf(os.Stderr, "\r%s %s", Cyan.Render(spinnerFrames[i%len(spinnerFrames)]), Dim.Render(label))
			}
		}
	}()
	return func() {
		close(done)
		<-finished
	}
}
