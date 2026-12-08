"""Executable contract for ssr-97s.11: GLiNER staging without symlink privilege.

On Windows, os.symlink needs admin rights or Developer Mode. load_gliner() must
still stage the pinned snapshot when symlinks are refused: hardlink first, then
copy. These tests force each fallback on every OS.
"""

import json
import os
import shutil
import sys
import tempfile
import time
import types
from pathlib import Path

import pytest

TUNITS = Path(__file__).resolve().parents[2] / "internal" / "sidecar" / "tunits.py"
sys.path.insert(0, str(TUNITS.parent))
import tunits  # noqa: E402


def refuse(*args, **kwargs):
    raise OSError(1314, "A required privilege is not held by the client")


def fake_snapshot(root):
    """Builds an HF-style cache: snapshot entries are symlinks into ../../blobs where possible."""
    repo = root / "hub" / "models--org--model"
    blobs = repo / "blobs"
    snapshot = repo / "snapshots" / "rev"
    blobs.mkdir(parents=True)
    snapshot.mkdir(parents=True)
    blob = blobs / "abc123"
    blob.write_bytes(b"weights")
    entry = snapshot / "pytorch_model.bin"
    try:
        os.symlink(os.path.relpath(blob, snapshot), entry)
    except OSError:
        entry.write_bytes(b"weights")
        blob = entry
    subdir = snapshot / "tokenizer"
    subdir.mkdir()
    (subdir / "vocab.txt").write_text("hello\n", encoding="utf-8")
    return snapshot, entry, blob, subdir


@pytest.fixture(autouse=True)
def reset_copy_note(monkeypatch):
    monkeypatch.setattr(tunits, "_STAGING_COPY_NOTED", False, raising=False)


@pytest.mark.skipif(sys.platform == "win32", reason="symlinks need privilege on Windows")
def test_stage_entry_uses_symlink_when_allowed(tmp_path):
    snapshot, entry, _, _ = fake_snapshot(tmp_path)
    dst = tmp_path / "staged"
    dst.mkdir()
    tunits._stage_entry(str(entry), str(dst / entry.name))
    assert os.path.islink(dst / entry.name)
    assert (dst / entry.name).read_bytes() == b"weights"


def test_stage_entry_falls_back_to_hardlink_of_the_real_blob(tmp_path, monkeypatch, capsys):
    snapshot, entry, blob, _ = fake_snapshot(tmp_path)
    dst = tmp_path / "staged"
    dst.mkdir()
    monkeypatch.setattr(os, "symlink", refuse)
    tunits._stage_entry(str(entry), str(dst / entry.name))
    staged = dst / entry.name
    assert not os.path.islink(staged), "hardlink must point at the blob, not copy the snapshot symlink"
    assert os.path.samefile(staged, blob), "expected a hardlink to the resolved blob"
    assert staged.read_bytes() == b"weights"
    assert capsys.readouterr().err == "", "hardlink fallback must stay quiet"


def test_stage_entry_copies_files_and_directories_when_links_are_refused(tmp_path, monkeypatch, capsys):
    snapshot, entry, blob, subdir = fake_snapshot(tmp_path)
    dst = tmp_path / "staged"
    dst.mkdir()
    monkeypatch.setattr(os, "symlink", refuse)
    monkeypatch.setattr(os, "link", refuse)
    tunits._stage_entry(str(entry), str(dst / entry.name))
    tunits._stage_entry(str(subdir), str(dst / subdir.name))

    staged = dst / entry.name
    assert not os.path.islink(staged)
    assert not os.path.samefile(staged, blob)
    assert staged.read_bytes() == b"weights"
    assert (dst / subdir.name).is_dir() and not os.path.islink(dst / subdir.name)
    assert (dst / subdir.name / "vocab.txt").read_text(encoding="utf-8") == "hello\n"

    err = capsys.readouterr().err
    assert err.count("\n") == 1 and "cop" in err.lower(), f"expected one copy note on stderr, got {err!r}"


@pytest.fixture(autouse=True)
def stage_beside_cache(monkeypatch):
    """Runs every test with Windows-style staging beside the cache, on any OS."""
    monkeypatch.setattr(tunits, "_STAGE_BESIDE_CACHE", True)


