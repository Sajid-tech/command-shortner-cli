package engine

import (
	"fmt"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/safety"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

type confirmNeed struct {
	required bool
	message  string
	env      string
}

func confirmFromAlias(t Target) confirmNeed {
	if t.Kind != KindAlias || t.Alias.Confirm == "" {
		return confirmNeed{}
	}
	return confirmNeed{required: true, message: t.Alias.Confirm.Message(fmt.Sprintf("Run %s?", t.Name))}
}

func (c confirmNeed) merge(other confirmNeed) confirmNeed {
	if !other.required {
		return c
	}
	if !c.required {
		return other
	}
	c.message += fmt.Sprintf(" (environment: %s)", other.env)
	return c
}

func Question(need confirmNeed, dangerReason string) string {
	msg := need.message
	if dangerReason == "" {
		return msg
	}
	warn := fmt.Sprintf("This command %s.", dangerReason)
	if msg == "" {
		return warn + " Run it?"
	}
	return warn + " " + msg
}

var askConfirm = ui.Confirm

func (r *Runner) confirm(t Target, req *Request, p *prepared, need confirmNeed) error {
	reason, dangerous := "", false
	if r.WS.Settings().SafetyEnabled() {
		reason, dangerous = safety.Dangerous(p.command)
	}
	if req.DryRun || req.Yes || (!need.required && !dangerous) {
		return nil
	}
	msg := Question(need, reason)
	if req.NoPrompt {
		return fmt.Errorf("%s needs confirmation and cannot run here: %s", t.Name, msg)
	}
	if !r.interactive() {
		if need.required {
			return fmt.Errorf("%s needs confirmation; pass --yes to run it without asking", t.Name)
		}
		ui.Warn("%s (running anyway because there is no terminal to ask; use --yes to hide this)", strings.TrimSuffix(msg, " Run it?"))
		return nil
	}
	ui.Println(ui.Dim.Render("  " + p.display))
	ok, err := askConfirm(msg, false)
	if err != nil || !ok {
		return ErrCancelled
	}
	return nil
}
