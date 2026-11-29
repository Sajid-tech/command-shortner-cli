package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

type stepOutcome struct {
	name    string
	code    int
	skipped bool
}

func (r *Runner) runWorkflow(ctx context.Context, t Target, req Request) (Result, error) {
	a := t.Alias
	total := 0
	for _, s := range a.Steps {
		total += len(s)
	}
	done := map[string]bool{}
	if req.Resume {
		done = r.State.Progress(t.Name)
		if len(done) > 0 && !req.Quiet {
			ui.Info("Resuming %s, skipping %d finished step(s)", t.Name, len(done))
		}
	}
	if req.DryRun {
		fmt.Fprintln(req.stdout(), ui.Cyan.Render("Would run workflow "+t.Name+":"))
	}
	if err := r.prefillWorkflow(ctx, a.Steps, &req, 0); err != nil {
		return Result{ExitCode: 1}, err
	}

	stderr := req.stderr()
	start := time.Now()
	var outcomes []stepOutcome
	var finished []string
	for d := range done {
		finished = append(finished, d)
	}
	index := 0
	failedCode := 0
	failedStep := ""

	for _, step := range a.Steps {
		var pending []string
		groupStart := index + 1
		for _, name := range step {
			index++
			if done[name] {
				outcomes = append(outcomes, stepOutcome{name: name, skipped: true})
				continue
			}
			pending = append(pending, name)
		}
		if len(pending) == 0 {
			continue
		}
		if req.DryRun {
			for _, name := range pending {
				sub := req
				sub.depth = req.depth + 1
				sub.Extra = nil
				fmt.Fprintln(req.stdout(), ui.Dim.Render("  • "+name))
				if _, err := r.runStep(ctx, name, sub); err != nil {
					return Result{ExitCode: 1}, err
				}
			}
			continue
		}
		var codes []int
		var err error
		if len(pending) == 1 {
			if !req.Silent && !req.Quiet {
				fmt.Fprintln(stderr, ui.Magenta.Render(fmt.Sprintf("━━ [%d/%d] %s", index, total, pending[0])))
			}
			var code int
			code, err = r.runStepWithRetry(ctx, pending[0], req, a.Retry)
			codes = []int{code}
		} else {
			if !req.Silent && !req.Quiet {
				fmt.Fprintln(stderr, ui.Magenta.Render(fmt.Sprintf("━━ [%d-%d/%d] %s (in parallel)", groupStart, index, total, strings.Join(pending, " + "))))
			}
			codes, err = r.runParallel(ctx, pending, req, a.Retry)
		}
		if err != nil {
			if errors.Is(err, ErrCancelled) {
				return Result{ExitCode: 130}, err
			}
			return Result{ExitCode: 1}, err
		}
		for i, name := range pending {
			outcomes = append(outcomes, stepOutcome{name: name, code: codes[i]})
			if codes[i] == 0 {
				finished = append(finished, name)
			} else if failedCode == 0 {
				failedCode, failedStep = codes[i], name
			}
		}
		if failedCode != 0 && !a.ContinueOnError {
			break
		}
	}

	if req.DryRun {
		return Result{}, nil
	}
	dur := time.Since(start)
	if !req.Quiet {
		fmt.Fprintln(stderr, summary(outcomes))
	}
	if failedCode != 0 && !a.ContinueOnError {
		r.State.SaveProgress(t.Name, finished, failedStep)
		_ = r.State.Save()
		if !req.Quiet {
			ui.Tip("Fix the problem, then continue from %q with: boost %s --resume", failedStep, t.Name)
		}
	} else {
		r.State.ClearProgress(t.Name)
		_ = r.State.Save()
	}
	p := &prepared{display: a.Summary()}
	r.record(t, req, p, failedCode, dur, start)
	if failedCode == 0 && !req.Silent && !req.Quiet {
		fmt.Fprintln(stderr, ui.Green.Render(fmt.Sprintf("✔ %s finished in %s", t.Name, ui.FormatDuration(dur))))
	} else if failedCode != 0 && !req.Quiet {
		fmt.Fprintln(stderr, ui.Red.Render(fmt.Sprintf("✖ %s failed at %q after %s", t.Name, failedStep, ui.FormatDuration(dur))))
	}
	return Result{ExitCode: failedCode, Duration: dur, Command: p.display}, nil
}

func summary(outcomes []stepOutcome) string {
	var parts []string
	for _, o := range outcomes {
		switch {
		case o.skipped:
			parts = append(parts, ui.Dim.Render("↷ "+o.name))
		case o.code == 0:
			parts = append(parts, ui.Green.Render("✔ "+o.name))
		default:
			parts = append(parts, ui.Red.Render("✖ "+o.name))
		}
	}
	return strings.Join(parts, "  ")
}

func (r *Runner) runStepWithRetry(ctx context.Context, name string, req Request, retry int) (int, error) {
	var code int
	for attempt := 0; attempt <= retry; attempt++ {
		if attempt > 0 && !req.Quiet {
			fmt.Fprintln(req.stderr(), ui.Yellow.Render(fmt.Sprintf("↻ retrying %s (%d/%d)", name, attempt, retry)))
			time.Sleep(time.Duration(attempt) * time.Second)
		}
		sub := req
		sub.depth = req.depth + 1
		sub.Extra = nil
		sub.Resume = false
		res, err := r.runStep(ctx, name, sub)
		if err != nil {
			var ge GuardError
			if errors.As(err, &ge) {
				ui.Error("%s", err)
				return 1, nil
			}
			return 1, err
		}
		code = res.ExitCode
		if code == 0 || code == 130 {
			return code, nil
		}
	}
	return code, nil
}

func (r *Runner) prefillWorkflow(ctx context.Context, steps []domain.Step, req *Request, depth int) error {
	if depth > 8 {
		return nil
	}
	for _, step := range steps {
		for _, name := range step {
			t, err := r.Resolve(name)
			if err != nil {
				continue
			}
			if t.Kind == KindAlias && t.Alias.IsWorkflow() {
				if err := r.prefillWorkflow(ctx, t.Alias.Steps, req, depth+1); err != nil {
					return err
				}
				continue
			}
			cwd := ""
			if t.Kind == KindAlias {
				cwd = r.WS.ResolveCwd(t.Alias, t.Scope)
			}
			if err := r.fillValues(ctx, t.Template(len(req.Hosts) > 0), req, cwd); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Runner) runStep(ctx context.Context, name string, req Request) (Result, error) {
	t, err := r.Resolve(name)
	if err != nil {
		t = Target{Kind: KindShell, Name: name, Shell: name}
	}
	return r.Run(ctx, t, req)
}
