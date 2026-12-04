# uv Provisioning on Windows x64 for an `irm` Installer

*Verified 2026-12-04 against live sources. These are the uv `0.13.13` release assets and uv source at commit [`dfaf065`](https://github.com/astral-sh/uv/tree/dfaf065da328171e8e5ce1d5847572f2fefcc648). They also include PyPI JSON, `download.pytorch.org`, the WinGet and Scoop manifests, and local `uv 0.13.12`.*

**Reader Takeaway: Bundle a pinned `uv.exe` in the Windows Release Artifact. That fixes the uv version and hash, with no PATH refresh. On Windows, uv writes `.venv\Scripts\python.exe`, which `cmd/sidecar.go` does not check yet. The locked PyPI `torch` wheel for `win_amd64` is CPU-only.**

## Bottom Line

- **Route:** ship `uv.exe` (from `uv-x86_64-pc-windows-msvc.zip`) in our zip. Pin it at build time. Check it against Astral's `sha256.sum`. Add `LICENSE-MIT` and `LICENSE-APACHE` next to it.
- **Runner-up:** Astral's versioned `install.ps1`. Set `UV_INSTALL_DIR` and `UV_NO_MODIFY_PATH=1`. It does not check the zip hash. WinGet, Scoop and `pip` each add a prerequisite.
- **PATH:** the Install Script prepends the install folder to `$env:Path` before it runs `sidecar install`. The child process inherits that PATH, so `exec.LookPath("uv")` finds it.
- **Code gap:** `installedSidecarPython` in `cmd/sidecar.go` only checks `.venv/bin/python`. On Windows, uv writes `.venv\Scripts\python.exe`. `sidecar install` will fail after a good `uv sync` until that changes.
- **Registry:** `uv sync` never writes the PEP 514 registry. Set `UV_PYTHON_NO_REGISTRY=1` anyway. §3.2 shows what each setting changes.
- **torch:** the locked `torch==2.6.0` wheel for `win_amd64` is CPU-only. Its `torch/version.py` reads `2.6.0+cpu` with `cuda = None`. The `cp313` wheel is 204,126,475 bytes.

## 1. What the Sidecar Install Needs From uv

`cmd/sidecar_install.go` does four things with uv:

1. It finds `uv` with `exec.LookPath("uv")`. If uv is missing, it stops with "uv is not on PATH".
2. It sets `UV_PROJECT_ENVIRONMENT=<root>\sidecar\.venv`.
3. It sets `UV_PYTHON_INSTALL_DIR=<root>\python`.
4. It runs `uv sync --locked --no-dev --project <root>\sidecar`.

The embedded project pins Python with `sidecar/.python-version` (`3.13`). `pyproject.toml` asks for `>=3.11,<3.14`.

The child gets `os.Environ()` plus our two variables, appended last. Go's [`os/exec` `Cmd.Env`](https://pkg.go.dev/os/exec#Cmd) uses the last value of a duplicate key. So our values win over a user-level `UV_PYTHON_INSTALL_DIR`, such as the one Scoop sets.

## 2. Route Comparison

### 2.1 At a Glance

| Route | Version pinning | Install location | Current-session PATH | Checksum check |
|---|---|---|---|---|
| **Bundled `uv.exe`** | Exact. Chosen at our build time. | Our install folder, e.g. `%ProgramFiles%\sesame-street-reader\`. | We set `$env:Path` ourselves. Or call by full path. | We check Astral's `sha256.sum` in CI. Our own artifact hash covers it after that. |
| **Astral `install.ps1`** | Exact. Use `https://astral.sh/uv/<ver>/install.ps1`. | `UV_INSTALL_DIR`, else `$env:XDG_BIN_HOME`, else `$HOME\.local\bin`. | Not refreshed. It edits `HKCU\Environment` only. | None on the zip. The script itself matches the release asset `uv-installer.ps1`. |
| **WinGet `astral-sh.uv`** | `--version <ver>`, if that version is in the repo. | User: `%LOCALAPPDATA%\Microsoft\WinGet\Packages`. Machine: `%ProgramFiles%\WinGet\Packages`. | Not refreshed [INFERENCE]. Links folder goes on the PATH registry value. | Yes. The manifest has `InstallerSha256`. |
| **Scoop `main/uv`** | `scoop install uv@<ver>`. Old versions may use a generated manifest. | `~\scoop\apps\uv\<ver>`, with shims in `~\scoop\shims`. | Not refreshed [INFERENCE]. | Yes. The manifest has `hash`. |
| **`pip install uv`** | `uv==<ver>`. | The `Scripts` folder of whatever Python runs pip. | Only if that `Scripts` folder is already on PATH. | Only with `--require-hashes` and a hashed requirements file. |

### 2.2 Fit for Our Installer

| Route | Extra prerequisite | Fit with an elevated, PowerShell 7 script | Freshness on 2026-12-04 |
|---|---|---|---|
| **Bundled `uv.exe`** | None. | Good. It is plain file copy. | Whatever we pin. |
| **Astral `install.ps1`** | None. | Fair. It always writes the *user* PATH, even when elevated. Use `UV_NO_MODIFY_PATH=1`. | `0.13.13`, same day. |
| **WinGet** | App Installer. Windows 10 1809+ only. | Fair. It may be absent on new or locked-down images. | `0.13.12`. One release behind. |
| **Scoop** | Scoop itself. | Poor. Scoop's installer refuses to run as admin by default. | `0.13.13`. |
| **`pip`** | A working Python with pip. | Poor. It is a chicken-and-egg problem, since uv exists to provide Python. | `0.13.13`. |

### 2.3 Route Details

**Bundled `uv.exe`.**

- The `0.13.13` zip holds three files: `uv.exe` (33 MB), `uvx.exe` and `uvw.exe`. Only `uv.exe` is needed.
- The zip is 15,732,878 bytes. Its SHA-256 `b656d0fe…8576a` matches `sha256.sum`, the `.zip.sha256` file, and the GitHub asset digest. I checked it locally.
- The release also carries SLSA provenance and release attestations for that digest. CI can check them with `gh attestation verify` [INFERENCE: not run].
- uv links the C runtime statically (`+crt-static` in [`.cargo/config.toml`](https://github.com/astral-sh/uv/blob/main/.cargo/config.toml)). No VC++ redistributable is needed. The WinGet manifest still lists one.
- Our artifact grows by about 15 MB zipped.

**Astral `install.ps1`.**

- A versioned URL pins the version. `https://astral.sh/uv/0.13.12/install.ps1` sets `$app_version = '0.13.12'`.
- The script served at `https://astral.sh/uv/0.13.13/install.ps1` hashes to `a89861bf…c55c1`. That equals the release asset `uv-installer.ps1`. So we can download it, check that hash, then run it.
- It downloads the zip with `Net.WebClient` and unpacks it. It does **not** check the zip's hash.
- `UV_INSTALL_DIR` forces a flat install into that folder.
- `UV_NO_MODIFY_PATH=1` skips the PATH edit. `UV_UNMANAGED_INSTALL=<dir>` also skips the updater receipt.
- Without those, `Add-Path` writes `HKCU\Environment\Path`, and it appends to `GITHUB_PATH` in CI. It only prints a hint for the current shell.

**WinGet.**

- The manifest is a `zip` with a `portable` nested installer. Its x64 URL is Astral's GitHub zip.
- Portable commands are linked from `%LOCALAPPDATA%\Microsoft\WinGet\Links`, or `%ProgramFiles%\WinGet\Links` for machine scope.
- WinGet checks the hash. Only `--ignore-security-hash` skips it.

**Scoop.**

- The manifest points at the same GitHub zip, with a hash.
- Its `env_set` writes user-level `UV_PYTHON_INSTALL_DIR`, `UV_CACHE_DIR` and others. Our child env overrides the Python folder, so this is harmless to us.

**`pip`.**

- The `win_amd64` wheel is 15,827,532 bytes. PyPI lists its licence as `MIT OR Apache-2.0`.
- uv's docs call PyPI a convenience and suggest an isolated environment such as `pipx`.

### 2.4 Licence for Bundling

- uv is dual-licensed MIT or Apache-2.0. The repo has `LICENSE-MIT` and `LICENSE-APACHE`, and no `NOTICE` file.
- The release zip has **no** licence file. So we must add one ourselves.
- MIT requires the copyright and permission notice in "all copies or substantial portions". Apache-2.0 §4 requires a copy of the licence.
- Shipping both files beside `uv.exe` meets either one [INFERENCE: licence reading, not legal advice].
- `uv.exe` is a Rust binary with many crate dependencies. Their licences reach us too [INFERENCE]. Astral ships no third-party notice file in the zip.

## 3. Confirmed Facts for `uv sync --locked` on `win_amd64`

### 3.1 Interpreter Path

- uv's virtualenv code uses `Scripts` on Windows and `bin` on Unix ([`uv-virtualenv/src/virtualenv.rs`](https://github.com/astral-sh/uv/blob/dfaf065da328171e8e5ce1d5847572f2fefcc648/crates/uv-virtualenv/src/virtualenv.rs#L214-L220)).
- Interpreter lookup expects `venv\Scripts\python.exe` ([`uv-python-interpreter/src/virtualenv.rs`](https://github.com/astral-sh/uv/blob/dfaf065da328171e8e5ce1d5847572f2fefcc648/crates/uv-python-interpreter/src/virtualenv.rs#L64-L65)).
- So the Sidecar interpreter is `<root>\sidecar\.venv\Scripts\python.exe`.
- **Gap:** `cmd/sidecar.go` `installedSidecarPython` builds `.venv/bin/python` only. The error text in `runSidecarInstall` names that path too. Both need a Windows branch. The earlier ARM64 study flagged this too ([windows-arm64-sidecar-and-ci-runners.md §1.5](windows-arm64-sidecar-and-ci-runners.md)).

### 3.2 Python Install Folder and the Registry

- `UV_PYTHON_INSTALL_DIR` is read with no OS check ([`uv-python-managed/src/managed.rs`](https://github.com/astral-sh/uv/blob/dfaf065da328171e8e5ce1d5847572f2fefcc648/crates/uv-python-managed/src/managed.rs#L125-L140)). It is honoured on Windows.
- Registry writes come only from `uv python install` ([`uv-python-commands/src/install.rs`](https://github.com/astral-sh/uv/blob/dfaf065da328171e8e5ce1d5847572f2fefcc648/crates/uv-python-commands/src/install.rs#L703-L716)). A GitHub code search finds no other caller of `create_registry_entry`.
- The write goes to `HKCU\Software\Python\Astral` ([`windows_registry.rs`](https://github.com/astral-sh/uv/blob/dfaf065da328171e8e5ce1d5847572f2fefcc648/crates/uv-python-managed/src/windows_registry.rs#L35-L61)). That matches the [PEP 514 section](https://docs.astral.sh/uv/concepts/python-versions/#registration-in-the-windows-registry) of uv's docs.
- So our `uv sync` download does **not** register Python.
- Discovery is the real risk. uv still uses a system Python before it downloads one ([python-preference docs](https://docs.astral.sh/uv/concepts/python-versions/#adjusting-python-version-preferences)). On Windows that search includes the registry and Store Pythons.
- A user with Python 3.13 installed would get a venv built on *their* interpreter. Nothing would land in `<root>\python`.

The table shows what each setting changes. [`discovery.rs`](https://github.com/astral-sh/uv/blob/dfaf065da328171e8e5ce1d5847572f2fefcc648/crates/uv-python-discovery/src/discovery.rs#L300-L306) shows the `UV_PYTHON_NO_REGISTRY` gate.

| Command and setting | Writes the HKCU registry | Uses registry and Store Pythons | Uses `python.exe` on PATH |
|---|---|---|---|
| `uv python install` | Yes | Not stated | Not stated |
| `uv sync`, default | No | Yes | Yes |
| `uv sync` with `UV_PYTHON_NO_REGISTRY=1` (uv ≥ 0.11.8) | No | No | Yes |
| `uv sync` with `UV_MANAGED_PYTHON=1` (uv ≥ 0.6.8) | No | No | No |

`UV_MANAGED_PYTHON=1` gives full isolation. It requires a uv-managed Python. It would also change macOS behaviour, so it is a decision for the contract ticket.

### 3.3 torch on `win_amd64`

- `pyproject.toml` sends `torch` to the `pytorch-cpu` index only when `sys_platform == 'linux'`. Windows resolves `torch==2.6.0` from PyPI.
- The lock has `torch 2.6.0` from `https://pypi.org/simple` with marker `sys_platform != 'linux'`.
- Its dependencies are `filelock`, `fsspec`, `jinja2`, `networkx`, `setuptools`, `sympy` and `typing-extensions`. There are no `nvidia-*` packages.
- [PyPI `torch` 2.6.0 metadata](https://pypi.org/pypi/torch/2.6.0/json) gates every `nvidia-*` requirement on `platform_system == "Linux"`.
- I read `torch/version.py` from the PyPI `cp313-win_amd64` wheel with HTTP range requests. It says `__version__ = '2.6.0+cpu'` and `cuda = None`. The wheel has `torch_cpu.dll` and no CUDA DLLs.

| Wheel (`cp313`, `win_amd64`) | Source | Size (bytes) |
|---|---|---|
| `torch-2.6.0` (locked) | PyPI | 204,126,475 |
| `torch-2.6.0+cpu` | `download.pytorch.org/whl/cpu` | 206,500,569 |
| `torch-2.6.0+cu124` | `download.pytorch.org/whl/cu124` | 2,532,308,219 |

The locked PyPI wheel is CPU-only. No marker change is needed for Windows x64.

### 3.4 Lock and Download Size

- `uv lock --check` on a `/tmp` copy passes: "Resolved 75 packages".
- `uv pip compile --python-platform x86_64-pc-windows-msvc --python-version 3.13` resolves the same pins. It adds the Windows-only `colorama` and `pyreadline3`, which are already in the lock.
- Summing the locked `cp313`/`win_amd64` (or pure) wheels gives about **288 MB** across 63 wheels. `torch` is 204 MB of that.
- `en_core_web_trf-3.8.0` adds 457,421,864 bytes from GitHub.
- So `uv sync` downloads about **745 MB** before the managed CPython and the GLiNER model prefetch.

## Primary Sources

- uv installation docs: <https://docs.astral.sh/uv/getting-started/installation/>
- uv installer reference: <https://docs.astral.sh/uv/reference/installer/>
- uv environment variables: <https://docs.astral.sh/uv/reference/environment/>
- uv Python versions (preference, registry): <https://docs.astral.sh/uv/concepts/python-versions/>
- Astral install script: <https://astral.sh/uv/install.ps1> and <https://astral.sh/uv/0.13.13/install.ps1>
- uv 0.13.13 release and `sha256.sum`: <https://github.com/astral-sh/uv/releases/tag/0.13.13>
- uv attestations API: <https://api.github.com/repos/astral-sh/uv/attestations/sha256:b656d0fee47bfac6d2656743c74131b248aaadcfa7359fa0b0c05b07d8ed576a>
- uv licences: <https://github.com/astral-sh/uv/blob/main/LICENSE-MIT>, <https://github.com/astral-sh/uv/blob/main/LICENSE-APACHE>
- uv static CRT: <https://github.com/astral-sh/uv/blob/main/.cargo/config.toml>
- uv source at `dfaf065`: links in §3.1 and §3.2
- WinGet manifest: <https://github.com/microsoft/winget-pkgs/blob/master/manifests/a/astral-sh/uv/0.13.12/astral-sh.uv.installer.yaml>
- WinGet install command: <https://learn.microsoft.com/en-us/windows/package-manager/winget/install>
- WinGet availability: <https://learn.microsoft.com/en-us/windows/package-manager/winget/>
- WinGet portable roots: <https://github.com/microsoft/winget-cli/blob/master/doc/Settings.md> and <https://github.com/microsoft/winget-cli/blob/master/src/AppInstallerCommonCore/Runtime.cpp>
- Scoop `uv` manifest: <https://github.com/ScoopInstaller/Main/blob/master/bucket/uv.json>
- Scoop install and admin refusal: <https://github.com/ScoopInstaller/Scoop/blob/master/README.md>, <https://github.com/ScoopInstaller/Install/blob/master/install.ps1>
- Scoop `name@version`: <https://github.com/ScoopInstaller/Scoop/blob/master/libexec/scoop-install.ps1>
- PyPI `uv`: <https://pypi.org/pypi/uv/json>
- pip hash-checking mode: <https://pip.pypa.io/en/stable/topics/secure-installs/>
- PyPI `torch` 2.6.0: <https://pypi.org/pypi/torch/2.6.0/json>
- PyTorch wheel indexes: <https://download.pytorch.org/whl/cpu/torch/>, <https://download.pytorch.org/whl/cu124/torch/>
- `en_core_web_trf` 3.8.0: <https://github.com/explosion/spacy-models/releases/tag/en_core_web_trf-3.8.0>
- Go `os/exec` `Cmd.Env`: <https://pkg.go.dev/os/exec#Cmd>
- Repo: `cmd/sidecar_install.go`, `cmd/sidecar.go`, `sidecar/pyproject.toml`, `sidecar/uv.lock`, `sidecar/.python-version`
- Prior study: [windows-arm64-sidecar-and-ci-runners.md](windows-arm64-sidecar-and-ci-runners.md)
