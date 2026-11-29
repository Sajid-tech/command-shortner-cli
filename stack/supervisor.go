package stack

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"sync"
	"syscall"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/shell"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

type running struct {
	name string
	pid  int
	done chan int
}

func (s *Stack) Up(ctx context.Context, only []string, detach bool) error {
	order, err := s.Order(only)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.stateDir(), storage.PrivateDir); err != nil {
		return err
	}
	reg := s.Load()
	for _, name := range order {
		if p, ok := reg.Services[name]; ok && p.Running() {
			return fmt.Errorf("%s is already running (pid %d); stop it with: boost stop %s", name, p.PID, name)
		}
	}

	var mu sync.Mutex
	var procs []*running
	started := map[string]bool{}
	for i, name := range order {
		svc := s.Services[name]
		for _, dep := range svc.WaitFor {
			if err := s.waitReady(ctx, dep, procs); err != nil {
				s.stopAll(procs, reg)
				return err
			}
		}
		cmdline := svc.Run.Current()
		if cmdline == "" {
			s.stopAll(procs, reg)
			return fmt.Errorf("%s has no command for this operating system", name)
		}
		logFile, err := storage.CreatePrivate(s.LogPath(name))
		if err != nil {
			s.stopAll(procs, reg)
			return err
		}
		cmd := s.Shell.Command(context.Background(), cmdline)
		cmd.Dir = s.serviceDir(svc)
		cmd.Env = shell.MergeEnv(os.Environ(), svc.Env)
		if detach {
			shell.Detach(cmd)
			cmd.Stdout, cmd.Stderr = logFile, logFile
		} else {
			shell.NewProcessGroup(cmd)
			w := io.MultiWriter(engine.NewPrefixWriter(ui.Out, name, i, &mu), logFile)
			cmd.Stdout, cmd.Stderr = w, w
		}
		if err := cmd.Start(); err != nil {
			logFile.Close()
			s.stopAll(procs, reg)
			return fmt.Errorf("could not start %s: %w", name, err)
		}
		mu.Lock()
		fmt.Fprintln(ui.ErrOut, ui.Green.Render(fmt.Sprintf("▶ started %s (pid %d)", name, cmd.Process.Pid)))
		mu.Unlock()
		reg.Services[name] = &ProcInfo{PID: cmd.Process.Pid, Started: time.Now(), Log: s.LogPath(name), Port: svc.Port}
		s.save(reg)
		p := &running{name: name, pid: cmd.Process.Pid, done: make(chan int, 1)}
		procs = append(procs, p)
		started[name] = true
		go func(c *running, lf *os.File) {
			err := cmd.Wait()
			lf.Close()
			c.done <- shell.ExitCode(err)
			close(c.done)
		}(p, logFile)
	}

	if detach {
		ui.Success("Stack started in the background. See it with: boost ps · logs: boost logs <service> · stop: boost stop")
		return nil
	}

	ui.Info("All services started. Press Ctrl+C to stop everything.")
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)

	exited := make(chan string, len(procs))
	for _, p := range procs {
		go func(p *running) {
			code := <-p.done
			mu.Lock()
			if code == 0 {
				fmt.Fprintln(ui.ErrOut, ui.Dim.Render(fmt.Sprintf("■ %s exited", p.name)))
			} else if code != 130 && code != 143 && code != -1 {
				fmt.Fprintln(ui.ErrOut, ui.Red.Render(fmt.Sprintf("✖ %s exited with code %d", p.name, code)))
			}
			mu.Unlock()
			exited <- p.name
		}(p)
	}
	remaining := len(procs)
	for remaining > 0 {
		select {
		case <-sig:
			fmt.Fprintln(ui.ErrOut, ui.Yellow.Render("\n■ stopping all services..."))
			s.stopAll(procs, reg)
			return nil
		case name := <-exited:
			remaining--
			mu.Lock()
			delete(reg.Services, name)
			s.save(reg)
			mu.Unlock()
		}
	}
	return nil
}

func (s *Stack) stopAll(procs []*running, reg *Registry) {
	var wg sync.WaitGroup
	for _, p := range procs {
		wg.Add(1)
		go func(p *running) {
			defer wg.Done()
			_ = shell.KillTree(p.pid, 5*time.Second)
		}(p)
		delete(reg.Services, p.name)
	}
	wg.Wait()
	s.save(reg)
}

func (s *Stack) Stop(names []string) ([]string, error) {
	reg := s.Load()
	if len(names) == 0 {
		for n := range reg.Services {
			names = append(names, n)
		}
		sort.Strings(names)
	}
	var stopped []string
	for _, n := range names {
		p, ok := reg.Services[n]
		if !ok {
			if _, known := s.Services[n]; !known {
				return stopped, fmt.Errorf("unknown service %q", n)
			}
			continue
		}
		if p.Running() {
			if err := shell.KillTree(p.PID, 5*time.Second); err != nil {
				return stopped, err
			}
			stopped = append(stopped, n)
		}
		delete(reg.Services, n)
	}
	s.save(reg)
	return stopped, nil
}
