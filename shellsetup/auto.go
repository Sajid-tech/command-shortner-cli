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
	Status Status
	Target Target
	Err    error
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
	target, err := Detect(home, os.Getenv("SHELL"), runtime.GOOS)
	if err != nil {
		return Result{Status: StatusUnsupported, Err: err}
	}
	added, err := Install(target)
	if err != nil {
		return Result{Status: StatusFailed, Target: target, Err: err}
	}
	st.ShellSetup = stateDone
	st.ShellFile = target.File
	_ = st.Save()
	if added {
		return Result{Status: StatusAdded, Target: target}
	}
	return Result{Status: StatusAlreadySet, Target: target}
}

func TurnOff(st *storage.State) (string, bool, error) {
	file := st.ShellFile
	if file == "" {
		if home, err := os.UserHomeDir(); err == nil {
			if t, err := Detect(home, os.Getenv("SHELL"), runtime.GOOS); err == nil {
				file = t.File
			}
		}
	}
	removed := false
	if file != "" {
		var err error
		removed, err = Uninstall(file)
		if err != nil {
			return file, false, err
		}
	}
	st.ShellSetup = stateOff
	st.ShellFile = ""
	return file, removed, st.Save()
}

func TurnOn(st *storage.State) Result {
	if st.ShellSetup == stateOff {
		st.ShellSetup = ""
	}
	return Auto(st)
}
