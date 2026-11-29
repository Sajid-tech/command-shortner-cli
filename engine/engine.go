package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/checks"
	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/shell"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/tasks"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

const (
	KindAlias Kind = "alias"
	KindTask  Kind = "task"
	KindShell Kind = "shell"
)

type Kind string

type Target struct {
	Kind  Kind
	Name  string
	Alias *domain.Alias
	Scope config.Scope
	Task  tasks.Task
	Shell string
}

func (t Target) StatKey() string {
	if t.Kind == KindTask {
		return t.Task.Qualified()
	}
	return t.Name
}

type Request struct {
	Flags
	Values    map[string]string
	Extra     []string
	NoPrompt  bool
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
	Quiet     bool
	depth     int
	prefilled bool
}

type Result struct {
	ExitCode int
	Duration time.Duration
	Command  string
}

type Runner struct {
	WS          *config.Workspace
	State       *storage.State
	Shell       shell.Shell
	Out         io.Writer
	Err         io.Writer
	Interactive func() bool
	tasks       []tasks.Task
	loaded      bool
	mu          sync.Mutex
}

var ErrCancelled = errors.New("cancelled")

type NotFoundError struct{ Name string }

func (e NotFoundError) Error() string { return fmt.Sprintf("no alias or task named %q", e.Name) }

type GuardError struct {
	Name    string
	Failed  []checks.Result
	Message string
}

func (e GuardError) Error() string {
	var parts []string
	for _, f := range e.Failed {
		parts = append(parts, f.Name+": "+f.Detail)
	}
	return fmt.Sprintf("blocked %s: %s", e.Name, strings.Join(parts, "; "))
}

func New(ws *config.Workspace, st *storage.State) *Runner {
	return &Runner{WS: ws, State: st, Shell: shell.Detect(ws.Settings().Shell), Interactive: ui.IsInteractive}
}

func (r *Runner) interactive() bool {
	if r.Interactive == nil {
		return false
	}
	return r.Interactive()
}

func (r *Runner) applyWriters(req *Request) {
	if req.Stdout == nil && r.Out != nil && r.Out != io.Writer(os.Stdout) {
		req.Stdout = r.Out
		if req.Stdin == nil {
			req.Stdin = os.Stdin
		}
	}
	if req.Stderr == nil && r.Err != nil && r.Err != io.Writer(os.Stderr) {
		req.Stderr = r.Err
	}
}

func (t Target) Template(remote bool) string {
	switch t.Kind {
	case KindAlias:
		if remote {
			return t.Alias.Run.Remote()
		}
		return t.Alias.Run.Current()
	case KindTask:
		return t.Task.Command
	default:
		return t.Shell
	}
}

func (r *Runner) Run(ctx context.Context, t Target, req Request) (Result, error) {
	if req.depth > 8 {
		return Result{ExitCode: 1}, fmt.Errorf("workflow %q calls itself too many times (loop?)", t.Name)
	}
	if req.Values == nil {
		req.Values = map[string]string{}
	}
	if os.Getenv("BOOST_YES") != "" {
		req.Yes = true
	}
	r.applyWriters(&req)
	if t.Kind == KindAlias && t.Alias.IsWorkflow() {
		return r.runWorkflow(ctx, t, req)
	}
	return r.runSingle(ctx, t, req)
}

func (r *Runner) runSingle(ctx context.Context, t Target, req Request) (Result, error) {
	p, err := r.Prepare(ctx, t, &req)
	if err != nil {
		return Result{ExitCode: 1}, err
	}
	stderr := req.stderr()
	if req.DryRun {
		fmt.Fprintln(req.stdout(), ui.Cyan.Render("Would run: ")+p.display)
		if p.cwd != "" {
			fmt.Fprintln(req.stdout(), ui.Dim.Render("  in   "+p.cwd))
		}
		for _, k := range shell.SortedEnvKeys(p.env) {
			fmt.Fprintln(req.stdout(), ui.Dim.Render("  env  "+k+"="+p.env[k]))
		}
		if len(p.hosts) > 0 {
			fmt.Fprintln(req.stdout(), ui.Dim.Render("  on   "+strings.Join(p.hosts, ", ")))
		}
		return Result{Command: p.display}, nil
	}
	if !req.Silent && !req.Quiet {
		label := "Running"
		if len(p.hosts) > 0 {
			label = "Running on " + strings.Join(p.hosts, ", ")
		}
		fmt.Fprintln(stderr, ui.Yellow.Render("▶ "+label+":")+" "+p.display)
	}

	logEnabled := req.Log || (t.Kind == KindAlias && t.Alias.Log)
	var logWriter io.WriteCloser
	if logEnabled {
		f, path, err := openLog(t.StatKey())
		if err == nil {
			logWriter = f
			p.logFile = path
			fmt.Fprintf(f, "$ %s\n", p.display)
		}
	}

	start := time.Now()
	var code int
	if len(p.hosts) > 0 {
		code = r.execRemote(ctx, p, req, logWriter)
	} else {
		code = r.execLocal(ctx, p, req, logWriter)
	}
	dur := time.Since(start)
	if logWriter != nil {
		fmt.Fprintf(logWriter, "\n[exit %d after %s]\n", code, ui.FormatDuration(dur))
		logWriter.Close()
	}

	r.record(t, req, p, code, dur, start)
	r.report(t, req, code, dur, start)
	return Result{ExitCode: code, Duration: dur, Command: p.display}, nil
}

func (req Request) stdin() io.Reader {
	if req.Stdin != nil {
		return req.Stdin
	}
	if req.Stdout != nil {
		return nil
	}
	return os.Stdin
}

func (req Request) stdout() io.Writer {
	if req.Stdout != nil {
		return req.Stdout
	}
	return os.Stdout
}

func (req Request) stderr() io.Writer {
	if req.Stderr != nil {
		return req.Stderr
	}
	if req.Stdout != nil {
		return req.Stdout
	}
	return os.Stderr
}

func Capture() (*bytes.Buffer, Request) {
	buf := &bytes.Buffer{}
	return buf, Request{Stdout: buf, Stderr: buf, Stdin: strings.NewReader("")}
}