def test_staging_stays_in_the_default_temp_dir_off_windows(tmp_path, monkeypatch):
    monkeypatch.setattr(tunits, "_STAGE_BESIDE_CACHE", False)
    snapshot, _, _, _ = fake_snapshot(tmp_path)
    default_tmp = tmp_path / "default-tmp"
    default_tmp.mkdir()
    monkeypatch.setattr(tempfile, "tempdir", str(default_tmp))

    assert tunits._staging_root(str(snapshot)) is None
    with tunits._staging_dir(str(snapshot)) as staged:
        assert Path(staged).parent == default_tmp
    assert not (tmp_path / "sesame-street-reader-staging").exists(), "nothing may be left beside the cache"


def test_staging_root_sits_on_the_snapshot_volume(tmp_path):
    snapshot, _, _, _ = fake_snapshot(tmp_path)
    root = tunits._staging_root(str(snapshot))
    assert root, "expected a staging directory next to the model cache"
    assert os.path.isdir(root)
    assert os.stat(root).st_dev == os.stat(snapshot).st_dev
    assert Path(root).resolve().parent == tmp_path.resolve(), "staging must sit beside the hub dir"
    assert not Path(root).resolve().is_relative_to((tmp_path / "hub").resolve()), (
        "staging must stay out of the HF hub dir so cache scans stay clean"
    )


def test_staging_root_falls_back_when_cache_parent_is_unwritable(tmp_path, monkeypatch):
    snapshot, _, _, _ = fake_snapshot(tmp_path)

    def no_mkdir(*args, **kwargs):
        raise PermissionError(13, "read-only")

    monkeypatch.setattr(os, "makedirs", no_mkdir)
    assert tunits._staging_root(str(snapshot)) is None


def keep_env(monkeypatch):
    """Lets load_gliner() set HF/offline env vars without leaking them past the test."""
    for name in (
        "HF_HUB_OFFLINE",
        "TRANSFORMERS_OFFLINE",
        "HF_HOME",
        "HF_HUB_CACHE",
        "HUGGINGFACE_HUB_CACHE",
        "SESAME_MODEL_CACHE",
    ):
        monkeypatch.setenv(name, os.environ.get(name, ""))
        if not os.environ.get(name):
            monkeypatch.delenv(name)


def staging_leftovers(root):
    return {p.name for p in Path(root).iterdir() if p.name.startswith("tmp")}


def test_staging_dir_falls_back_to_default_temp_when_root_is_unusable(tmp_path, monkeypatch):
    snapshot, _, _, _ = fake_snapshot(tmp_path)
    (tmp_path / "sesame-street-reader-staging").write_text("not a directory", encoding="utf-8")
    default_tmp = tmp_path / "default-tmp"
    default_tmp.mkdir()
    monkeypatch.setattr(tempfile, "tempdir", str(default_tmp))

    with tunits._staging_dir(str(snapshot)) as staged:
        assert Path(staged).parent == default_tmp
        (Path(staged) / "probe").write_text("ok", encoding="utf-8")
    assert not os.path.exists(staged)


def test_staging_dir_falls_back_when_mkdtemp_in_root_fails(tmp_path, monkeypatch):
    snapshot, _, _, _ = fake_snapshot(tmp_path)
    default_tmp = tmp_path / "default-tmp"
    default_tmp.mkdir()
    monkeypatch.setattr(tempfile, "tempdir", str(default_tmp))
    real_mkdtemp = tempfile.mkdtemp

    def mkdtemp(*args, **kwargs):
        if kwargs.get("dir"):
            raise PermissionError(5, "Access is denied")
        return real_mkdtemp(*args, **kwargs)

    monkeypatch.setattr(tempfile, "mkdtemp", mkdtemp)
    with tunits._staging_dir(str(snapshot)) as staged:
        assert Path(staged).parent == default_tmp


