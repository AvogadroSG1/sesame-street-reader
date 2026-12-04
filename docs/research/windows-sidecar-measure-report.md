# ssr-rx6.4 Windows Sidecar measurement

## Timings (seconds)

| run | host | cold n | cold p50 | cold p90 | cold min | cold max | docs | doc p50 | doc p90 | docs total | s per KB |
|---|---|---|---|---|---|---|---|---|---|---|---|
| macos (baseline) | darwin/arm64 (3 CPU) | 7 | 13.52 | 33.76 | 12.01 | 33.76 | 91 | 1.07 | 28.96 | 835.53 | 1.24 |
| windows-lf | windows/amd64 (4 CPU) | 7 | 4.35 | 11.13 | 4.20 | 11.13 | 91 | 0.48 | 15.83 | 450.58 | 0.67 |
| windows-default-checkout | windows/amd64 (4 CPU) | 0 | n/a | n/a | n/a | n/a | 91 | 0.44 | 15.68 | 443.50 | 0.65 |

- CLI `macos (baseline)`: `{"doc": "testdata/l2sca/01-architecture-decision.md", "stdio_cold_seconds": [21.876, 13.751, 20.923], "daemon_warm_seconds": [6.931, 4.245, 5.969]}`
- CLI `windows-lf`: `{"doc": "testdata/l2sca/01-architecture-decision.md", "stdio_cold_seconds": [7.479, 7.373, 7.763], "daemon_warm_seconds": []}`

- Slowest docs `macos (baseline)`: docs/research/udl-cogload-prose-vs-diagram.md 53 KB 97.7s, docs/cognitive-load-metrics-reference.md 27 KB 74.8s, docs/research/prior-art-diagram-readiness-detection.md 50 KB 52.7s, docs/research/linguistic-nlp-signals-diagrammable-prose.md 53 KB 51.1s, docs/research/windows-arm64-sidecar-and-ci-runners.md 49 KB 38.9s
- Capabilities `macos (baseline)`: `{"spacy": {"available": true, "model": "en_core_web_trf"}, "gliner": {"available": true, "model": "urchade/gliner_medium-v2.1", "revision": "40ec419335d09393f298636f471328b722c6da9e"}}`
- Slowest docs `windows-lf`: docs/research/udl-cogload-prose-vs-diagram.md 53 KB 55.9s, docs/research/linguistic-nlp-signals-diagrammable-prose.md 53 KB 35.7s, docs/cognitive-load-metrics-reference.md 27 KB 33.9s, docs/research/prior-art-diagram-readiness-detection.md 50 KB 32.3s, docs/research/windows-arm64-sidecar-and-ci-runners.md 49 KB 22.7s
- Capabilities `windows-lf`: `{"spacy": {"available": true, "model": "en_core_web_trf"}, "gliner": {"available": true, "model": "urchade/gliner_medium-v2.1", "revision": "40ec419335d09393f298636f471328b722c6da9e"}}`
- Slowest docs `windows-default-checkout`: docs/research/udl-cogload-prose-vs-diagram.md 53 KB 55.4s, docs/research/linguistic-nlp-signals-diagrammable-prose.md 54 KB 32.9s, docs/cognitive-load-metrics-reference.md 28 KB 32.4s, docs/research/prior-art-diagram-readiness-detection.md 50 KB 31.8s, docs/research/windows-arm64-sidecar-and-ci-runners.md 50 KB 22.4s
- Capabilities `windows-default-checkout`: `{"spacy": {"available": true, "model": "en_core_web_trf"}, "gliner": {"available": true, "model": "urchade/gliner_medium-v2.1", "revision": "40ec419335d09393f298636f471328b722c6da9e"}}`

## Output parity against macOS

### windows-lf

