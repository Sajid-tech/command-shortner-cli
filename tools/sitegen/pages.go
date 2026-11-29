package main

type PageSpec struct {
	Slug        string
	Source      string
	NavTitle    string
	Title       string
	Description string
}

func (p PageSpec) File() string {
	if p.Slug == "" {
		return "index.html"
	}
	return p.Slug + ".html"
}

const (
	SiteURL     = "https://sajiddev.is-a.dev/command-shortner-cli/"
	RepoURL     = "https://github.com/Sajid-tech/command-shortner-cli"
	LinkedInURL = "https://www.linkedin.com/in/sajid-h-8300a11ab/"
)

var Pages = []PageSpec{
	{
		Slug:        "",
		Source:      "website/home.md",
		NavTitle:    "Overview",
		Title:       "boost: Command Shortener & Alias Manager CLI for Bash, Zsh, Fish, PowerShell",
		Description: "boost (command-shortner) is a free command shortener and alias manager for your terminal. Save long shell commands as short aliases, run any project's tasks, start your dev stack, and run workflows on Linux, macOS and Windows.",
	},
	{
		Slug:        "getting-started",
		Source:      "docs/getting-started.md",
		NavTitle:    "Getting started",
		Title:       "Getting started with boost",
		Description: "Install boost, save your first alias, and type aliases directly in your terminal.",
	},
	{
		Slug:        "configuration",
		Source:      "docs/configuration.md",
		NavTitle:    "Configuration",
		Title:       "boost configuration reference",
		Description: "Every option for aliases, placeholders, environments, stack, setup, hosts and settings in boost.",
	},
	{
		Slug:        "workflows",
		Source:      "docs/workflows.md",
		NavTitle:    "Workflows",
		Title:       "boost workflows: run many steps in order",
		Description: "Run steps in order or at the same time, retry failures, and resume from where a workflow stopped.",
	},
	{
		Slug:        "stack",
		Source:      "docs/stack.md",
		NavTitle:    "Dev stack",
		Title:       "boost up: start your whole dev stack",
		Description: "Start your database, API and frontend in one terminal with boost up, and manage them with ps, logs and stop.",
	},
	{
		Slug:        "safety",
		Source:      "docs/safety.md",
		NavTitle:    "Safety",
		Title:       "boost safety: guards, confirmations and secrets",
		Description: "Ask before risky commands, block commands with guards, use environment profiles, and keep secrets in your keychain.",
	},
	{
		Slug:        "ai-and-mcp",
		Source:      "docs/ai-and-mcp.md",
		NavTitle:    "AI and MCP",
		Title:       "boost AI help and MCP for AI coding agents",
		Description: "Optional Gemini help with boost ask, explain and fix, and an MCP server so AI coding agents run only approved commands.",
	},
}

func pageBySource() map[string]PageSpec {
	out := map[string]PageSpec{}
	for _, p := range Pages {
		out[p.Source] = p
	}
	return out
}
