# Windows ARM64 Sidecar Wheels, Windows Daemon IPC, and GitHub Actions Runner Matrix (`ssr-6qm.3`)

**Reader Takeaway:** Full native `win_arm64` Python Sidecar wheels work on Python 3.12 and 3.13 with zero compilation once four `sidecar/pyproject.toml` pins are updated. Because CPython 3.11–3.13 lacks `socket.AF_UNIX` on Windows, ship Windows v1 on the existing direct-stdio fallback (`daemon_other.go`) and add a Windows Named Pipe daemon in Phase 2. All three GitHub Actions hosted runners (`macos-15`/`macos-26`, `windows-2025`, `windows-11-arm`) are free on public repos and have enough disk and RAM for Sidecar smoke tests.

*Verification date: 2026-12-01 (live queries against PyPI JSON API, `https://download.pytorch.org/whl/cpu/torch/`, GitHub API, Hugging Face Hub API, local `uv 0.13.10` with `--no-build`, and local Go stdlib source).*

**Research Question:** For non-engineer distribution and Codex Desktop onboarding of `sesame-street-reader` across `darwin/arm64`, `windows/amd64`, and `windows/arm64` (Intel Mac `darwin/amd64` out of scope) on corporate-managed laptops without admin rights:

1. Does the full transitive Python Sidecar stack (`spacy` + `en_core_web_trf-3.8.0` + `gliner==0.2.21` + `torch`) have prebuilt native wheels on `win_arm64` for Python 3.11, 3.12, and 3.13? What pin/marker strategy preserves macOS version compatibility?
2. Which local per-user IPC mechanism works between the Go binary and the Python sidecar daemon on Windows without admin rights or firewall prompts?
3. Are GitHub Actions hosted runners for `darwin/arm64`, `windows/amd64`, and `windows/arm64` free on public repositories with sufficient CPU/RAM/disk for Sidecar smoke tests? Do `uv` and `python-build-standalone` natively support `windows/arm64`?

**Bottom Line:**

1. **Native `win_arm64` Sidecar wheels work 100% natively (zero compilation, zero x64 emulation) on Python 3.12 and 3.13** once four blockers in `sidecar/pyproject.toml` are fixed:
   - Tighten `requires-python` to `>=3.12,<3.14` (Python 3.11 fails on `win_arm64` because `pyyaml` has no `cp311-win_arm64` wheel).
   - Bump `spacy==3.8.8` to `spacy==3.8.18`.
   - Bump `torch==2.6.0` to `torch==2.9.1` (or `2.10.0`) and expand `[tool.uv.sources]` to `sys_platform == 'linux' or sys_platform == 'win32'`. PyPI has *zero* `win_arm64` `torch` wheels; `download.pytorch.org/whl/cpu` ships them for `2.8.0+cpu`–`2.15.0+cpu` (excluding `2.11.0+cpu`).
   - Lift `onnxruntime<1.24` on Windows (`onnxruntime>=1.24.2` adds `win_arm64` wheels, whereas `1.23.2` has none). Because `onnxruntime>=1.24.2` raises the macOS arm64 wheel floor from `macosx_13_0_arm64` to `macosx_14_0_arm64` (every other native pin stays at `macosx_11_0_arm64` through `torch==2.10.0`), a two-line marker split (`onnxruntime<1.24; sys_platform == 'darwin'` and `onnxruntime>=1.24.2; sys_platform != 'darwin'`) preserves macOS 13 compatibility in a single universal `uv.lock` verified with `uv lock --no-build`.
   - `protobuf==7.36.2` has no `win_arm64` binary wheel but installs its pure-Python `py3-none-any.whl` fallback with no runtime cost.
2. **CPython stdlib does NOT support `socket.AF_UNIX` on Windows in Python 3.11–3.13:**
   - `python/cpython#77589` and PR `#137420` remain open as of late 2026; `Modules/socketmodule.h` explicitly `#undef AF_UNIX` when `<sys/un.h>` is absent.
   - Go stdlib supports `AF_UNIX` on Windows 10 1803+, but the Python sidecar cannot bind it without a raw Winsock2 `ctypes` wrapper.
   - **Recommended phased path:** Ship Windows v1 on the existing direct-stdio fallback (`internal/sidecar/daemon_other.go`). Then add a **Windows Named Pipe daemon** (`github.com/Microsoft/go-winio` v0.6.4 on Go + Win32 `CreateNamedPipeW` via `ctypes` with explicit user-only SDDL DACL, `PIPE_REJECT_REMOTE_CLIENTS`, `FILE_FLAG_FIRST_PIPE_INSTANCE`, and overlapped I/O in `tunits.py`) for zero firewall prompts, zero stale socket files, and kernel-enforced per-user ACLs.
3. **All three CI runner targets are free and unlimited on public GitHub repositories** with enough disk and RAM for Sidecar smoke tests:
   - `windows-11-arm` (4 vCPU, 16 GB RAM, 14 GB SSD), `windows-2025` / `windows-latest` (4 vCPU, 16 GB RAM, 14 GB SSD), and `macos-15` / `macos-26` (`macos-latest`, 3 vCPU M1, 7 GB RAM, 14 GB SSD).
   - **Deprecation note:** `macos-14` was retired on GitHub Actions on November 2, 2026 (`actions/runner-images#13518`).
   - **Resource fit:** Peak Sidecar disk usage is ~2.7–3.2 GB (well within 14 GB SSD). macOS runners' 7 GB RAM cap requires non-parallel Sidecar test execution.
   - **Native ARM64 Python tooling:** `astral-sh/uv` (v0.13.12, Tier 2 on Windows ARM64), `astral-sh/setup-uv`, and `astral-sh/python-build-standalone` (`20261201`) all ship native `aarch64-pc-windows-msvc` binaries and managed Python 3.11/3.12/3.13 builds.

---

## 1. Sidecar Python Wheel Compatibility (`darwin/arm64`, `windows/amd64`, `windows/arm64`)

### 1.1 Current Repo State & Why `win_arm64` Fails Today

Current configuration in `sidecar/pyproject.toml`, `sidecar/.python-version` (`3.13`), and `sidecar/prefetch_gliner.py`:

* `requires-python = ">=3.11,<3.14"`
* `spacy==3.8.8`, `spacy-curated-transformers>=0.2.2,<0.3.0`, `en_core_web_trf-3.8.0` (whose wheel `METADATA` declares `Requires-Dist: spacy-curated-transformers <1.0.0,>=0.2.2` and spaCy `>=3.8.0,<3.9.0`), `click>=8.1`, `gliner==0.2.21`, `transformers>=4.38.2,<5`, `onnxruntime<1.24`, `truststore>=0.10.0,<0.11`, `torch==2.6.0`.
* `[tool.uv.sources]` routes `torch` to `https://download.pytorch.org/whl/cpu` **only** for `marker = "sys_platform == 'linux'"`.

Running `uv lock --no-build --system-certs` against the current `sidecar/pyproject.toml` with a `required-environments` entry for `win32` + `ARM64` + Python `3.13` fails immediately on `spacy==3.8.8`, and live index audits reveal **four independent `win_arm64` blockers**:

