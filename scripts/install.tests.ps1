<#
.SYNOPSIS
    Fast local tests for scripts/install.ps1 against a local HttpListener.

.DESCRIPTION
    Builds the Release Artifact with `go run ./scripts/release-windows
    assemble-zip` from a real sesame-street-reader.exe (built with
    -X .../cmd.version=<Version>) and a fake uv.exe
    (scripts/install-tests/fakeuv), serves it from a System.Net.HttpListener
    in the release layout (<base>/latest redirects to <base>/tag/vX.Y.Z;
    assets under <base>/download/vX.Y.Z/), and runs install.ps1 with -BaseUrl
    in child pwsh processes (scripts/install-tests/runner.ps1).

    Every run gets its own LOCALAPPDATA, APPDATA, USERPROFILE, PATH and
    working directory. The user PATH goes to a throwaway HKCU subkey through
    the SSR_INSTALL_TEST_USER_ENV_KEY seam, so the real HKCU\Environment is
    never written; the suite checks that at the end. Nothing downloads the
    Sidecar.

    Windows only. Requires Go on PATH.

        pwsh -NoProfile -File scripts/install.tests.ps1 -Exe <sesame-street-reader.exe> -FakeUv <fakeuv.exe> -Version 1.2.3

    Exits 1 on any assertion failure.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Exe,
    [Parameter(Mandatory = $true)][string]$FakeUv,
    [Parameter(Mandatory = $true)][string]$Version
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version 3.0

if (-not $IsWindows) {
    Write-Error 'install.tests.ps1 runs on Windows only.'
    exit 1
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$installScript = Join-Path $PSScriptRoot 'install.ps1'
$runner = Join-Path $PSScriptRoot 'install-tests\runner.ps1'
$Exe = (Resolve-Path $Exe).Path
$FakeUv = (Resolve-Path $FakeUv).Path
$Version = $Version.TrimStart('v')
$tag = "v$Version"
$zipName = 'sesame-street-reader_windows_amd64.zip'
$pwsh = (Get-Process -Id $PID).Path
$winPs = Join-Path $env:SystemRoot 'System32\WindowsPowerShell\v1.0\powershell.exe'
$runId = [guid]::NewGuid().ToString('N')
$work = Join-Path ([IO.Path]::GetTempPath()) "ssr-install-tests-$runId"
$regRoot = "Software\ssr-install-tests\$runId"
$failures = [Collections.Generic.List[string]]::new()
$script:currentCase = ''
$lockers = [Collections.Generic.List[Diagnostics.Process]]::new()
$isAdmin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
$releaseFiles = @('sesame-street-reader.exe', 'LICENSE', 'NOTICE', 'uv\uv.exe', 'uv\LICENSE-MIT', 'uv\LICENSE-APACHE')
$elevationPattern = '*running as Administrator*'

function Assert-True([bool]$Condition, [string]$Message) {
    if (-not $Condition) { $failures.Add("[$script:currentCase] $Message") }
}

function Invoke-TestCase([string]$Name, [scriptblock]$Body) {
    $script:currentCase = $Name
    Write-Host "--- $Name"
    try {
        & $Body
    } catch {
        $failures.Add("[$Name] error: $_ $($_.ScriptStackTrace)")
    }
}

# --- Real user PATH guard ----------------------------------------------------

function Get-RealUserPath {
    $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $false)
    if ($null -eq $key) { return '' }
    try { return [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames) } finally { $key.Dispose() }
}
$realUserPathBefore = Get-RealUserPath

# --- Case contexts -------------------------------------------------------------

$contexts = @{}
function Get-Context([string]$Name) {
    if ($contexts.ContainsKey($Name)) { return $contexts[$Name] }
    $root = Join-Path $work "cases\$Name"
    $ctx = [pscustomobject]@{
        Name       = $Name
        Root       = $root
        Local      = Join-Path $root 'local'
        Roaming    = Join-Path $root 'roaming'
        Profile    = Join-Path $root 'profile'
        Cwd        = Join-Path $root 'cwd'
        RegKey     = "$regRoot\$Name"
        UvLog      = Join-Path $root 'fakeuv.log'
        DefaultDir = Join-Path $root 'local\Programs\sesame-street-reader'
    }
    foreach ($d in @($ctx.Local, $ctx.Roaming, $ctx.Profile, $ctx.Cwd)) { $null = New-Item -ItemType Directory -Force -Path $d }
    $contexts[$Name] = $ctx
    return $ctx
}

