package shared

import (
	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/tasks"
)

func RunTarget(t engine.Target, flags engine.Flags, values map[string]string, extra []string) error {
	r := app.Get().Runner()
	if values == nil {
		values = map[string]string{}
	}
	res, err := r.Run(app.Get().Ctx, t, engine.Request{Flags: flags, Values: values, Extra: extra})
	if err != nil {
		return DescribeRunError(err)
	}
	return ExitWith(res.ExitCode)
}

func RunByName(name string, args []string, allowShort bool) error {
	r := app.Get().Runner()
	flags, err := engine.ParseFlags(args, allowShort, r.KnownHosts())
	if err != nil {
		return err
	}
	t, err := r.Resolve(name)
	if err != nil {
		return NotFound(name)
	}
	values, extra := engine.SplitValues(flags.Rest, r.VarNames(t))
	extra = append(extra, flags.Forced...)
	return RunTarget(t, flags, values, extra)
}

func TaskByName(name string) (tasks.Task, bool) {
	return tasks.Find(app.Get().Runner().Tasks(), name)
}
