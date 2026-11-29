# boost features

A simple list of everything boost (version 3) can do. For examples and details, see the [README](README.md).

## Install and update

- Install or update with `npm install -g command-shortner`
- Gives you the `boost` command (`command-shortner` works too)
- Shows a short welcome after installing or updating
- Sets up your shell automatically, so you can type aliases directly
- Aliases from version 2 are copied over automatically
- Checks for a new version once a day

## Save and run commands

- `boost add` saves a command under a short name
- Run it with `boost <name>`, or just `<name>` in a new terminal
- Warns you if a name is already a command on your computer, and lets you pick another
- Extra words are added to the end of the command (`boost gl -5`)
- `boost` alone opens a search: type, pick, run
- `list`, `show`, `edit`, `rename`, `remove`, `undo`, `copy`, `find`
- Descriptions and tags for your aliases
- `--dry-run` shows what would run without running it

## Smarter commands

- Placeholders: boost asks for values (`{{message}}`)
- Default values (`{{port=3000}}`)
- Pick from a list, like branches or containers (`{{branch: git branch}}`)
- Different commands per operating system (Linux, macOS, Windows)
- Run in a set folder, with set environment variables

## Projects and teams

- `.boost.yaml` project file, shared with your team through git (`boost init`)
- Finds and runs project tasks: npm, pnpm, yarn, bun, make, just, Taskfile, deno, composer, Python, cargo, Go, Docker Compose (`boost tasks`)
- `boost doctor` checks that tools and files are ready
- `boost setup` gets a new team member ready

## Workflows and dev stack

- Run many steps in order, or some at the same time
- Retry failed steps, and continue from where it stopped (`--resume`)
- `boost up` starts your whole dev stack in one terminal
- `boost ps`, `boost logs`, `boost stop` for that stack

## Safety

- Asks before risky commands like `rm -rf` or `git push --force`
- Your own confirmation questions
- Guards: only run on a branch, with no uncommitted changes, with tools installed
- Environment profiles (`--env staging`), and `prod` always asks first
- Secrets stay in your OS keychain and never show on screen

## History and stats

- `boost history` and `boost again`
- Save a command's output (`--log`) and see it with `boost logs`
- `boost stats` shows your most used aliases and how much typing you saved
- Warns when a command gets much slower than usual
- Desktop notification when a long command finishes
- `boost clean` finds aliases you no longer use

## Shell and suggestions

- Press Tab to finish alias names (bash, zsh, fish, PowerShell)
- Suggests saving long commands you type often (`boost suggest`)
- `boost save-last` saves the command you just ran
- `boost import --from-shell` brings in your existing shell aliases

## Sharing

- Export and import aliases as a file
- Starter packs: git, docker, npm, k8s (`boost pack`)
- Sync aliases between computers with a private GitHub Gist (`boost sync`)

## Servers

- Run an alias on a server over SSH (`@server`), or on many at once (`@all`)

## AI (optional)

- `boost ask` turns a plain-English request into a command (Google Gemini)
- `boost explain` explains a command or alias
- `boost fix` explains why the last command failed
- `boost mcp` lets AI coding tools run only the commands you approve

## Menus

- `boost interactive` opens a simple menu for everything
