# Security policy

## Reporting a problem

Please do not open a public issue for security problems. Use GitHub's private reporting instead: **Security** tab → **Report a vulnerability** on <https://github.com/Sajid-tech/command-shortner-cli>.

You'll get an answer within a few days. Fixes are released as a new version on npm.

## Supported versions

Only the latest version on npm gets security fixes.

## How boost protects you

- **Secrets** are stored in your operating system's keychain, never in config files, history or logs, and are shown as `••••` on screen.
- **Private data** (your config, history, logs, stats) is readable only by your user account.
- **AI agents** using `boost mcp` can run only commands you approved. They cannot answer confirmation questions, cannot get around guards, and the values they send can only use plain characters, so they can't sneak in extra commands.
- **Dangerous commands** such as `rm -rf` or `git push --force` ask before running.
- **Releases** are built and published by GitHub Actions only after all tests and a vulnerability scan (`govulncheck`) pass, with a provenance badge on npm that shows each package was built from this repository by GitHub Actions.
- **Dependencies** are checked weekly by Dependabot and on every pull request by `govulncheck`.
