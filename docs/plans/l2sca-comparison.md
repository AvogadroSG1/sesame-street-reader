# L2SCA comparison

Date: 2026-11-26

Reference: NeoSCA, not the original Java L2SCA. NeoSCA is a fork of Xiaofei Lu's L2 Syntactic Complexity Analyzer (L2SCA) that runs the Stanford Parser and Stanford Tregex patterns on Java. The original L2SCA was not used: its download was not reachable from the environment where this report was made.

Versions:

- NeoSCA: 0.0.55
- Java: `openjdk version "21.0.13.1" 2026-11-17`
- Stanford Parser jars: stanford-parser-4.2.0-models.jar, stanford-parser.jar
- Stanford Tregex jar: stanford-tregex.jar
- spaCy (this tool's sidecar): 3.8.8
- spaCy model (this tool's sidecar): en_core_web_trf 3.8.0
- Stanza: not used by NeoSCA and not installed

The measured binary is built from the working tree when this report is generated, not from a commit.

Tolerance: each metric on each sample must be within 6% of NeoSCA. The comparison exits with an error when any value falls outside it.

## Tolerance

Every value is within the 6% tolerance.

## Summary

Gap is (this tool minus NeoSCA) divided by NeoSCA. NeoSCA's values are as it prints them.

| Sample | MLT: this tool | MLT: NeoSCA | MLT: difference | MLT: gap | C/T: this tool | C/T: NeoSCA | C/T: difference | C/T: gap | T-units: this tool / NeoSCA | Clauses: this tool / NeoSCA |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 01-architecture-decision.md | 14.77 | 14.81 | -0.04 | -0.3% | 1.73 | 1.65 | +0.08 | +4.7% | 26 / 26 | 45 / 43 |
| 02-database-failover-incident.md | 15.60 | 15.08 | +0.52 | +3.5% | 2.00 | 1.92 | +0.08 | +4.0% | 25 / 26 | 50 / 50 |
| 03-quarterly-planning-memo.md | 13.63 | 13.21 | +0.42 | +3.1% | 1.52 | 1.46 | +0.05 | +3.7% | 27 / 28 | 41 / 41 |

## 01-architecture-decision.md

| Measure | This tool | NeoSCA | Difference | Gap |
|---|---:|---:|---:|---:|
| Mean T-Unit Length | 14.77 | 14.81 | -0.04 | -0.3% |
| Clauses per T-Unit | 1.73 | 1.65 | +0.08 | +4.7% |

| Count | This tool | NeoSCA |
|---|---:|---:|
| Words | 384 | 385 |
| Sentences | 20 | 20 |
| T-units | 26 | 26 |
| Clauses | 45 | 43 |
| Fragments excluded | 0 | not reported |

## 02-database-failover-incident.md

| Measure | This tool | NeoSCA | Difference | Gap |
|---|---:|---:|---:|---:|
| Mean T-Unit Length | 15.60 | 15.08 | +0.52 | +3.5% |
| Clauses per T-Unit | 2.00 | 1.92 | +0.08 | +4.0% |

| Count | This tool | NeoSCA |
|---|---:|---:|
| Words | 390 | 392 |
| Sentences | 21 | 21 |
| T-units | 25 | 26 |
| Clauses | 50 | 50 |
| Fragments excluded | 0 | not reported |

## 03-quarterly-planning-memo.md

| Measure | This tool | NeoSCA | Difference | Gap |
|---|---:|---:|---:|---:|
| Mean T-Unit Length | 13.63 | 13.21 | +0.42 | +3.1% |
| Clauses per T-Unit | 1.52 | 1.46 | +0.05 | +3.7% |

| Count | This tool | NeoSCA |
|---|---:|---:|
| Words | 368 | 370 |
| Sentences | 18 | 18 |
| T-units | 27 | 28 |
| Clauses | 41 | 41 |
| Fragments excluded | 0 | not reported |
