package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMainPrintsVersion(t *testing.T) {
	if os.Getenv("BOOST_MAIN_CHILD") == "1" {
		os.Args = []string{"boost", "--version"}
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestMainPrintsVersion")
	cmd.Env = append(os.Environ(), "BOOST_MAIN_CHILD=1", "BOOST_HOME="+t.TempDir(), "BOOST_NO_UPDATE_CHECK=1", "BOOST_NO_BANNER=1", "BOOST_NO_SHELL_SETUP=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.HasPrefix(string(out), "boost ") {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestMainExitCode(t *testing.T) {
	if os.Getenv("BOOST_MAIN_CHILD") == "2" {
		os.Args = []string{"boost", "__has", "definitely-not-an-alias"}
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestMainExitCode")
	cmd.Env = append(os.Environ(), "BOOST_MAIN_CHILD=2", "BOOST_HOME="+t.TempDir(), "BOOST_NO_UPDATE_CHECK=1", "BOOST_NO_BANNER=1", "BOOST_NO_SHELL_SETUP=1")
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
		t.Fatalf("exit code must reach the shell: %v", err)
	}
}