function Get-TestUserPath($Ctx) {
    $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey($Ctx.RegKey, $false)
    if ($null -eq $key) { return [pscustomobject]@{ Value = ''; Kind = $null } }
    try {
        $value = $key.GetValue('Path', $null, [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
        if ($null -eq $value) { return [pscustomobject]@{ Value = ''; Kind = $null } }
        return [pscustomobject]@{ Value = [string]$value; Kind = $key.GetValueKind('Path') }
    } finally { $key.Dispose() }
}

function Set-TestUserPath($Ctx, [string]$Value) {
    $key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey($Ctx.RegKey)
    try { $key.SetValue('Path', $Value, [Microsoft.Win32.RegistryValueKind]::ExpandString) } finally { $key.Dispose() }
}

function Get-PathEntries([string]$PathList) {
    return @($PathList -split ';' | Where-Object { $_ -ne '' })
}

function Test-SameDir([string]$A, [string]$B) {
    return [string]::Equals($A.TrimEnd('\'), $B.TrimEnd('\'), [StringComparison]::OrdinalIgnoreCase)
}

function Get-MatchingEntryCount([string]$PathList, [string]$Dir) {
    return @(Get-PathEntries $PathList | Where-Object { Test-SameDir $_ $Dir }).Count
}

function Test-HasUvEntry([string]$PathList) {
    return @(Get-PathEntries $PathList | Where-Object { $_.TrimEnd('\') -match '\\uv$' }).Count -gt 0
}

# Sets process variables and the working folder for Body, then restores them.
# PowerShell starts native processes (and Start-Process) in the current
# FileSystem location, so Push-Location is what gives child processes Cwd.
function Invoke-WithEnvironment([hashtable]$Vars, [string]$Cwd, [scriptblock]$Body) {
    $saved = @{}
    foreach ($k in $Vars.Keys) { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }
    $pushed = $false
    try {
        foreach ($k in $Vars.Keys) { [Environment]::SetEnvironmentVariable($k, $Vars[$k]) }
        if ($Cwd) {
            Push-Location -LiteralPath $Cwd
            $pushed = $true
        }
        & $Body
    } finally {
        if ($pushed) { Pop-Location }
        foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) }
    }
}

function Get-CaseEnvironment($Ctx, [hashtable]$ExtraEnv, [string[]]$PathPrefix) {
    $basePath = @("$env:SystemRoot\System32", $env:SystemRoot, "$env:SystemRoot\System32\WindowsPowerShell\v1.0")
    $vars = @{
        LOCALAPPDATA                  = $Ctx.Local
        APPDATA                       = $Ctx.Roaming
        USERPROFILE                   = $Ctx.Profile
        XDG_DATA_HOME                 = $null
        XDG_CACHE_HOME                = $null
        XDG_CONFIG_HOME               = $null
        UV_CACHE_DIR                  = $null
        SESAME_SIDECAR_PYTHON         = $null
        SESAME_MODEL_CACHE            = $null
        SSR_INSTALL_TEST_USER_ENV_KEY = $Ctx.RegKey
        SSR_INSTALL_TEST_ARCH         = $null
        SSR_INSTALL_TEST_OSBUILD      = $null
        SSR_FAKE_UV_EXIT              = $null
        SSR_FAKE_UV_SLEEP             = $null
        SSR_FAKE_UV_CREATE_VENV       = $null
        SSR_FAKE_UV_LOG               = $Ctx.UvLog
        PATH                          = (@($PathPrefix) + $basePath) -join ';'
    }
    foreach ($k in $ExtraEnv.Keys) { $vars[$k] = $ExtraEnv[$k] }
    return $vars
}

# Runs install.ps1 in a child process and parses runner.ps1's output.
function Invoke-Installer {
    param(
        $Ctx,
        [hashtable]$Params = @{},
        [hashtable]$ExtraEnv = @{},
        [string[]]$PathPrefix = @(),
        [ValidateSet('ScriptBlock', 'Iex', 'WindowsPowerShell')][string]$Mode = 'ScriptBlock'
    )
    $argsFile = Join-Path $Ctx.Root ('args-' + [guid]::NewGuid().ToString('N') + '.json')
    ($Params | ConvertTo-Json -Depth 3) | Set-Content -LiteralPath $argsFile -Encoding ascii
    $vars = Get-CaseEnvironment $Ctx $ExtraEnv $PathPrefix
    $host_ = $pwsh
    $runMode = $Mode
    if ($Mode -eq 'WindowsPowerShell') {
        $host_ = $winPs
        $runMode = 'ScriptBlock'
        $vars['PSModulePath'] = $null
    }
    $lines = Invoke-WithEnvironment $vars $Ctx.Cwd {
        $ErrorActionPreference = 'Continue'
        @(& $host_ -NoProfile -NonInteractive -ExecutionPolicy Bypass -File $runner -Script $installScript -ArgsFile $argsFile -Mode $runMode 2>&1 | ForEach-Object { "$_" })
    }
    $lines = @($lines)
    $result = @($lines | Where-Object { $_ -like 'SSR-RESULT: *' } | Select-Object -Last 1)
    $resultText = if ($result.Count -gt 0) { $result[0].Substring('SSR-RESULT: '.Length) } else { '<no result line>' }
    $marker = {
        param([string]$Prefix)
        $m = @($lines | Where-Object { $_ -like "${Prefix}*" } | Select-Object -Last 1)
        if ($m.Count -gt 0) { $m[0].Substring($Prefix.Length) } else { $null }
    }
    $warnings = @($lines | Where-Object { $_ -like 'WARNING: *' } | ForEach-Object { $_.Substring('WARNING: '.Length) })
    $r = [pscustomobject]@{
        Lines       = $lines
        Text        = $lines -join "`n"
        Ok          = $resultText -eq 'ok'
        Threw       = $resultText -like 'threw: *'
        Message     = $resultText
        Warnings    = $warnings
        Other       = @($warnings | Where-Object { $_ -notlike $elevationPattern })
        Elevation   = @($warnings | Where-Object { $_ -like $elevationPattern })
        Eap         = & $marker 'SSR-EAP: '
        EnvPath     = & $marker 'SSR-ENVPATH: '
        Cwd         = & $marker 'SSR-CWD: '
        GetCommand  = & $marker 'SSR-GETCOMMAND: '
    }
    Write-Host ($r.Lines | ForEach-Object { "    | $_" } | Out-String).TrimEnd()
    return $r
}

function Assert-Ok($R, [string]$What) {
    Assert-True $R.Ok "${What}: expected success, got: $($R.Message)"
}

function Assert-Threw($R, [string]$Pattern, [string]$What) {
    Assert-True $R.Threw "${What}: expected a throw, got: $($R.Message)"
    Assert-True ($R.Message -like $Pattern) "${What}: throw message '$($R.Message)' does not match '$Pattern'"
}

function Assert-NoOtherWarnings($R, [string]$What) {
    Assert-True ($R.Other.Count -eq 0) "${What}: unexpected warnings: $($R.Other -join ' | ')"
}

function Assert-ElevationWarning($R, $Ctx, [string]$What) {
    if ($isAdmin) {
        Assert-True ($R.Elevation.Count -eq 1) "${What}: expected one elevation warning (running elevated), got $($R.Elevation.Count)"
        Assert-True ((($R.Elevation -join ' ')) -like "*$($Ctx.Profile)*") "${What}: elevation warning does not name the profile $($Ctx.Profile): $($R.Elevation -join ' | ')"
    } else {
        Assert-True ($R.Elevation.Count -eq 0) "${What}: elevation warning while not elevated"
    }
}

function Assert-Installed([string]$Dir, [string]$What) {
    foreach ($rel in $releaseFiles) {
        Assert-True (Test-Path -LiteralPath (Join-Path $Dir $rel) -PathType Leaf) "${What}: missing $rel in $Dir"
    }
    if (Test-Path -LiteralPath (Join-Path $Dir 'sesame-street-reader.exe')) {
        Assert-True ((Get-FileHash (Join-Path $Dir 'sesame-street-reader.exe')).Hash -eq $exeHash) "${What}: installed sesame-street-reader.exe differs from -Exe"
        Assert-True ((Get-FileHash (Join-Path $Dir 'uv\uv.exe')).Hash -eq $fakeUvHash) "${What}: installed uv\uv.exe differs from -FakeUv"
    }
}

function Get-OldFiles([string]$Dir) {
    $all = @()
    foreach ($d in @($Dir, (Join-Path $Dir 'uv'))) {
        if (Test-Path -LiteralPath $d) { $all += @(Get-ChildItem -LiteralPath $d -File -Force | Where-Object { $_.Name -like '*.old' }) }
    }
    return , $all
}

function New-File([string]$Path, [string]$Content = 'x') {
    $null = New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Path)
    Set-Content -LiteralPath $Path -Value $Content -NoNewline
}

function Get-RequestsSince([int]$Mark) {
    $all = @($state.Requests.ToArray())
    if ($all.Count -le $Mark) { return , @() }
    return , @($all[$Mark..($all.Count - 1)])
}

# Starts `sesame-street-reader sidecar install` from Dir with a fake uv that
# sleeps, so both Dir\sesame-street-reader.exe and Dir\uv\uv.exe stay running
# (locked). Waits until uv has started.
function Start-Locker($Ctx, [string]$Dir) {
    $log = Join-Path $Ctx.Root ('locker-' + [guid]::NewGuid().ToString('N') + '.log')
    # Each locker gets its own Sidecar root. One root allows one install at a
    # time, and a case may run two lockers at once.
    $data = Join-Path $Ctx.Root ('locker-data-' + [guid]::NewGuid().ToString('N'))
    $vars = Get-CaseEnvironment $Ctx @{ SSR_FAKE_UV_SLEEP = '300'; SSR_FAKE_UV_LOG = $log; XDG_DATA_HOME = $data } @()
    $proc = Invoke-WithEnvironment $vars $Ctx.Cwd {
        Start-Process -FilePath (Join-Path $Dir 'sesame-street-reader.exe') -ArgumentList 'sidecar', 'install' -PassThru -NoNewWindow `
            -RedirectStandardOutput "$log.out" -RedirectStandardError "$log.err"
    }
    $lockers.Add($proc)
    $deadline = [DateTime]::UtcNow.AddSeconds(30)
    while (-not (Test-Path -LiteralPath $log) -and [DateTime]::UtcNow -lt $deadline) { Start-Sleep -Milliseconds 200 }
    if (-not (Test-Path -LiteralPath $log)) { throw "locker from $Dir never started uv" }
}

function Stop-Lockers {
    foreach ($p in $lockers) { try { if (-not $p.HasExited) { $p.Kill($true) } } catch { $null = $_ } }
    foreach ($p in @(Get-Process | Where-Object { $_.Path -and $_.Path.StartsWith($work, [StringComparison]::OrdinalIgnoreCase) })) {
        try { $p.Kill(); $null = $p.WaitForExit(10000) } catch { $null = $_ }
    }
    foreach ($p in $lockers) { try { $null = $p.WaitForExit(10000) } catch { $null = $_ } }
    $lockers.Clear()
    Start-Sleep -Milliseconds 500
}

# --- HttpListener --------------------------------------------------------------

$state = [hashtable]::Synchronized(@{
        Routes   = [hashtable]::Synchronized(@{})
        Requests = [Collections.ArrayList]::Synchronized([Collections.ArrayList]::new())
    })
$listener = $null
$serverPs = $null

function Start-ReleaseServer {
    for ($attempt = 0; $attempt -lt 10; $attempt++) {
        $probe = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0)
        $probe.Start()
        $port = ([Net.IPEndPoint]$probe.LocalEndpoint).Port
        $probe.Stop()
        $l = [Net.HttpListener]::new()
        $l.Prefixes.Add("http://localhost:$port/")
        try {
            $l.Start()
        } catch {
            $l.Close()
            continue
        }
        $ps = [powershell]::Create()
        $null = $ps.AddScript({
                param($Listener, $State)
                while ($Listener.IsListening) {
                    try { $ctx = $Listener.GetContext() } catch { break }
                    $path = $ctx.Request.Url.AbsolutePath
                    [void]$State.Requests.Add($path)
                    $route = $State.Routes[$path]
                    $resp = $ctx.Response
                    try {
                        if ($null -eq $route) {
                            $resp.StatusCode = 404
                        } elseif ($route.ContainsKey('Location')) {
                            $resp.StatusCode = 302
                            $resp.RedirectLocation = $route.Location
                        } else {
                            $resp.StatusCode = 200
                            $resp.ContentType = 'application/octet-stream'
                            $resp.ContentLength64 = $route.Body.Length
                            $resp.OutputStream.Write($route.Body, 0, $route.Body.Length)
                        }
                    } catch {
                        $null = $_
                    } finally {
                        $resp.Close()
                    }
                }
            }).AddArgument($l).AddArgument($state)
        $null = $ps.BeginInvoke()
        $script:listener = $l
        $script:serverPs = $ps
        return "http://localhost:$port/releases"
    }
    throw 'could not start the HttpListener'
}

function Set-Release([string]$Base, [string]$ReleaseTag, [byte[]]$Zip, [byte[]]$Sha) {
    $prefix = ([Uri]$Base).AbsolutePath
    $state.Routes["$prefix/download/$ReleaseTag/$zipName"] = @{ Body = $Zip }
    $state.Routes["$prefix/download/$ReleaseTag/$zipName.sha256"] = @{ Body = $Sha }
}

# --- Suite ---------------------------------------------------------------------

$exitCode = 0
try {
    $null = New-Item -ItemType Directory -Force -Path $work
    $exeHash = (Get-FileHash $Exe).Hash
    $fakeUvHash = (Get-FileHash $FakeUv).Hash

    # Static checks: no exit, no #Requires, parses cleanly.
    $script:currentCase = 'static'
    $tokens = $null
    $parseErrors = $null
    $ast = [Management.Automation.Language.Parser]::ParseFile($installScript, [ref]$tokens, [ref]$parseErrors)
    Assert-True ($parseErrors.Count -eq 0) "install.ps1 has parse errors: $($parseErrors -join ' | ')"
    Assert-True ($null -eq $ast.ScriptRequirements) 'install.ps1 has a #Requires line (fails under iex)'
    $exits = @($ast.FindAll({ param($n) $n -is [Management.Automation.Language.ExitStatementAst] }, $true))
    Assert-True ($exits.Count -eq 0) "install.ps1 calls exit ($($exits.Count) times; closes an iex host)"
    $nonAscii = [regex]::Matches((Get-Content -Raw $installScript), '[^\x00-\x7F]').Count
    Assert-True ($nonAscii -eq 0) "install.ps1 has $nonAscii non-ASCII characters (Windows PowerShell misreads them)"

    # Assemble the Release Artifact exactly as release.yml does.
    $dist = Join-Path $work 'dist'
    $savedGo = @{ GOWORK = $env:GOWORK; GOFLAGS = $env:GOFLAGS }
    Push-Location $repoRoot
    try {
        $env:GOWORK = 'off'
        $env:GOFLAGS = ''
        & go run ./scripts/release-windows assemble-zip --exe $Exe --uv-exe $FakeUv --out $dist --root $repoRoot
        if ($LASTEXITCODE -ne 0) { throw "assemble-zip failed with exit code $LASTEXITCODE" }
    } finally {
        Pop-Location
        foreach ($k in $savedGo.Keys) { [Environment]::SetEnvironmentVariable($k, $savedGo[$k]) }
    }
    $zipBytes = [IO.File]::ReadAllBytes((Join-Path $dist $zipName))
    $shaText = [IO.File]::ReadAllText((Join-Path $dist "$zipName.sha256"))
    $shaBytes = [Text.Encoding]::ASCII.GetBytes($shaText)
    $realHash = $shaText.Substring(0, 64)
    $flipped = $(if ($realHash[0] -eq '0') { '1' } else { '0' }) + $realHash.Substring(1)
    $tamperedSha = [Text.Encoding]::ASCII.GetBytes($shaText.Replace($realHash, $flipped))

    $base = Start-ReleaseServer
    $basePath = ([Uri]$base).AbsolutePath
    $state.Routes["$basePath/latest"] = @{ Location = "$base/tag/$tag" }
    Set-Release $base $tag $zipBytes $shaBytes
    Set-Release $base 'v8.8.8' $zipBytes $tamperedSha   # tampered .sha256
    Set-Release $base 'v9.9.9' $zipBytes $shaBytes      # zip holds $Version, not 9.9.9

    Invoke-TestCase 'preflight' {
        $ctx = Get-Context 'preflight'
        $mark = $state.Requests.Count

        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; NoSidecar = $true } -Mode WindowsPowerShell
        Assert-Threw $r '*PowerShell 7 or later*' 'Windows PowerShell 5.1'

        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; NoSidecar = $true } -ExtraEnv @{ SSR_INSTALL_TEST_ARCH = 'Arm64' }
        Assert-Threw $r '*x64 (AMD64) only*Arm64*' 'non-AMD64'

        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; NoSidecar = $true } -ExtraEnv @{ SSR_INSTALL_TEST_OSBUILD = '17762' }
        Assert-Threw $r '*build 17763*build 17762*' 'Windows build below 17763'

        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = '1.2' }
        Assert-Threw $r "*-Version must be latest, vX.Y.Z or X.Y.Z*" 'malformed -Version'

        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true; NoSidecar = $true }
        Assert-Threw $r '*Parameter set cannot be resolved*' '-Uninstall with -NoSidecar'

        # irm | iex: no parameters, the Install set by default. An unset
        # LOCALAPPDATA throws before any download; the host survives (no exit)
        # and the caller's $ErrorActionPreference is untouched.
        $r = Invoke-Installer $ctx -Mode Iex -ExtraEnv @{ LOCALAPPDATA = '' }
        Assert-Threw $r '*LOCALAPPDATA is not set to an absolute path*' 'iex with no LOCALAPPDATA'
        Assert-True ($r.Eap -eq 'Continue') "iex leaked `$ErrorActionPreference = '$($r.Eap)' into the caller"

        Assert-True ((Get-RequestsSince $mark).Count -eq 0) "preflight failures made requests: $((Get-RequestsSince $mark) -join ', ')"
        Assert-True (-not (Test-Path $ctx.DefaultDir)) 'preflight failures created the install folder'
    }

    Invoke-TestCase 'tampered-sha256' {
        $ctx = Get-Context 'tampered'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = 'v8.8.8'; NoSidecar = $true }
        Assert-Threw $r '*SHA-256 mismatch*Nothing was installed*' 'tampered .sha256'
        Assert-True (-not (Test-Path (Join-Path $ctx.DefaultDir 'sesame-street-reader.exe'))) 'tampered .sha256 still installed the exe'
        Assert-True ((Get-TestUserPath $ctx).Value -eq '') 'tampered .sha256 still changed the user PATH'
    }

    Invoke-TestCase 'version-mismatch' {
        $ctx = Get-Context 'mismatch'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = '9.9.9'; NoSidecar = $true }
        Assert-Threw $r "*not 'sesame-street-reader version 9.9.9'*" '--version mismatch'
        Assert-True ((Get-TestUserPath $ctx).Value -eq '') 'failed version check left the user PATH entry'
        Assert-True ($r.Message -like '*The new executables were removed.*') "fresh-install failure does not say the exes were removed: $($r.Message)"
        Assert-True (-not (Test-Path (Join-Path $ctx.DefaultDir 'sesame-street-reader.exe'))) 'failed version check left an unusable sesame-street-reader.exe'
        Assert-True (-not (Test-Path (Join-Path $ctx.DefaultDir 'uv\uv.exe'))) 'failed version check left the new uv.exe'
    }

    Invoke-TestCase 'version-mismatch-upgrade-restores-previous' {
        $ctx = Get-Context 'mismatch-upgrade'
        $dir = Join-Path $ctx.Root 'app'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; InstallDir = $dir; NoSidecar = $true }
        Assert-Ok $r 'first install'
        $pathBefore = (Get-TestUserPath $ctx).Value

        # The v9.9.9 zip holds an exe that reports $Version, so its check fails.
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = '9.9.9'; InstallDir = $dir; NoSidecar = $true }
        Assert-Threw $r "*not 'sesame-street-reader version 9.9.9'*The previous files were restored.*" 'failed version check on upgrade'
        Assert-Installed $dir 'after the failed upgrade'
        Assert-True ((Get-OldFiles $dir).Count -eq 0) "failed upgrade left *.old files: $((Get-OldFiles $dir) -join ', ')"
        Assert-True ((Get-TestUserPath $ctx).Value -eq $pathBefore) 'failed upgrade changed the user PATH'

        # The restored install still runs and still upgrades.
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; InstallDir = $dir; NoSidecar = $true }
        Assert-Ok $r 'install after the failed upgrade'
        Assert-True ($r.Lines -contains "sesame-street-reader version $Version") 'restored exe does not run'
    }

    Invoke-TestCase 'install-latest-nosidecar-path' {
        $ctx = Get-Context 'main'
        $dir = $ctx.DefaultDir
        $seed = 'C:\ssr-test-existing;%SystemRoot%\ssr-test-unexpanded'
        Set-TestUserPath $ctx $seed
        $mark = $state.Requests.Count

        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; NoSidecar = $true }
        Assert-Ok $r 'latest install'
        Assert-True ($r.Text -like "*Installing $tag*") "no 'Installing $tag' line"
        Assert-True ($r.Text -like "*sesame-street-reader version $Version*") 'no --version line'
        $reqs = Get-RequestsSince $mark
        Assert-True (@($reqs | Where-Object { $_ -eq "$basePath/latest" }).Count -eq 1) "expected one /latest request, got: $($reqs -join ', ')"
        Assert-True ($reqs -contains "$basePath/download/$tag/$zipName") "zip not fetched from the resolved tag: $($reqs -join ', ')"
        Assert-True ($reqs -contains "$basePath/download/$tag/$zipName.sha256") ".sha256 not fetched from the resolved tag: $($reqs -join ', ')"
        Assert-True ($reqs.Count -eq 3) "expected exactly 3 requests, got: $($reqs -join ', ')"
        Assert-Installed $dir 'latest install'
        Assert-True ((Get-OldFiles $dir).Count -eq 0) 'fresh install left *.old files'
        Assert-NoOtherWarnings $r 'latest install'
        Assert-ElevationWarning $r $ctx 'latest install'
        Assert-True (-not (Test-Path $ctx.UvLog)) '-NoSidecar still ran uv'

        $user = Get-TestUserPath $ctx
        Assert-True ($user.Value -eq "$seed;$dir") "user PATH is '$($user.Value)', want '$seed;$dir'"
        Assert-True ($user.Kind -eq [Microsoft.Win32.RegistryValueKind]::ExpandString) "user PATH kind is $($user.Kind), want ExpandString"
        Assert-True (-not (Test-HasUvEntry $user.Value)) "user PATH has a uv\ entry: $($user.Value)"
        Assert-True ((Get-MatchingEntryCount $r.EnvPath $dir) -eq 1) "session `$env:Path lacks $dir once: $($r.EnvPath)"
        Assert-True (-not (Test-HasUvEntry $r.EnvPath)) "session `$env:Path has a uv\ entry: $($r.EnvPath)"
        Assert-True ($r.GetCommand -eq (Join-Path $dir 'sesame-street-reader.exe')) "Get-Command resolved '$($r.GetCommand)' in the same session"

        # Re-run with X.Y.Z: no /latest request, PATH unchanged.
        $mark = $state.Requests.Count
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $Version; NoSidecar = $true }
        Assert-Ok $r 'pinned X.Y.Z re-install'
        Assert-True ($r.Text -like "*Installing $tag*") 'X.Y.Z not normalized to vX.Y.Z'
        Assert-True (@((Get-RequestsSince $mark) | Where-Object { $_ -like '*/latest' }).Count -eq 0) 'pinned version still resolved /latest'
        Assert-True ((Get-TestUserPath $ctx).Value -eq "$seed;$dir") "re-install changed the user PATH: $((Get-TestUserPath $ctx).Value)"
        Assert-True ((Get-MatchingEntryCount $r.EnvPath $dir) -eq 1) "re-install duplicated $dir in `$env:Path"

        # Case- and trailing-slash-insensitive match: no duplicate.
        $variant = "$seed;$($dir.ToUpperInvariant())\"
        Set-TestUserPath $ctx $variant
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; NoSidecar = $true }
        Assert-Ok $r 'vX.Y.Z re-install'
        Assert-True ((Get-TestUserPath $ctx).Value -eq $variant) "variant-cased entry was duplicated: $((Get-TestUserPath $ctx).Value)"
    }

    # Uninstall must hand back the user PATH byte-for-byte, trailing ';' included.
    Invoke-TestCase 'uninstall-restores-user-path-bytes' {
        $ctx = Get-Context 'trailing'
        $seed = 'C:\ssr-test-trail;'
        Set-TestUserPath $ctx $seed
        $dir = $ctx.DefaultDir
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; NoSidecar = $true }
        Assert-Ok $r 'install over a trailing-separator PATH'
        Assert-True ((Get-MatchingEntryCount (Get-TestUserPath $ctx).Value $dir) -eq 1) "install did not add $dir once: $((Get-TestUserPath $ctx).Value)"
        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true }
        Assert-Ok $r 'uninstall'
        Assert-True ((Get-TestUserPath $ctx).Value -ceq $seed) "uninstall left the user PATH as '$((Get-TestUserPath $ctx).Value)', want '$seed'"
    }

    # The post-release smoke workflow's call: -Version vX.Y.Z -InstallDir <dir>.
    Invoke-TestCase 'install-custom-dir-session-path' {
        $ctx = Get-Context 'custom'
        $dir = Join-Path $ctx.Root 'custom install'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; InstallDir = $dir; NoSidecar = $true }
        Assert-Ok $r 'custom -InstallDir'
        Assert-Installed $dir 'custom -InstallDir'
        Assert-True (-not (Test-Path $ctx.DefaultDir)) 'custom -InstallDir also used the default folder'
        $user = (Get-TestUserPath $ctx).Value
        Assert-True ((Get-MatchingEntryCount $user $dir) -eq 1) "user PATH lacks $dir`: $user"
        Assert-True ((Get-MatchingEntryCount $user (Join-Path $dir 'uv')) -eq 0) "user PATH has $dir\uv: $user"
        Assert-True ((Get-MatchingEntryCount $r.EnvPath $dir) -eq 1) "session `$env:Path lacks $dir`: $($r.EnvPath)"
        Assert-True ((Get-MatchingEntryCount $r.EnvPath (Join-Path $dir 'uv')) -eq 0) "session `$env:Path has $dir\uv"
        Assert-True ($r.GetCommand -eq (Join-Path $dir 'sesame-street-reader.exe')) "Get-Command sesame-street-reader resolved '$($r.GetCommand)' after the scriptblock call"
    }

    Invoke-TestCase 'sidecar-install-fails' {
        $ctx = Get-Context 'sidecar-fail'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag } -ExtraEnv @{ SSR_FAKE_UV_EXIT = '3' }
        Assert-Ok $r 'failing sidecar install must finish cleanly'
        Assert-Installed $ctx.DefaultDir 'failing sidecar install'
        $warn = $r.Other -join "`n"
        Assert-True ($warn -like '*Sidecar setup failed (exit code 1)*') "no failure warning with exit code: $warn"
        Assert-True ($warn -like '*retry with: sesame-street-reader sidecar install*') "no rerun command: $warn"
        Assert-True ($warn -like '*6 Cognitive Load Metrics report unavailable*7 pure-Go metrics work now*') "no 6/7 metrics note: $warn"
        $log = if (Test-Path $ctx.UvLog) { Get-Content -Raw $ctx.UvLog } else { '' }
        Assert-True ($log -like '*sync --locked --no-dev --project*') "sidecar install did not run uv sync: '$log'"
    }

    Invoke-TestCase 'sidecar-install-succeeds' {
        $ctx = Get-Context 'sidecar-ok'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag } -ExtraEnv @{ SSR_FAKE_UV_CREATE_VENV = '1' }
        Assert-Ok $r 'successful sidecar install'
        Assert-NoOtherWarnings $r 'successful sidecar install'
        Assert-True ($r.Text -like '*Installed sidecar:*') 'sidecar install did not report success'
        Assert-True (Test-Path (Join-Path $ctx.Local 'sesame-street-reader\sidecar\.venv\Scripts\python.exe')) 'Sidecar venv not created under %LOCALAPPDATA%'
    }

    Invoke-TestCase 'shadowing-copy' {
        $ctx = Get-Context 'shadow'
        $shadowDir = Join-Path $ctx.Root 'shadow'
        $null = New-Item -ItemType Directory -Force -Path $shadowDir
        $shadowExe = Join-Path $shadowDir 'sesame-street-reader.exe'
        Copy-Item -LiteralPath $Exe -Destination $shadowExe
        $ours = Join-Path $ctx.DefaultDir 'sesame-street-reader.exe'

        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; NoSidecar = $true } -PathPrefix $shadowDir
        Assert-Ok $r 'install with a shadowing copy'
        $warn = $r.Other -join "`n"
        Assert-True ($r.Other.Count -eq 1) "expected one shadow warning, got: $warn"
        Assert-True ($warn -like "*on PATH: $shadowExe.*This install is $ours.*runs $shadowExe.*") "shadow warning lacks both paths and the winner: $warn"

        # Uninstall while the other copy stays on PATH keeps the Sidecar.
        $marker = Join-Path $ctx.Local 'sesame-street-reader\sidecar\marker.txt'
        $cacheMarker = Join-Path $ctx.Local 'sesame-street-reader\sidecar-script\tunits-abc.py'
        New-File $marker
        New-File $cacheMarker
        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true } -PathPrefix $shadowDir
        Assert-Ok $r 'uninstall with a shadowing copy'
        Assert-True (-not (Test-Path $ours)) 'uninstall left the exe'
        Assert-True (Test-Path $marker) 'uninstall deleted the Sidecar while another copy is on PATH'
        Assert-True (Test-Path $cacheMarker) 'uninstall deleted the script cache while another copy is on PATH'
        Assert-True (($r.Other -join "`n") -like "*still on PATH: $shadowExe*") "no coexistence warning: $($r.Other -join ' | ')"
        Assert-True (Test-Path $shadowExe) 'uninstall touched the other copy'

        # Without the other copy, the next uninstall removes the Sidecar.
        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true }
        Assert-Ok $r 'second uninstall without the shadowing copy'
        Assert-True (-not (Test-Path (Join-Path $ctx.Local 'sesame-street-reader'))) 'Sidecar root kept with no other copy on PATH'
    }

    Invoke-TestCase 'locked-exe-swap-and-sweep' {
        $ctx = Get-Context 'locked'
        $dir = Join-Path $ctx.Root 'app'
        $exePath = Join-Path $dir 'sesame-street-reader.exe'
        $params = @{ BaseUrl = $base; Version = $tag; InstallDir = $dir; NoSidecar = $true }
        try {
            $r = Invoke-Installer $ctx -Params $params
            Assert-Ok $r 'first install'

            # Stale, unlocked .old files are swept; running exes move aside.
            New-File "$exePath.old" 'stale'
            New-File (Join-Path $dir 'uv\uv.exe.old') 'stale'
            Start-Locker $ctx $dir
            $r = Invoke-Installer $ctx -Params $params
            Assert-Ok $r 'upgrade over running exes'
            Assert-Installed $dir 'upgrade over running exes'
            Assert-True ((Get-FileHash "$exePath.old").Hash -eq $exeHash) 'stale sesame-street-reader.exe.old was not swept (or the running exe was not moved to .old)'
            Assert-True ((Get-FileHash (Join-Path $dir 'uv\uv.exe.old')).Hash -eq $fakeUvHash) 'stale uv.exe.old was not swept (or the running uv was not moved to .old)'

            # A locked .old forces <name>.<8hex>.old.
            Start-Locker $ctx $dir
            $r = Invoke-Installer $ctx -Params $params
            Assert-Ok $r 'upgrade with locked .old files'
            Assert-Installed $dir 'upgrade with locked .old files'
            $names = @((Get-OldFiles $dir) | ForEach-Object { $_.Name })
            Assert-True ($names -contains 'sesame-street-reader.exe.old') "locked .old vanished: $($names -join ', ')"
            Assert-True (@($names | Where-Object { $_ -match '^sesame-street-reader\.exe\.[0-9a-f]{8}\.old$' }).Count -eq 1) "no sesame-street-reader.exe.<8hex>.old: $($names -join ', ')"
            Assert-True (@($names | Where-Object { $_ -match '^uv\.exe\.[0-9a-f]{8}\.old$' }).Count -eq 1) "no uv.exe.<8hex>.old: $($names -join ', ')"
            $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; InstallDir = $dir; NoSidecar = $true }
            Assert-True ($r.Lines -contains "sesame-street-reader version $Version") 'installed exe does not run after the swaps'

            # Uninstall names locked files and throws, leaving PATH alone.
            $hexOld = @((Get-OldFiles $dir) | Where-Object { $_.Name -match '^sesame-street-reader\.exe\.[0-9a-f]{8}\.old$' })
            $r = Invoke-Installer $ctx -Params @{ Uninstall = $true; InstallDir = $dir }
            Assert-Threw $r '*Could not delete these files*' 'uninstall with locked files'
            if ($hexOld.Count -gt 0) {
                Assert-True ($r.Message -like "*$($hexOld[0].FullName)*") "locked-file error does not name $($hexOld[0].FullName): $($r.Message)"
            }
            Assert-True ((Get-MatchingEntryCount (Get-TestUserPath $ctx).Value $dir) -eq 1) 'failed uninstall still changed the user PATH'

            # Once nothing runs, the next install sweeps every .old.
            Stop-Lockers
            $r = Invoke-Installer $ctx -Params $params
            Assert-Ok $r 'install after the lockers exit'
            Assert-True ((Get-OldFiles $dir).Count -eq 0) "*.old files survived the sweep: $((Get-OldFiles $dir) -join ', ')"

            $r = Invoke-Installer $ctx -Params @{ Uninstall = $true; InstallDir = $dir }
            Assert-Ok $r 'uninstall after the lockers exit'
            Assert-True (-not (Test-Path $dir)) 'empty install folder not removed'
            Assert-True ((Get-MatchingEntryCount (Get-TestUserPath $ctx).Value $dir) -eq 0) 'uninstall left the user PATH entry'
        } finally {
            Stop-Lockers
        }
    }

    Invoke-TestCase 'swap-rollback' {
        $ctx = Get-Context 'rollback'
        $dir = Join-Path $ctx.Root 'app'
        $uvDir = Join-Path $dir 'uv'
        $params = @{ BaseUrl = $base; Version = $tag; InstallDir = $dir; NoSidecar = $true }
        $r = Invoke-Installer $ctx -Params $params
        Assert-Ok $r 'first install'
        # Mark the "previous version", then block moving uv\uv.exe aside.
        Copy-Item -LiteralPath $FakeUv -Destination (Join-Path $dir 'sesame-street-reader.exe') -Force
        $acl = Get-Acl -LiteralPath $uvDir
        $rule = [Security.AccessControl.FileSystemAccessRule]::new([Security.Principal.WindowsIdentity]::GetCurrent().User, 'CreateFiles', 'Deny')
        $acl.AddAccessRule($rule)
        Set-Acl -LiteralPath $uvDir -AclObject $acl
        try {
            $probe = Join-Path $uvDir 'probe.txt'
            $blocked = $false
            try { [IO.File]::WriteAllText($probe, 'x') } catch { $blocked = $true }
            Assert-True $blocked 'test precondition: the deny ACE did not block creating files in uv\'
            $r = Invoke-Installer $ctx -Params $params
            Assert-Threw $r '*Could not move*uv.exe*previous files were restored*' 'failed swap'
            Assert-True ((Get-FileHash (Join-Path $dir 'sesame-street-reader.exe')).Hash -eq $fakeUvHash) 'previous sesame-street-reader.exe not restored after the failed swap'
            Assert-True ((Get-OldFiles $dir).Count -eq 0) "rollback left *.old files: $((Get-OldFiles $dir) -join ', ')"
        } finally {
            $acl = Get-Acl -LiteralPath $uvDir
            $null = $acl.RemoveAccessRule($rule)
            Set-Acl -LiteralPath $uvDir -AclObject $acl
        }
    }

    Invoke-TestCase 'uninstall-absolute-xdg-shared-dir-appdata' {
        $ctx = Get-Context 'uninstall'
        $dir = $ctx.DefaultDir
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; NoSidecar = $true }
        Assert-Ok $r 'install'

        $xdgData = Join-Path $ctx.Root 'xdg-data'
        $xdgCache = Join-Path $ctx.Root 'xdg-cache'
        $uvCache = Join-Path $ctx.Root 'external-uv-cache'
        New-File (Join-Path $xdgData 'sesame-street-reader\sidecar\marker.txt')
        New-File (Join-Path $xdgData 'other-app\keep.txt')
        New-File (Join-Path $xdgCache 'sesame-street-reader\sidecar-script\tunits-abc.py')
        New-File (Join-Path $uvCache 'keep.txt')
        New-File (Join-Path $ctx.Local 'sesame-street-reader\not-the-sidecar.txt')
        New-File (Join-Path $ctx.Roaming 'sesame-street-reader\preferences.toml')
        New-File (Join-Path $dir 'other-tool.txt')
        New-File (Join-Path $dir 'uv\other-tool.txt')
        New-File (Join-Path $dir 'sesame-street-reader.exe.old')
        New-File (Join-Path $dir 'uv\uv.exe.1234abcd.old')
        Set-TestUserPath $ctx "C:\ssr-test-keep;$dir\;C:\ssr-test-keep2"
        $envVars = @{ XDG_DATA_HOME = $xdgData; XDG_CACHE_HOME = $xdgCache; UV_CACHE_DIR = $uvCache }

        # The session PATH starts with -InstallDir (trailing slash), as in a shell
        # opened after the install; uninstall must strip it from $env:Path too.
        $sessionPrefix = @("$dir\")
        $mark = $state.Requests.Count
        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true } -ExtraEnv $envVars -PathPrefix $sessionPrefix
        Assert-Ok $r 'uninstall'
        foreach ($rel in $releaseFiles) { Assert-True (-not (Test-Path (Join-Path $dir $rel))) "uninstall left $rel" }
        Assert-True ((Get-OldFiles $dir).Count -eq 0) 'uninstall left *.old files'
        Assert-True (Test-Path (Join-Path $dir 'other-tool.txt')) 'uninstall deleted a non-release file in -InstallDir'
        Assert-True (Test-Path (Join-Path $dir 'uv\other-tool.txt')) 'uninstall deleted a non-release file in uv\'
        Assert-True ((Get-TestUserPath $ctx).Value -eq 'C:\ssr-test-keep;C:\ssr-test-keep2') "user PATH after uninstall: '$((Get-TestUserPath $ctx).Value)'"
        Assert-True ((Get-MatchingEntryCount $r.EnvPath $dir) -eq 0) "session `$env:Path still has $dir"
        Assert-True (-not (Test-Path (Join-Path $xdgData 'sesame-street-reader'))) 'Sidecar root under absolute XDG_DATA_HOME not deleted'
        Assert-True (Test-Path (Join-Path $xdgData 'other-app\keep.txt')) 'uninstall touched another app under XDG_DATA_HOME'
        Assert-True (-not (Test-Path (Join-Path $xdgCache 'sesame-street-reader'))) 'script cache under absolute XDG_CACHE_HOME not deleted'
        Assert-True (Test-Path (Join-Path $uvCache 'keep.txt')) 'uninstall deleted the external UV_CACHE_DIR'
        Assert-True (Test-Path (Join-Path $ctx.Local 'sesame-street-reader\not-the-sidecar.txt')) 'uninstall deleted %LOCALAPPDATA%\sesame-street-reader although XDG_DATA_HOME is absolute'
        Assert-True (Test-Path (Join-Path $ctx.Roaming 'sesame-street-reader\preferences.toml')) 'uninstall deleted %APPDATA%\sesame-street-reader'
        Assert-True ($r.Text -like "*$(Join-Path $ctx.Roaming 'sesame-street-reader')*") 'uninstall did not print the %APPDATA% path'
        Assert-NoOtherWarnings $r 'uninstall'
        Assert-ElevationWarning $r $ctx 'uninstall'

        # Idempotent: a second run is a clean no-op.
        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true } -ExtraEnv $envVars -PathPrefix $sessionPrefix
        Assert-Ok $r 'second uninstall'
        Assert-True ((Get-MatchingEntryCount $r.EnvPath $dir) -eq 0) "second uninstall: session `$env:Path still has $dir"
        Assert-True ((Get-TestUserPath $ctx).Value -eq 'C:\ssr-test-keep;C:\ssr-test-keep2') 'second uninstall changed the user PATH'
        Assert-True (Test-Path (Join-Path $dir 'other-tool.txt')) 'second uninstall deleted a non-release file'
        Assert-True (Test-Path (Join-Path $ctx.Roaming 'sesame-street-reader\preferences.toml')) 'second uninstall deleted %APPDATA%\sesame-street-reader'
        Assert-True ((Get-RequestsSince $mark).Count -eq 0) "uninstall made network requests: $((Get-RequestsSince $mark) -join ', ')"
    }

    Invoke-TestCase 'uninstall-relative-xdg' {
        $ctx = Get-Context 'relative'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; NoSidecar = $true }
        Assert-Ok $r 'install'
        New-File (Join-Path $ctx.Local 'sesame-street-reader\sidecar\marker.txt')
        New-File (Join-Path $ctx.Local 'sesame-street-reader\sidecar-script\tunits-abc.py')
        New-File (Join-Path $ctx.Cwd 'relative-data\sesame-street-reader\keep.txt')
        New-File (Join-Path $ctx.Cwd 'relative-cache\sesame-street-reader\sidecar-script\keep.py')
        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true } -ExtraEnv @{ XDG_DATA_HOME = 'relative-data'; XDG_CACHE_HOME = 'relative-cache'; XDG_CONFIG_HOME = 'relative-config' }
        Assert-Ok $r 'uninstall'
        Assert-True ($r.Text -like "*Preferences and Vocabulary in $(Join-Path $ctx.Roaming 'sesame-street-reader').*") 'relative XDG_CONFIG_HOME: uninstall did not print the %APPDATA% config path'
        Assert-True (Test-SameDir ([string]$r.Cwd) $ctx.Cwd) "installer ran in '$($r.Cwd)', not the relative base $($ctx.Cwd)"
        Assert-True (-not (Test-Path (Join-Path $ctx.Local 'sesame-street-reader'))) 'relative XDG_DATA_HOME: %LOCALAPPDATA% Sidecar root not deleted'
        Assert-True (Test-Path (Join-Path $ctx.Cwd 'relative-data\sesame-street-reader\keep.txt')) 'relative XDG_DATA_HOME was used'
        Assert-True (Test-Path (Join-Path $ctx.Cwd 'relative-cache\sesame-street-reader\sidecar-script\keep.py')) 'relative XDG_CACHE_HOME was used'
        Assert-True (-not (Test-Path $ctx.DefaultDir)) 'empty install folder not removed'
        Assert-True (Test-Path (Join-Path $ctx.Local 'Programs')) 'uninstall removed the parent of -InstallDir'
    }

    Invoke-TestCase 'uninstall-keep-sidecar' {
        $ctx = Get-Context 'keep'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; NoSidecar = $true }
        Assert-Ok $r 'install'
        $marker = Join-Path $ctx.Local 'sesame-street-reader\sidecar\marker.txt'
        $cacheMarker = Join-Path $ctx.Local 'sesame-street-reader\sidecar-script\tunits-abc.py'
        New-File $marker
        New-File $cacheMarker
        $xdgConfig = Join-Path $ctx.Root 'xdg-config'
        New-File (Join-Path $xdgConfig 'sesame-street-reader\preferences.toml')
        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true; KeepSidecar = $true } -ExtraEnv @{ XDG_CONFIG_HOME = $xdgConfig }
        Assert-Ok $r 'uninstall -KeepSidecar'
        Assert-True (-not (Test-Path (Join-Path $ctx.DefaultDir 'sesame-street-reader.exe'))) '-KeepSidecar left the exe'
        Assert-True (Test-Path $marker) '-KeepSidecar deleted the Sidecar'
        Assert-True (Test-Path $cacheMarker) '-KeepSidecar deleted the script cache'
        Assert-True ($r.Text -like '*-KeepSidecar*') 'no -KeepSidecar note'
        Assert-True (Test-Path (Join-Path $xdgConfig 'sesame-street-reader\preferences.toml')) 'uninstall deleted the XDG_CONFIG_HOME config'
        Assert-True ($r.Text -like "*Preferences and Vocabulary in $(Join-Path $xdgConfig 'sesame-street-reader').*") 'absolute XDG_CONFIG_HOME: uninstall did not print that config path'
        Assert-True ($r.Text -notlike "*$(Join-Path $ctx.Roaming 'sesame-street-reader')*") 'absolute XDG_CONFIG_HOME: uninstall still printed the %APPDATA% path'
    }

    Invoke-TestCase 'uninstall-installdir-overlaps-sidecar' {
        # -InstallDir inside the Sidecar root: the root holds user files too.
        $ctx = Get-Context 'overlap-inside'
        $root = Join-Path $ctx.Local 'sesame-street-reader'
        $dir = Join-Path $root 'bin'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; InstallDir = $dir; NoSidecar = $true }
        Assert-Ok $r 'install inside the Sidecar root'
        New-File (Join-Path $root 'sidecar\marker.txt')
        New-File (Join-Path $root 'user-notes.txt')
        New-File (Join-Path $dir 'other-tool.txt')
        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true; InstallDir = $dir }
        Assert-Ok $r 'uninstall with -InstallDir inside the Sidecar root'
        Assert-True (-not (Test-Path (Join-Path $dir 'sesame-street-reader.exe'))) 'overlap: uninstall left the exe'
        Assert-True (Test-Path (Join-Path $root 'user-notes.txt')) 'overlap: uninstall removed the Sidecar root over user files'
        Assert-True (Test-Path (Join-Path $dir 'other-tool.txt')) 'overlap: uninstall deleted a file in -InstallDir'
        Assert-True (($r.Other -join "`n") -like "*Kept the Sidecar at $root because it overlaps -InstallDir ($dir)*") "overlap: no warning: $($r.Other -join ' | ')"

        # The Sidecar root inside -InstallDir (absolute XDG_DATA_HOME under it).
        $ctx = Get-Context 'overlap-holds'
        $dir = Join-Path $ctx.Root 'tools'
        $dataHome = Join-Path $dir 'data'
        $r = Invoke-Installer $ctx -Params @{ BaseUrl = $base; Version = $tag; InstallDir = $dir; NoSidecar = $true }
        Assert-Ok $r 'install holding the Sidecar root'
        New-File (Join-Path $dataHome 'sesame-street-reader\sidecar\marker.txt')
        $r = Invoke-Installer $ctx -Params @{ Uninstall = $true; InstallDir = $dir } -ExtraEnv @{ XDG_DATA_HOME = $dataHome }
        Assert-Ok $r 'uninstall with the Sidecar root inside -InstallDir'
        Assert-True (Test-Path (Join-Path $dataHome 'sesame-street-reader\sidecar\marker.txt')) 'reverse overlap: uninstall removed the Sidecar root inside -InstallDir'
        Assert-True (($r.Other -join "`n") -like '*overlaps -InstallDir*') "reverse overlap: no warning: $($r.Other -join ' | ')"
    }
} catch {
    $failures.Add("setup error: $_ $($_.ScriptStackTrace)")
} finally {
    Stop-Lockers
    if ($null -ne $listener) { try { $listener.Stop(); $listener.Close() } catch { $null = $_ } }
    if ($null -ne $serverPs) { $serverPs.Dispose() }
    try { [Microsoft.Win32.Registry]::CurrentUser.DeleteSubKeyTree($regRoot, $false) } catch { $null = $_ }
    try {
        $parent = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Software\ssr-install-tests', $false)
        if ($null -ne $parent) {
            $empty = $parent.SubKeyCount -eq 0
            $parent.Dispose()
            if ($empty) { [Microsoft.Win32.Registry]::CurrentUser.DeleteSubKey('Software\ssr-install-tests', $false) }
        }
    } catch { $null = $_ }
    Remove-Item -Recurse -Force -ErrorAction SilentlyContinue -LiteralPath $work
}

$script:currentCase = 'isolation'
Assert-True ((Get-RealUserPath) -eq $realUserPathBefore) 'the real HKCU\Environment Path changed during the suite'

if ($failures.Count -gt 0) {
    foreach ($f in $failures) { Write-Host "FAIL: $f" }
    exit 1
}
Write-Host 'PASS: install.ps1 (preflight, sha256, PATH, sidecar, shadowing, locked swap, rollback, uninstall)'
exit $exitCode
