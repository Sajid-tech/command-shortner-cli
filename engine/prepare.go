package engine

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/checks"
	"github.com/Sajid-tech/command-shortner-cli/placeholder"
	"github.com/Sajid-tech/command-shortner-cli/safety"
	"github.com/Sajid-tech/command-shortner-cli/secrets"
	"github.com/Sajid-tech/command-shortner-cli/shell"
)

type prepared struct {
	command   string
	display   string
	cwd       string
	env       map[string]string
	hosts     []string
	logFile   string
	remoteCwd string
}

func (r *Runner) Prepare(ctx context.Context, t Target, req *Request) (*prepared, error) {
	remote := len(req.Hosts) > 0
	template := t.Template(remote)
	if template == "" {
		if t.Kind == KindAlias && t.Alias.Run.HasOSVariants() {
			return nil, fmt.Errorf("%s has no command for this operating system", t.Name)
		}
		return nil, fmt.Errorf("%s has no command", t.Name)
	}
	p := &prepared{env: map[string]string{}}
	switch t.Kind {
	case KindAlias:
		p.cwd = r.WS.ResolveCwd(t.Alias, t.Scope)
		for k, v := range t.Alias.Env {
			p.env[k] = v
		}
	case KindTask:
		p.cwd = t.Task.Dir
	}

	need := confirmFromAlias(t)
	if req.Env != "" {
		profileNeed, err := r.applyProfile(t, req.Env, p.env)
		if err != nil {
			return nil, err
		}
		need = need.merge(profileNeed)
	}

	if err := r.fillValues(ctx, template, req, p.cwd); err != nil {
		return nil, err
	}
	if err := r.render(template, req, p, remote); err != nil {
		return nil, err
	}
	if err := r.checkGuards(t, p); err != nil {
		return nil, err
	}
	if remote {
		hosts, err := r.resolveHosts(req.Hosts)
		if err != nil {
			return nil, err
		}
		p.hosts = hosts
		if t.Kind == KindAlias && t.Alias.Cwd != "" {
			p.remoteCwd = t.Alias.Cwd
		}
	}
	if err := r.confirm(t, req, p, need); err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Runner) applyProfile(t Target, name string, env map[string]string) (confirmNeed, error) {
	prof, ok := r.WS.Profile(name)
	if !ok {
		names := r.WS.ProfileNames()
		if len(names) == 0 {
			return confirmNeed{}, fmt.Errorf("environment %q not found (add it under \"envs:\" in your config)", name)
		}
		return confirmNeed{}, fmt.Errorf("environment %q not found (available: %s)", name, strings.Join(names, ", "))
	}
	for k, v := range prof.Vars {
		env[k] = v
	}
	env["BOOST_ENV"] = name
	if !prof.NeedsConfirm(name) {
		return confirmNeed{}, nil
	}
	return confirmNeed{required: true, message: fmt.Sprintf("Run %s on %s?", t.Name, strings.ToUpper(name)), env: strings.ToUpper(name)}, nil
}

func (r *Runner) render(template string, req *Request, p *prepared, remote bool) error {
	if req.NoPrompt {
		for name := range placeholder.VarNames(template) {
			if err := safety.CheckAgentValue(name, req.Values[name]); err != nil {
				return err
			}
		}
	}
	secretValues := placeholder.MaskSecrets(template)
	if names := placeholder.Secrets(template); len(names) > 0 && !req.DryRun {
		vals, err := secrets.Resolve(names)
		if err != nil {
			return err
		}
		secretValues = vals
	}
	p.command = placeholder.Render(template, req.Values, secretValues)
	p.display = placeholder.Render(template, req.Values, placeholder.MaskSecrets(template))
	if len(req.Extra) > 0 {
		suffix := " " + r.Shell.Join(req.Extra)
		if remote {
			suffix = " " + shell.JoinPosix(req.Extra)
		}
		p.command += suffix
		p.display += suffix
	}
	return nil
}

func (r *Runner) checkGuards(t Target, p *prepared) error {
	if t.Kind != KindAlias || t.Alias.Require.IsZero() {
		return nil
	}
	dir := p.cwd
	if dir == "" {
		dir, _ = os.Getwd()
	}
	if failed := checks.Failed(checks.Guards(t.Alias.Require, dir)); len(failed) > 0 {
		return GuardError{Name: t.Name, Failed: failed}
	}
	return nil
}
