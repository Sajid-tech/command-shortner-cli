package engine

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"

	"github.com/Sajid-tech/command-shortner-cli/shell"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func (r *Runner) execLocal(ctx context.Context, p *prepared, req Request, logWriter io.Writer) int {
	cmd := r.Shell.Command(ctx, p.command)
	cmd.Dir = p.cwd
	cmd.Env = shell.MergeEnv(os.Environ(), p.env)
	cmd.Stdin = req.stdin()
	cmd.Stdout = req.stdout()
	cmd.Stderr = req.stderr()
	if logWriter != nil {
		cmd.Stdout = io.MultiWriter(cmd.Stdout, logWriter)
		cmd.Stderr = io.MultiWriter(cmd.Stderr, logWriter)
	}
	stop := ignoreInterrupts()
	defer stop()
	err := cmd.Run()
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			fmt.Fprintln(req.stderr(), ui.Red.Render("✖ "+err.Error()))
		}
	}
	return shell.ExitCode(err)
}

func ignoreInterrupts() func() {
	ch := make(chan os.Signal, 4)
	signal.Notify(ch, os.Interrupt)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-ch:
			case <-done:
				return
			}
		}
	}()
	return func() {
		signal.Stop(ch)
		close(done)
	}
}
