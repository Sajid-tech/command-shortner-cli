package shellsetup

import (
	"os"
	"runtime"

	"github.com/Sajid-tech/command-shortner-cli/storage"
)

type Status string

const (
	StatusAdded       Status = "added"
	StatusAlreadySet  Status = "already"
	StatusOff         Status = "off"
	StatusSkipped     Status = "skipped"
	StatusUnsupported Status = "unsupported"
	StatusFailed      Status = "failed"
)

const (
	stateDone = "done"
	stateOff  = "off"
)

type Result struct {
	Status  Status
	Target  Target
	Targets []Target
	Err     error
}

func (r Result) Blocked() bool {
	for _, t := range r.Targets {
		if t.Blocked {
			return true
		}
	}
	return false
}

func (r Result) Ready() bool { return r.Status == StatusAdded || r.Status == StatusAlreadySet }

var Geteuid = os.Geteuid

func Skip() bool {
	if os.Getenv("BOOST_NO_SHELL_SETUP") != "" || os.Getenv("CI") != "" {
		return true
	}
	return Geteuid() == 0 && os.Getenv("SUDO_USER") != ""
}

func Auto(st *storage.State) Result {
	if st.ShellSetup == stateOff {
		return Result{Status: StatusOff}
	}
	if Skip() {
		return Result{Status: StatusSkipped}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Result{Status: StatusFailed, Err: err}
	}
	targets, err := DetectAll(home, os.Getenv("SHELL"), runtime.GOOS)
	if err != nil {
		return Result{Status: StatusUnsupported, Err: err}
	}
	res := Result{Status: StatusAlreadySet, Target: targets[0]}
	var firstErr error
	for _, target := range targets {
		added, err := Install(target)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		res.Targets = append(res.Targets, target)
		if added {
			res.Status = StatusAdded
		}
	}
	if len(res.Targets) == 0 {
		return Result{Status: StatusFailed, Target: targets[0], Err: firstErr}
	}
	res.Target = res.Targets[0]
	st.ShellSetup = stateDone
	st.ShellFile = res.Target.File
	_ = st.Save()
	return res
}

func TurnOff(st *storage.State) (string, bool, error) {
	files := []string{}
	if st.ShellFile != "" {
		files = append(files, st.ShellFile)
	}
	if home, err := os.UserHomeDir(); err == nil {
		if targets, err := DetectAll(home, os.Getenv("SHELL"), runtime.GOOS); err == nil {
			for _, t := range targets {
				files = append(files, t.File)
			}
		}
	}
	shown, removedAny := "", false
	seen := map[string]bool{}
	for _, file := range files {
		if seen[file] {
			continue
		}
		seen[file] = true
		if shown == "" {
			shown = file
		}
		removed, err := Uninstall(file)
		if err != nil {
			return file, removedAny, err
		}
		if removed && !removedAny {
			shown, removedAny = file, true
		}
	}
	st.ShellSetup = stateOff
	st.ShellFile = ""
	return shown, removedAny, st.Save()
}

func TurnOn(st *storage.State) Result {
	if st.ShellSetup == stateOff {
		st.ShellSetup = ""
	}
	return Auto(st)
}
