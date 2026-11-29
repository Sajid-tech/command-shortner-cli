# Getting started

## 1. Install

```bash
npm install -g command-shortner
```

Check it works:

```bash
boost --version
```

## 2. Save your first alias

```bash
boost add gs "git status"
boost gs
```

That's the whole idea: save a long command once, run it with a short name.

## 3. Turn on tab completion and smart suggestions

Add one line to your shell config, then open a new terminal:

| Shell | Add this line | To file |
| --- | --- | --- |
| bash | `eval "$(boost shell bash)"` | `~/.bashrc` |
| zsh | `eval "$(boost shell zsh)"` | `~/.zshrc` |
| fish | `boost shell fish \| source` | `~/.config/fish/config.fish` |
| PowerShell | `boost shell powershell \| Out-String \| Invoke-Expression` | `$PROFILE` |

## 4. Bring in what you already have

```bash
boost import --from-shell   # aliases from ~/.bashrc, ~/.zshrc, fish config
boost suggest               # long commands you type often
boost pack git              # a starter pack of git shortcuts
```

## 5. Try it in a project

Go to any project folder and run:

```bash
boost tasks
```

boost lists the tasks it found (npm scripts, Makefile targets, and more). Run one with `boost <task>`.

To share shortcuts with your team, create a project file:

```bash
boost init
boost add dev "npm run dev" --project
```

Commit `.boost.yaml` to git.

## Next

- [Configuration reference](configuration.md): every option in `.boost.yaml`
- [Workflows](workflows.md): run many steps in order or in parallel
- [Dev stack](stack.md): `boost up`
- [Safety](safety.md): guards, confirmations, environments, secrets
- [AI and MCP](ai-and-mcp.md): optional AI help and AI coding agents
