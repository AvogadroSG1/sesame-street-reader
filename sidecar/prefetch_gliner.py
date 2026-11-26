"""Cache the pinned GLiNER model and its transformer backbone for offline use."""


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


def main():
    import truststore

    truststore.inject_into_ssl()
    from huggingface_hub import snapshot_download

    snapshot_download(
        repo_id=GLINER_MODEL,
        revision=GLINER_REVISION,
        allow_patterns=GLINER_FILES,
    )
    snapshot_download(
        repo_id=DEBERTA_MODEL,
        revision=DEBERTA_REVISION,
        allow_patterns=DEBERTA_FILES,
    )

if __name__ == "__main__":
    main()
