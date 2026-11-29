package ai

import (
	"os"

	"github.com/Sajid-tech/command-shortner-cli/app"
	"github.com/Sajid-tech/command-shortner-cli/mcp"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/spf13/cobra"
)

func NewMCPCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Let AI coding agents run your approved commands (MCP server over stdio)",
		Long: `Starts an MCP server so AI coding tools (Gemini CLI, Claude Code, Cursor and others) can see
and run the commands you approved, and nothing else.

Approve commands with "agent: true" on an alias, or list them in .boost.yaml:

  mcp:
    allow: [test, lint, build]

Connect it to Gemini CLI:    gemini mcp add boost boost mcp
Connect it to Claude Code:   claude mcp add boost -- boost mcp`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ui.Out = os.Stderr
			s := &mcp.Server{Runner: app.Get().Runner(), Version: app.Get().Version}
			return s.Serve(app.Get().Ctx, os.Stdin, os.Stdout)
		},
	}
}
