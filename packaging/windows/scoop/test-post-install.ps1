#Requires -Version 7.0
<#
.SYNOPSIS
    Fast local check of the rendered Scoop manifest's post_install script.

.DESCRIPTION
    Renders packaging/windows/scoop/sesame-street-reader.json with
    `go run ./scripts/release-windows render-scoop`, extracts post_install, and
    runs it the way Scoop does (a script block that sees $dir and $global)
    against a fake app folder. The fake sesame-street-reader.exe is a tiny Go
    stub that records its arguments and exits with $env:SSR_STUB_EXIT, so the
    real `& "$dir\sesame-street-reader.exe" sidecar install` call path runs
    without downloading the Sidecar.

    Asserts that:
      - $global = $true skips `sidecar install` and prints the per-user instruction;
      - a failing `sidecar install` (stub exit 7) warns with its real exit code, the retry command and the Smart
        App Control link, and never throws (also under
        $PSNativeCommandUseErrorActionPreference and a missing executable);
      - a successful `sidecar install` runs `sidecar install` and stays quiet.

    Windows only (the manifest uses Windows paths). Requires Go on PATH.
    Run from anywhere: pwsh -NoProfile -File packaging/windows/scoop/test-post-install.ps1
    Exits 1 on any assertion failure.
#>
[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'

if (-not $IsWindows) {
    Write-Error 'test-post-install.ps1 runs on Windows only.'
    exit 1
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$work = Join-Path ([IO.Path]::GetTempPath()) ("ssr-scoop-post-install-" + [guid]::NewGuid())
$failures = [Collections.Generic.List[string]]::new()
$savedEnv = @{ SSR_STUB_EXIT = $env:SSR_STUB_EXIT; SSR_STUB_ARGS_FILE = $env:SSR_STUB_ARGS_FILE; GOWORK = $env:GOWORK; GOFLAGS = $env:GOFLAGS }

function Assert-True([bool]$Condition, [string]$Message) {
    if (-not $Condition) { $failures.Add($Message) }
}

# Runs post_install the way Scoop's hook runner does: the script block is
# dot-sourced in a scope holding $app, $dir and $global.
function Invoke-PostInstall {
    param(
        [string]$Script,
        [string]$dir,
        [bool]$global,
        [bool]$NativeStrict
    )
    $app = 'sesame-street-reader'
    $null = $app
    $PSNativeCommandUseErrorActionPreference = $NativeStrict
    . ([scriptblock]::Create($Script))
}

# Runs one case and returns its captured output lines, warnings, whether it
# threw, and the arguments the stub received ($null if it never ran).
function Invoke-Case {
    param(
        [string]$Script,
        [string]$Dir,
        [bool]$Global,
        [int]$StubExit,
        [bool]$NativeStrict = $false
    )
    $argsFile = Join-Path $work 'stub-args.txt'
    Remove-Item -Force -ErrorAction SilentlyContinue $argsFile
    $env:SSR_STUB_EXIT = "$StubExit"
    $env:SSR_STUB_ARGS_FILE = $argsFile

    $records = @()
    $threw = $null
    try {
        $records = @(Invoke-PostInstall -Script $Script -dir $Dir -global $Global -NativeStrict $NativeStrict *>&1)
    } catch {
        $threw = $_
    }
    $warnings = @($records | Where-Object { $_ -is [Management.Automation.WarningRecord] } | ForEach-Object { $_.Message })
    $lines = @($records | ForEach-Object {
            if ($_ -is [Management.Automation.WarningRecord]) { "WARNING: $($_.Message)" } else { "$_" }
        })
    $stubArgs = if (Test-Path $argsFile) { (Get-Content -Raw $argsFile).Trim() } else { $null }
    [pscustomobject]@{ Lines = $lines; Warnings = $warnings; Threw = $threw; StubArgs = $stubArgs }
}

try {
    New-Item -ItemType Directory -Path $work | Out-Null
    $env:GOWORK = 'off'
    $env:GOFLAGS = ''

    # Render the committed template exactly as release.yml does.
    $manifestPath = Join-Path $work 'scoop.json'
    Push-Location $repoRoot
    try {
        & go run ./scripts/release-windows render-scoop --version v0.0.0 --sha256 ('0' * 64) --out $manifestPath
        if ($LASTEXITCODE -ne 0) { throw "render-scoop failed with exit code $LASTEXITCODE" }
    } finally {
        Pop-Location
    }
    $manifest = Get-Content -Raw $manifestPath | ConvertFrom-Json
    $postInstall = @($manifest.post_install) -join "`r`n"
    Assert-True ($postInstall.Length -gt 0) 'rendered manifest has no post_install'

    # Build the stub that stands in for sesame-street-reader.exe.
    $stubSrc = Join-Path $work 'stub'
    $appDir = Join-Path $work 'app'
    $emptyDir = Join-Path $work 'empty-app'
    New-Item -ItemType Directory -Path $stubSrc, $appDir, $emptyDir | Out-Null
    Set-Content -NoNewline -Path (Join-Path $stubSrc 'go.mod') -Value "module stub`n`ngo 1.21`n"
    Set-Content -NoNewline -Path (Join-Path $stubSrc 'main.go') -Value @'
package main

import (
	"os"
	"strconv"
	"strings"
)

func main() {
	if f := os.Getenv("SSR_STUB_ARGS_FILE"); f != "" {
		_ = os.WriteFile(f, []byte(strings.Join(os.Args[1:], " ")), 0o644)
	}
	code, _ := strconv.Atoi(os.Getenv("SSR_STUB_EXIT"))
	os.Exit(code)
}
'@
    Push-Location $stubSrc
    try {
        & go build -o (Join-Path $appDir 'sesame-street-reader.exe') .
        if ($LASTEXITCODE -ne 0) { throw "stub build failed with exit code $LASTEXITCODE" }
    } finally {
        Pop-Location
    }

    $retry = 'retry with: sesame-street-reader sidecar install'
    $sacLink = 'https://github.com/AvogadroSG1/sesame-street-reader/blob/main/SETUP.md#smart-app-control'

    # (a) --global: skip sidecar install and tell each user to run it once.
    $r = Invoke-Case -Script $postInstall -Dir $appDir -Global $true -StubExit 0
    Assert-True ($null -eq $r.Threw) "global: post_install threw: $($r.Threw)"
    Assert-True ($null -eq $r.StubArgs) "global: sidecar install ran with '$($r.StubArgs)'"
    Assert-True ((($r.Lines -join "`n")) -like '*Each user must run this once: sesame-street-reader sidecar install*') "global: no per-user instruction in: $($r.Lines -join ' | ')"
    Assert-True ($r.Warnings.Count -eq 0) "global: unexpected warnings: $($r.Warnings -join ' | ')"

    # (b) per-user install whose sidecar install fails: warn, never throw.
    foreach ($nativeStrict in $false, $true) {
        $label = "failing sidecar install (PSNativeCommandUseErrorActionPreference=$nativeStrict)"
        $r = Invoke-Case -Script $postInstall -Dir $appDir -Global $false -StubExit 7 -NativeStrict $nativeStrict
        Assert-True ($null -eq $r.Threw) "${label}: post_install threw: $($r.Threw)"
        Assert-True ($r.StubArgs -eq 'sidecar install') "${label}: stub got '$($r.StubArgs)', want 'sidecar install'"
        $warnText = $r.Warnings -join "`n"
        Assert-True ($warnText -like '*(exit code 7)*') "${label}: warnings do not report the stub's exit code 7: $warnText"
        Assert-True ($warnText -like "*$retry*") "${label}: no retry command in warnings: $warnText"
        Assert-True ($warnText -like "*$sacLink*") "${label}: no Smart App Control link in warnings: $warnText"
    }

    # (b') the executable cannot start at all (e.g. blocked): warn, never throw.
    $r = Invoke-Case -Script $postInstall -Dir $emptyDir -Global $false -StubExit 0
    Assert-True ($null -eq $r.Threw) "missing exe: post_install threw: $($r.Threw)"
    Assert-True (($r.Warnings -join "`n") -like "*$retry*") "missing exe: no retry command in warnings: $($r.Warnings -join ' | ')"

    # (c) per-user install whose sidecar install succeeds: run it, stay quiet.
    $r = Invoke-Case -Script $postInstall -Dir $appDir -Global $false -StubExit 0
    Assert-True ($null -eq $r.Threw) "success: post_install threw: $($r.Threw)"
    Assert-True ($r.StubArgs -eq 'sidecar install') "success: stub got '$($r.StubArgs)', want 'sidecar install'"
    Assert-True ($r.Warnings.Count -eq 0) "success: unexpected warnings: $($r.Warnings -join ' | ')"
} catch {
    $failures.Add("setup error: $_")
} finally {
    foreach ($name in $savedEnv.Keys) {
        [Environment]::SetEnvironmentVariable($name, $savedEnv[$name])
    }
    Remove-Item -Recurse -Force -ErrorAction SilentlyContinue $work
}

if ($failures.Count -gt 0) {
    foreach ($f in $failures) { Write-Host "FAIL: $f" }
    exit 1
}
Write-Host 'PASS: Scoop post_install (--global skip, failing and successful sidecar install)'
exit 0
