<#
.SYNOPSIS
    Runs scripts/install.ps1 once for scripts/install.tests.ps1.

.DESCRIPTION
    Loads the Install Script text and runs it the way users do: as a
    parameterized [scriptblock]::Create(...) call (Mode ScriptBlock) or piped to
    Invoke-Expression with no parameters (Mode Iex). Prints each output record
    on its own line ("WARNING: " for warnings), then these marker lines:

      SSR-RESULT: ok | threw: <message>
      SSR-EAP: <$ErrorActionPreference after the run>
      SSR-ENVPATH: <$env:Path after the run>
      SSR-CWD: <the process working folder>
      SSR-GETCOMMAND: <first Get-Command sesame-street-reader path, or empty>

    Stays parseable by Windows PowerShell 5.1, which the preflight test uses.
#>
param(
    [string]$Script,
    [string]$ArgsFile,
    [string]$Mode
)

$ErrorActionPreference = 'Continue'

function Write-Record($Record) {
    if ($Record -is [System.Management.Automation.WarningRecord]) {
        'WARNING: ' + $Record.Message
    } elseif ($Record -is [System.Management.Automation.ErrorRecord]) {
        'ERROR: ' + $Record
    } else {
        '' + $Record
    }
}

$text = Get-Content -Raw -LiteralPath $Script
$splat = @{}
$parsed = Get-Content -Raw -LiteralPath $ArgsFile | ConvertFrom-Json
foreach ($p in $parsed.PSObject.Properties) { $splat[$p.Name] = $p.Value }

try {
    if ($Mode -eq 'Iex') {
        $text | Invoke-Expression *>&1 | ForEach-Object { Write-Record $_ }
    } else {
        & ([scriptblock]::Create($text)) @splat *>&1 | ForEach-Object { Write-Record $_ }
    }
    'SSR-RESULT: ok'
} catch {
    'SSR-RESULT: threw: ' + ($_.Exception.Message -replace '\s+', ' ')
}
'SSR-EAP: ' + $ErrorActionPreference
'SSR-ENVPATH: ' + $env:Path
'SSR-CWD: ' + [Environment]::CurrentDirectory
$found = @(Get-Command -Name 'sesame-street-reader' -CommandType Application -ErrorAction SilentlyContinue)
if ($found.Count -gt 0) { 'SSR-GETCOMMAND: ' + $found[0].Path } else { 'SSR-GETCOMMAND: ' }
