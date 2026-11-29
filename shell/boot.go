package shell

import (
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var bootSecondsPattern = regexp.MustCompile(`sec\s*=\s*(\d+)`)

func BootTime() (time.Time, bool) {
	switch runtime.GOOS {
	case "linux":
		data, err := os.ReadFile("/proc/stat")
		if err != nil {
			return time.Time{}, false
		}
		return ParseLinuxBootTime(string(data))
	case "darwin", "freebsd":
		out, err := exec.Command("sysctl", "-n", "kern.boottime").Output()
		if err != nil {
			return time.Time{}, false
		}
		return ParseBSDBootTime(string(out))
	}
	return time.Time{}, false
}

func ParseLinuxBootTime(stat string) (time.Time, bool) {
	for _, line := range strings.Split(stat, "\n") {
		if rest, ok := strings.CutPrefix(line, "btime "); ok {
			sec, err := strconv.ParseInt(strings.TrimSpace(rest), 10, 64)
			if err == nil && sec > 0 {
				return time.Unix(sec, 0), true
			}
		}
	}
	return time.Time{}, false
}

func ParseBSDBootTime(text string) (time.Time, bool) {
	m := bootSecondsPattern.FindStringSubmatch(text)
	if m == nil {
		return time.Time{}, false
	}
	sec, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil || sec <= 0 {
		return time.Time{}, false
	}
	return time.Unix(sec, 0), true
}

func StartedBeforeBoot(started time.Time) bool {
	boot, ok := BootTime()
	return ok && !started.IsZero() && started.Before(boot)
}
