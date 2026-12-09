"""Cache the pinned GLiNER model and its transformer backbone for offline use."""

import os
import sys

GLINER_MODEL = "urchade/gliner_medium-v2.1"
GLINER_REVISION = "40ec419335d09393f298636f471328b722c6da9e"
DEBERTA_MODEL = "microsoft/deberta-v3-base"
DEBERTA_REVISION = "8ccc9b6f36199bec6961081d44eb72fb3f7353f3"

GLINER_FILES = [
    "gliner_config.json",
    "model.safetensors",
    "config.json",
    "tokenizer*",
    "spm.model",
    "special_tokens_map.json",
    "added_tokens.json",
]
DEBERTA_FILES = [
    "config.json",
    "tokenizer*",
    "spm.model",
    "special_tokens_map.json",
    "added_tokens.json",
]


def _apply_model_cache_env(env=os.environ):
    cache_dir = env.get("SESAME_MODEL_CACHE", "").strip()
    if not cache_dir:
        return ""
    cache_dir = os.path.expanduser(cache_dir)
    env["HF_HOME"] = cache_dir
    env.pop("HF_HUB_CACHE", None)
    env.pop("HUGGINGFACE_HUB_CACHE", None)
    return cache_dir


def main():
    cache_dir = _apply_model_cache_env()
    if cache_dir:
        os.makedirs(cache_dir, exist_ok=True)

    import truststore

    truststore.inject_into_ssl()
    from huggingface_hub import snapshot_download

    download_options = {"cache_dir": os.path.join(cache_dir, "hub")} if cache_dir else {}
    if sys.platform == "win32":
        # huggingface_hub 0.36.2 caches a positive symlink result before the
        # probe finishes. A second worker can see it and hit WinError 1314.
        # Serial downloads let the probe finish and select the file fallback.
        download_options["max_workers"] = 1

    snapshot_download(
        repo_id=GLINER_MODEL,
        revision=GLINER_REVISION,
        allow_patterns=GLINER_FILES,
        **download_options,
    )
    snapshot_download(
        repo_id=DEBERTA_MODEL,
        revision=DEBERTA_REVISION,
        allow_patterns=DEBERTA_FILES,
        **download_options,
    )


if __name__ == "__main__":
    main()
