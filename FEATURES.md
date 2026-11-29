# Command Shortner (boost) – v2 Features (old TypeScript version)

> This is the feature list of the old v2.3 TypeScript version, kept for reference.
> boost v3 is written in Go and keeps all of these (except the ones marked as replaced in the README).
> For the current features, see [README.md](README.md).

---

## 1. Install

- Installed with `npm install -g command-shortner`
- Gives two command names: `boost` and `command-shortner` (both do the same thing)
- Shows a colorful "Installation Successful" box after install
  - On Windows it also shows a tip to run `boost fix-windows`

---

## 2. Commands

### `boost add <alias> "<command>"`
- Saves a long command under a short name
- Alias can only use letters, numbers, `_` and `-`
- Shows an error if the alias already exists

### `boost run <alias>`
- Runs the saved command
- Prints `▶ Running: <command>` before running
- Option: `-s, --silent` → does not print the command
- Counts how many times the alias was run (used by `stats`)

### `boost <alias>` (shortcut)
- Same as `boost run <alias>`, just shorter

### `boost list`
- Shows all saved aliases in a neat list: `alias → command`
- Shows "No commands saved yet" if empty

### `boost remove <alias>`
- Deletes an alias
- Also deletes its usage count
- Shows an error if the alias does not exist

### `boost chain-alias <a,b,c>`
- Runs many aliases one after another (comma separated)
- Stops if one of them fails
- Option: `-s, --silent` → does not print each command

### `boost interactive`
- Opens a menu you control with arrow keys
- Menu options:
  - Run a command (pick from a list)
  - List all commands
  - Add a new command
  - Remove a command (pick from a list)
  - Chain commands (type aliases, comma or space separated)
  - Export commands
  - Exit

### `boost export [file]`
- Saves all aliases to a JSON file
- Default file: `./boost-commands.json`

### `boost import <file>`
- Loads aliases from a JSON file
- Overwrites aliases that already exist with the same name

### `boost stats`
- Shows a table of the most used aliases (highest first)
- Columns: Alias, Run Count, Command
- Marks aliases that were deleted as `(deleted)`

### `boost fix-windows`
- Windows only
- Creates a `boost.cmd` file in your home folder to help run `boost` in PowerShell

---

## 3. Built-in Helpers

### Typo suggestions
- If you type a wrong command, it suggests the closest one
  - Example: `boost lst` → *Did you mean "boost list"?*
- Also suggests close alias names
  - Example: `boost run biuld` → *Did you mean "boost run build"?*

### Update check
- Checks npm for a newer version
- Shows a yellow box if a new version is available

### Welcome screen
- Running just `boost` (no arguments) shows a colorful welcome box + help

### `--version` / `--help`
- `boost --version` shows the version
- `boost --help` shows all commands

---

## 4. How Commands Run

- **Linux / macOS:** runs inside your shell (`$SHELL`, or `/bin/bash` if not set)
- **Windows:** runs inside PowerShell
- **Windows command translation:** changes common Linux commands to Windows ones
  - Examples: `ls` → `dir`, `pwd` → `cd`, `cat` → `type`, `grep` → `findstr`, `clear` → `cls`
  - Prints `Translated command: ...` when it changes something
- **Custom shell:** a `shellOverride` setting can force a specific shell
- Command output shows live in your terminal (colors and input work)
- If the command fails, `boost` exits with an error code

---

## 5. Where Data Is Saved

- One JSON config file on your computer (managed by the `conf` library)
  - Linux: `~/.config/command-shortner-nodejs/config.json`
  - macOS: `~/Library/Preferences/command-shortner-nodejs/config.json`
  - Windows: `%APPDATA%\command-shortner-nodejs\Config\config.json`
- It stores 3 things:
  - `commands` → your aliases
  - `stats` → how many times each alias was run
  - `settings` → `shellOverride`, `lastVersionCheck`

---

## 6. Known Problems Today (not features, just for reference)

- Commands with spaces don't run correctly (only the first word runs)
- Windows translation uses CMD syntax but runs in PowerShell
- Update check runs on every command (slows things down)
- Usage count only works with `boost run`, not shortcut / chain / interactive
- Interactive mode closes if a command fails
- Import does not check alias names
- `fix-windows` points to the wrong file path
