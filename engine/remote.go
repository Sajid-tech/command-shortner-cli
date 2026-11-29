package engine

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/shell"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func (r *Runner) execRemote(ctx context.Context, p *prepared, req Request, logWriter io.Writer) int {
	remoteCmd := p.command
	var prefix []string
	if p.remoteCwd != "" {
		prefix = append(prefix, "cd "+p.remoteCwd)
	}
	for _, k := range shell.SortedEnvKeys(p.env) {
		prefix = append(prefix, "export "+k+"="+shell.QuotePosix(p.env[k]))
	}
	if len(prefix) > 0 {
		remoteCmd = strings.Join(prefix, " && ") + " && " + remoteCmd
	}
	stop := ignoreInterrupts()
	defer stop()
	if len(p.hosts) == 1 {
		args := []string{}
		if r.interactive() && req.Stdout == nil {
			args = append(args, "-t")
		}
		args = append(args, p.hosts[0], remoteCmd)
		cmd := exec.CommandContext(ctx, "ssh", args...)
		cmd.Stdin = req.stdin()
		cmd.Stdout, cmd.Stderr = req.stdout(), req.stderr()
		if logWriter != nil {
			cmd.Stdout = io.MultiWriter(cmd.Stdout, logWriter)
			cmd.Stderr = io.MultiWriter(cmd.Stderr, logWriter)
		}
		return shell.ExitCode(cmd.Run())
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := make([]int, len(p.hosts))
	for i, h := range p.hosts {
		wg.Add(1)
		go func(i int, host string) {
			defer wg.Done()
			out := NewPrefixWriter(req.stdout(), host, i, &mu)
			var w io.Writer = out
			if logWriter != nil {
				w = io.MultiWriter(out, NewPrefixWriter(logWriter, host, -1, &mu))
			}
			cmd := exec.CommandContext(ctx, "ssh", "-o", "BatchMode=yes", host, remoteCmd)
			cmd.Stdout, cmd.Stderr = w, w
			codes[i] = shell.ExitCode(cmd.Run())
			out.Flush()
		}(i, h)
	}
	wg.Wait()
	for i, c := range codes {
		if c != 0 {
			fmt.Fprintln(req.stderr(), ui.Red.Render(fmt.Sprintf("✖ %s exited with code %d", p.hosts[i], c)))
		}
	}
	for _, c := range codes {
		if c != 0 {
			return c
		}
	}
	return 0
}

func (r *Runner) resolveHosts(names []string) ([]string, error) {
	hosts := r.WS.Hosts()
	var out []string
	seen := map[string]bool{}
	add := func(h string) {
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	for _, n := range names {
		if n == "all" {
			if len(hosts) == 0 {
				return nil, fmt.Errorf("no hosts configured (add them under \"hosts:\" in your config)")
			}
			for _, k := range config.SortedKeys(hosts) {
				for _, h := range hosts[k] {
					add(h)
				}
			}
			continue
		}
		if list, ok := hosts[n]; ok {
			for _, h := range list {
				add(h)
			}
			continue
		}
		add(n)
	}
	return out, nil
}
