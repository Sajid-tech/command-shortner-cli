package hooks

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const bashDirect = `__boost_cnf_is_ours() { declare -f command_not_found_handle 2>/dev/null | grep -q __boost_direct; }
if declare -F command_not_found_handle >/dev/null 2>&1 && ! __boost_cnf_is_ours && ! declare -F __boost_prev_cnf >/dev/null 2>&1; then
  eval "__boost_prev_cnf () $(declare -f command_not_found_handle | tail -n +2)"
fi
command_not_found_handle() {
  local __boost_direct=1
  if command -v boost >/dev/null 2>&1 && command boost __has "$1" >/dev/null 2>&1; then
    command boost __run "$@"
    return $?
  fi
  if declare -F __boost_prev_cnf >/dev/null 2>&1; then
    __boost_prev_cnf "$@"
    return $?
  fi
  printf 'bash: %s: command not found\n' "$1" >&2
  return 127
}
if [ "${BASH_VERSINFO[0]:-0}" -lt 4 ] && command -v boost >/dev/null 2>&1; then
  eval "$(command boost __functions bash 2>/dev/null)"
fi
`

const zshDirect = `if (( ${+functions[command_not_found_handler]} )) && [[ ${functions[command_not_found_handler]} != *__boost_direct* ]] && (( ! ${+functions[__boost_prev_cnf]} )); then
  functions[__boost_prev_cnf]=$functions[command_not_found_handler]
fi
command_not_found_handler() {
  local __boost_direct=1
  if (( ${+commands[boost]} )) && command boost __has "$1" >/dev/null 2>&1; then
    command boost __run "$@"
    return $?
  fi
  if (( ${+functions[__boost_prev_cnf]} )); then
    __boost_prev_cnf "$@"
    return $?
  fi
  print -u2 "zsh: command not found: $1"
  return 127
}
`

const fishDirect = `if functions -q fish_command_not_found; and not functions -q __boost_prev_cnf; and not functions fish_command_not_found | string match -q '*__boost_direct*'
    functions -c fish_command_not_found __boost_prev_cnf
end
function fish_command_not_found
    set -l __boost_direct 1
    if command -q boost; and command boost __has $argv[1] >/dev/null 2>&1
        command boost __run $argv
        return $status
    end
    if functions -q __boost_prev_cnf
        __boost_prev_cnf $argv
    else if functions -q __fish_default_command_not_found_handler
        __fish_default_command_not_found_handler $argv
    else
        printf 'fish: Unknown command: %s\n' $argv[1] >&2
    end
end
`

const powershellDirectTemplate = `$global:__boostExe = '%s'
if (-not (Test-Path -LiteralPath $global:__boostExe -PathType Leaf)) { $global:__boostExe = 'boost' }
if ($ExecutionContext.InvokeCommand.CommandNotFoundAction -ne $global:__boostCnf) {
  $global:__boostPrevCnf = $ExecutionContext.InvokeCommand.CommandNotFoundAction
}
$global:__boostCnf = {
  param($Name, $EventArgs)
  $alias = $Name -replace '^get-', ''
  if ($alias -match '^[A-Za-z0-9_][A-Za-z0-9_.-]*$' -and (Get-Command $global:__boostExe -ErrorAction SilentlyContinue)) {
    & $global:__boostExe __has $alias *> $null
    if ($LASTEXITCODE -eq 0) {
      $EventArgs.CommandScriptBlock = { & $global:__boostExe __run $alias @args }.GetNewClosure()
      $EventArgs.StopSearch = $true
      return
    }
  }
  if ($global:__boostPrevCnf) { & $global:__boostPrevCnf $Name $EventArgs }
}
$ExecutionContext.InvokeCommand.CommandNotFoundAction = $global:__boostCnf
`

func powershellDirect(exe string) string {
	return fmt.Sprintf(powershellDirectTemplate, strings.ReplaceAll(exe, "'", "''"))
}

var Executable = func() string {
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	return p
}

func BoostExecutable() string {
	p := Executable()
	base := strings.TrimSuffix(strings.ToLower(filepath.Base(strings.ReplaceAll(p, `\`, "/"))), ".exe")
	if p == "" || base != "boost" {
		return "boost"
	}
	return p
}

var functionName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

func Functions(shellName string, names []string) (string, error) {
	if shellName != "bash" {
		return "", fmt.Errorf("functions are only needed for bash 3")
	}
	var b strings.Builder
	for _, name := range names {
		if !functionName.MatchString(name) {
			continue
		}
		fmt.Fprintf(&b, "type %s >/dev/null 2>&1 || %s() { command boost __run %s \"$@\"; }\n", name, name, name)
	}
	return b.String(), nil
}
