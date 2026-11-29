package app

import (
	"context"
	"os"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

type App struct {
	Version string
	Ctx     context.Context
	ws      *config.Workspace
	st      *storage.State
	run     *engine.Runner
}

var current = &App{Ctx: context.Background(), Version: "dev"}

var exit = os.Exit

func Get() *App { return current }

func Reset(version string) *App {
	current = &App{Ctx: context.Background(), Version: version}
	return current
}

func (a *App) Loaded() bool { return a.ws != nil }

func (a *App) WS() *config.Workspace {
	if a.ws == nil {
		ws, err := config.Load()
		if err != nil {
			ui.Error("Could not read your boost config: %v", err)
			exit(1)
			return &config.Workspace{Global: &config.File{}}
		}
		a.ws = ws
		if ws.Migrated != nil {
			a.welcomeMigrated(ws.Migrated)
		}
	}
	return a.ws
}

func (a *App) welcomeMigrated(m *config.Migration) {
	st := a.State()
	for name, runs := range m.Stats {
		if s := st.Stat(name); s.Runs == 0 {
			s.Runs = runs
		}
	}
	for name := range a.ws.Global.Aliases {
		st.MarkCreated(name)
	}
	_ = st.Save()
	ui.Success("Welcome to boost v3! Imported %d alias(es) from your previous version.", m.Aliases)
}

func (a *App) State() *storage.State {
	if a.st == nil {
		a.st = storage.LoadState()
	}
	return a.st
}

func (a *App) Runner() *engine.Runner {
	if a.run == nil {
		a.run = engine.New(a.WS(), a.State())
		a.run.Out = ui.Out
		a.run.Err = ui.ErrOut
	}
	return a.run
}

func (a *App) Reload() {
	a.ws = nil
	a.run = nil
}

func (a *App) Save(scope config.Scope) error { return a.WS().Save(scope) }
