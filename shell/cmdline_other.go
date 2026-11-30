//go:build !windows

package shell

import "os/exec"

func setRawCommandLine(cmd *exec.Cmd, line string) {}
