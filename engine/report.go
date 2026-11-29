package engine

import (
	"fmt"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/platform"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func (r *Runner) report(t Target, req Request, code int, dur time.Duration, start time.Time) {
	stderr := req.stderr()
	if code != 0 {
		if code != 130 {
			fmt.Fprintln(stderr, ui.Red.Render(fmt.Sprintf("✖ %s failed (exit %d) after %s", t.Name, code, ui.FormatDuration(dur))))
		}
	} else if !req.Silent && !req.Quiet && dur >= 3*time.Second {
		fmt.Fprintln(stderr, ui.Green.Render(fmt.Sprintf("✔ %s done in %s", t.Name, ui.FormatDuration(dur))))
	}
	if code == 0 && len(req.Hosts) == 0 && !req.Quiet {
		if typical, ok := storage.TypicalDuration(t.StatKey(), start); ok && dur > 2*typical && dur > 5*time.Second {
			fmt.Fprintln(stderr, ui.Yellow.Render(fmt.Sprintf("⚠ %s took %s, usually %s (%.1f× slower)", t.Name, ui.FormatDuration(dur), ui.FormatDuration(typical), float64(dur)/float64(typical))))
		}
	}
	if req.depth == 0 && !req.NoPrompt && r.interactive() {
		after := r.WS.Settings().NotifyAfterSeconds()
		if after > 0 && dur >= time.Duration(after)*time.Second {
			status := "finished"
			if code != 0 {
				status = fmt.Sprintf("failed (exit %d)", code)
			}
			platform.Notify("boost", fmt.Sprintf("%s %s after %s", t.Name, status, ui.FormatDuration(dur)))
		}
	}
}