| # | Blocker in Current `sidecar/pyproject.toml` | Root Cause (Verified Live 2026-12-01) | Fix |
| :--- | :--- | :--- | :--- |
| 1 | `spacy==3.8.8` | Zero `win_arm64` wheels on [PyPI `spacy`](https://pypi.org/pypi/spacy/json). `win_arm64` wheels were added starting in `3.8.11` (note `3.8.14`/`3.8.15` omitted `cp313`; `3.8.16`–`3.8.18` cover `cp311`–`cp315`). | Pin `spacy==3.8.18` (satisfies `en_core_web_trf-3.8.0`'s `>=3.8.0,<3.9.0`). |
| 2 | `torch==2.6.0` + Linux-only `pytorch-cpu` marker | [PyPI `torch`](https://pypi.org/pypi/torch/json) publishes **zero** `win_arm64` wheels for *any* release (`2.6.0` through `2.15.0`). On [`download.pytorch.org/whl/cpu`](https://download.pytorch.org/whl/cpu/torch/), `2.6.0+cpu` has no `win_arm64` wheels; `2.7.0+cpu`/`2.7.1+cpu` have `cp312` only; `2.8.0+cpu`, `2.9.0+cpu`, `2.9.1+cpu`, `2.10.0+cpu`, `2.12.0+cpu`, `2.13.0+cpu`, `2.14.0+cpu`, `2.14.1+cpu`, and `2.15.0+cpu` ship `cp311`–`cp313` `win_arm64` wheels (`2.11.0+cpu` omitted `win_arm64`; `2.12.1+cpu` has `cp311` only). | Pin `torch==2.9.1` (or `2.10.0`) and change `[tool.uv.sources]` marker to `sys_platform == 'linux' or sys_platform == 'win32'`. |
| 3 | `onnxruntime<1.24` (locks `1.23.2`) | [PyPI `onnxruntime`](https://pypi.org/pypi/onnxruntime/json) `1.23.2` has zero `win_arm64` wheels. `win_arm64` wheels (`cp311`–`cp314`) begin in **`1.24.2`** (through latest `1.32.0`). `gliner==0.2.21` imports `onnxruntime` unconditionally at top level (`gliner/model.py:9`), so it is a hard runtime dependency even though inference runs on PyTorch (`model.safetensors`). | Use `onnxruntime>=1.24.2` on Windows/Linux (see §1.3 for macOS 13 vs. 14 marker split). |
| 4 | `requires-python = ">=3.11,<3.14"` | `transformers>=4.38.2,<5` requires `pyyaml>=5.1`. [PyPI `pyyaml`](https://pypi.org/pypi/pyyaml/json) (`6.0.3` and `6.0.4`) publishes `win_arm64` wheels **only** for `cp312`, `cp313`, `cp314`, `cp315` — **no `cp311-win_arm64` wheel exists in any release**. Empirically verified: `uv lock --no-build` fails for `python_version == '3.11'` on `win_arm64`. | Tighten to `requires-python = ">=3.12,<3.14"` (matches existing `sidecar/.python-version` = `3.13`). |

### 1.2 Full Transitive Native Dependency Audit (Live PyPI + `pytorch-cpu` + `uv lock --no-build`)

The complete dependency graph of `spacy==3.8.18`, `spacy-curated-transformers==0.2.2`, `en_core_web_trf==3.8.0`, `gliner==0.2.21`, `transformers==4.57.6`, and `torch==2.9.1` resolves to **70–73 packages** (depending on whether `onnxruntime` is marker-split). Of those, **23 are native or hybrid packages**. The rest are pure-Python `py3-none-any` wheels, including `spacy-curated-transformers==0.2.2`, `curated-transformers==0.1.1`, `gliner==0.2.21`, `transformers==4.57.6`, `en-core-web-trf==3.8.0`, `huggingface-hub==0.36.2`, `truststore==0.10.5`, `sympy==1.13.1`, `networkx`, and `pydantic`.

**Packages excluded from the transitive closure:**
- Live metadata checks confirm `gliner==0.2.21` declares only `torch>=2.0.0`, `transformers>=4.38.2`, `huggingface_hub>=0.21.4`, `tqdm`, `onnxruntime`, and `sentencepiece` ([PyPI `gliner/0.2.21`](https://pypi.org/pypi/gliner/0.2.21/json)).
- Neither `scipy`, `scikit-learn`, nor `pyarrow` is pulled in. Inside `gliner`, only the optional `gliner/multitask/classification.py` module imports `sklearn.metrics`, which `internal/sidecar/tunits.py` never imports.
- For future reference, live PyPI shows `scipy==1.18.1` has `win_arm64` for `cp312`/`cp313` and `scikit-learn==1.9.1` has `win_arm64` for `cp311`–`cp313`, whereas `pyarrow==26.0.1` still has zero `win_arm64` wheels.

Every native or hybrid package below was verified against live PyPI JSON metadata, `download.pytorch.org/whl/cpu`, and a live multi-platform `uv lock --no-build --system-certs` run across `darwin/arm64` (`3.12`, `3.13`), `windows/amd64` (`3.12`, `3.13`), `windows/arm64` (`3.12`, `3.13`), and `linux/x86_64` (`3.13`):

| Package (Candidate Pin/Lock) | Source | `darwin/arm64` Min macOS Wheel Tag | `win_amd64` (`3.11`/`3.12`/`3.13`) | `win_arm64` (`3.11`/`3.12`/`3.13`) | Notes / Source URL |
| :--- | :--- | :--- | :---: | :---: | :--- |
| **`torch==2.9.1`** (`+cpu` on Win/Linux) | PyPI (macOS) / `pytorch-cpu` (Win/Linux) | **`macosx_11_0_arm64`** | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | `win_arm64`: 90.5 MB; `win_amd64`: 105.7 MB ([`pytorch-cpu`](https://download.pytorch.org/whl/cpu/torch/), [PyPI](https://pypi.org/pypi/torch/json)). See §1.3 for `2.10.0` vs. `>=2.12.0`. |
| **`spacy==3.8.18`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | Replaces `3.8.8` (no `win_arm64`). Compatible with `en_core_web_trf-3.8.0` ([PyPI](https://pypi.org/pypi/spacy/3.8.18/json)). |
| **`thinc==8.3.14`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | Required by `spacy==3.8.18` (`>=8.3.12,<8.4.0`) ([PyPI](https://pypi.org/pypi/thinc/json)). |
| **`blis==1.3.4`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | First `blis` release with `win_arm64` wheels ([PyPI](https://pypi.org/pypi/blis/json)). |
| **`curated-tokenizers==0.0.10`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | Required by `spacy-curated-transformers==0.2.2` (`>=0.0.9,<0.1.0`) ([PyPI](https://pypi.org/pypi/curated-tokenizers/json)). |
| **`cymem==2.0.16`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | spaCy Cython memory pool ([PyPI](https://pypi.org/pypi/cymem/json)). |
| **`murmurhash==1.0.16`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | spaCy hashing ([PyPI](https://pypi.org/pypi/murmurhash/json)). |
| **`preshed==3.0.15`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | spaCy hash tables ([PyPI](https://pypi.org/pypi/preshed/json)). |
| **`srsly==2.5.6`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | spaCy msgpack/ujson serialization ([PyPI](https://pypi.org/pypi/srsly/json)). |
| **`onnxruntime==1.23.2`** *(macOS opt.)* | PyPI | **`macosx_13_0_arm64`** | 3.11, 3.12, 3.13 | **None** | Last `macosx_13_0_arm64` release ([PyPI](https://pypi.org/pypi/onnxruntime/json)). |
| **`onnxruntime==1.24.2`–`1.32.0`** | PyPI | **`macosx_14_0_arm64`** | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | First `win_arm64` release is `1.24.2`; raises macOS wheel floor to 14.0 ([PyPI](https://pypi.org/pypi/onnxruntime/json)). |
| **`protobuf==7.36.2`** *(via `onnxruntime`)* | PyPI | `macosx_10_9_universal2` | 3.11, 3.12, 3.13 (`abi3`) | **Pure-Py `py3-none-any.whl`** | Zero `win_arm64` native `upb` wheels in any version, but every 5.x/6.x/7.x release ships `py3-none-any.whl` ([PyPI](https://pypi.org/pypi/protobuf/json)). No perf impact: `tunits.py` runs GLiNER via PyTorch, not ONNX. |
| **`sentencepiece==0.2.3`** *(via `gliner`)* | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | Needed for DeBERTa-v3 `spm.model` tokenizer ([PyPI](https://pypi.org/pypi/sentencepiece/json)). |
| **`tokenizers==0.22.2`** *(via `transformers`)* | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 (`cp39-abi3`) | **3.11, 3.12, 3.13** (`cp39-abi3`) | Rust `abi3` wheel ([PyPI](https://pypi.org/pypi/tokenizers/json)). |
| **`safetensors==0.8.0`** *(via `transformers`)* | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 (`cp310-abi3`) | **3.11, 3.12, 3.13** (`cp310-abi3`) | Rust `abi3` wheel; loads GLiNER `model.safetensors` ([PyPI](https://pypi.org/pypi/safetensors/json)). |
| **`hf-xet==1.8.0`** *(via `huggingface-hub`)* | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 (`cp38-abi3`) | **3.11, 3.12, 3.13** (`cp38-abi3`) | Rust `abi3` wheel ([PyPI](https://pypi.org/pypi/hf-xet/json)). |
| **`numpy==2.5.5`** *(or `2.4.6`)* | PyPI | `macosx_11_0_arm64` (also `14_0`) | 3.12, 3.13 (`2.4.6` adds 3.11) | **3.12, 3.13** (`2.4.6` adds 3.11) | `2.5.5` ships both `macosx_11_0_arm64` and `macosx_14_0_arm64` for `cp312`/`cp313` ([PyPI](https://pypi.org/pypi/numpy/json)). |
| **`pyyaml==6.0.4`** *(via `transformers`)* | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.12, 3.13 only** (no `cp311`!) | Forces `requires-python = ">=3.12,<3.14"` for zero-build `win_arm64` ([PyPI](https://pypi.org/pypi/pyyaml/json)). |
| **`pydantic-core==2.50.5`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | Rust wheel ([PyPI](https://pypi.org/pypi/pydantic-core/json)). |
| **`regex==2026.11.30`** | PyPI | `macosx_10_13_universal2` / `11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | ([PyPI](https://pypi.org/pypi/regex/json)). |
| **`markupsafe==3.0.4`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | ([PyPI](https://pypi.org/pypi/markupsafe/json)). |
| **`charset-normalizer==3.5.3`** | PyPI | `macosx_10_9_universal2` / `10_13` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | ([PyPI](https://pypi.org/pypi/charset-normalizer/json)). |
| **`wrapt==2.5.2`** | PyPI | `macosx_11_0_arm64` | 3.11, 3.12, 3.13 | **3.11, 3.12, 3.13** | ([PyPI](https://pypi.org/pypi/wrapt/json)). |

### 1.3 Minimum macOS Version Floor (`macosx_XX_0_arm64`) & Marker-Split vs. Floor-Raise Evaluation

Dropping Intel Mac (`darwin/amd64`) does **not** make a global `onnxruntime>=1.24.2` bump free for Apple Silicon (`darwin/arm64`). Live PyPI wheel-tag inspection reveals:

* **Every native package except `onnxruntime` and `torch>=2.12.0` retains a `macosx_11_0_arm64` (macOS 11 Big Sur) or older wheel tag:**
  * `torch==2.6.0`, `2.9.0`, `2.9.1`, `2.10.0` (standard GIL `cp311`/`cp312`/`cp313`), and `2.11.0` all ship `macosx_11_0_arm64` wheels (`torch==2.10.0` uses `macosx_14_0_arm64` only for free-threaded `cp313t`).
  * **`torch>=2.12.0` (`2.12.0`–`2.15.0`) drops `macosx_11_0_arm64` entirely** and requires **`macosx_14_0_arm64`**.
  * `spacy==3.8.18`, `thinc==8.3.14`, `blis==1.3.4`, `curated-tokenizers==0.0.10`, `sentencepiece==0.2.3`, `numpy==2.5.5`, `safetensors==0.8.0`, `tokenizers==0.22.2`, `pyyaml==6.0.4`, `pydantic-core==2.50.5`, and all other spaCy Cython libraries ship `macosx_11_0_arm64` wheels.
* **`onnxruntime` is the sole binding macOS floor constraint if `torch` stays at `2.9.1` or `2.10.0`:**
  * `onnxruntime==1.23.2` → **`macosx_13_0_arm64`** (macOS 13 Ventura+, zero `win_arm64` wheels).
  * `onnxruntime>=1.24.2` (through `1.32.0`) → **`macosx_14_0_arm64`** (macOS 14 Sonoma+, includes `win_arm64` wheels).

Two clean strategies both pass `uv lock --no-build --system-certs` in a single universal `uv.lock`:

| Dimension | Strategy A: Per-Platform `onnxruntime` Marker Split | Strategy B: Uniform `onnxruntime>=1.24.2` |
| :--- | :--- | :--- |
| **`pyproject.toml` lines** | `"onnxruntime<1.24; sys_platform == 'darwin'"` and `"onnxruntime>=1.24.2; sys_platform != 'darwin'"` | `"onnxruntime>=1.24.2"` |
| **Apple Silicon macOS floor** | **macOS 13.0 (Ventura)** (`macosx_13_0_arm64`), matching `uv`'s own macOS 13+ support floor ([uv platform policy](https://docs.astral.sh/uv/reference/policies/platforms/)). | **macOS 14.0 (Sonoma)** (`macosx_14_0_arm64`). |
| **`uv.lock` complexity** | 73 locked package entries (two `onnxruntime` entries: `1.23.2` for `darwin`, `1.32.0` for Windows/Linux). Verified `uv lock --no-build` exit 0. | 70 locked package entries (one uniform `onnxruntime` across all OSes). Verified `uv lock --no-build` exit 0. |
| **CI testability on GitHub Actions** | GitHub Actions retired `macos-14` on 2026-11-02 (`actions/runner-images#13518`); hosted CI only runs `macos-15` and `macos-26`, so macOS 13 compatibility is wheel-tag guaranteed rather than CI-exercised. | Same CI coverage (`macos-15`/`macos-26`), and future-proofed when `torch` eventually moves to `>=2.12.0` (`macosx_14_0_arm64`). |
| **Risk on lagging corporate Mac fleets** | Protects corporate Macs still on macOS 13 Ventura (at negligible maintenance cost since `tunits.py` never runs ONNX inference). | Blocks macOS 13 corporate laptops outright with a wheel-tag install error; fine if enterprise MDM already enforces macOS 14+/15+. |

**Recommendation:** Adopt **Strategy A** (per-platform marker split) paired with **`torch==2.9.1`** (or **`2.10.0`**). This keeps the macOS 13 (`macosx_13_0_arm64`) floor matching `uv`'s own macOS 13+ support policy while unlocking native `win_arm64` wheels immediately. Collapse to Strategy B only when the project bumps `torch` to `>=2.12.0` (which moves `torch` itself to `macosx_14_0_arm64`) or formally sets macOS 14+ as the minimum supported OS.

### 1.4 Compatibility Audit of `torch==2.9.1` / `spacy==3.8.18` with `tunits.py` & Models

Static source inspection of the installed packages in `sidecar/.venv` and upstream metadata confirms runtime compatibility:

- **`spacy==3.8.18` + `en_core_web_trf==3.8.0`:** `en_core_web_trf-3.8.0`'s `METADATA` specifies `spacy >=3.8.0,<3.9.0` and `spacy-curated-transformers >=0.2.2,<1.0.0`. `spacy==3.8.18` ([PyPI](https://pypi.org/pypi/spacy/3.8.18/json)) requires `thinc>=8.3.12,<8.4.0` (`8.3.14`), `srsly>=2.5.3,<3.0.0` (`2.5.6`), and `click>=8.2.1,<9.0.0`. The explicit `click>=8.1` workaround comment is worth revisiting, though keeping it is harmless.
- **`torch.load` / `weights_only=True`:** PyTorch switched `torch.load` to `weights_only=True` in PyTorch 2.6.0, which `sidecar/pyproject.toml` **already** runs cleanly. `thinc/shims/pytorch.py:261` calls `model.load_state_dict(torch.load(filelike, map_location=device))` (tensor state dicts only, compatible with `weights_only=True`). `spacy_curated_transformers/models/architectures.py:804` (`build_pytorch_checkpoint_loader_v1`) is a training-only initializer not invoked during `spacy.load("en_core_web_trf")`. `gliner/model.py:818` already passes `weights_only=True`, and `prefetch_gliner.py` downloads `model.safetensors`, loaded via `safetensors`.
- **`internal/sidecar/tunits.py` cold-start monkeypatches:** `_skip_weight_init()` temporarily no-ops `torch.nn.init.{normal_,uniform_,kaiming_uniform_,xavier_uniform_,zeros_,ones_}` and `torch.Tensor.normal_`. `_inference_mode()` wraps `torch.inference_mode()`. None of these APIs were removed in PyTorch 2.9.1 or 2.10.0. When implementing the pin bump, run `mise run test:sidecar` and `mise run bdd` to confirm byte-for-byte JSON parity against golden outputs.

**Why `torch==2.9.1` over `2.10.0`–`2.15.0`:**

| PyTorch Version | `win_arm64` (`pytorch-cpu`) | `darwin/arm64` (PyPI) | Verdict |
| :--- | :--- | :--- | :--- |
| **`2.9.1`** ([release](https://github.com/pytorch/pytorch/releases/tag/v2.9.1)) | Full `cp311`–`cp313` | `macosx_11_0_arm64` | **Recommended** mature patch release. |
| **`2.10.0`** | Full `cp311`–`cp313` | `macosx_11_0_arm64` (standard GIL) | Equally viable newer option. |
| **`2.11.0` / `2.12.1`** | `2.11.0`: none; `2.12.1`: `cp311` only | `2.11.0`: `11_0`; `2.12.1`: `14_0` | **Avoid** (missing `win_arm64` wheels). |
| **`2.12.0`–`2.15.0`** | Full `cp311`–`cp313` (except `2.12.1`) | **`macosx_14_0_arm64`** (drops `11_0`) | Defer until macOS 14+ becomes the floor. |

### 1.5 Recommended `sidecar/pyproject.toml` Pin & `[tool.uv.sources]` Strategy

```toml
[project]
name = "sesame-sidecar"
version = "0.1.0"
requires-python = ">=3.12,<3.14"
dependencies = [
    # Pinned exactly. en_core_web_trf 3.8.0 requires spacy >=3.8.0,<3.9.0;
    # spacy>=3.8.16 provides full cp311-cp314 win_arm64 wheels alongside macosx_11_0_arm64.
    "spacy==3.8.18",
    "spacy-curated-transformers>=0.2.2,<0.3.0",
    "click>=8.2.1",
    "gliner==0.2.21",
    "transformers>=4.38.2,<5",
    # Preserve macOS 13 Ventura (macosx_13_0_arm64) on Apple Silicon while enabling
    # native win_arm64 wheels (>=1.24.2) on Windows and Linux.
    "onnxruntime<1.24; sys_platform == 'darwin'",
    "onnxruntime>=1.24.2; sys_platform != 'darwin'",
    "truststore>=0.10.0,<0.11",
    "en-core-web-trf @ https://github.com/explosion/spacy-models/releases/download/en_core_web_trf-3.8.0/en_core_web_trf-3.8.0-py3-none-any.whl",
    # 2.9.1+cpu provides cp311-cp313 win_arm64 & win_amd64 wheels on pytorch-cpu
    # while keeping macosx_11_0_arm64 on PyPI (2.12+ raises macOS to 14.0).
    "torch==2.9.1",
]

[tool.uv]
required-environments = [
    "sys_platform == 'darwin' and platform_machine == 'arm64' and python_version == '3.13'",
    "sys_platform == 'win32' and platform_machine == 'AMD64' and python_version == '3.13'",
    "sys_platform == 'win32' and platform_machine == 'ARM64' and python_version == '3.13'",
    "sys_platform == 'linux' and platform_machine == 'x86_64' and python_version == '3.13'",
]

[tool.uv.sources]
torch = [
    { index = "pytorch-cpu", marker = "sys_platform == 'linux' or sys_platform == 'win32'" },
]

[[tool.uv.index]]
name = "pytorch-cpu"
url = "https://download.pytorch.org/whl/cpu"
explicit = true
```

**Two Windows deployment notes discovered during verification:**
- **Corporate TLS inspection:** Just as `sidecar/prefetch_gliner.py` injects `truststore`, `uv` behind SSL-inspecting proxies requires `UV_SYSTEM_CERTS=true` (or `--system-certs`, verified in `uv 0.13.10` CLI help). This tells `uv sync` to trust the OS root store when fetching `download.pytorch.org` and PyPI.
- **Windows venv interpreter path:** `cmd/sidecar.go:103` currently hardcodes `<data dir>/sesame-street-reader/sidecar/.venv/bin/python` under `$XDG_DATA_HOME` or `~/.local/share`. On Windows, `uv` creates `.venv\Scripts\python.exe`, and user-local non-admin data lives under `%LOCALAPPDATA%` (`os.UserCacheDir()` or `LOCALAPPDATA`). The packaging and installer track will need to adapt this path.

---

## 2. Windows Per-User Local IPC for the Sidecar Daemon

### 2.1 Audit of the Existing Unix Daemon Implementation

Inspecting `internal/sidecar/daemon_unix.go`, `internal/sidecar/daemon_other.go`, `internal/sidecar/sysproc_unix.go`, `internal/sidecar/sysproc_other.go`, and `internal/sidecar/tunits.py:2591-2963` shows that the current daemon relies on **seven Unix-only primitives**:

| Unix-Only Primitive | Go Implementation | Python Implementation (`tunits.py`) | Windows Gap |
| :--- | :--- | :--- | :--- |
| **1. Transport (`AF_UNIX`)** | `net.DialContext(ctx, "unix", sockPath)` (`daemon_unix.go:115`) | `socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)` (`tunits.py:2871`) | `socket.AF_UNIX` is undefined in CPython 3.11–3.13 on Windows. |
| **2. Ownership & mode checks** | `os.MkdirAll(dir, 0o700)`, `fi.Sys().(*syscall.Stat_t).Uid == os.Getuid()`, `fi.Mode().Perm()&0o077 == 0`, `syscall.Access(dir, 3)` (`daemon_unix.go:88-101`) | `os.umask(0o177)` + `stat.S_ISSOCK(os.lstat(socket_path).st_mode)` (`tunits.py:2786-2794`) | POSIX UID/mode bits do not enforce Windows ACLs. |
| **3. Startup lock** | `os.OpenFile(..., syscall.O_NOFOLLOW\|syscall.O_NONBLOCK, 0o600)` + `syscall.Flock(fd, syscall.LOCK_EX\|syscall.LOCK_NB)` (`daemon_unix.go:169,223`) | Not stated | Requires Win32 mutex or `LockFileEx`. |
| **4. Detachment & group kill** | `cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}` (`daemon_unix.go:259`); `syscall.Kill(-pid, SIGKILL)` (`sysproc_unix.go:24`) | Not stated | Requires Windows `CreationFlags` (`CREATE_NO_WINDOW`, etc.). |
| **5. Graceful shutdown signals** | Not stated | `signal.signal(signal.SIGTERM, stop)` (`tunits.py:2877`) | Windows has no POSIX `SIGTERM` IPC delivery (`TerminateProcess` kills immediately; detached processes have no console for `CTRL_C_EVENT`/`CTRL_BREAK_EVENT`; [CPython 3.13 `signal` docs](https://raw.githubusercontent.com/python/cpython/3.13/Doc/library/signal.rst)). |
| **6. Queued client disconnect detection** | Not stated | `_is_peer_disconnected(conn)` uses `select.kqueue` or `select.poll` (`tunits.py:2591-2616`) | Neither exists on Windows; falls through to `return False`. |
| **7. Stale socket error classification** | `errors.Is(err, syscall.ENOENT) \|\| errors.Is(err, syscall.ECONNREFUSED) \|\| errors.Is(err, syscall.ENOTSOCK)` (`daemon_unix.go:158-160`) | Not stated | Windows returns Winsock error codes instead of POSIX errno. |

**Current fallback:** On non-Unix platforms today, `internal/sidecar/daemon_other.go` (`//go:build !unix || aix || solaris`) sets `daemonSupported = false` and transparently falls back to direct stdio `Start(ctx, cfg)`.

### 2.2 Verification of `AF_UNIX` in Go Stdlib vs. CPython Stdlib on Windows

| Runtime | Windows `AF_UNIX` Status | Key Finding |
| :--- | :--- | :--- |
| **Go stdlib (`net`)** | **Supported** (with caveats) | Works on Windows 10 build 17063 (1803)+ and Windows 11 for pathname `SOCK_STREAM` sockets (`golang/go#26072`). |
| **CPython stdlib (`socket`)** | **Not supported** (Python 3.11–3.13) | `Modules/socketmodule.h` explicitly `#undef AF_UNIX` when `<sys/un.h>` is absent. `python/cpython#77589` and PR `#137420` remain open. |

**Go stdlib findings (`net` package on Windows):**
- **Implementation:** `src/net/unixsock_posix.go` carries build tag `//go:build unix || js || wasip1 || windows`, and `src/syscall/syscall_windows.go:892-960` implements `SockaddrUnix` (`AF_UNIX`, `UNIX_PATH_MAX = 108` bytes from `<afunix.h>`, verified in local Go stdlib `src/syscall/types_windows.go:1212`). `net.Listen("unix", ...)` and `net.Dial("unix", ...)` work on Windows 10 build 17063 (1803)+ and Windows 11 for `SOCK_STREAM` pathname sockets (`golang/go#26072`).
- **Reparse point `os.Stat` bug (fixed in Go 1.23+):** Earlier Go versions returned `ERROR_CANT_ACCESS_FILE` or omitted `os.ModeSocket` when calling `os.Stat` on a Windows `AF_UNIX` socket file ([`golang/go#33357`](https://github.com/golang/go/issues/33357), [`golang/go#57535`](https://github.com/golang/go/issues/57535)). Go 1.23+ fixed this via CL 561937 by checking `windows.IO_REPARSE_TAG_AF_UNIX` (`0x80000023`) and setting `os.ModeSocket` (verified in local Go stdlib `src/os/types_windows.go:210-211`).
- **`os.Chmod` and `os.umask` do NOT set ACLs:** Verified in Go stdlib `src/os/file.go:636-640` and `src/syscall/syscall_windows.go:759-773`—`Chmod` on Windows *only* toggles `FILE_ATTRIBUTE_READONLY` via `SetFileAttributes`. Access control depends on NTFS DACL inheritance of the parent directory (`%LOCALAPPDATA%` inherits user+SYSTEM+Administrators DACLs, whereas shared temp dirs do not).
- **107-byte usable path limit:** `UNIX_PATH_MAX` in `<afunix.h>` is 108 bytes including NUL (`107` bytes max). Corporate Windows paths like `C:\Users\first.last.corp\AppData\Local\sesame-street-reader\run\s-abcdef123456.sock` can exceed 107 bytes, requiring short paths under `%LOCALAPPDATA%\ssr\` or `%TEMP%` with a length guard.
- **Stale 0-byte socket files:** Unlike Named Pipes, Windows `AF_UNIX` leaves a 0-byte reparse-point file on disk after an abnormal exit. Subsequent `bind()` fails with `WSAEADDRINUSE` until unlinked, and `connect()` to a stale file returns `WSAECONNREFUSED` (or `WSAENETUNREACH` on some edge cases) rather than POSIX `syscall.ECONNREFUSED` unless mapped via `golang.org/x/sys/windows`.
- **Feature subset & firewall:** Windows `AF_UNIX` supports **only** pathname `SOCK_STREAM`—no `SOCK_DGRAM`, `SOCK_SEQPACKET`, abstract namespace sockets, or `SCM_RIGHTS` FD passing ([`microsoft/WSL#4240#issuecomment-620805115`](https://github.com/microsoft/WSL/issues/4240#issuecomment-620805115)). Because `afunix.sys` runs locally without TCP/IP, it does **not** trigger Windows Defender Firewall prompts.

**CPython stdlib findings (`socket.AF_UNIX` on Windows — NOT SUPPORTED in Python 3.11, 3.12, or 3.13):**
- Directly verified in CPython 3.13's [`Modules/socketmodule.h:97-101`](https://raw.githubusercontent.com/python/cpython/3.13/Modules/socketmodule.h):
  ```c
  #ifdef HAVE_SYS_UN_H
  # include <sys/un.h>
  #else
  # undef AF_UNIX
  #endif
  ```
- Windows MSVC builds do not define `HAVE_SYS_UN_H` (Windows exposes `SOCKADDR_UN` in `<afunix.h>`), so `socket.AF_UNIX` is **undefined** on Windows. CPython's [`Doc/library/socket.rst:350-351`](https://raw.githubusercontent.com/python/cpython/3.13/Doc/library/socket.rst) states: *"If the `AF_UNIX` constant is not defined then this protocol is unsupported."*
- Tracking issue [`python/cpython#77589`](https://github.com/python/cpython/issues/77589) ("Enable AF_UNIX support in Windows", opened 2018) and PR [`python/cpython#137420`](https://github.com/python/cpython/pull/137420) remain **open and unmerged** as of 2026-11-26. Even once merged, it would target a future Python 3.16+, never backported to 3.12/3.13.
- **Verdict: Rule out `AF_UNIX` on Windows.** Using `AF_UNIX` would require re-implementing Winsock2 `WSASocketW`/`bind`/`listen`/`accept`/`recv`/`send` directly via `ctypes` against `ws2_32.dll` inside `tunits.py`, forfeiting Python's `socket` wrapper and inheriting every Windows `AF_UNIX` path-length and stale-file quirk.

### 2.3 Evaluation of Windows IPC Alternatives

| Option | Go Side | Python Side (`tunits.py`) | Per-User Security & Firewall/EDR | Stale State & Path Limits | Engineering Complexity & Latency |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **1. Windows `AF_UNIX`** | Stdlib `net.Dial("unix", ...)` (works on Win10 1803+) | **Blocked in CPython 3.11–3.13** (`python/cpython#77589`); requires raw `ctypes` Winsock2 wrapper | Relies on NTFS directory DACLs (`os.Chmod`/`umask` no-ops); no Windows Firewall prompt | Stale 0-byte reparse files left after crash; 107-byte path limit tight under `%LOCALAPPDATA%` | High fragile `ctypes` Winsock code for an unsupported CPython path. **Not recommended.** |
| **2. Windows Named Pipes** | [`github.com/Microsoft/go-winio`](https://github.com/microsoft/go-winio) (`v0.6.4`, MIT, pure Go via `golang.org/x/sys/windows`, zero cgo, works on `amd64` & `arm64`) | Win32 `CreateNamedPipeW` / `ConnectNamedPipe` / `ReadFile` / `WriteFile` via `ctypes` (`kernel32` + `advapi32`) with `FILE_FLAG_OVERLAPPED` | **Best OS-native isolation** *if* explicit SDDL DACL + `PIPE_REJECT_REMOTE_CLIENTS` + `FILE_FLAG_FIRST_PIPE_INSTANCE` are set (see critical caveat below). Runs over NPFS (`\Device\NamedPipe\`); **never touches TCP/IP or Windows Firewall**. | **Zero stale files** — kernel deletes pipe automatically when last handle closes ([Microsoft Learn](https://learn.microsoft.com/en-us/windows/win32/api/namedpipeapi/nf-namedpipeapi-createnamedpipew)). 256-char name limit (`\\.\pipe\ssr-<hash>`). | Moderate (~150–200 LOC in `tunits.py` + `daemon_windows.go`); ~0.3–0.5s warm latency matching Unix ADR 0003. **Best long-term Windows daemon.** |
| **3. Loopback TCP (`127.0.0.1:0` + auth token)** | Stdlib `net.Dial("tcp", "127.0.0.1:<port>")` | Stdlib `socket.AF_INET` bound explicitly to `("127.0.0.1", 0)` | Binding explicit `127.0.0.1` (never `0.0.0.0` / `""`) avoids standard Windows Defender Firewall inbound prompts (WFP tags loopback with `FWP_CONDITION_FLAG_IS_LOOPBACK`, [Microsoft Learn WFP](https://learn.microsoft.com/en-us/windows/win32/fwp/filtering-condition-flags-); contrast wildcard prompt in [`vitejs/vite#23766`](https://github.com/vitejs/vite/issues/23766)). **Risk:** any local user/process can connect unless a random per-daemon bearer token is enforced over the wire; corporate third-party EDR/DLP firewalls may still alert on or block `python.exe` opening TCP listeners. | Requires discovery file (`port` + secret `token`) in user-private `%LOCALAPPDATA%` with stale-port / ephemeral port-reuse handling after daemon exit. | Lowest Python/Go code (~100 LOC), zero new Go deps; ~0.3–0.5s warm latency. Secondary choice due to corporate EDR TCP-listener risk and weaker OS peer isolation. |
| **4. Direct stdio (`daemon_other.go`, no daemon)** | Already implemented (`daemonSupported = false` -> `Start(ctx, cfg)`) | Already implemented (stdio path in `tunits.py`) | Anonymous OS pipes inherited directly by child process; zero listening endpoints, zero firewall/ACL surface, zero background process persistence. | Zero stale state, zero cleanup, zero detached process lifecycle issues. | **Zero new code** for Windows v1. Pays cold-start latency on every invocation: ~4.0–4.6s on Apple Silicon (ADR 0003), likely ~6–12s `[INFERENCE]` on corporate Windows laptops where Microsoft Defender Real-Time Protection scans Python/PyTorch `.py`/`.pyd` imports on NTFS without Dev Drive exclusions. |

### 2.4 Critical Security & Implementation Details for Option 2 (Windows Named Pipes)

Primary Microsoft Learn documentation identifies **four mandatory invariants** for a Windows Named Pipe daemon. Violating any one creates a real security or hang bug:

1. **NEVER pass `lpSecurityAttributes = NULL` (rules out CPython's `multiprocessing.connection.PipeListener` as-is):**
   - **Risk:** CPython 3.13 [`Lib/multiprocessing/connection.py:693-699`](https://raw.githubusercontent.com/python/cpython/3.13/Lib/multiprocessing/connection.py) shows `PipeListener._new_handle` calls `_winapi.CreateNamedPipe(..., _winapi.NULL)` and omits `PIPE_REJECT_REMOTE_CLIENTS`. Per [Microsoft Learn `CreateNamedPipeW`](https://learn.microsoft.com/en-us/windows/win32/api/namedpipeapi/nf-namedpipeapi-createnamedpipew) and [Named Pipe Security and Access Rights](https://learn.microsoft.com/en-us/windows/win32/ipc/named-pipe-security-and-access-rights): *"If `lpSecurityAttributes` is `NULL` ... The ACLs in the default security descriptor for a named pipe grant full control to the LocalSystem account, administrators, and the creator owner. **They also grant read access to members of the Everyone group and the anonymous account.**"*
   - **Required fix:** Build an explicit `SECURITY_ATTRIBUTES` via `advapi32.ConvertStringSecurityDescriptorToSecurityDescriptorW` with a protected DACL SDDL granting access only to the current user's SID (or `OW` Creator Owner + `SY` LocalSystem + `BA` Builtin Administrators, e.g., `D:P(A;;GA;;;<USER_SID>)(A;;GA;;;SY)`). Pass `PIPE_REJECT_REMOTE_CLIENTS` (`0x00000008`) in `dwPipeMode`.
2. **Prevent pipe squatting with `FILE_FLAG_FIRST_PIPE_INSTANCE`:**
   - Pass `FILE_FLAG_FIRST_PIPE_INSTANCE` (`0x00080000`) when creating the initial pipe instance. Startup then fails with `ERROR_ACCESS_DENIED` if another process already holds `\\.\pipe\ssr-<user-sid-hash>-<cfg-hash>`.
   - Include the user's SID in the pipe name so two users on a shared Windows host never collide in the global `\Device\NamedPipe\` namespace.
3. **Use `FILE_FLAG_OVERLAPPED` for idle timeout & shutdown:**
   - Synchronous `ConnectNamedPipe` blocks indefinitely with no timeout.
   - Create pipe instances with `PIPE_ACCESS_DUPLEX | FILE_FLAG_OVERLAPPED` and wait with `WaitForMultipleObjects([connect_event, stop_event], False, timeout_ms)`. This supports `tunits.py`'s idle TTL and shutdown without leaking threads.
4. **Replace Unix daemon launcher primitives cleanly in `daemon_windows.go`:**
   - **Startup lock:** Use a named session-local mutex `CreateMutexW(nil, false, "Local\\ssr-daemon-<hash>")` or `windows.LockFileEx` via `golang.org/x/sys/windows` (already an indirect dependency in `go.mod` at `v0.48.0`) instead of `syscall.Flock`.
   - **Process detachment:** Use `syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS | windows.CREATE_NO_WINDOW}` instead of `Setsid: true`. `CREATE_NO_WINDOW` prevents flashing a console window when invoked from Codex Desktop.
   - **Go client dialing:** Use `winio.DialPipeContext(ctx, pipePath)` from `github.com/Microsoft/go-winio` (`v0.6.4`, verified in [`pipe.go:255-274`](https://raw.githubusercontent.com/microsoft/go-winio/main/pipe.go)). It defaults to `PipeImpLevelAnonymous` (preventing server impersonation of the client token) and returns a standard `net.Conn` compatible with `internal/sidecar.Client`.

### 2.5 Windows IPC Recommendation

- **Phase 1 (Initial Windows rollout / MVP distribution):** Keep `daemon_other.go`'s transparent stdio fallback (`daemonSupported = false`). Windows packaging, `win_arm64` wheels, and Codex Desktop integration can ship immediately with zero Windows IPC risk, zero firewall/EDR friction, and zero background daemon lifecycle edge cases. Add `CREATE_NO_WINDOW` in `sysproc_windows.go` so stdio subprocesses never flash console windows under Codex Desktop.
- **Phase 2 (Warm latency optimization on Windows):** Implement **Windows Named Pipes** (`go-winio` + Python `ctypes` with explicit user-SID SDDL, `PIPE_REJECT_REMOTE_CLIENTS`, `FILE_FLAG_FIRST_PIPE_INSTANCE`, and `FILE_FLAG_OVERLAPPED`). Avoid `AF_UNIX` (blocked in CPython 3.11–3.13). Avoid loopback TCP unless Named Pipe `ctypes` maintenance proves undesirable and corporate EDR testing explicitly approves loopback `python.exe` listeners.

---

## 3. GitHub Actions Runner Matrix & `uv` / `python-build-standalone` Support

### 3.1 Hosted Runner Specifications & Free-Tier Availability (Public vs. Private Repos)

Verified directly from [GitHub Docs: GitHub-hosted runners reference](https://docs.github.com/en/actions/reference/runners/github-hosted-runners), [GitHub Changelog (Aug 7, 2025 — public arm64 GA)](https://github.blog/changelog/2025-08-07-arm64-hosted-runners-for-public-repositories-are-now-generally-available), [GitHub Changelog (Jan 29, 2026 — private arm64 GA)](https://github.blog/changelog/2026-01-29-arm64-standard-runners-are-now-available-in-private-repositories), and the live `actions/runner-images` READMEs:

| Target Platform | Recommended `runs-on` Label | Public Repo (Free & Unlimited) | Private Repo (Included Plan Minutes / Per-Min) | Preinstalled Tooling (Verified Nov 2026 Images) | Critical Deprecation / Image Notes |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`darwin/arm64`** | `macos-15` or `macos-26` (`macos-latest`) | **3 vCPU (M1), 7 GB RAM, 14 GB SSD** | **3 vCPU (M1), 7 GB RAM, 14 GB SSD** | Go 1.26.11 default ([`#15253`](https://github.com/actions/runner-images/issues/15253)), Python 3.11–3.15 cached ([`macos-15-arm64-Readme.md`](https://github.com/actions/runner-images/blob/main/images/macos/macos-15-arm64-Readme.md), [`macos-26-arm64-Readme.md`](https://github.com/actions/runner-images/blob/main/images/macos/macos-26-arm64-Readme.md)) | **`macos-14` Sonoma WAS RETIRED on GitHub Actions on Nov 2, 2026** ([`actions/runner-images#13518`](https://github.com/actions/runner-images/issues/13518)). `macos-latest` migrated to `macos-26` in June 2026 ([`#14167`](https://github.com/actions/runner-images/issues/14167)). |
| **`windows/amd64`** | `windows-2025` (or `windows-latest`) | **4 vCPU, 16 GB RAM, 14 GB SSD** | **2 vCPU, 8 GB RAM, 14 GB SSD** | Go 1.26.11, Python 3.12+ cached, Git Bash 5.3 ([`Windows2025-VS2026-Readme.md`](https://github.com/actions/runner-images/blob/main/images/windows/Windows2025-VS2026-Readme.md)) | Avoid `windows-2025-vs2026` (deprecating Dec 1, 2026 in favor of `windows-2025`/`windows-latest` with VS 2027, [`#15373`](https://github.com/actions/runner-images/issues/15373)). `D:` drive switched to ReFS on Nov 30, 2026 ([`#15315`](https://github.com/actions/runner-images/issues/15315)). |
| **`windows/arm64`** | `windows-11-arm` | **4 vCPU, 16 GB RAM, 14 GB SSD** | **2 vCPU, 8 GB RAM, 14 GB SSD** | Windows 11 Enterprise Build 26200, Go 1.26.11, Python **3.12.10, 3.13.17**, 3.14.10, 3.15.2 cached ([`Windows11-VS2026-Arm64-Readme.md`](https://github.com/actions/runner-images/blob/main/images/windows/Windows11-VS2026-Arm64-Readme.md)) | Avoid `windows-11-vs2026-arm` (deprecating Dec 1, 2026, [`#15373`](https://github.com/actions/runner-images/issues/15373)). Actions workspace moved to `D:` (ReFS) starting Nov 30, 2026 ([`#15314`](https://github.com/actions/runner-images/issues/15314), [`#15315`](https://github.com/actions/runner-images/issues/15315)) — **never hardcode `C:`**; always use `GITHUB_WORKSPACE` / `RUNNER_TEMP`. |

### 3.2 Sidecar Resource Footprint vs. Hosted Runner Disk & RAM Limits

Measured directly from the local `sidecar/.venv` and live Hugging Face / PyTorch / GitHub artifact headers (2026-12-01):

| Component | Download Size | Unpacked Disk Size | Notes |
| :--- | ---: | ---: | :--- |
| `en_core_web_trf-3.8.0-py3-none-any.whl` | 436.2 MB | 477.5 MB | Measured from GitHub Releases `Content-Length` & `sidecar/.venv`. |
| `torch==2.9.1+cpu` (`win_arm64` / `win_amd64`) | 90.5 / 105.7 MB | ~293 MB | Measured from `pytorch-cpu` `Content-Length` & `sidecar/.venv` (`torch` 292.5 MB). |
| Remaining Python packages (`onnxruntime`, `transformers`, `spacy`, `gliner`, etc.) | ~150 MB | ~282 MB | Total `sidecar/.venv` measured at **1,052.2 MB** (~1.05 GB). |
| Pinned GLiNER + DeBERTa tokenizer cache (`sidecar/prefetch_gliner.py`) | **747.0 MB** | **~747 MB** | Exact HF API sizes: `urchade/gliner_medium-v2.1@40ec4193` `model.safetensors` (744.57 MB) + `microsoft/deberta-v3-base@8ccc9b6f` `spm.model` (2.35 MB) + JSON configs. |
| Managed Python (`python-build-standalone` `3.13.18`) | ~46 MB | ~150 MB | Only needed if not using runner-cached Python 3.13.17. |
| `uv` download/wheel cache during sync | ~700–900 MB | ~700–900 MB | Reclaimable via `uv cache clean` or `setup-uv` `prune-cache: true`. |
| **Total Peak CI Disk Footprint** | **~1.4–1.5 GB** | **~2.7–3.2 GB** | **Fits comfortably inside the 14 GB SSD allocation** on all three runners. |

**RAM caution on `macos-15` / `macos-26` (7 GB RAM) and private Windows runners (8 GB RAM):**
* Loading `en_core_web_trf` (RoBERTa-base) + `gliner_medium-v2.1` (DeBERTa-v3-base) simultaneously consumes ~2.0–3.5 GB RSS `[INFERENCE]` (plus Go build/test overhead).
* On public `windows-11-arm` and `windows-2025` (16 GB RAM), headroom is generous.
* On **`macos-15` / `macos-26` (7 GB RAM)**, keep Sidecar smoke tests serial (avoid `pytest-xdist` or concurrent Go tests spawning multiple independent Sidecar processes simultaneously; daemon reuse keeps only one Python process resident).

### 3.3 `uv` and `python-build-standalone` Support on `windows/arm64`

Verified directly from official Astral documentation, GitHub Releases API, `setup-uv` source, and local `uv python list --all-platforms`:

**Native `uv` binary for `windows/arm64`:**
- **Official release:** [`astral-sh/uv` release `0.13.12`](https://github.com/astral-sh/uv/releases/tag/0.13.12) (2026-12-01) publishes native **`uv-aarch64-pc-windows-msvc.zip`** (15.3 MB, SHA-256 checksummed), alongside `uv-x86_64-pc-windows-msvc.zip` (15.0 MB) and `uv-aarch64-apple-darwin.tar.gz` (14.6 MB).
- **Support tier:** Per [uv Platform Support Policy](https://docs.astral.sh/uv/reference/policies/platforms/), macOS (Apple Silicon) and Windows (`x86_64`) are **Tier 1** ("guaranteed to work", CI-tested). **Windows (`arm64`) is Tier 2** ("guaranteed to build": official GitHub binaries and PyPI wheels are continuously published, though `uv`'s own test suite is not run on it). Minimum supported Windows OS is Windows 10+.
- **CI action support:** [`astral-sh/setup-uv`](https://github.com/astral-sh/setup-uv) natively detects Windows ARM64 in [`src/utils/platforms.ts`](https://raw.githubusercontent.com/astral-sh/setup-uv/main/src/utils/platforms.ts) (`process.arch === "arm64"` + `process.platform === "win32"` → `aarch64-pc-windows-msvc`) and verifies download SHA-256 checksums.

**Managed Python builds (`python-build-standalone`) for `windows/arm64`:**
- **Official release:** [`astral-sh/python-build-standalone` release `20261201`](https://github.com/astral-sh/python-build-standalone/releases/tag/20261201) publishes native `aarch64-pc-windows-msvc` `install_only` and `install_only_stripped` distributions for **CPython 3.11.18, 3.12.16, and 3.13.18** (plus 3.14.10, 3.15.2, and free-threaded variants).
- **No-admin download:** Verified locally via `uv python list --all-platforms`: `cpython-3.13.18-windows-aarch64-none`, `cpython-3.12.16-windows-aarch64-none`, and `cpython-3.11.18-windows-aarch64-none` are all directly downloadable by `uv` without admin rights.
- **Built-in escape hatch:** Per [uv Python versions — Transparent x86_64 emulation on aarch64](https://docs.astral.sh/uv/concepts/python-versions/#transparent-x86_64-emulation-on-aarch64), if an upstream wheel regression ever temporarily breaks `win_arm64`, `uv` can fall back on ARM64 Windows laptops via `UV_PYTHON_ARCH=x86_64` (Windows on ARM transparent x64 emulation) without changing the installer architecture.
- **Corporate registry note:** On Windows, `uv python install` registers managed Pythons in HKCU Windows Registry (PEP 514, no admin required). Setting `UV_PYTHON_NO_REGISTRY=1` (`uv >= 0.11.8`, [uv environment docs](https://docs.astral.sh/uv/configuration/environment/)) keeps managed sidecar Pythons isolated from users' system `py` launcher if desired.

---

## 4. Primary Sources

1. **PyPI JSON API (queried live 2026-12-01):**
   - `spacy` (`https://pypi.org/pypi/spacy/json`, `3.8.18`), `torch` (`https://pypi.org/pypi/torch/json`), `onnxruntime` (`https://pypi.org/pypi/onnxruntime/json`), `pyyaml` (`https://pypi.org/pypi/pyyaml/json`), `protobuf` (`https://pypi.org/pypi/protobuf/json`), `sentencepiece` (`https://pypi.org/pypi/sentencepiece/json`)
   - `gliner` (`https://pypi.org/pypi/gliner/0.2.21/json`), `spacy-curated-transformers` (`https://pypi.org/pypi/spacy-curated-transformers/0.2.2/json`), `curated-tokenizers` (`https://pypi.org/pypi/curated-tokenizers/json`), `thinc` (`https://pypi.org/pypi/thinc/json`), `blis` (`https://pypi.org/pypi/blis/json`), `numpy` (`https://pypi.org/pypi/numpy/json`)
   - `tokenizers` (`https://pypi.org/pypi/tokenizers/json`), `safetensors` (`https://pypi.org/pypi/safetensors/json`), `hf-xet` (`https://pypi.org/pypi/hf-xet/json`), `pydantic-core` (`https://pypi.org/pypi/pydantic-core/json`), `pywin32` (`https://pypi.org/pypi/pywin32/json`)
2. **PyTorch CPU Wheel Index & Release Notes:**
   - `https://download.pytorch.org/whl/cpu/torch/` (queried live 2026-12-01)
   - PyTorch v2.9.1 release (`https://github.com/pytorch/pytorch/releases/tag/v2.9.1`)
3. **Model Artifacts (verified live 2026-12-01):**
   - `en_core_web_trf-3.8.0` (`https://github.com/explosion/spacy-models/releases/download/en_core_web_trf-3.8.0/en_core_web_trf-3.8.0-py3-none-any.whl`)
   - Hugging Face Hub API (`https://huggingface.co/api/models/urchade/gliner_medium-v2.1/tree/40ec419335d09393f298636f471328b722c6da9e`, `https://huggingface.co/api/models/microsoft/deberta-v3-base/tree/8ccc9b6f36199bec6961081d44eb72fb3f7353f3`)
4. **CPython Source & Issues:**
   - `Modules/socketmodule.h` (`https://raw.githubusercontent.com/python/cpython/3.13/Modules/socketmodule.h`)
   - `Doc/library/socket.rst` (`https://raw.githubusercontent.com/python/cpython/3.13/Doc/library/socket.rst`)
   - `Doc/library/signal.rst` (`https://raw.githubusercontent.com/python/cpython/3.13/Doc/library/signal.rst`)
   - `Lib/multiprocessing/connection.py` (`https://raw.githubusercontent.com/python/cpython/3.13/Lib/multiprocessing/connection.py`)
   - Issue #77589 (`https://github.com/python/cpython/issues/77589`)
   - PR #137420 (`https://github.com/python/cpython/pull/137420`)
5. **Go Stdlib & Issues:**
   - `src/net/unixsock_posix.go`, `src/syscall/syscall_windows.go`, `src/syscall/types_windows.go`, `src/os/types_windows.go`, `src/os/file.go` (Go stdlib)
   - `golang/go#26072` (`https://github.com/golang/go/issues/26072`), `golang/go#33357` (`https://github.com/golang/go/issues/33357`), `golang/go#57535` (`https://github.com/golang/go/issues/57535`)
6. **Microsoft Win32 / WFP / Named Pipes / WSL Docs:**
   - `CreateNamedPipeW` (`https://learn.microsoft.com/en-us/windows/win32/api/namedpipeapi/nf-namedpipeapi-createnamedpipew`)
   - Named Pipe Security and Access Rights (`https://learn.microsoft.com/en-us/windows/win32/ipc/named-pipe-security-and-access-rights`)
   - WFP ALE Layers (`https://learn.microsoft.com/en-us/windows/win32/fwp/ale-layers`)
   - WFP Filtering Condition Flags (`https://learn.microsoft.com/en-us/windows/win32/fwp/filtering-condition-flags-`)
   - `microsoft/go-winio` v0.6.4 (`https://github.com/microsoft/go-winio/releases/tag/v0.6.4`, `https://raw.githubusercontent.com/microsoft/go-winio/main/pipe.go`)
   - `microsoft/WSL#4240` (`https://github.com/microsoft/WSL/issues/4240#issuecomment-620805115`)
   - `vitejs/vite#23766` (`https://github.com/vitejs/vite/issues/23766`)
7. **GitHub Actions Runners & Runner Images:**
   - GitHub-hosted runners reference (`https://docs.github.com/en/actions/reference/runners/github-hosted-runners`)
   - Public arm64 GA (`https://github.blog/changelog/2025-08-07-arm64-hosted-runners-for-public-repositories-are-now-generally-available`)
   - Private arm64 GA (`https://github.blog/changelog/2026-01-29-arm64-standard-runners-are-now-available-in-private-repositories`)
   - Win11 arm64 VS2026 GA (`https://github.blog/changelog/2026-08-20-windows-11-arm64-vs2026-image-generally-available`)
   - `actions/runner-images` READMEs (`Windows11-VS2026-Arm64-Readme.md`, `Windows2025-VS2026-Readme.md`, `macos-15-arm64-Readme.md`, `macos-26-arm64-Readme.md`) and announcements (`#13518`, `#15314`, `#15315`, `#15373`)
8. **Astral `uv` & `python-build-standalone`:**
   - Platform support (`https://docs.astral.sh/uv/reference/policies/platforms/`)
   - Python versions (`https://docs.astral.sh/uv/concepts/python-versions/`)
   - `uv 0.13.12` release (`https://github.com/astral-sh/uv/releases/tag/0.13.12`)
   - `python-build-standalone 20261201` release (`https://github.com/astral-sh/python-build-standalone/releases/tag/20261201`)
   - `astral-sh/setup-uv` (`https://raw.githubusercontent.com/astral-sh/setup-uv/main/src/utils/platforms.ts`)
