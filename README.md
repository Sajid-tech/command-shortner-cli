# ⚡ boost: command shortener and alias manager for your terminal

**boost (`command-shortner` on npm) saves long terminal commands as short aliases, and a lot more.**

- Type `boost deploy` (or just `deploy`) instead of a 100-character command.
- Run any project's tasks with one tool: npm scripts, Makefile, just, cargo, go, docker compose.
- Start your whole dev stack in one terminal.
- Avoid running the wrong command on production.

Works with bash, zsh, fish, PowerShell and CMD on Linux, macOS and Windows.

[![npm version](https://img.shields.io/npm/v/command-shortner.svg)](https://www.npmjs.com/package/command-shortner)
[![npm downloads](https://img.shields.io/npm/dm/command-shortner.svg)](https://www.npmjs.com/package/command-shortner)
[![CI](https://github.com/Sajid-tech/command-shortner-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/Sajid-tech/command-shortner-cli/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/license-GPLv3-blue.svg)](LICENSE)

Website: <https://sajiddev.is-a.dev/command-shortner-cli/>

- **Fast.** It starts instantly. npm is only used to install it.
- **Works everywhere.** Linux, macOS and Windows (PowerShell and CMD).
- **Simple first.** `boost add` and `boost <alias>` are all you need. Everything else is optional.

---

## Install

```bash
npm install -g command-shortner
```

This gives you the `boost` command (`command-shortner` works too).

To update later, run the same command again.

After installing or updating, boost shows a short welcome and sets up your shell, so in a new terminal you can type aliases directly. If you run the install again when you already have the latest version, it tells you so, and if a newer version exists it shows the command to update.

> Coming from version 2? Just update. Your saved aliases are copied over automatically the first time you run boost.

---

## Quick start

```bash
boost add gs "git status"      # save a command
boost gs                       # run it (or just: gs, in a new terminal)
boost list                     # see all your aliases
boost                          # search everything and pick one to run
```

That's it. Read on for the extra features when you need them.

---

## Contents

- [Everyday use](#everyday-use)
- [Placeholders: one alias, many values](#placeholders-one-alias-many-values)
- [Project aliases you can share with your team](#project-aliases-you-can-share-with-your-team)
- [Run any project's tasks](#run-any-projects-tasks)
- [Workflows: run many steps in order](#workflows-run-many-steps-in-order)
- [Start your whole dev stack: `boost up`](#start-your-whole-dev-stack-boost-up)
- [Safety: guards, confirmations, environments, secrets](#safety-guards-confirmations-environments-secrets)
- [Different commands for each operating system](#different-commands-for-each-operating-system)
- [Run on servers over SSH](#run-on-servers-over-ssh)
- [Shell setup: type aliases directly, tab completion, smart suggestions](#shell-setup-type-aliases-directly-tab-completion-smart-suggestions)
- [History, logs and stats](#history-logs-and-stats)
- [New team members: `boost doctor` and `boost setup`](#new-team-members-boost-doctor-and-boost-setup)
- [Sync your aliases between computers](#sync-your-aliases-between-computers)
- [AI help (optional)](#ai-help-optional)
- [Let AI coding agents use your commands (MCP)](#let-ai-coding-agents-use-your-commands-mcp)
- [Starter packs, import and export](#starter-packs-import-and-export)
- [All commands](#all-commands)
- [Settings and where data is stored](#settings-and-where-data-is-stored)
- [Questions](#questions)
- [Building from source](#building-from-source)

---

## Everyday use

```bash
boost add deploy "./scripts/deploy.sh --prod" --desc "Deploy the app" --tag ops
boost deploy                   # run it (same as: boost run deploy)
boost show deploy              # see everything about it without running it
boost edit deploy              # change it (opens your editor)
boost rename deploy ship       # rename it
boost remove ship              # delete it
boost undo                     # changed your mind? bring it back
boost copy deploy              # copy the command to the clipboard instead of running it
boost find dep                 # search, then pick one to run
```

**Extra words are added to the end of the command:**

```bash
boost add gl "git log --oneline"
boost gl -5                    # runs: git log --oneline -5
```

**See what would run without running it:** `boost deploy --dry-run`

**Don't print the command before it runs:** `boost deploy --silent`

> If you need to pass a word that boost also uses (like `--yes`) to your command, put it after `--`:
> `boost mycmd -- --yes`

---

## Placeholders: one alias, many values

Put `{{name}}` in a command. boost asks for the value when you run it.

```bash
boost add gc 'git commit -m "{{message}}"'

boost gc                       # asks: message?
boost gc message="fix login"   # or give it directly
```

**Default values:** `{{port=3000}}` uses 3000 if you just press Enter.

**Pick from a list.** Put a command after `:`. boost runs it and lets you pick from its output:

```bash
boost add co   "git checkout {{branch: git branch --format='%(refname:short)'}}"
boost add logs "docker logs -f {{container: docker ps --format '{{.Names}}'}}"
boost add pod  "kubectl logs -f {{pod: kubectl get pods -o name}}"
```

```
boost logs
? container
> api-1
  postgres-1
  redis-1
```

No more copying branch names or container IDs.

---

## Project aliases you can share with your team

Create a `.boost.yaml` file in your project:

```bash
boost init
boost add dev "npm run dev" --project
```

```yaml
# my-app/.boost.yaml
aliases:
  dev: npm run dev
  test: npm test -- --watch
  db: docker compose up -d postgres
```

- Inside that folder (or any folder in it), these aliases just work.
- They always run from the project's main folder.
- Commit the file to git, and everyone on the team gets the same shortcuts.
- If a project alias has the same name as one of yours, the project one is used inside that project.

---

## Run any project's tasks

Inside a project, boost finds its tasks automatically. You don't have to set anything up.

```
boost tasks
╭────────────┬────────┬───────────────────────╮
│ Task       │ Tool   │ Command               │
├────────────┼────────┼───────────────────────┤
│ dev        │ npm    │ npm run dev           │
│ build      │ npm    │ npm run build         │
│ migrate    │ make   │ make migrate          │
│ api        │ docker │ docker compose up api │
╰────────────┴────────┴───────────────────────╯

boost dev                      # runs npm run dev
boost make:migrate             # pick a specific tool when names clash
```

boost looks in these files: `package.json` (npm, pnpm, yarn, bun), `Makefile`, `justfile`, `Taskfile.yml`, `deno.json`, `composer.json`, `pyproject.toml` (uv, poetry, pdm, poe), `Cargo.toml`, `go.mod` and Docker Compose files.

So you use the same command in every project, whatever tools it uses.

---

## Workflows: run many steps in order

Save a list of steps as one alias:

```bash
boost add release --chain "lint+test,build,deploy"
boost release
```

- Steps joined with `+` run **at the same time**.
- Steps separated by `,` run one after another.
- A step can be an alias, a project task, or a plain command.

In `.boost.yaml` it looks like this:

```yaml
aliases:
  release:
    steps:
      - [lint, test]           # these two run at the same time
      - build
      - push
      - deploy
    retry: 2                   # retry a failing step up to 2 times
```

**If a step fails, continue from where it stopped:**

```
boost release
✔ lint  ✔ test  ✔ build  ✖ push
💡 Fix the problem, then continue from "push" with: boost release --resume

boost release --resume         # skips the steps that already passed
```

To run aliases in order without saving a workflow: `boost chain-alias build,test,deploy`

---

## Start your whole dev stack: `boost up`

Stop opening four terminals every morning.

```yaml
# .boost.yaml
stack:
  db:
    run: docker compose up postgres
    port: 5432                 # boost waits until this port is open
  api:
    run: npm run dev
    cwd: api
    wait_for: db               # start api only after db is ready
  web:
    run: npm run dev
    cwd: web
```

```
boost up
✔ db is ready on port 5432
[api] listening on :4000
[web] ready on :3000
```

Everything runs in one terminal with a colored label on each line. Press **Ctrl+C** to stop everything.

```bash
boost up api web               # start only some services (and what they wait for)
boost up -d                    # start in the background
boost ps                       # what's running?
boost logs api -f              # see one service's output
boost stop api                 # stop one service (or all: boost stop)
```

---

## Safety: guards, confirmations, environments, secrets

### Ask before running

```bash
boost add deploy "./deploy.sh" --confirm "Deploy to PRODUCTION?"
```

boost also asks automatically before commands that look dangerous, such as `rm -rf`, `git push --force`, `git reset --hard`, `DROP TABLE` and `kubectl delete`. Skip the question with `--yes`.

### Guards: rules that must pass first

```yaml
aliases:
  deploy:
    run: ./deploy.sh
    require:
      branch: main             # only on the main branch
      clean_git: true          # no uncommitted changes
      tools: [docker]          # docker must be installed
      files: [.env]            # this file must exist
      env: [AWS_PROFILE]       # this variable must be set
```

```
boost deploy
✖ Blocked: deploy cannot run right now
  ✖ branch: you are on branch "feature/login", this needs "main"
```

### Environment profiles

```yaml
envs:
  staging:
    vars:
      API_URL: https://staging.example.com
  prod:
    vars:
      API_URL: https://example.com
    confirm: true
```

```bash
boost deploy --env staging
boost deploy --env prod        # always asks first
```

Your command can use these values, like `$API_URL`. An environment named `prod`, `production` or `live` always asks before running.

### Secrets stay out of your files

```bash
boost secret set API_TOKEN     # saved in your OS keychain, not in a file
boost add me 'curl -H "Authorization: Bearer {{secret:API_TOKEN}}" https://api.example.com/me'
```

The token is never saved in your files or git, and never shown on screen (boost shows `••••` instead). On build servers with no keychain, boost reads an environment variable with the same name.

---

## Different commands for each operating system

```bash
boost add ip --linux "ip a" --mac "ifconfig" --windows "ipconfig"
```

```yaml
aliases:
  open-docs:
    run:
      mac: open docs/index.html
      windows: start docs/index.html
      default: xdg-open docs/index.html
```

One alias, the right command everywhere.

---

## Run on servers over SSH

```yaml
hosts:
  web: deploy@10.0.0.5
  workers: [deploy@10.0.0.6, deploy@10.0.0.7]
```

```bash
boost disk @web                # runs the "disk" alias on that server
boost restart-api @workers     # runs on both, at the same time
boost uptime @all              # every host in your list
boost disk @me@my-server.com   # any ssh address works too
```

It uses your normal `ssh` login and keys.

---

## Shell setup: type aliases directly, tab completion, smart suggestions

**You don't need to do anything.** boost sets this up when you install or update it. Just open a new terminal.

How it works:
- boost adds one line to your shell's settings file (`~/.bashrc`, `~/.zshrc`, fish's `config.fish`, or your PowerShell profile).
- On Windows it sets up every shell it finds: Windows PowerShell, PowerShell 7 and Git Bash.
- The line only does something while boost is installed, so removing boost never breaks your shell.

```bash
boost shell --uninstall   # remove the line (updates won't add it back)
boost shell --install     # add it again
```

To skip it when installing, set `BOOST_NO_SHELL_SETUP=1`. To add it yourself instead, here is the line for each shell:

| Shell | Line | File |
| --- | --- | --- |
| bash | `eval "$(boost shell bash)"` | `~/.bashrc` (macOS: `~/.bash_profile`) |
| zsh | `eval "$(boost shell zsh)"` | `~/.zshrc` |
| fish | `boost shell fish \| source` | `~/.config/fish/config.fish` |
| PowerShell | `boost shell powershell \| Out-String \| Invoke-Expression` | `$PROFILE` |

What you get:

**1. Run aliases without typing `boost`.** Both of these work:

```bash
boost deploy      # always works
deploy            # works in any new terminal
```

Typing aliases directly works in bash (including macOS's built-in bash 3.2), zsh, fish, PowerShell and Git Bash. In the old Windows CMD window, use `boost deploy`.

**Windows PowerShell says scripts are disabled?** Windows blocks profile scripts by default on some computers, so the setup line can't run. boost tells you when this happens. Allow them once with:

```powershell
Set-ExecutionPolicy -Scope CurrentUser RemoteSigned
```

Real commands always come first. If an alias has the same name as a program on your computer (like `date`), typing `date` runs the real program, and your alias works as `boost date`. boost warns you about this when you save the alias, and offers to pick a different name.

On a Mac, typing `deploy` alone works in zsh (the default shell). The old bash that comes with macOS (version 3) can't do it, so use `boost deploy` there, or install a newer bash with `brew install bash`.

**2. Press Tab to finish names:** `boost de` + <kbd>Tab</kbd> → `boost deploy`

**3. Smart suggestions.** boost notices long commands you type again and again:

```
💡 You typed "docker compose logs -f --tail=100 api" 14 times this week. Save it as an alias: boost suggest
```

```bash
boost suggest                  # pick the commands you want to save
boost save-last dlogs          # save the command you just ran
boost save-last --pick         # pick from your recent commands
boost import --from-shell      # bring in aliases from ~/.bashrc, ~/.zshrc, fish config
```

---

## History, logs and stats

```bash
boost history                  # recent runs: result, time taken, when
boost again                    # run the last boost command again
boost deploy --log             # save the output of this run
boost logs deploy              # see the saved output of the last run
boost stats                    # most used aliases, and how much typing boost saved you
boost clean                    # find aliases you haven't used in 90 days and remove them
```

To always save an alias's output, add `log: true` to it.

boost also helps you notice problems:

```
⚠ build took 1m 34s, usually 40.0s (2.3× slower)
```

Commands that take longer than 30 seconds show a desktop notification when they finish. You can change this with `notify_after` (see [Settings](#settings-and-where-data-is-stored)).

---

## New team members: `boost doctor` and `boost setup`

```yaml
setup:
  check:
    node: ">=20"               # needs Node.js 20 or newer
    docker: running            # installed AND running
    git: "*"                   # just needs to be installed
    files: [.env]
    env: [DATABASE_URL]
  steps:
    - npm install
    - cp .env.example .env
    - db:migrate               # steps can be aliases or tasks too
```

```
boost doctor
  ✔ node  22.3.0
  ✖ docker  installed but not running
  ✖ .env  missing

boost setup                    # runs the steps, then checks again
```

A new developer clones the repo, runs `boost setup`, and is ready to work.

---

## Sync your aliases between computers

Your personal aliases are synced through a private GitHub Gist.

1. Create a GitHub token with only the **gist** permission: <https://github.com/settings/tokens/new?scopes=gist&description=boost>
2. Save it: `boost secret set GITHUB_TOKEN`
3. Run `boost sync`. boost creates the gist and prints its id.
4. On your other computers: `boost sync --gist <id>`

After that, just run `boost sync`. boost checks which computer changed. If both changed, it asks which one to keep. Use `--push` to upload or `--pull` to download.

---

## AI help (optional)

These commands use Google Gemini. You need your own Gemini API key, which is free at <https://aistudio.google.com/apikey>. Nothing is sent anywhere unless you use these commands.

```bash
boost secret set GEMINI_API_KEY      # or set the GEMINI_API_KEY environment variable
```

```bash
boost ask "find all files bigger than 100MB"
╭──────────────────────────────────╮
│ $ find . -type f -size +100M     │
╰──────────────────────────────────╯
? What next?  ▶ Run it  ＋ Save it as an alias  ⧉ Copy it

boost explain deploy           # explain an alias (or any command) in plain English
boost fix                      # after a failed command: why did it fail, and how to fix it
```

`boost fix` works best when the failed command was run with `--log`, so it can read the error. The default model is `gemini-3.8-flash`. You can change it with the `ai_model` setting.

---

## Let AI coding agents use your commands (MCP)

AI coding tools (Gemini CLI, Claude Code, Cursor and others) can run your commands through `boost mcp`, but **only the ones you approve**. So the AI runs your real `test` command instead of guessing. (MCP is the standard way AI tools connect to other programs.)

Approve commands with `agent: true` on an alias, or list them in `.boost.yaml`:

```yaml
mcp:
  allow: [test, lint, build]
```

Connect it to Gemini CLI or Claude Code:

```bash
gemini mcp add boost boost mcp
```

```bash
claude mcp add boost -- boost mcp
```

Other tools: add an MCP server with the command `boost` and the argument `mcp`.

AI tools can't run anything you didn't approve, can't say "yes" to confirmation questions, and must pass your guards, just like you.

---

## Starter packs, import and export

```bash
boost pack                     # list packs: git, docker, npm, k8s
boost pack git --show          # see what's inside
boost pack git                 # add them (your own aliases are never replaced)
```

```bash
boost export                   # save to ./boost-commands.json
boost export backup.json
boost import backup.json       # asks what to do when an alias already exists
boost import backup.json --overwrite
```

`boost import` also reads backup files made by version 2.

---

## All commands

| Command | What it does |
| --- | --- |
| `boost` | Search everything and pick something to run |
| `boost <alias> [args]` | Run an alias or project task |
| `boost run <alias> [args]` | Same as above (needed when an alias has the same name as a boost command) |
| `boost add <alias> "<command>"` | Save a command |
| `boost list` | Show your aliases (`--tag`, `--json`) |
| `boost show <alias>` | Show everything about an alias |
| `boost edit <alias>` | Change an alias |
| `boost rename <old> <new>` | Rename an alias |
| `boost remove <alias>...` | Delete aliases |
| `boost undo` | Bring back the last deleted alias |
| `boost copy <alias>` | Copy the command to the clipboard |
| `boost find [text]` | Search and pick |
| `boost init` | Create `.boost.yaml` in this folder |
| `boost tasks` | List this project's tasks |
| `boost chain-alias a,b,c` | Run aliases one after another |
| `boost again` | Run the last command again |
| `boost up` / `ps` / `stop` / `logs` | Manage your dev stack |
| `boost history` | Recent runs |
| `boost stats` | Usage and time saved |
| `boost clean` | Remove aliases you no longer use |
| `boost doctor` / `setup` | Check and prepare a project |
| `boost secret set/get/list/rm` | Manage secrets in your keychain |
| `boost shell --uninstall` / `--install` | Turn the shell setup off or on |
| `boost suggest` | Turn often-typed commands into aliases |
| `boost save-last [alias]` | Save the command you just ran |
| `boost sync` | Sync aliases between computers |
| `boost pack [name]` | Add starter packs |
| `boost export` / `import` | Back up or load aliases |
| `boost ask` / `explain` / `fix` | AI help (optional) |
| `boost mcp` | Let AI agents run approved commands |
| `boost interactive` | A simple menu for everything |

**Run options** (work with `boost <alias>` and `boost run <alias>`):

| Option | What it does |
| --- | --- |
| `--dry-run` | Show what would run, without running it |
| `--yes` | Skip confirmation questions |
| `--silent` | Don't print the command first |
| `--env <name>` | Use an environment profile |
| `--log` | Save the output |
| `--resume` | Continue a failed workflow |
| `@host` | Run on a server over SSH |
| `name=value` | Fill a placeholder |
| `--` | Pass everything after it to the command as-is |

With `boost run` you can also use the short forms `-n`, `-y`, `-s` and `-e`.

Run `boost <command> --help` for details on any command.

---

## Settings and where data is stored

Your personal aliases are saved in one easy-to-read text file:

| System | File |
| --- | --- |
| Linux | `~/.config/boost/config.yaml` |
| macOS | `~/Library/Application Support/boost/config.yaml` |
| Windows | `%AppData%\boost\config.yaml` |

You can edit it by hand. Settings go under `settings:`:

```yaml
settings:
  shell: /bin/zsh              # shell used to run commands (default: your $SHELL; on Windows, see below)
  editor: code --wait          # editor for boost edit (default: $VISUAL / $EDITOR)
  notify_after: 30             # desktop notification for commands longer than this many seconds (-1 = off)
  update_check: true           # check for new versions once a day
  safety: true                 # ask before dangerous-looking commands
  ai_model: gemini-3.8-flash   # model for boost ask / explain / fix
```

**Windows:** by default boost runs aliases that only call programs (like `git pull && npm test`) through CMD, because it starts much faster. Everything else runs in PowerShell 7 if you have it, otherwise in Windows PowerShell. `&&` and `||` work in all of them. Set `shell` (or `BOOST_SHELL`) to always use one shell.

**Environment variables:**

| Variable | What it does |
| --- | --- |
| `BOOST_HOME` | Use a different folder for boost's files |
| `BOOST_YES=1` | Never ask for confirmation (for scripts) |
| `BOOST_NO_UPDATE_CHECK=1` | Turn off the update check |
| `BOOST_NO_PROJECT=1` | Ignore `.boost.yaml` files |
| `BOOST_SHELL` | Shell to run commands with |
| `BOOST_NO_BANNER=1` | Don't show the welcome after installing or updating |
| `BOOST_NO_SHELL_SETUP=1` | Don't add the shell setup line when installing or updating |

---

## Questions

**What is a command shortener?**
A tool that saves a long terminal command under a short name (an alias). Save `./scripts/deploy.sh --prod --region eu-west-1` once, then just type `deploy`.

**How is boost different from aliases in `.bashrc` or `.zshrc`?**
boost aliases work in every shell (bash, zsh, fish, PowerShell, CMD), can ask for values or let you pick from a list, can be shared with your team in a `.boost.yaml` file, sync between computers, and support workflows, guards and confirmations. You can import your existing shell aliases with `boost import --from-shell`.

**Is boost a task runner like `make`, `just` or npm scripts?**
It works with them. boost finds and runs tasks from package.json, Makefile, justfile, Taskfile, deno.json, composer.json, pyproject.toml, Cargo.toml, go.mod and docker-compose files, so you use one command in every project.

**Does boost need Node.js?**
No. npm is only used to install it. boost itself runs on its own.

**Is it free?**
Yes, free and open source (GPL-3.0).

---

## Building from source

You need [Go](https://go.dev/dl/) 1.26.11 or newer.

```bash
git clone https://github.com/Sajid-tech/command-shortner-cli.git
cd command-shortner-cli
make build        # creates ./boost
make test         # unit and end-to-end tests
```

How the code is organized is explained in [CONTRIBUTING.md](CONTRIBUTING.md). How releases are published to npm is explained in [docs/releasing.md](docs/releasing.md).

More guides are in [docs/](docs/): [getting started](docs/getting-started.md), [configuration reference](docs/configuration.md), [workflows](docs/workflows.md), [dev stack](docs/stack.md), [safety](docs/safety.md), [AI and MCP](docs/ai-and-mcp.md). Example config files are in [examples/](examples/).

## Contributing

Issues and pull requests are welcome: <https://github.com/Sajid-tech/command-shortner-cli/issues>. Security problems: see [SECURITY.md](SECURITY.md).

## License

GPL-3.0. See [LICENSE](LICENSE).
