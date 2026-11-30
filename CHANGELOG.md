# Changelog

All notable changes to boost (command-shortner). The newest version is at the top.

When you want a release, add a new section here with the same version you put in the `VERSION` file. The release workflow uses this section as the GitHub release notes.

## [3.1.0]

This release makes boost work the same on Windows, macOS and Linux. Update with `npm install -g command-shortner`.

### Fixed
- Windows: aliases with `&&` and `||` (like `git stash && git pull`) failed in Windows PowerShell 5.1 with "The token '&&' is not a valid statement separator". They now work in PowerShell 5.1, PowerShell 7, cmd and Git Bash, and stop at the first failing step with its exit code
- Windows: aliases that only call programs (git, npm, node, ...) now run through cmd instead of starting PowerShell, so they start much faster
- Windows: the welcome banner showed garbled characters after `npm install`
- The banner now shows on every `npm install -g command-shortner`: "Already installed" on a reinstall, and the newer version to update to if there is one
- Windows: typing aliases directly (`deploy` instead of `boost deploy`) is now set up for both Windows PowerShell and PowerShell 7, and for Git Bash. If PowerShell blocks profile scripts, boost tells you the one command that fixes it
- macOS: typing aliases directly now also works in the built-in bash 3.2
- macOS: new zsh terminals no longer print "command not found: compdef" when zsh's completion system isn't loaded; tab completion now works there too
- zsh: aliases with `?` or `*` (like `curl localhost/users?id=1`) no longer fail with "no matches found"; they behave like bash
- macOS: `sudo npm install -g` no longer leaves root-owned files in your home folder that later stopped `boost add` from saving
- bash: when boost creates `~/.bash_profile` (macOS, Git Bash), it keeps loading your existing `~/.profile` or `~/.bash_login`
- bash 3 and 4: command history for `boost suggest` now records real timestamps

### Tests
- The end-to-end tests now also run on Windows, including real Windows PowerShell 5.1, PowerShell 7 and cmd
- `npm install` is tested on Linux and Windows before every release
- Shell tests run against bash and zsh, including old-bash (3.2) behaviour
- Every Go package now has tests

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
- Type aliases directly (`deploy` instead of `boost deploy`) and tab completion for bash, zsh, fish and PowerShell, set up automatically on install and update (`boost shell --uninstall` to remove)
- Warning when an alias name is already a command on your computer
- History, `again`, saved logs, slowdown warnings, desktop notifications for long commands
- `doctor` and `setup` to get new team members ready
- Sync aliases between computers with a private GitHub Gist
- Optional AI help with Google Gemini: `ask`, `explain`, `fix`
- `boost mcp` lets AI coding agents run only the commands you approve
- `edit`, `rename`, `show`, `copy`, `undo`, `clean`, starter packs
- A short welcome with the version after installing or updating

### Fixed
- Commands with more than one word now run correctly
- The update check runs once a day and never slows down your command

### Removed
- Automatic translation of Linux commands on Windows (use per-OS commands instead)
- `fix-windows` is no longer needed
