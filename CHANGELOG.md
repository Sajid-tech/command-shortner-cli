# Changelog

All notable changes to boost (command-shortner). The newest version is at the top.

When you want a release, add a new section here with the same version you put in the `VERSION` file. The release workflow uses this section as the GitHub release notes.

## [3.0.0]

boost is rewritten in Go. It starts instantly, works on Linux, macOS and Windows, and no longer needs Node.js to run. You still install it with `npm install -g command-shortner`, and your saved aliases are copied over automatically.

### New
- Placeholders: `{{name}}`, defaults `{{port=3000}}`, and pick-from-a-list `{{branch: git branch}}`
- Extra arguments are added to the end of the command (`boost gl -5`)
- Search picker: just type `boost`
- Project aliases in `.boost.yaml`, shared with your team through git
- Runs any project's tasks: npm, pnpm, yarn, bun, make, just, Taskfile, deno, composer, Python, cargo, Go, Docker Compose
- Workflows with parallel steps, retries and `--resume`
- `boost up` / `ps` / `stop` / `logs` to run your whole dev stack in one terminal
- Guards (`require:`), confirmation questions, environment profiles (`--env`) and secrets in your OS keychain
- Different commands per operating system
- Run aliases on servers over SSH (`@host`, `@all`)
- Smart suggestions from your shell history, `save-last`, `import --from-shell`
- Tab completion for bash, zsh, fish and PowerShell (`boost shell`)
- History, `again`, saved logs, slowdown warnings, desktop notifications for long commands
- `doctor` and `setup` to get new team members ready
- Sync aliases between computers with a private GitHub Gist
- Optional AI help with Google Gemini: `ask`, `explain`, `fix`
- `boost mcp` lets AI coding agents run only the commands you approve
- `edit`, `rename`, `show`, `copy`, `undo`, `clean`, starter packs

### Fixed
- Commands with more than one word now run correctly
- The update check runs once a day and never slows down your command

### Removed
- Automatic translation of Linux commands on Windows (use per-OS commands instead)
- `fix-windows` is no longer needed
