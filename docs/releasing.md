# Releasing boost to npm

Releases are automatic. When code is **merged into the `production` branch**, GitHub Actions builds boost for every system and publishes it to npm.

## How it works

boost is written in Go, so it is built once for each system. Each build goes into its own small npm package:

| npm package | For |
| --- | --- |
| `command-shortner-linux-x64` | Linux (Intel/AMD) |
| `command-shortner-linux-arm64` | Linux (ARM) |
| `command-shortner-darwin-x64` | macOS (Intel) |
| `command-shortner-darwin-arm64` | macOS (Apple Silicon) |
| `command-shortner-win32-x64` | Windows (Intel/AMD) |
| `command-shortner-win32-arm64` | Windows (ARM) |
| `command-shortner` | The main package users install |

The main package lists the others as `optionalDependencies`. npm installs only the one that matches the user's computer. After install, a small script:
- swaps in the real program, so boost starts instantly (if install scripts are turned off, a tiny Node.js launcher runs the right program instead)
- shows the welcome message and sets up the user's shell, so they can type aliases directly

Users just run `npm install -g command-shortner`, the same as before.

**Only compiled programs go to npm, never the source code.** The main package contains the launcher, the install script, the README and the license. Each platform package contains only the compiled `boost` program. The npm install test checks this on every pull request.

## One-time setup

1. **Create an npm token** with the account that owns the `command-shortner` package. On npmjs.com go to *Access Tokens* → *Generate New Token* → *Granular Access Token*:
   - Permissions: **Read and write** for packages
   - Packages: **All packages** (the platform packages don't exist yet, so you can't pick them one by one the first time)
   - Turn on **Bypass two-factor authentication** for automation, if your account uses 2FA
2. **Add it to GitHub.** In the repository go to *Settings* → *Secrets and variables* → *Actions* → *New repository secret*:
   - Name: `NPM_TOKEN`
   - Value: the token from step 1
3. **Create the `production` branch** (once): `git push origin main:production`
4. **Recommended:** protect `production` (*Settings* → *Branches* → *Add rule*) so code only gets there through a reviewed pull request with passing tests.
5. **For the website:** *Settings* → *Pages* → *Source*: **GitHub Actions**. Then *Settings* → *Environments* → **github-pages** → add `production` to the allowed branches.

npm tokens expire. When yours does, publishing fails with a login error: create a new token and update the `NPM_TOKEN` secret.

Each release also gets a "provenance" badge on npm, which shows it was built from this repository by GitHub Actions.

## Publishing a new version

1. On your branch, change the `VERSION` file to the new number, for example `3.0.1`.
2. Add a `## [3.0.1]` section at the top of `CHANGELOG.md`. It becomes the GitHub release notes. **This is required:** if the section is missing, the Release preview check fails and the release stops before publishing.
3. Open a pull request into `production`. The **Release preview** check tells you whether merging will publish.
4. Merge it.

GitHub Actions then:

1. reads the `VERSION` file, checks whether that version is already on npm, and checks that `CHANGELOG.md` has its release notes
2. runs these checks at the same time:
   - all unit tests and end-to-end tests on Linux and Windows (including real Windows PowerShell 5.1, PowerShell 7, cmd, bash and zsh)
   - a security scan of boost and every library it uses (`govulncheck`)
   - a real `npm install` of the packages on Linux and Windows, then running aliases with `&&`

macOS is not tested in CI right now, because GitHub's hosted Mac machines often stay stuck in the queue. To turn it back on, add `macos-15` to the `os:` list in `.github/workflows/ci.yml` and `release.yml`.
3. **only if every check passes**, builds boost for all 6 systems
4. publishes the 6 platform packages, then the main `command-shortner` package
5. creates the git tag `v3.0.1` and a GitHub Release with downloadable files

If any test fails, nothing is built or published. Fix it, then merge again.

Watch it in the **Actions** tab of the repository.

### Merges that should not publish

If you merge into `production` without changing `VERSION`, nothing is published. The workflow sees that this version is already on npm and stops with a note. So small fixes or doc changes can go to `production` safely.

### Version numbers

- npm never lets you publish the **same version twice**, even after deleting it. To ship a fix, use a new number (`3.0.1`, `3.0.2`, ...).
- A version with a dash, like `3.1.0-beta.1`, is published under the `next` tag, so normal users don't get it. Testers install it with `npm install -g command-shortner@next`.

### If a release fails halfway

Open the failed run in *Actions* and click *Re-run jobs*. Packages that were already published are skipped, and the rest are published.

## Trying the packages on your own computer

```bash
make npm-test
```

This builds the packages for your system, installs them globally into a temporary folder (with and without install scripts), runs boost, and checks that no source code is inside.

On Windows, run the same test in PowerShell:

```powershell
./test/npm/install_test.ps1 -Version 0.0.0-local
```

To see what would be published without publishing:

```bash
node scripts/npm/build.mjs
node scripts/npm/publish.mjs --dry-run
```

## Publishing by hand (only if GitHub Actions is not available)

```bash
npm login
node scripts/npm/build.mjs
node scripts/npm/publish.mjs
```
