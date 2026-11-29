package ai

import (
	"os"

	aiclient "github.com/Sajid-tech/command-shortner-cli/ai"
	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

func aiClient() (*aiclient.Client, error) {
	a := app.Get()
	return aiclient.New(a.Ctx, aiclient.Options{
		Model:   a.WS().Settings().AIModel,
		Shell:   string(a.Runner().Shell.Kind),
		BaseURL: os.Getenv("BOOST_GEMINI_BASE_URL"),
	})
}

func spinner(label string) func() { return ui.Spinner(label) }
