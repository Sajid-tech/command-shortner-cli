package ui

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

var (
	Out    io.Writer = os.Stdout
	ErrOut io.Writer = os.Stderr
)

func IsInteractive() bool {
	if os.Getenv("BOOST_NONINTERACTIVE") != "" || os.Getenv("CI") != "" {
		return false
	}
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func IsStdoutTTY() bool { return term.IsTerminal(int(os.Stdout.Fd())) }

func Width() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return 100
	}
	return w
}

func Success(format string, a ...any) {
	fmt.Fprintln(Out, Green.Render("✔ "+fmt.Sprintf(format, a...)))
}
func Error(format string, a ...any) {
	fmt.Fprintln(ErrOut, Red.Render("✖ "+fmt.Sprintf(format, a...)))
}
func Warn(format string, a ...any) {
	fmt.Fprintln(ErrOut, Yellow.Render("⚠ "+fmt.Sprintf(format, a...)))
}
func Info(format string, a ...any) { fmt.Fprintln(Out, Cyan.Render(fmt.Sprintf(format, a...))) }
func Tip(format string, a ...any) {
	fmt.Fprintln(ErrOut, Magenta.Render("💡 "+fmt.Sprintf(format, a...)))
}
func Hint(text string)               { fmt.Fprintln(Out, Dim.Render("  "+text)) }
func Println(a ...any)               { fmt.Fprintln(Out, a...) }
func Printf(format string, a ...any) { fmt.Fprintf(Out, format, a...) }

func Capture() (out, errOut *CaptureBuffer, restore func()) {
	out, errOut = &CaptureBuffer{}, &CaptureBuffer{}
	prevOut, prevErr := Out, ErrOut
	Out, ErrOut = out, errOut
	return out, errOut, func() { Out, ErrOut = prevOut, prevErr }
}