- JSON identical (config paths normalised): **0 / 91**
- Tables byte-identical: **88 / 91**
- Max absolute numeric difference: 7.105427357601002e-15
- Differing leaves by metric: `vocabulary.sets` 91, `sections.flesch_kincaid_grade` 41, `sections.targets` 41, `document.flesch_kincaid_grade` 8, `document.targets` 8
- Differing docs: CONTEXT.md.json (9), README.md.json (1), SETUP.md.json (5), docs__adr__0000-template.md.json (1), docs__adr__0001-python-sidecar-for-syntax-metrics.md.json (5), docs__adr__0002-expand-sidecar-and-gliner-for-new-metrics.md.json (3), docs__adr__0003-sidecar-unix-socket-daemon.md.json (3), docs__adr__0004-bundle-mermaid-skills-in-package.md.json (7), docs__adr__0005-layered-toml-metric-preferences.md.json (3), docs__adr__0006-self-provisioning-sidecar-and-homebrew-formula.md.json (1), docs__cognitive-load-metrics-reference.md.json (7), docs__documentation-quality.md.json (3), docs__legacy_examples__always_bad.md.json (1), docs__legacy_examples__better_still_dense.md.json (5), docs__legacy_examples__ctpo.md.json (3), docs__legacy_examples__good.md.json (3), docs__legacy_examples__pmm.md.json (3), docs__legacy_examples__support.md.json (3), docs__plans__cognitive-load-metrics.md.json (1), docs__plans__cognitive-load-new-metrics.md.json (3), docs__plans__diagrammable-prose-density.md.json (1), docs__plans__l2sca-comparison.md.json (1), docs__plans__metric-preferences.md.json (1), docs__plans__prose-comparison-density.md.json (3), docs__plans__textstat-go-cli.md.json (3), docs__releasing.md.json (1), docs__research__code-signing-and-corporate-install-trust.md.json (3), docs__research__codex-desktop-skills-and-bootstrap.md.json (3), docs__research__linguistic-nlp-signals-diagrammable-prose.md.json (3), docs__research__prior-art-diagram-readiness-detection.md.json (1), docs__research__udl-cogload-prose-vs-diagram.md.json (5), docs__research__windows-arm64-sidecar-and-ci-runners.md.json (11), docs__usage.md.json (5), testdata__action_units_benchmark.json--sentences.json (5), testdata__diagrammable_benchmark.json--dp-01.json (1), testdata__diagrammable_benchmark.json--dp-02.json (1), testdata__diagrammable_benchmark.json--dp-03.json (1), testdata__diagrammable_benchmark.json--dp-04.json (1), testdata__diagrammable_benchmark.json--dp-05.json (1), testdata__diagrammable_benchmark.json--dp-06.json (1)
  - `CONTEXT.md.json` `.document.flesch_kincaid_grade`: mac `9.52666666666667` vs `9.526666666666667`
  - `CONTEXT.md.json` `.document.targets.flesch_kincaid_grade.diff`: mac `-0.47333333333332916` vs `-0.4733333333333327`
  - `CONTEXT.md.json` `.sections[11].flesch_kincaid_grade`: mac `8.333333333333336` vs `8.333333333333332`
  - `CONTEXT.md.json` `.sections[11].targets.flesch_kincaid_grade.diff`: mac `-1.6666666666666643` vs `-1.6666666666666679`
  - `CONTEXT.md.json` `.sections[17].flesch_kincaid_grade`: mac `5.936666666666667` vs `5.936666666666671`
  - `CONTEXT.md.json` `.sections[17].targets.flesch_kincaid_grade.diff`: mac `-4.063333333333333` vs `-4.063333333333329`
  - `CONTEXT.md.json` `.sections[31].flesch_kincaid_grade`: mac `13.911944444444451` vs `13.911944444444448`
  - `CONTEXT.md.json` `.sections[31].targets.flesch_kincaid_grade.diff`: mac `3.911944444444451` vs `3.9119444444444476`
  - `CONTEXT.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `README.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `SETUP.md.json` `.sections[10].flesch_kincaid_grade`: mac `12.56923076923077` vs `12.569230769230767`
  - `SETUP.md.json` `.sections[10].targets.flesch_kincaid_grade.diff`: mac `2.5692307692307708` vs `2.569230769230767`
  - `SETUP.md.json` `.sections[14].flesch_kincaid_grade`: mac `4.215000000000003` vs `4.215`
  - `SETUP.md.json` `.sections[14].targets.flesch_kincaid_grade.diff`: mac `-5.784999999999997` vs `-5.785`
  - `SETUP.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `docs__adr__0000-template.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.sections[1].flesch_kincaid_grade`: mac `8.2921052631579` vs `8.292105263157897`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.sections[1].targets.flesch_kincaid_grade.diff`: mac `-1.7078947368420998` vs `-1.7078947368421034`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.sections[3].flesch_kincaid_grade`: mac `10.634324324324325` vs `10.634324324324329`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.sections[3].targets.flesch_kincaid_grade.diff`: mac `0.6343243243243251` vs `0.6343243243243286`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `docs__adr__0002-expand-sidecar-and-gliner-for-new-metrics.md.json` `.sections[5].flesch_kincaid_grade`: mac `11.220350877192985` vs `11.220350877192981`
  - `docs__adr__0002-expand-sidecar-and-gliner-for-new-metrics.md.json` `.sections[5].targets.flesch_kincaid_grade.diff`: mac `1.2203508771929847` vs `1.2203508771929812`
  - `docs__adr__0002-expand-sidecar-and-gliner-for-new-metrics.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `docs__adr__0003-sidecar-unix-socket-daemon.md.json` `.sections[2].flesch_kincaid_grade`: mac `11.68766129032258` vs `11.687661290322584`
- Differing tables: CONTEXT.md.txt, SETUP.md.txt, docs__plans__metric-preferences.md.txt

### windows-default-checkout

- JSON identical (config paths normalised): **0 / 91**
- Tables byte-identical: **88 / 91**
- Max absolute numeric difference: 7.105427357601002e-15
- Differing leaves by metric: `vocabulary.sets` 91, `sections.flesch_kincaid_grade` 41, `sections.targets` 41, `document.flesch_kincaid_grade` 8, `document.targets` 8
- Differing docs: CONTEXT.md.json (9), README.md.json (1), SETUP.md.json (5), docs__adr__0000-template.md.json (1), docs__adr__0001-python-sidecar-for-syntax-metrics.md.json (5), docs__adr__0002-expand-sidecar-and-gliner-for-new-metrics.md.json (3), docs__adr__0003-sidecar-unix-socket-daemon.md.json (3), docs__adr__0004-bundle-mermaid-skills-in-package.md.json (7), docs__adr__0005-layered-toml-metric-preferences.md.json (3), docs__adr__0006-self-provisioning-sidecar-and-homebrew-formula.md.json (1), docs__cognitive-load-metrics-reference.md.json (7), docs__documentation-quality.md.json (3), docs__legacy_examples__always_bad.md.json (1), docs__legacy_examples__better_still_dense.md.json (5), docs__legacy_examples__ctpo.md.json (3), docs__legacy_examples__good.md.json (3), docs__legacy_examples__pmm.md.json (3), docs__legacy_examples__support.md.json (3), docs__plans__cognitive-load-metrics.md.json (1), docs__plans__cognitive-load-new-metrics.md.json (3), docs__plans__diagrammable-prose-density.md.json (1), docs__plans__l2sca-comparison.md.json (1), docs__plans__metric-preferences.md.json (1), docs__plans__prose-comparison-density.md.json (3), docs__plans__textstat-go-cli.md.json (3), docs__releasing.md.json (1), docs__research__code-signing-and-corporate-install-trust.md.json (3), docs__research__codex-desktop-skills-and-bootstrap.md.json (3), docs__research__linguistic-nlp-signals-diagrammable-prose.md.json (3), docs__research__prior-art-diagram-readiness-detection.md.json (1), docs__research__udl-cogload-prose-vs-diagram.md.json (5), docs__research__windows-arm64-sidecar-and-ci-runners.md.json (11), docs__usage.md.json (5), testdata__action_units_benchmark.json--sentences.json (5), testdata__diagrammable_benchmark.json--dp-01.json (1), testdata__diagrammable_benchmark.json--dp-02.json (1), testdata__diagrammable_benchmark.json--dp-03.json (1), testdata__diagrammable_benchmark.json--dp-04.json (1), testdata__diagrammable_benchmark.json--dp-05.json (1), testdata__diagrammable_benchmark.json--dp-06.json (1)
  - `CONTEXT.md.json` `.document.flesch_kincaid_grade`: mac `9.52666666666667` vs `9.526666666666667`
  - `CONTEXT.md.json` `.document.targets.flesch_kincaid_grade.diff`: mac `-0.47333333333332916` vs `-0.4733333333333327`
  - `CONTEXT.md.json` `.sections[11].flesch_kincaid_grade`: mac `8.333333333333336` vs `8.333333333333332`
  - `CONTEXT.md.json` `.sections[11].targets.flesch_kincaid_grade.diff`: mac `-1.6666666666666643` vs `-1.6666666666666679`
  - `CONTEXT.md.json` `.sections[17].flesch_kincaid_grade`: mac `5.936666666666667` vs `5.936666666666671`
  - `CONTEXT.md.json` `.sections[17].targets.flesch_kincaid_grade.diff`: mac `-4.063333333333333` vs `-4.063333333333329`
  - `CONTEXT.md.json` `.sections[31].flesch_kincaid_grade`: mac `13.911944444444451` vs `13.911944444444448`
  - `CONTEXT.md.json` `.sections[31].targets.flesch_kincaid_grade.diff`: mac `3.911944444444451` vs `3.9119444444444476`
  - `CONTEXT.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `README.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `SETUP.md.json` `.sections[10].flesch_kincaid_grade`: mac `12.56923076923077` vs `12.569230769230767`
  - `SETUP.md.json` `.sections[10].targets.flesch_kincaid_grade.diff`: mac `2.5692307692307708` vs `2.569230769230767`
  - `SETUP.md.json` `.sections[14].flesch_kincaid_grade`: mac `4.215000000000003` vs `4.215`
  - `SETUP.md.json` `.sections[14].targets.flesch_kincaid_grade.diff`: mac `-5.784999999999997` vs `-5.785`
  - `SETUP.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `docs__adr__0000-template.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.sections[1].flesch_kincaid_grade`: mac `8.2921052631579` vs `8.292105263157897`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.sections[1].targets.flesch_kincaid_grade.diff`: mac `-1.7078947368420998` vs `-1.7078947368421034`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.sections[3].flesch_kincaid_grade`: mac `10.634324324324325` vs `10.634324324324329`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.sections[3].targets.flesch_kincaid_grade.diff`: mac `0.6343243243243251` vs `0.6343243243243286`
  - `docs__adr__0001-python-sidecar-for-syntax-metrics.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `docs__adr__0002-expand-sidecar-and-gliner-for-new-metrics.md.json` `.sections[5].flesch_kincaid_grade`: mac `11.220350877192985` vs `11.220350877192981`
  - `docs__adr__0002-expand-sidecar-and-gliner-for-new-metrics.md.json` `.sections[5].targets.flesch_kincaid_grade.diff`: mac `1.2203508771929847` vs `1.2203508771929812`
  - `docs__adr__0002-expand-sidecar-and-gliner-for-new-metrics.md.json` `.vocabulary.sets[0].path`: mac `"built-in/engineering.toml"` vs `"<config>/engineering.toml"`
  - `docs__adr__0003-sidecar-unix-socket-daemon.md.json` `.sections[2].flesch_kincaid_grade`: mac `11.68766129032258` vs `11.687661290322584`
- Differing tables: CONTEXT.md.txt, SETUP.md.txt, docs__plans__metric-preferences.md.txt


## Runner notes

```text
== measure-macos-15/notes/autocrlf.txt
system=unset
global=unset
crlf README CRLF lines: 0
== measure-macos-15/notes/uv.txt
uv 0.13.13 (f213d1e48 2026-12-04 aarch64-apple-darwin)
install_seconds=18.406
1.0G	/Users/runner/.local/share/sesame-street-reader/sidecar
bin
CACHEDIR.TAG
lib
pyvenv.cfg
share
== measure-windows-2025/notes/autocrlf.txt
system=true
global=unset
crlf README CRLF lines: 183
== measure-windows-2025/notes/uv.txt
uv 0.13.13 (f213d1e48 2026-12-04 x86_64-pc-windows-msvc)
install_seconds=63.010
2.0G	/c/Users/runneradmin/.local/share/sesame-street-reader/sidecar
CACHEDIR.TAG
Lib
Scripts
pyvenv.cfg
share
```
