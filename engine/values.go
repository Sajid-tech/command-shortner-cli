package engine

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/placeholder"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

const typeOwn = "\x00type-own"

func (r *Runner) fillValues(ctx context.Context, template string, req *Request, cwd string) error {
	var missing []string
	for _, v := range placeholder.Vars(template) {
		if _, ok := req.Values[v.Name]; ok {
			continue
		}
		if req.NoPrompt || req.prefilled || !r.interactive() {
			if v.HasDefault {
				req.Values[v.Name] = v.Default
				continue
			}
			missing = append(missing, v.Name)
			continue
		}
		value, err := r.askValue(ctx, v, req, cwd)
		if err != nil {
			return err
		}
		req.Values[v.Name] = value
	}
	if len(missing) > 0 {
		var hints []string
		for _, m := range missing {
			hints = append(hints, m+"=...")
		}
		return fmt.Errorf("missing value for %s (pass %s)", strings.Join(missing, ", "), strings.Join(hints, " "))
	}
	return nil
}

func (r *Runner) askValue(ctx context.Context, v placeholder.Var, req *Request, cwd string) (string, error) {
	if v.Suggest != "" {
		suggestCmd := placeholder.Render(v.Suggest, req.Values, nil)
		options := r.suggestions(ctx, suggestCmd, cwd)
		if len(options) > 0 {
			opts := make([]ui.Option, 0, len(options)+1)
			for _, o := range options {
				opts = append(opts, ui.Option{Label: o, Value: o})
			}
			opts = append(opts, ui.Option{Label: ui.Dim.Render("✎ type something else"), Value: typeOwn})
			choice, err := ui.Select(v.Name, opts, true)
			if err != nil {
				return "", ErrCancelled
			}
			if choice != typeOwn {
				return choice, nil
			}
		}
	}
	value, err := ui.Input(v.Name, v.Default, v.Default)
	if err != nil {
		return "", ErrCancelled
	}
	if value == "" && v.HasDefault {
		value = v.Default
	}
	return value, nil
}

func (r *Runner) suggestions(ctx context.Context, command, cwd string) []string {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := r.Shell.Command(ctx, command)
	cmd.Dir = cwd
	cmd.Env = os.Environ()
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		return nil
	}
	var lines []string
	seen := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "* "))
		if line == "" || seen[line] {
			continue
		}
		seen[line] = true
		lines = append(lines, line)
		if len(lines) >= 500 {
			break
		}
	}
	return lines
}

func (r *Runner) FillValues(ctx context.Context, template string, values map[string]string, cwd string) (map[string]string, error) {
	if values == nil {
		values = map[string]string{}
	}
	req := &Request{Values: values}
	if err := r.fillValues(ctx, template, req, cwd); err != nil {
		return nil, err
	}
	return req.Values, nil
}
