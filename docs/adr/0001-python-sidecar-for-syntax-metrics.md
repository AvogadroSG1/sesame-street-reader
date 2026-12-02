# ADR 0001: Python sidecar for the two syntax-based Cognitive Load Metrics

- Status: Accepted (amended by ADR 0002)
- Date: 2026-11-26

## Context and Problem Statement

Mean T-Unit Length and Clauses per T-Unit need a syntactic parse of each Sentence.
No pure-Go parser with a trained English model exists. The original plan for this
tool required no Python at runtime and a single binary.

## Decision Drivers

- The two metrics MUST mean one thing wherever they are reported.
- The other five Cognitive Load Metrics SHOULD work with nothing installed beyond the binary.
- A single binary is not a requirement.
- Install weight and speed matter, because the tool re-scores text interactively.

## Considered Options

- Pure-Go heuristics from part-of-speech tags, checked against a Python reference.
- A Python sidecar using spaCy's dependency parse with our own clause and T-Unit rules.
- A Python sidecar using Stanza's constituency parse with the original L2SCA patterns.
- The `neosca` package (GPL-3).

## Decision Outcome

Chosen option: "A Python sidecar using spaCy's dependency parse", because it gives a
real parse without Stanza's constituency pipeline or neosca's GPL-3 dependency.

- The sidecar serves only Mean T-Unit Length and Clauses per T-Unit. Go computes the other five metrics.
- The sidecar uses spaCy's transformer English model (`en_core_web_trf`) with CPU-only PyTorch.
- Smaller spaCy models tag verbs such as "cache", "ship", and "retries" as nouns and drop the clause. On 14 engineering sentences, model accuracy broke down as follows:

| spaCy model | Sentences with exact clause count (of 14) |
| --- | ---: |
| Small | 8 |
| Medium | 10 |
| Large | 11 |
| Transformer (`en_core_web_trf`) | 14 |

- Go starts the sidecar as a child process and exchanges JSON lines over stdin and stdout. It keeps the process alive for the session.
- When Python or the model is missing, the two metrics report as unavailable with the reason. There is no heuristic fallback.

## Consequences

- Five of seven metrics keep the single-binary property. Two need Python and a spaCy model.
- The sidecar install is about 1.5 GB. Parsing is several times slower than the small model.
- Values will be close to L2SCA's but not identical. The agreed tolerance is 6% per metric per sample, checked by `mise run compare:l2sca` against NeoSCA, a fork of L2SCA.
- The "no Python at runtime" line in `docs/plans/textstat-go-cli.md` now holds only for the Simple Readability Metrics and the five Go-computed Cognitive Load Metrics.

## Links

- `docs/plans/textstat-go-cli.md`
- `CONTEXT.md`
- `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`
