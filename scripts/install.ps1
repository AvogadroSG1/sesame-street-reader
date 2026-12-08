<#
.SYNOPSIS
    Installs, upgrades, or uninstalls sesame-street-reader on Windows x64.

.DESCRIPTION
    The sesame-street-reader Install Script for PowerShell 7 or later. It
    downloads the Release Artifact (sesame-street-reader_windows_amd64.zip)
    and its .sha256, verifies the hash, installs into -InstallDir, adds
    -InstallDir to your user PATH, and runs `sesame-street-reader sidecar
    install` unless you pass -NoSidecar.

    Run it again to upgrade in place. A running sesame-street-reader.exe or
    uv\uv.exe is moved aside to a .old file, which the next run deletes.

    Install the latest release:

        irm https://github.com/AvogadroSG1/sesame-street-reader/releases/latest/download/install.ps1 | iex

    `irm | iex` takes no parameters. It also resets $Version, $InstallDir,
    $NoSidecar, $BaseUrl, $Uninstall, and $KeepSidecar in your session. Pass
    parameters through a script block instead:

        & ([scriptblock]::Create((irm https://github.com/AvogadroSG1/sesame-street-reader/releases/latest/download/install.ps1))) -Version v1.2.3 -NoSidecar
        & ([scriptblock]::Create((irm https://github.com/AvogadroSG1/sesame-street-reader/releases/latest/download/install.ps1))) -Uninstall

    Mirror trust: with -BaseUrl, the .sha256 only proves the zip matches what
    the mirror serves. To check that a zip came from the upstream release
    build, run:

        gh attestation verify sesame-street-reader_windows_amd64.zip --repo AvogadroSG1/sesame-street-reader

    Test seams (used only by scripts/install.tests.ps1; leave them unset):
      SSR_INSTALL_TEST_USER_ENV_KEY  HKCU subkey that holds the user Path
                                     instead of HKCU\Environment. No
                                     WM_SETTINGCHANGE broadcast is sent.
      SSR_INSTALL_TEST_ARCH          Extra architecture to preflight. It can
      SSR_INSTALL_TEST_OSBUILD       only add a failure: the real values are
                                     always checked too.

.PARAMETER Version
    latest (default), vX.Y.Z, or X.Y.Z.

.PARAMETER InstallDir
    Where sesame-street-reader.exe goes. Defaults to
    %LOCALAPPDATA%\Programs\sesame-street-reader. Only this folder is added to
    PATH, never its uv\ subfolder.

.PARAMETER NoSidecar
    Skip `sesame-street-reader sidecar install` (about 1.5 GB of downloads).

.PARAMETER BaseUrl
    Release origin. Defaults to
    https://github.com/AvogadroSG1/sesame-street-reader/releases. The script
    fetches <BaseUrl>/latest and <BaseUrl>/download/<tag>/<asset>.

.PARAMETER Uninstall
    Remove the release files, the PATH entry and, unless another copy remains
    on PATH or -KeepSidecar is set, the Sidecar and its script cache. A
    Sidecar folder that holds -InstallDir, or lies inside it, is kept. Your
    Preferences and Vocabulary always stay: %APPDATA%\sesame-street-reader, or
    $XDG_CONFIG_HOME\sesame-street-reader when XDG_CONFIG_HOME is absolute.

.PARAMETER KeepSidecar
    With -Uninstall, keep the Sidecar and its script cache.
#>
[CmdletBinding(DefaultParameterSetName = 'Install')]
param(
    [Parameter(ParameterSetName = 'Install')]
    [string]$Version = 'latest',

    [Parameter(ParameterSetName = 'Install')]
    [Parameter(ParameterSetName = 'Uninstall')]
    [string]$InstallDir = '',

    [Parameter(ParameterSetName = 'Install')]
    [switch]$NoSidecar,

    [Parameter(ParameterSetName = 'Install')]
    [string]$BaseUrl = 'https://github.com/AvogadroSG1/sesame-street-reader/releases',

    [Parameter(ParameterSetName = 'Uninstall', Mandatory = $true)]
    [switch]$Uninstall,

    [Parameter(ParameterSetName = 'Uninstall')]
    [switch]$KeepSidecar
)

# The work runs in a child scope, so `irm | iex` leaves no preference changes
# (such as $ErrorActionPreference) or helper functions in the caller's session.
# Under iex the parameter variables above ($Version, $InstallDir, $NoSidecar,
# $BaseUrl, $Uninstall, $KeepSidecar) do land in the caller's session, because
# iex runs the text in the current scope. This script never calls
# `exit` (it would close an iex host) and has no #Requires line (it fails under
# iex): it checks the PowerShell version at run time and throws instead.
& {
    param(
        [string]$Version,
        [string]$InstallDir,
        [bool]$NoSidecar,
        [string]$BaseUrl,
        [bool]$Uninstall,
        [bool]$KeepSidecar
    )

    Set-StrictMode -Version 3.0
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    $PSNativeCommandUseErrorActionPreference = $false

    $DefaultBaseUrl = 'https://github.com/AvogadroSG1/sesame-street-reader/releases'
    $ReleaseZipName = 'sesame-street-reader_windows_amd64.zip'
    $ExeName = 'sesame-street-reader.exe'
    # The Release Artifact's 6 entries, as paths under -InstallDir.
    $ReleaseFiles = @('sesame-street-reader.exe', 'LICENSE', 'NOTICE', 'uv\uv.exe', 'uv\LICENSE-MIT', 'uv\LICENSE-APACHE')
    $SwapFiles = @('sesame-street-reader.exe', 'uv\uv.exe')
    $LicenceFiles = @('LICENSE', 'NOTICE', 'uv\LICENSE-MIT', 'uv\LICENSE-APACHE')
    $SacUrl = 'https://github.com/AvogadroSG1/sesame-street-reader/blob/main/SETUP.md#smart-app-control'
    $MinWindowsBuild = 17763
    $RetryCommand = 'sesame-street-reader sidecar install'

    # --- Preflight ---------------------------------------------------------

    function Assert-PowerShell7 {
        if ($PSVersionTable.PSVersion.Major -lt 7) {
            throw ("The sesame-street-reader installer needs PowerShell 7 or later, but this is PowerShell {0}. Install PowerShell 7 (https://aka.ms/powershell), then run the command again in pwsh." -f $PSVersionTable.PSVersion)
        }
        if (-not $IsWindows) {
            throw 'This installer is for Windows x64 only. On macOS and Linux, install with Homebrew.'
        }
    }

    function Assert-Platform {
        $arches = @([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString())
        if (-not [string]::IsNullOrEmpty($env:SSR_INSTALL_TEST_ARCH)) { $arches += $env:SSR_INSTALL_TEST_ARCH }
        foreach ($arch in $arches) {
            if ($arch -notin @('X64', 'AMD64')) {
                throw "sesame-street-reader ships for Windows x64 (AMD64) only, but this machine is $arch."
            }
        }

        $builds = @([Environment]::OSVersion.Version.Build)
        if (-not [string]::IsNullOrEmpty($env:SSR_INSTALL_TEST_OSBUILD)) {
            $parsed = 0
            if (-not [int]::TryParse($env:SSR_INSTALL_TEST_OSBUILD, [ref]$parsed)) {
                throw "SSR_INSTALL_TEST_OSBUILD must be a number, not '$($env:SSR_INSTALL_TEST_OSBUILD)'."
            }
            $builds += $parsed
        }
        foreach ($build in $builds) {
            if ($build -lt $MinWindowsBuild) {
                throw "sesame-street-reader needs Windows 10 version 1809 (build $MinWindowsBuild) or later, but this is build $build."
            }
        }
    }

    # Returns the Smart App Control state (0 Off, 1 On, 2 Evaluation), or -1
    # when it cannot be read (for example, on Windows 10 or Windows Server).
    function Get-SmartAppControlState {
        try {
            return [int](Get-ItemPropertyValue -LiteralPath 'HKLM:\SYSTEM\CurrentControlSet\Control\CI\Policy' -Name 'VerifiedAndReputablePolicyState' -ErrorAction Stop)
        } catch {
            return -1
        }
    }

    function Write-SmartAppControlNotice {
        $state = Get-SmartAppControlState
        if ($state -eq 1) {
            Write-Warning "Smart App Control is on. It can block sesame-street-reader and the Sidecar, which are unsigned. The installer continues; the fix is to turn Smart App Control off: see $SacUrl"
        } elseif ($state -eq 2) {
            Write-Host "Note: Smart App Control is in evaluation mode, and Windows may turn it on later. See $SacUrl"
        }
    }

    function Write-ElevationWarning([string]$Action) {
        $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
        $principal = [Security.Principal.WindowsPrincipal]::new($identity)
        if ($principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
            Write-Warning ("PowerShell is running as Administrator. This {0} sesame-street-reader for the account {1}, whose profile is {2}. To {3} for another account, run this from that account's non-elevated PowerShell." -f $Action, $identity.Name, $env:USERPROFILE, ($Action -replace 's$', ''))
        }
    }

    # --- Paths -------------------------------------------------------------

    # Matches Go's filepath.IsAbs on Windows.
    function Test-FullyQualified([string]$Path) {
        return (-not [string]::IsNullOrEmpty($Path)) -and [System.IO.Path]::IsPathFullyQualified($Path)
    }

    function ConvertTo-PathKey([string]$Path) {
        $expanded = [Environment]::ExpandEnvironmentVariables($Path.Trim().Trim('"'))
        return $expanded.TrimEnd('\', '/')
    }

    # Compares two folders or files case-insensitively, ignoring trailing
    # slashes and expanding %VARIABLES%.
    function Test-SamePath([string]$A, [string]$B) {
        return [string]::Equals((ConvertTo-PathKey $A), (ConvertTo-PathKey $B), [System.StringComparison]::OrdinalIgnoreCase)
    }

    # Reports whether Child is Parent or lies inside it.
    function Test-PathWithin([string]$Child, [string]$Parent) {
        $c = [System.IO.Path]::GetFullPath($Child).TrimEnd('\', '/') + '\'
        $p = [System.IO.Path]::GetFullPath($Parent).TrimEnd('\', '/') + '\'
        return $c.StartsWith($p, [System.StringComparison]::OrdinalIgnoreCase)
    }

    function Resolve-InstallDir([string]$Dir) {
        if ([string]::IsNullOrWhiteSpace($Dir)) {
            if (-not (Test-FullyQualified $env:LOCALAPPDATA)) {
                throw 'LOCALAPPDATA is not set to an absolute path: pass -InstallDir.'
            }
            $Dir = Join-Path $env:LOCALAPPDATA 'Programs\sesame-street-reader'
        }
        $full = [System.IO.Path]::GetFullPath($ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Dir))
        $root = [System.IO.Path]::GetPathRoot($full)
        if ($full.Length -gt $root.Length) { $full = $full.TrimEnd('\', '/') }
        return $full
    }

    # --- User PATH ---------------------------------------------------------

    function Get-UserEnvironmentSubKey {
        if ([string]::IsNullOrEmpty($env:SSR_INSTALL_TEST_USER_ENV_KEY)) { return 'Environment' }
        return $env:SSR_INSTALL_TEST_USER_ENV_KEY
    }

    # Reads the user Path without expanding %VARIABLES%, so writing it back
    # keeps them.
    function Get-UserPath {
        $result = [pscustomobject]@{ Value = ''; Kind = [Microsoft.Win32.RegistryValueKind]::ExpandString }
        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey((Get-UserEnvironmentSubKey), $false)
        if ($null -eq $key) { return $result }
        try {
            $value = $key.GetValue('Path', $null, [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
            if ($null -ne $value) {
                $result.Value = [string]$value
                $kind = $key.GetValueKind('Path')
                if ($kind -eq [Microsoft.Win32.RegistryValueKind]::String) { $result.Kind = $kind }
            }
        } finally {
            $key.Dispose()
        }
        return $result
    }

    function Set-UserPath([string]$Value, [Microsoft.Win32.RegistryValueKind]$Kind) {
        $key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey((Get-UserEnvironmentSubKey))
        try {
            if ([string]::IsNullOrEmpty($Value)) {
                $key.DeleteValue('Path', $false)
            } else {
                $key.SetValue('Path', $Value, $Kind)
            }
        } finally {
            $key.Dispose()
        }
        if ([string]::IsNullOrEmpty($env:SSR_INSTALL_TEST_USER_ENV_KEY)) {
            # .NET broadcasts WM_SETTINGCHANGE after any user-variable write, so
            # new terminals see the new PATH. Deleting an unset name changes nothing.
            [Environment]::SetEnvironmentVariable('SSR_INSTALL_SETTINGCHANGE', $null, [EnvironmentVariableTarget]::User)
        }
    }

    # Returns PathList with Dir appended, or $null when Dir is already there.
    function Add-PathEntry([string]$PathList, [string]$Dir) {
        foreach ($entry in ($PathList -split ';')) {
            if ($entry.Trim() -ne '' -and (Test-SamePath $entry $Dir)) { return $null }
        }
        $trimmed = $PathList.TrimEnd(';')
        if ($trimmed.Trim() -eq '') { return $Dir }
        $trailing = if ($PathList.EndsWith(';')) { ';' } else { '' }
        return "$trimmed;$Dir$trailing"
    }

    # Returns PathList without Dir, or $null when Dir is not there.
    function Remove-PathEntry([string]$PathList, [string]$Dir) {
        $kept = [System.Collections.Generic.List[string]]::new()
        $found = $false
        foreach ($entry in ($PathList -split ';')) {
            if ($entry.Trim() -ne '' -and (Test-SamePath $entry $Dir)) { $found = $true } else { $kept.Add($entry) }
        }
        if (-not $found) { return $null }
        return ($kept -join ';')
    }

    function Add-InstallDirToPath([string]$Dir) {
        $user = Get-UserPath
        $updated = Add-PathEntry $user.Value $Dir
        if ($null -ne $updated) {
            Set-UserPath $updated $user.Kind
            Write-Host "Added $Dir to your user PATH."
        }
        $session = Add-PathEntry ([string]$env:Path) $Dir
        if ($null -ne $session) { $env:Path = $session }
    }

    function Remove-InstallDirFromPath([string]$Dir) {
        $user = Get-UserPath
        $updated = Remove-PathEntry $user.Value $Dir
        if ($null -ne $updated) {
            Set-UserPath $updated $user.Kind
            Write-Host "Removed $Dir from your user PATH."
        }
        $session = Remove-PathEntry ([string]$env:Path) $Dir
        if ($null -ne $session) { $env:Path = $session }
    }

    function Get-PathCopies {
        $copies = [System.Collections.Generic.List[string]]::new()
        foreach ($command in @(Get-Command -Name 'sesame-street-reader' -CommandType Application -All -ErrorAction SilentlyContinue)) {
            $path = [string]$command.Path
            $seen = $false
            foreach ($c in $copies) { if (Test-SamePath $c $path) { $seen = $true } }
            if (-not $seen) { $copies.Add($path) }
        }
        return , $copies.ToArray()
    }

    # --- Download and verify -----------------------------------------------

    function ConvertTo-Tag([string]$Value) {
        if ($Value.Trim() -match '^v?(\d+\.\d+\.\d+)$') { return "v$($Matches[1])" }
        throw "-Version must be latest, vX.Y.Z or X.Y.Z, not '$Value'."
    }

    # Resolves <Base>/latest with one request: its redirect names .../tag/vX.Y.Z.
    function Resolve-LatestTag([string]$Base) {
        $url = "$Base/latest"
        $handler = [System.Net.Http.HttpClientHandler]::new()
        $handler.AllowAutoRedirect = $false
        $client = [System.Net.Http.HttpClient]::new($handler)
        try {
            $client.Timeout = [TimeSpan]::FromSeconds(60)
            $null = $client.DefaultRequestHeaders.UserAgent.TryParseAdd('sesame-street-reader-install-script')
            try {
                $response = $client.GetAsync($url).GetAwaiter().GetResult()
            } catch {
                throw "Could not reach $url to find the latest release: $($_.Exception.GetBaseException().Message)"
            }
            try {
                $status = [int]$response.StatusCode
                $location = $response.Headers.Location
                if ($status -lt 300 -or $status -ge 400 -or $null -eq $location) {
                    throw "Expected $url to redirect to the latest release, but it answered HTTP $status."
                }
                if (-not $location.IsAbsoluteUri) { $location = [Uri]::new([Uri]$url, $location) }
                if ($location.AbsolutePath.TrimEnd('/') -notmatch '/tag/(v?\d+\.\d+\.\d+)$') {
                    throw "Expected $url to redirect to .../tag/vX.Y.Z, but it redirected to $location."
                }
                return ConvertTo-Tag $Matches[1]
            } finally {
                $response.Dispose()
            }
        } finally {
            $client.Dispose()
        }
    }

    function Save-Url([string]$Url, [string]$Path) {
        try {
            Invoke-WebRequest -Uri $Url -OutFile $Path -MaximumRedirection 10 -ErrorAction Stop
        } catch {
            throw "Could not download ${Url}: $($_.Exception.Message)"
        }
    }

    # Reads a sha256sum-format file holding exactly one entry for Name.
    function Read-ExpectedSha256([string]$Path, [string]$Name) {
        $lines = @(Get-Content -LiteralPath $Path | Where-Object { $_.Trim() -ne '' })
        if ($lines.Count -ne 1) {
            throw "$Name.sha256 must hold exactly one sha256sum line, but it has $($lines.Count)."
        }
        if ($lines[0].Trim() -notmatch '^([0-9A-Fa-f]{64}) [ *](.+)$') {
            throw "$Name.sha256 is not in sha256sum format: '$($lines[0])'."
        }
        $hash = $Matches[1]
        if ($Matches[2] -ne $Name) {
            throw "$Name.sha256 is for '$($Matches[2])', not $Name."
        }
        return $hash
    }

    # --- Install files -----------------------------------------------------

    # Deletes leftover *.old files; ones still locked by a running process stay.
    function Remove-StaleOld([string]$Dir) {
        if (-not (Test-Path -LiteralPath $Dir -PathType Container)) { return }
        foreach ($file in @(Get-ChildItem -LiteralPath $Dir -File -Force | Where-Object { $_.Name -like '*.old' })) {
            Remove-Item -LiteralPath $file.FullName -Force -ErrorAction SilentlyContinue
        }
    }

    function New-Hex8 {
        return [guid]::NewGuid().ToString('N').Substring(0, 8)
    }

    # Undoes a swap, newest first: deletes each new exe and moves its .old copy
    # back. Returns one line per file that could not be restored.
    function Restore-SwappedFiles([object[]]$Swapped) {
        $problems = [System.Collections.Generic.List[string]]::new()
        for ($i = $Swapped.Count - 1; $i -ge 0; $i--) {
            $item = $Swapped[$i]
            try {
                if (Test-Path -LiteralPath $item.Dest) { Remove-Item -LiteralPath $item.Dest -Force }
                if ($null -ne $item.Old) { Move-Item -LiteralPath $item.Old -Destination $item.Dest }
            } catch {
                $problems.Add("$($item.Dest): $($_.Exception.Message)")
            }
        }
        return $problems.ToArray()
    }

    # Deletes the .old copies of a swap that is known to be good. A copy that a
    # running process still holds stays for the next run to sweep.
    function Remove-SwappedOld([object[]]$Swapped) {
        foreach ($item in $Swapped) {
            if ($null -ne $item.Old) { Remove-Item -LiteralPath $item.Old -Force -ErrorAction SilentlyContinue }
        }
    }

    # Moves each existing exe aside to <name>.old (or <name>.<8hex>.old when a
    # locked .old is still there), copies the staged exe into place, and puts
    # every moved exe back if any step fails. Returns the swapped files. Their
    # .old copies stay until the caller has checked the new exe, so a bad
    # release can still be undone (Restore-SwappedFiles, Remove-SwappedOld).
    function Install-ReleaseFiles([string]$Stage, [string]$Dir) {
        $null = New-Item -ItemType Directory -Force -Path (Join-Path $Dir 'uv')
        $swapped = [System.Collections.Generic.List[object]]::new()
        try {
            foreach ($rel in $SwapFiles) {
                $dest = Join-Path $Dir $rel
                $old = $null
                if (Test-Path -LiteralPath $dest -PathType Leaf) {
                    $old = "$dest.old"
                    if (Test-Path -LiteralPath $old) { $old = '{0}.{1}.old' -f $dest, (New-Hex8) }
                    try {
                        Move-Item -LiteralPath $dest -Destination $old
                    } catch {
                        throw "Could not move $dest aside to ${old}: $($_.Exception.Message)"
                    }
                }
                $swapped.Add([pscustomobject]@{ Dest = $dest; Old = $old })
                Copy-Item -LiteralPath (Join-Path $Stage $rel) -Destination $dest -Force
            }
        } catch {
            $reason = $_.Exception.Message
            $problems = @(Restore-SwappedFiles ($swapped.ToArray()))
            if ($problems.Count -gt 0) {
                throw "Could not install into ${Dir}: $reason. Restoring the previous files also failed: $($problems -join '; ')"
            }
            throw "Could not install into ${Dir}: $reason. The previous files were restored."
        }
        foreach ($rel in $LicenceFiles) {
            Copy-Item -LiteralPath (Join-Path $Stage $rel) -Destination (Join-Path $Dir $rel) -Force
        }
        return $swapped.ToArray()
    }

    # --- Verify the installed binary ---------------------------------------

    function Invoke-Captured([string]$Exe, [string[]]$Arguments) {
        $ErrorActionPreference = 'Continue'
        $output = @(& $Exe @Arguments 2>&1 | ForEach-Object { "$_" })
        return [pscustomobject]@{ Output = $output; ExitCode = $LASTEXITCODE }
    }

    function Add-ApplicationControlHint([string]$Text) {
        if ($Text -match 'Application Control') {
            return "$Text Smart App Control or another Application Control policy blocked it: see $SacUrl"
        }
        return $Text
    }

    function Assert-InstalledVersion([string]$Exe, [string]$Want) {
        $expected = "sesame-street-reader version $Want"
        try {
            $run = Invoke-Captured $Exe @('--version')
        } catch {
            throw (Add-ApplicationControlHint "Could not run $Exe --version: $($_.Exception.Message)")
        }
        $text = ($run.Output -join "`n").Trim()
        if ($run.ExitCode -ne 0 -or $text -cne $expected) {
            throw (Add-ApplicationControlHint "$Exe --version printed '$text' (exit code $($run.ExitCode)), not '$expected'.")
        }
        Write-Host $text
    }

    function Write-ShadowWarning([string]$Exe) {
        $copies = Get-PathCopies
        $others = @($copies | Where-Object { -not (Test-SamePath $_ $Exe) })
        if ($others.Count -eq 0) { return }
        Write-Warning ("Another sesame-street-reader is on PATH: {0}. This install is {1}. The command 'sesame-street-reader' runs {2}. Remove or reorder the other copy if that is not the one you want." -f ($others -join ', '), $Exe, $copies[0])
    }

    function Invoke-SidecarInstall([string]$Exe) {
        Write-Host 'Setting up the Sidecar (sesame-street-reader sidecar install; downloads about 1.5 GB)...'
        $code = $null
        $reason = ''
        try {
            $ErrorActionPreference = 'Continue'
            & $Exe sidecar install | Out-Host
            $code = $LASTEXITCODE
        } catch {
            $reason = $_.Exception.Message
        } finally {
            $ErrorActionPreference = 'Stop'
        }
        if ($code -eq 0) { return }
        if ($reason -eq '') { $reason = "exit code $code" }
        Write-Warning "Sidecar setup failed ($reason). sesame-street-reader is installed; retry with: $RetryCommand"
        if ((Get-SmartAppControlState) -eq 1 -or $reason -match 'Application Control') {
            Write-Warning "Smart App Control can block the Sidecar's unsigned files: see $SacUrl"
        }
        Write-Warning 'Until the Sidecar is set up, its 6 Cognitive Load Metrics report unavailable; the 7 pure-Go metrics work now.'
    }

    # --- Uninstall -------------------------------------------------------------

    function Remove-DirectoryIfEmpty([string]$Dir) {
        if (-not (Test-Path -LiteralPath $Dir -PathType Container)) { return }
        if (@(Get-ChildItem -LiteralPath $Dir -Force).Count -eq 0) {
            Remove-Item -LiteralPath $Dir -Force
        }
    }

    # Deletes only the release files and *.old files, so a shared folder keeps
    # everything else. Locked files are listed in one error.
    function Remove-ReleaseFiles([string]$Dir) {
        $uvDir = Join-Path $Dir 'uv'
        $targets = [System.Collections.Generic.List[string]]::new()
        foreach ($rel in $ReleaseFiles) { $targets.Add((Join-Path $Dir $rel)) }
        foreach ($folder in @($Dir, $uvDir)) {
            if (Test-Path -LiteralPath $folder -PathType Container) {
                foreach ($file in @(Get-ChildItem -LiteralPath $folder -File -Force | Where-Object { $_.Name -like '*.old' })) {
                    $targets.Add($file.FullName)
                }
            }
        }
        $locked = [System.Collections.Generic.List[string]]::new()
        foreach ($target in $targets) {
            if (-not (Test-Path -LiteralPath $target -PathType Leaf)) { continue }
            try {
                Remove-Item -LiteralPath $target -Force -ErrorAction Stop
            } catch {
                $locked.Add($target)
            }
        }
        if ($locked.Count -gt 0) {
            throw "Could not delete these files; close any running sesame-street-reader or uv and run the uninstall again: $($locked -join ', ')"
        }
        Remove-DirectoryIfEmpty $uvDir
        Remove-DirectoryIfEmpty $Dir
    }

    # Mirrors cmd.userSidecarRootFor on Windows: $XDG_DATA_HOME when absolute,
    # else %LOCALAPPDATA% when absolute, else none.
    function Get-SidecarRoot {
        $base = $env:XDG_DATA_HOME
        if (-not (Test-FullyQualified $base)) {
            $base = $env:LOCALAPPDATA
            if (-not (Test-FullyQualified $base)) { return '' }
        }
        return (Join-Path $base 'sesame-street-reader')
    }

    # Mirrors sidecar.ScriptCacheDir on Windows: $XDG_CACHE_HOME when absolute,
    # else %LOCALAPPDATA% (os.UserCacheDir) when absolute, else none.
    function Get-ScriptCacheBase {
        $base = $env:XDG_CACHE_HOME
        if (-not (Test-FullyQualified $base)) {
            $base = $env:LOCALAPPDATA
            if (-not (Test-FullyQualified $base)) { return '' }
        }
        return (Join-Path $base 'sesame-street-reader')
    }

    # Reports whether deleting Path would delete part of, or all of, a
    # UV_CACHE_DIR the user set. The default <root>\uv-cache is Sidecar data.
    function Test-ExternalUvCacheOverlap([string]$Path, [string]$DefaultUvCache) {
        $uvCache = $env:UV_CACHE_DIR
        if (-not (Test-FullyQualified $uvCache)) { return $false }
        if ($DefaultUvCache -ne '' -and (Test-SamePath $uvCache $DefaultUvCache)) { return $false }
        return (Test-PathWithin $uvCache $Path) -or (Test-PathWithin $Path $uvCache)
    }

    function Remove-Tree([string]$Path, [string]$What, [string]$DefaultUvCache, [string]$Dir) {
        if (-not (Test-Path -LiteralPath $Path)) { return }
        # -InstallDir may be a shared folder: never recurse over it, or into a
        # folder that holds it.
        if ((Test-PathWithin $Dir $Path) -or (Test-PathWithin $Path $Dir)) {
            Write-Warning "Kept $What at $Path because it overlaps -InstallDir ($Dir). Delete what you no longer need yourself."
            return
        }
        if (Test-ExternalUvCacheOverlap $Path $DefaultUvCache) {
            Write-Warning "Kept $What at $Path because it overlaps UV_CACHE_DIR ($($env:UV_CACHE_DIR)). Delete what you no longer need yourself."
            return
        }
        try {
            Remove-Item -LiteralPath $Path -Recurse -Force -ErrorAction Stop
        } catch {
            throw "Could not delete $What at ${Path}; close any running sesame-street-reader and run the uninstall again: $($_.Exception.Message)"
        }
        Write-Host "Removed $What`: $Path"
    }

    function Remove-SidecarData([string]$Dir) {
        $root = Get-SidecarRoot
        $cacheBase = Get-ScriptCacheBase
        $scriptCache = ''
        if ($cacheBase -ne '') { $scriptCache = Join-Path $cacheBase 'sidecar-script' }

        $copies = Get-PathCopies
        if ($copies.Count -gt 0) {
            Write-Warning "Another sesame-street-reader is still on PATH: $($copies -join ', '). Kept the Sidecar ($root) and its script cache ($scriptCache) for it."
            return
        }
        if ($KeepSidecar) {
            Write-Host "Kept the Sidecar ($root) and its script cache ($scriptCache) because of -KeepSidecar."
            return
        }
        if ($root -ne '') { Remove-Tree $root 'the Sidecar' (Join-Path $root 'uv-cache') $Dir }
        if ($scriptCache -ne '') {
            Remove-Tree $scriptCache 'the Sidecar script cache' '' $Dir
            if (-not ((Test-PathWithin $Dir $cacheBase) -or (Test-PathWithin $cacheBase $Dir))) {
                Remove-DirectoryIfEmpty $cacheBase
            }
        }
    }

    # Mirrors vocabulary.UserDir (and preferences.ConfigDir) on Windows:
    # $XDG_CONFIG_HOME when absolute, else %APPDATA% (os.UserConfigDir).
    function Write-UserConfigNote {
        $base = $env:XDG_CONFIG_HOME
        if (-not (Test-FullyQualified $base)) {
            $base = $env:APPDATA
            if ([string]::IsNullOrEmpty($base)) { return }
        }
        $config = Join-Path $base 'sesame-street-reader'
        Write-Host "Kept your Preferences and Vocabulary in $config. Delete that folder yourself if you no longer need them."
    }

    # --- Lifecycles --------------------------------------------------------

    function Invoke-Install {
        Assert-PowerShell7
        Assert-Platform
        Write-SmartAppControlNotice
        Write-ElevationWarning 'installs'

        $dir = Resolve-InstallDir $InstallDir
        $parsedBase = $null
        if (-not [Uri]::TryCreate($BaseUrl, [UriKind]::Absolute, [ref]$parsedBase) -or $parsedBase.Scheme -notin @('https', 'http')) {
            throw "-BaseUrl must be an absolute http(s) URL, not '$BaseUrl'."
        }
        $base = $BaseUrl.TrimEnd('/')
        if ($base -ne $DefaultBaseUrl) {
            Write-Host "Note: with -BaseUrl, the .sha256 only checks the mirror's copy. Check upstream provenance with: gh attestation verify $ReleaseZipName --repo AvogadroSG1/sesame-street-reader"
        }
        if ($Version.Trim() -eq 'latest') {
            $tag = Resolve-LatestTag $base
        } else {
            $tag = ConvertTo-Tag $Version
        }
        Write-Host "Installing $tag"

        $work = Join-Path ([System.IO.Path]::GetTempPath()) ('sesame-street-reader-install-' + [guid]::NewGuid().ToString('N'))
        $null = New-Item -ItemType Directory -Path $work
        try {
            $zipUrl = "$base/download/$tag/$ReleaseZipName"
            $zip = Join-Path $work $ReleaseZipName
            Save-Url $zipUrl $zip
            Save-Url "$zipUrl.sha256" "$zip.sha256"
            $expected = Read-ExpectedSha256 "$zip.sha256" $ReleaseZipName
            $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath $zip).Hash
            if (-not [string]::Equals($expected, $actual, [System.StringComparison]::OrdinalIgnoreCase)) {
                throw "SHA-256 mismatch for $zipUrl`: the .sha256 says $expected, but the download is $actual. Nothing was installed."
            }

            $stage = Join-Path $work 'stage'
            Expand-Archive -LiteralPath $zip -DestinationPath $stage -Force
            foreach ($rel in $ReleaseFiles) {
                if (-not (Test-Path -LiteralPath (Join-Path $stage $rel) -PathType Leaf)) {
                    throw "$ReleaseZipName from $zipUrl has no $rel. Nothing was installed."
                }
            }

            Remove-StaleOld $dir
            Remove-StaleOld (Join-Path $dir 'uv')
            $swapped = @(Install-ReleaseFiles $stage $dir)
        } finally {
            Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
        }

        # The previous exes stay as .old files until the new exe proves it runs
        # and reports this version. A failed check puts them back.
        $exe = Join-Path $dir $ExeName
        try {
            Assert-InstalledVersion $exe $tag.Substring(1)
        } catch {
            $reason = $_.Exception.Message
            $hadPrevious = @($swapped | Where-Object { $null -ne $_.Old }).Count -gt 0
            $problems = @(Restore-SwappedFiles $swapped)
            if ($problems.Count -gt 0) {
                throw "$reason Undoing the install also failed: $($problems -join '; ')"
            }
            if ($hadPrevious) { throw "$reason The previous files were restored." }
            throw "$reason The new executables were removed."
        }
        Remove-SwappedOld $swapped
        Add-InstallDirToPath $dir
        Write-ShadowWarning $exe

        if ($NoSidecar) {
            Write-Host "Skipped the Sidecar setup (-NoSidecar). Run it later with: $RetryCommand"
        } else {
            Invoke-SidecarInstall $exe
        }
        Write-Host "Installed sesame-street-reader $tag in $dir. It is on PATH in this session now, and new terminals pick it up too."
    }

    function Invoke-Uninstall {
        Assert-PowerShell7
        Write-ElevationWarning 'uninstalls'
        $dir = Resolve-InstallDir $InstallDir
        Remove-ReleaseFiles $dir
        Remove-InstallDirFromPath $dir
        Remove-SidecarData $dir
        Write-UserConfigNote
        Write-Host "Uninstalled sesame-street-reader from $dir."
    }

    if ($Uninstall) { Invoke-Uninstall } else { Invoke-Install }
} -Version $Version -InstallDir $InstallDir -NoSidecar ([bool]$NoSidecar) -BaseUrl $BaseUrl -Uninstall ([bool]$Uninstall) -KeepSidecar ([bool]$KeepSidecar)