def test_staging_dir_sweeps_only_stale_tmp_leftovers(tmp_path):
    snapshot, _, _, _ = fake_snapshot(tmp_path)
    root = tmp_path / "sesame-street-reader-staging"
    root.mkdir()
    stale = time.time() - 2 * tunits._STAGING_STALE_SECONDS
    for name in ("tmpold", "keep-old"):
        (root / name).mkdir()
        (root / name / "weights.bin").write_bytes(b"x")
        os.utime(root / name, (stale, stale))
    (root / "tmpfresh").mkdir()

    with tunits._staging_dir(str(snapshot)) as staged:
        assert Path(staged).parent == root
        assert os.path.isdir(staged)
        assert not (root / "tmpold").exists(), "stale tmp* leftover must be swept"
        assert (root / "tmpfresh").is_dir(), "a fresh staging dir may belong to a concurrent load"
        assert (root / "keep-old").is_dir(), "only tmp* dirs are swept"


def test_load_gliner_keeps_model_when_staging_cleanup_fails(tmp_path, monkeypatch):
    keep_env(monkeypatch)
    snapshot, _, _, _ = fake_snapshot(tmp_path)
    (snapshot / "gliner_config.json").write_text('{"model_name": "remote"}', encoding="utf-8")
    deberta = tmp_path / "deberta"
    deberta.mkdir()

    import huggingface_hub

    def snapshot_download(repo, **kwargs):
        return str(snapshot if repo == tunits.GLINER_MODEL else deberta)

    monkeypatch.setattr(huggingface_hub, "snapshot_download", snapshot_download)
    loaded = object()

    class FakeGLiNER:
        @staticmethod
        def from_pretrained(model_dir, **kwargs):
            config = json.loads((Path(model_dir) / "gliner_config.json").read_text(encoding="utf-8"))
            assert config["model_name"] == str(deberta)
            assert (Path(model_dir) / "pytorch_model.bin").read_bytes() == b"weights"
            return loaded

    monkeypatch.setitem(sys.modules, "gliner", types.SimpleNamespace(GLiNER=FakeGLiNER))

    def locked(*args, **kwargs):
        raise PermissionError(32, "The process cannot access the file because it is being used by another process")

    monkeypatch.setattr(shutil, "rmtree", locked)
    model, reason = tunits.load_gliner()
    assert reason == ""
    assert model is loaded


def pinned_gliner_snapshot():
    """Returns the cached pinned GLiNER snapshot dir, or None when either pinned model is missing."""
    try:
        from huggingface_hub import snapshot_download

        cache_dir = tunits._apply_model_cache_env(dict(os.environ))
        kwargs = {"cache_dir": os.path.join(cache_dir, "hub")} if cache_dir else {}
        paths = [
            snapshot_download(repo, revision=rev, local_files_only=True, **kwargs)
            for repo, rev in (
                (tunits.GLINER_MODEL, tunits.GLINER_REVISION),
                (tunits.DEBERTA_MODEL, tunits.DEBERTA_REVISION),
            )
        ]
        return paths[0]
    except Exception:
        return None


def require_pinned_gliner_snapshot():
    snapshot = pinned_gliner_snapshot()
    if snapshot:
        return snapshot
    message = "pinned GLiNER/DeBERTa snapshots are not in the local cache"
    if os.environ.get("CI"):
        pytest.fail(message + "; CI prefetches them, so this is cache drift, not a skip")
    pytest.skip(message)


def test_load_gliner_loads_without_symlink_privilege(monkeypatch, capfd):
    snapshot = require_pinned_gliner_snapshot()
    keep_env(monkeypatch)
    root = tunits._staging_root(snapshot)
    before = staging_leftovers(root) if root else set()
    monkeypatch.setattr(os, "symlink", refuse)
    model, reason = tunits.load_gliner()
    assert reason == ""
    assert model is not None
    entities = model.predict_entities(
        "The billing service calls the Postgres platform.",
        tunits.GLINER_LABELS,
        threshold=tunits.GLINER_THRESHOLD,
    )
    assert isinstance(entities, list)
    assert "copying" not in capfd.readouterr().err, "same-volume staging should hardlink, not copy"
    assert root, "expected a staging root beside the model cache"
    assert not staging_leftovers(root) - before, "load_gliner must remove its staging dir"
