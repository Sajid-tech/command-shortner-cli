param([string]$Version = '0.0.0-local')
$ErrorActionPreference = 'Continue'

$root = Resolve-Path (Join-Path $PSScriptRoot '..\..')
$work = Join-Path ([IO.Path]::GetTempPath()) ('boost-npm-' + [guid]::NewGuid())
New-Item -ItemType Directory -Path $work | Out-Null
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'x64' }
$platform = "win32-$arch"

function Check([string]$what, [bool]$ok, [string]$detail) {
  if (-not $ok) { throw "$what failed: $detail" }
  Write-Output "ok: $what"
}

try {
  Push-Location $root
  node scripts/npm/build.mjs $Version --current
  if ($LASTEXITCODE) { throw 'npm package build failed' }
  foreach ($dir in Get-ChildItem (Join-Path $root 'dist\npm') -Directory) {
    Push-Location $dir.FullName
    npm pack --pack-destination $work | Out-Null
    Pop-Location
  }
  Pop-Location

  $env:BOOST_HOME = Join-Path $work 'home'
  $env:BOOST_NO_UPDATE_CHECK = '1'
  $env:BOOST_NO_SHELL_SETUP = '1'
  $prefix = Join-Path $work 'global'
  npm install -g --prefix $prefix (Join-Path $work "command-shortner-$platform-$Version.tgz") (Join-Path $work "command-shortner-$Version.tgz") | Out-Null
  if ($LASTEXITCODE) { throw 'npm install failed' }
  $boost = Join-Path $prefix 'boost.cmd'

  $versionOutput = (& $boost --version) -join "`n"
  Check 'boost --version' ($versionOutput -match [regex]::Escape("boost $Version")) $versionOutput

  & $boost add gu 'git --version && git --version' | Out-Null
  $out = (& $boost gu) -join "`n"
  Check 'alias with && runs every step' (([regex]::Matches($out, 'git version')).Count -eq 2 -and $LASTEXITCODE -eq 0) $out

  & $boost add dt 'date && echo done' | Out-Null
  $out = (& $boost dt 2>&1) -join "`n"
  Check 'date && echo done' ($out -match 'done' -and $out -notmatch 'not a valid statement separator') $out

  & $boost add stop 'git not-a-git-command && echo never' | Out-Null
  $out = (& $boost stop 2>&1) -join "`n"
  Check '&& stops after a failure' ($LASTEXITCODE -ne 0 -and $out -notmatch 'never') "$LASTEXITCODE $out"

  & $boost missing-alias *> $null
  Check 'unknown alias exits 1' ($LASTEXITCODE -eq 1) "$LASTEXITCODE"

  $sw = [Diagnostics.Stopwatch]::StartNew()
  & $boost gu | Out-Null
  $sw.Stop()
  Write-Output ("info: boost gu took {0} ms" -f $sw.ElapsedMilliseconds)

  Write-Output 'all Windows npm install checks passed'
} finally {
  Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}
