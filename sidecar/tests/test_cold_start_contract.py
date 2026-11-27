"""Executable acceptance contract for ssr-hsq.1: cold-start weight init skip,
inference mode, and length-sorted GLiNER batching.
"""

import json
import subprocess
import sys
from pathlib import Path

import pytest

TUNITS = Path(__file__).resolve().parents[2] / "internal" / "sidecar" / "tunits.py"


def _load_tunits():
    sys.path.insert(0, str(TUNITS.parent))
    import tunits

    return tunits


def test_importing_tunits_does_not_import_torch():
    """Module import must stay stdlib-only; torch is imported lazily inside _skip_weight_init."""
    code = "\n".join(
        [
            "import sys",
            f"sys.path.insert(0, {str(TUNITS.parent)!r})",
            "import tunits",
            "assert hasattr(tunits, '_skip_weight_init'), 'missing _skip_weight_init'",
            "assert hasattr(tunits, '_inference_mode'), 'missing _inference_mode'",
            "assert 'torch' not in sys.modules, 'torch imported eagerly'",
            "with tunits._inference_mode():",
            "    pass",
            "assert 'torch' not in sys.modules, '_inference_mode imported torch eagerly'",
        ]
    )
    proc = subprocess.run(
        [sys.executable, "-c", code],
        capture_output=True,
        text=True,
        check=False,
    )
    assert proc.returncode == 0, f"stdout={proc.stdout!r} stderr={proc.stderr!r}"


def test_skip_weight_init_patches_and_restores_all_seven_torch_initializers():
    tunits = _load_tunits()
    import torch

    originals = {
        "normal_": torch.nn.init.normal_,
        "uniform_": torch.nn.init.uniform_,
        "kaiming_uniform_": torch.nn.init.kaiming_uniform_,
        "xavier_uniform_": torch.nn.init.xavier_uniform_,
        "zeros_": torch.nn.init.zeros_,
        "ones_": torch.nn.init.ones_,
        "tensor_normal_": torch.Tensor.normal_,
    }

    with pytest.raises(RuntimeError, match="boom"):
        with tunits._skip_weight_init():
            assert torch.nn.init.normal_ is not originals["normal_"]
            assert torch.nn.init.uniform_ is not originals["uniform_"]
            assert torch.nn.init.kaiming_uniform_ is not originals["kaiming_uniform_"]
            assert torch.nn.init.xavier_uniform_ is not originals["xavier_uniform_"]
            assert torch.nn.init.zeros_ is not originals["zeros_"]
            assert torch.nn.init.ones_ is not originals["ones_"]
            assert torch.Tensor.normal_ is not originals["tensor_normal_"]

            tensor = torch.empty(4)
            assert torch.nn.init.normal_(tensor) is tensor
            assert tensor.normal_() is tensor
            raise RuntimeError("boom")

    assert torch.nn.init.normal_ is originals["normal_"]
    assert torch.nn.init.uniform_ is originals["uniform_"]
    assert torch.nn.init.kaiming_uniform_ is originals["kaiming_uniform_"]
    assert torch.nn.init.xavier_uniform_ is originals["xavier_uniform_"]
    assert torch.nn.init.zeros_ is originals["zeros_"]
    assert torch.nn.init.ones_ is originals["ones_"]
    assert torch.Tensor.normal_ is originals["tensor_normal_"]


def test_inference_mode_enables_torch_inference_mode_when_torch_loaded():
    tunits = _load_tunits()
    import torch

    assert not torch.is_inference_mode_enabled()
    with tunits._inference_mode():
        assert torch.is_inference_mode_enabled()
    assert not torch.is_inference_mode_enabled()


def test_populate_gliner_results_length_sorts_batches_and_preserves_order():
    tunits = _load_tunits()
    import torch

    class FakeDoc:
        def __init__(self, text):
            self.text = text

        def __iter__(self):
            return iter([])

    class RecordingGLiNER:
        def __init__(self):
            self.calls = []
            self.inference_mode_seen = []

        def batch_predict_entities(self, texts, labels, threshold=0.5):
            self.calls.append(list(texts))
            self.inference_mode_seen.append(torch.is_inference_mode_enabled())
            out = []
            for text in texts:
                token = text.split()[0]
                out.append(
                    [
                        {
                            "text": token,
                            "start": 0,
                            "end": len(token),
                            "score": 0.9,
                        }
                    ]
                )
            return out

    long_s = "LongPlatform handles very long distributed routing workflows across clusters."
    short_s = "Redis caches."
    medium_s = "Slack delivers alerts to teams."
    docs = [FakeDoc(long_s), FakeDoc(short_s), FakeDoc(medium_s)]
    results = [{}, {}, {}]
    model = RecordingGLiNER()

    tunits._populate_gliner_results(
        docs,
        results,
        model,
        code_spans=[None, None, None],
        budget_seconds=None,
        batch_size=2,
        start_time=0.0,
    )

    assert model.calls == [[short_s, medium_s], [long_s]]
    assert model.inference_mode_seen == [True, True]
    assert results[0]["entities"][0]["text"] == "LongPlatform"
    assert results[1]["entities"][0]["text"] == "Redis"
    assert results[2]["entities"][0]["text"] == "Slack"


def test_real_subprocess_parses_unsorted_sentences_cleanly():
    proc = subprocess.Popen(
        [sys.executable, str(TUNITS)],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    try:
        ready_line = proc.stdout.readline()
        assert ready_line, f"sidecar exited before ready; stderr={proc.stderr.read()!r}"
        ready = json.loads(ready_line)
        assert ready.get("ready") is True

        sentences = [
            "The Knowledge Layer routes incoming requests through the Content Ingestion pipeline before writing to Postgres.",
            "Redis caches keys.",
            "Slack sends deployment alerts to engineering.",
        ]
        req = {"id": 1, "sentences": sentences}
        proc.stdin.write(json.dumps(req) + "\n")
        proc.stdin.flush()
        reply_line = proc.stdout.readline()
        assert reply_line, f"no reply; stderr={proc.stderr.read()!r}"
        reply = json.loads(reply_line)
        assert reply["id"] == 1
        assert "error" not in reply
        assert len(reply["results"]) == 3
        assert all(not r["fragment"] for r in reply["results"])
    finally:
        if proc.stdin:
            proc.stdin.close()
        proc.wait(timeout=15)
