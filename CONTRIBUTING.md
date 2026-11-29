# Contributing to boost

Thanks for helping! Here is everything you need.

## Setup

You need [Go](https://go.dev/dl/) 1.26 or newer. Node.js is only needed to test the npm packages.

```bash
git clone https://github.com/Sajid-tech/command-shortner-cli.git
cd command-shortner-cli
make build
./boost --version
```

## Tests

```bash
make unit       # unit tests for every package
make e2e        # builds boost and runs it like a user would
make npm-test   # packs the npm packages and installs them globally in a temp folder
make lint       # formatting and code checks
```

Every source file has a test file next to it (`add.go` → `add_test.go`). Please add or update tests with your change.

Tests never touch your real boost data: they use a temporary `BOOST_HOME`. The AI, sync and SSH tests use fake servers, so no internet or accounts are needed.

## Where things live

| Folder | What it holds |
| --- | --- |
| `cmd/boost` | Program entry point |
| `commands/<group>` | One folder per group of commands: alias, run, project, stack, insights, share, shellcmd, secret, ai |
| `commands/root` | The `boost` command itself, `boost <alias>`, the home screen |
| `commands/shared` | Helpers the commands share |
| `app` | Loads config and state once per run |
| `domain` | Plain data types: alias, workflow step, service, profile, settings |
| `config` | Reads and writes `config.yaml` and `.boost.yaml`, imports v2 data |
| `storage` | Stats, history, trash, workflow progress |
| `engine` | Runs aliases: placeholders, guards, confirmations, SSH, workflows, logging |
| `tasks` | Finds project tasks, one file per tool |
| `stack` | `boost up` and friends |
| `suggest` | Shell hooks, history readers, suggestions |
| `...` | Smaller focused packages: placeholder, safety, checks, shell, secrets, ai, mcp, gistsync, ui, ... |
| `testutil` | Test helpers (temporary boost folder, sample projects, CLI runner) |
| `test/e2e` | End-to-end tests |
| `test/testdata` | Sample projects, shell configs, history files, v2 config |
| `test/npm` | npm install test |
| `npm/`, `scripts/` | npm launcher, build and release scripts |
| `docs/` | Longer guides |
| `examples/` | Example `.boost.yaml` files |

## Code style

- Run `make fmt` before committing.
- Keep functions small and names clear. We don't use code comments; the names should explain the code.
- User-facing text should be short, simple English.

## Releasing

See [docs/releasing.md](docs/releasing.md).
