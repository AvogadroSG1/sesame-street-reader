# Prior Art: Detecting Diagram-Worthy Prose (`ssr-dxe.3`)

**Research Question:**

1. What prior art exists in academic literature, technical writing rubrics, accessibility/UDL auditing tools, readability linters, or text-to-diagram pipelines for scoring whether prose should become a diagram (using occurrence counts, structural depth, or visual-complexity thresholds)?
2. What worked, what caused false positives, and what evaluation benchmarks exist?

## Reader Takeaway

No existing readability linter, accessibility checker, or academic NLP benchmark directly scores whether arbitrary prose in a mixed technical document *should* become a diagram. Existing tools split into two disconnected halves:

- **Prose linters** (Vale, write-good, proselint, Hemingway, Acrolinx, Grammarly, LanguageTool) inspect lexical, sentence, and shallow formatting features. They avoid visual recommendations due to precision risk and a lack of discourse or AST parsing.
- **Text-to-process and text-to-diagram pipelines** (Friedrich et al., PET, MGTC, SciDoc2Diagrammer, MermaidSeqBench) assume the input passage already describes a diagrammable process or arrives with an explicit user intent.

**Bottom Line:** Four bodies of prior art still supply concrete structural signals, documented false-positive traps, and a rigorous benchmark design for `sesame-street-reader cogload`:

- Cognitive and BPM comprehension research (Larkin & Simon 1987; Ottensooser et al. 2012; Figl 2017; Sánchez-González et al. 2010; 7PMG).
- Process extraction from text (PET, Neuberger et al. 2023, van der Aa et al. 2018).
- Technical-writing and accessibility standards (WCAG 2.2 G103, W3C COGA, ISO 24495-1, PlainLanguage.gov, Google, GitHub Docs, Microsoft).
- Diagram evaluation benchmarks (PET, DiagramEval, MermaidSeqBench).

---

## 1. Academic NLP, HCI, and Software Engineering Literature

### 1.1 Cognitive & Empirical Foundations: When Diagrams Beat Prose (and When They Don't)

The literature does **not** support a naive "more diagrams = lower cognitive load" rule. Empirical studies instead define specific structural conditions where diagrams outperform prose—and upper bounds where a single diagram becomes unreadable.

**Computational efficiency via locational indexing — Larkin & Simon (1987):**

- In *"Why a Diagram is (Sometimes) Worth Ten Thousand Words"* (*Cognitive Science*, 11(1), 65–100; [Wiley](https://onlinelibrary.wiley.com/doi/10.1111/j.1551-6708.1987.tb00863.x)), Larkin and Simon separate **informational equivalence** from **computational efficiency**. Two representations can encode the exact same facts while imposing radically different search, recognition, and inference costs.
- Diagrams outperform sentential (sequential prose) representations when they:
  1. Group related elements spatially by location, eliminating linear search across non-adjacent sentences.
  2. Avoid repeated symbolic label-matching across distant clauses.
  3. Support direct perceptual inference, such as tracing branching paths, loops, or containment.
- *Caveat:* When information is strictly linear or requires no cross-reference matching, diagrammatic indexing adds little computational advantage.

**Instructive vs. decorative visuals — Sung & Mayer (2012):**

- Cited in Google's Technical Writing Two (*Illustrating*; [Google Developers](https://developers.google.com/tech-writing/two/illustrations)), [Sung & Mayer (2012)](https://www.sciencedirect.com/science/article/pii/S0747563212000921) showed that *any* graphic increases reader liking. However, **only instructive graphics**—those encoding structural or conceptual relationships needed for comprehension—improve learning.

**Graphical vs. textual process descriptions — Ottensooser et al. (2012) & Figl (2017):**

- *Notation training boundary:* Ottensooser, Fekete, Reijers, Mendling & Menictas (2012), *"Making sense of business process descriptions: An experimental comparison of graphical and textual notations"* (*Journal of Systems and Software*, 85(3), 596–606; [ScienceDirect](https://www.sciencedirect.com/science/article/abs/pii/S0164121211002408)), compared BPMN diagrams against written use cases. BPMN improved comprehension accuracy **for readers trained in the notation**, but yielded **no significant accuracy gain over prose for untrained readers**.
- *Systematic review:* Kathrin Figl (2017), *"Comprehension of Procedural Visual Business Process Models: A Literature Review"* (*Business & Information Systems Engineering*, 59, 41–67; [Springer Open Access](https://link.springer.com/article/10.1007/s12599-016-0460-2)), synthesized 40 objective comprehension studies, 7 subjective/preference studies, and 32 theoretical/guideline articles:
  - Readers generally *prefer* diagrams over structured text (Figl & Recker 2016). Process models outperform natural language for **complex execution logic** (Mendling 2008, p. 23, cited in [van der Aa et al. 2018](https://aclanthology.org/C18-1236.pdf)).
  - *Control-flow difficulty hierarchy:* Pure **order/sequence** is easiest to comprehend, **exclusiveness (XOR)** and **concurrency (AND)** are medium difficulty, and **repetition/loops** and **inclusive OR** are hardest (Figl & Laue 2015; Sarshar & Loos 2005). Pure sequential prose therefore needs a diagram least, while branching, concurrency, and looping benefit most.
  - *Global reasoning:* **Global/circumstantial reasoning** (*"which combination of conditions leads to outcome X?"*) is markedly harder than local step-following. Multi-condition, multi-branch passages are therefore strong visual candidates (Figl 2017, §4.3.6).

**Empirical visual-complexity upper bounds — 7PMG (Mendling et al. 2010) & Sánchez-González et al. (2010):**

- Mendling, Reijers & van der Aalst (2010), *"Seven Process Modeling Guidelines (7PMG)"* (*Information and Software Technology*, 52(2), 127–136; [ScienceDirect](https://www.sciencedirect.com/science/article/abs/pii/S0950584909001268)), and Mendling, Sánchez-González, García & La Rosa (2012a), *"Thresholds for error probability measures of business process models"* (*J. Syst. Softw.*, 85(5), 1188–1197), established empirical size and complexity limits. Key rules include using as few elements as possible (G1), decomposing models above ~31–50 nodes, minimizing routing paths per element, and avoiding OR gateways.
- Sánchez-González, García, Mendling & Ruiz (2010), *"Quality Assessment of Business Process Models Based on Thresholds"* (OTM 2010, LNCS 6426, pp. 78–95; [PDF](http://congres.cran.univ-lorraine.fr/2010/OTM%202010/papers/6426/64260078.pdf)), ran 6 controlled experiments (127 participants, 15 BPMN models). Using Bender's logistic-regression VARL method, they derived **empirical understandability efficiency thresholds**:

| Structural Metric (BPMN Graph) | Level 4: Very Efficient (70% prob.) | Level 3: Rather Efficient (50%) | Level 2: Rather Inefficient (30%) | Level 1: Very Inefficient (10%) | Correlation w/ Understandability Efficiency |
| :--- | :---: | :---: | :---: | :---: | :--- |
| Number of nodes (`Nºnodes`) | $\le 31$ | $37$ | $50$ | $\ge 65$ | $r = -0.80 \text{ to } -0.94$ |
| Nesting depth (`Depth`) | $\le 1$ | $1$ | $2$ | $\ge 4$ | Strongly negative (modifiability $r = -0.75$) |
| Gateway mismatch | $\le 1$ | $6$ | $16$ | $\ge 29$ | $r = -0.74 \text{ to } -0.77$ |
| Total gateways (`TNG`) | $0$ | $5$ | $10$ | $\ge 17$ | Negative |
| Sequentiality ratio | $\ge 0.70$ | $0.60$ | $0.35$ | $\le 0.10$ | Positive (higher pure sequence = easier) |
| Control-Flow Complexity (`CFC_xor`) | $\le 1$ | $8$ | $17$ | $\ge 30$ | Negative |

**Implication for diagram-worthiness:** Diagram utility is **non-monotonic** (a sweet-spot band, not a one-way ramp):

- Prose with *zero* branching or nesting (pure sequence, sequentiality $\approx 1.0$) is already clear as a numbered list.
- Prose encoding multi-branching, nested conditions, loops, or multi-actor handoffs crosses into diagram-worthy territory.
- Prose encoding $>30$–$50$ elements or depth $\ge 4$ requires *decomposed* subsystem diagrams, confirming the complexity management principle in Moody (2009), *"The 'Physics' of Notations"* (IEEE TSE 35(6), 756–779; [IEEE](https://www.computer.org/csdl/journal/ts/2009/06/tts2009060756/13rRUwInvut)).

### 1.2 Process Model Extraction from Natural Language Text (Text-to-BPMN / NLP4BPM)

The largest body of automated NLP work closest to diagram-worthiness is **Process Extraction from Text (PET / NLP4BPM)**. These systems extract actors, activities, data objects, gateways, conditions, and control-flow edges from prose.

| Study | Approach & Scope | Key Quantitative Results | Primary Limitation / Failure Mode |
| :--- | :--- | :--- | :--- |
| **Friedrich, Mendling & Puhlmann (2011)** ([Springer](https://link.springer.com/chapter/10.1007/978-3-642-21640-4_36)) | Two-step rule-based pipeline using Stanford CoreNLP dependency parses, WordNet, and VerbNet. Maps active/passive verbs to `Actions`, subjects to `Actors`, and conditional lexicons to XOR/AND gateways (CAiSE 2011, LNCS 6741, pp. 482–496). | **0.77 average Graph Edit Distance similarity** across **47 text–BPMN pairs** (academic, industry, textbook, public sector). | Assumes input is a clean process description; lower precision on gateways when re-evaluated on PET. |
| **Bellan, van der Aa, Dragoni, Ghidini & Ponzetto (2022/2023)** ([PET Dataset](https://arxiv.org/html/2203.04860v2); [Hugging Face](https://huggingface.co/datasets/patriziobellan/PET); [Benchmark](https://arxiv.org/html/2110.03754v2)) | Re-annotated **45 of Friedrich's 47 documents** (413 sentences) with 7 entity types and 6 relation types; benchmarked 10 approaches / 6 executable tools on PET ($\pm 1$-token relaxed boundary). | Best F1s were moderate: `Activity` `0.70`, `Actor` `0.65`, `XOR Gateway` `0.47`, `Flow` `0.44`, `AND Gateway` `0.12` (CRF baseline `0.00`). | Discarded 2 of 47 docs for irreducible annotator ambiguity; severe rarity of `AND Gateway` (8 instances in 413 sentences). |
| **Neuberger, Ackermann & Jablonski (2023)** ([arXiv:2305.03960v2](https://arxiv.org/html/2305.03960v2)) | Extended PET with Entity Resolution (163 clusters: 75 Activity Data, 88 Actors); compared CatBoost relation extractor (`BoostRelEx`) against end-to-end neural `Jerex`. | `BoostRelEx`: **0.82 F1** on gold entities, `-0.20` with predicted coref, **0.31 F1** end-to-end (beating `Jerex` at `0.22 F1`). | Severe pipeline error propagation; distance decay past ~33 tokens (`Flow`) and 15–32 tokens (`Same Gateway`). |
| **Qian et al. (2020) — MGTC** ([arXiv:1906.02127v3](https://arxiv.org/html/1906.02127v3)) | Coarse-to-fine classification (CAiSE 2020): **ST1** `Action` vs. `Statement`, **ST2** control-flow semantics (`block begin`, `block end`, `sequence`, `optional`, `concurrent`), **ST3** word-level SRL (`role`, `action`, `object`). Trained on 2,636 cooking-recipe sentences (COR) and 2,172 iFixit sentences (MAM). | **91–93% accuracy** in-domain; collapsed to **0.03 Activity F1** out-of-domain on PET (Bellan et al. 2023, Table 10). | Domain collapse: recipes and repair manuals are mostly flat imperatives lacking complex branching and actors. |
| **Van Woensel & Motie (2024) — NLP4PBM** ([arXiv:2409.13738](https://arxiv.org/html/2409.13738)) | PRISMA systematic review (*Enterprise Information Systems*) of **20 peer-reviewed papers (2011–2023)** covering imperative (BPMN, UML Activity), declarative (Declare, DCR), and decisional (DMN) extraction. | Not stated (qualitative systematic synthesis across 20 papers). | Nearly every method assumes pre-filtered, diagram-ready input (e.g., templated `As <Role>, I want <Action>` or Text2Dec / Etikala et al.'s assumption of *"no irrelevant information or redundancies, and only 1 main decision"*). |
| **Van der Aa, Carmona, Leopold, Mendling & Padró (2018)** ([ACL Anthology](https://aclanthology.org/C18-1236.pdf)) | Survey of NLP failure modes in Business Process Management (COLING 2018, pp. 2791–2801). | Not stated (taxonomy of real-world NLP failure modes). | Enumerates 5 core traps: contextual/background vs. process sentences, role-level coreference (*"the sales department"* vs. *"a member of the sales department"*), ambiguous discourse markers (*"in the meantime"*, *"this procedure"*), omitted common-sense steps, and modality (*"can"* vs. *"must"*). |

**PET Corpus & Benchmark Details ([Bellan et al., 2022/2023](https://arxiv.org/html/2110.03754v2)):**

- **Corpus schema (45 documents, 413 sentences; mean 9.27 sentences/doc, 18.15 words/sentence):**
  - *7 entity types:* `Activity`, `Activity Data`, `Actor`, `Further Specification`, `XOR Gateway`, `AND Gateway`, `Condition Specification`.
  - *6 relation types:* `Flow`, `Uses`, `Actor Performer`, `Actor Recipient`, `Further Specification`, `Same Gateway`.
  - *Average per document:* **11.13 Activities, 9.76 Actors, 2.60 XOR Gateways, 1.78 Condition Specifications, 0.18 AND Gateways, and 15.31 Flow relations** (1.20 Activities, 1.05 Actors, and 0.28 XOR Gateways per sentence).
- **Evaluated executable tools:** Bellan et al. (2023) tested Friedrich et al. (2011), Honkisz et al. (2018), Gonçalves et al. (2011), Epure et al. (2015), van der Aa et al. (2019), and Qian et al. (2020) using a relaxed $\pm 1$-token boundary window:

| PET Element / Relation | Top Reported Scores ($\pm 1$-Token Window) | Caveat |
| :--- | :--- | :--- |
| `Activity` | Honkisz `0.70` F1; Friedrich `0.68` F1 (recall `0.82`, precision `0.59`) | Highest extraction reliability, but recall outpaces precision. |
| `Actor` | Friedrich `0.65` F1; van der Aa `0.48`; Honkisz `0.44` | Sensitive to coreference and role aliases. |
| `XOR Gateway` | Honkisz `0.47` F1; Friedrich `0.32` (precision `0.50`, recall `0.26`) | Low recall on implicit or varied branching phrases. |
| `AND Gateway` | Friedrich `0.12` F1; PET CRF baseline `0.00` | Extreme class rarity (only 8 instances in 413 sentences). |
| `Flow` relation | Honkisz `0.44` F1 (prec `0.97`, rec `0.31`); Friedrich `0.39` (prec `0.92`, rec `0.27`) | High precision when detected, but misses most implicit flows. |

**Neuberger et al. (2023) Error Propagation & Distance-Decay Findings ([arXiv:2305.03960v2](https://arxiv.org/html/2305.03960v2)):**

1. **Pipeline error cliff:** `BoostRelEx` dropped from **0.82 F1** on gold entities by `-0.20` with predicted coreference clusters, collapsing to **0.31 F1** end-to-end. End-to-end neural `Jerex` scored lower (`0.22 F1`) due to overfitting PET's small corpus.
2. **Distance-decay limit:** Logistic regression over `(argument_distance, correctness)` showed `Flow` relations degrade markedly past **~33 tokens**. `Same Gateway` relations (linking `if` to `otherwise` across sentences) degrade past **15 tokens** (ML) or **32 tokens** (rules).
3. **Long actor coreference spans:** Mean intra-entity mention distance was **54.84 tokens** for Actors versus **31.93 tokens** for Activity Data. Naive string overlap reached only `0.26` ER F1 compared to `0.52` for pretrained neural coreference.

### 1.3 Text-to-Diagram, Text-to-Sequence, and Scientific Diagram Generation

Recent LLM and VLM benchmarks target *generating* diagrams from prose. They quantify the structural properties of diagram-worthy technical prose, but **none score diagram-worthiness as a pre-generation gate**:

| Benchmark / System | Primary Source | Corpus & Task | Structural / Evaluation Findings | Pre-Generation Gate? |
| :--- | :--- | :--- | :--- | :--- |
| **MermaidSeqBench** (Shbita, Ahmed & DeLuca, IBM Research, 2025/2026) | [arXiv:2511.14967v3](https://arxiv.org/html/2511.14967v3) | 132 NL-to-Mermaid sequence diagram pairs (10 SME seeds $\rightarrow$ 40 LLM-expanded + SME-verified $\rightarrow$ 132 via deterministic branch-reordering and identifier-normalization augmentation). | Real sequence-diagram prose shows **4–7 participants (mean 5.0)**, **89.4% conditional branching (`alt`)**, **87.9% multi-branch (`else`)**, **33.3% nested control flow**, and **95.5% bidirectional request/response arrows**. | No |
| **SciDoc2Diagrammer-MAF & SciDoc2DiagramBench** (Mondal et al., EMNLP 2024 Findings) | [ACL Anthology](https://aclanthology.org/2024.findings-emnlp.780.pdf) | 1,080 "Extrapolated Diagrams" from 89 ACL papers/slides, repurposing DOC2PPT (Fu et al. 2021), which found **39.2%** of ACL slide figures are newly built visuals extrapolated from text/tables. | Presenters extrapolated 4 archetypes: **Flowcharts / methodology (32%)**, **Results / plots (33%)**, **Summary / taxonomy of related work (25%)**, and **Architecture clarification (10%)**. | No (requires human-supplied intent $I$) |
| **DiagramEval** (Liang & You, EMNLP 2025) | [ACL Anthology](https://aclanthology.org/2025.emnlp-main.640.pdf) | Evaluates 361 CVPR 2025 paper diagrams by converting SVGs into Text-Attributed Graphs (TAGs). | Computes **Node Alignment F1** and **Path Alignment F1** (reachability over induced matched subgraphs); proves vision metrics like CLIPScore suffer from layout over-sensitivity and metric hacking. | No |
| **DiagramGenBenchmark / DiagramAgent** (Wei et al., CVPR 2025) | [CVF Open Access](https://openaccess.thecvf.com/content/CVPR2025/papers/Wei_From_Words_to_Structured_Visuals_A_Benchmark_and_Framework_for_CVPR_2025_paper.pdf); [arXiv:2411.11916](https://arxiv.org/html/2411.11916) | Benchmarks text-to-diagram code generation and editing across diagram types. | Assumes the user already requested a diagram. | No |
| **Graphologue** (Jiang et al., UIST 2023) | [ACM DL](https://dl.acm.org/doi/fullHtml/10.1145/3586183.3606737) | Instructs LLMs to emit inline entity-relationship annotations that render interactive concept/node-link diagrams alongside prose. | Demonstrates user value of dual text+diagram views. | No |
| **NLP-to-UML Requirements Pipelines** (Maatuk & Abdelnabi 2021; Nasiri et al.) | [ACM DL](https://dl.acm.org/doi/fullHtml/10.1145/3460620.3460768); [NLP4PBM 2024](https://arxiv.org/html/2409.13738) | Maps actor–verb–object heuristics from pre-scoped software requirements into UML Use Case and Activity diagrams. | Relies on pre-filtered requirements text. | No |

**Key Literature Gap:** Across all surveyed NLP, BPM, and SE work, **automated "diagrammability" or "diagram-readiness" scoring of mixed-genre prose remains an open gap**. As Bellan et al. ([2023, §7](https://arxiv.org/html/2110.03754v2)) diagnose: *"filtering out uninformative information is rarely considered in state-of-the-art contributions ... because there are almost no uninformative textual fragments in the reference dataset of Friedrich et al. (2011)."*

---

## 2. Technical Writing, Plain-Language, and Accessibility Standards

Authoritative writing and accessibility standards share three consistent positions. They agree on the semantic archetypes that merit diagrams, they insist that diagrams supplement rather than replace text, and they offer very few numeric heuristics—mostly upper complexity caps rather than lower-bound triggers:

| Standard / Guide | Primary Source | Semantic Triggers ("Use a Diagram When...") | Concrete Quantitative Heuristics | Accessibility / Co-Presence Mandate |
| :--- | :--- | :--- | :--- | :--- |
| **W3C WCAG 2.2 SC 3.1.5 + Technique G103** | [WCAG 2.2 G103](https://www.w3.org/WAI/WCAG22/Techniques/general/G103) | • **Processes** $\rightarrow$ diagrams, flowcharts, animations<br>• **Idea relationships** $\rightarrow$ concept maps / graphic organizers<br>• **Complex data** $\rightarrow$ charts/graphs<br>• **Events/objects** $\rightarrow$ drawings/photos | None (manual test: *"Identify text that discusses ideas or processes that must be understood"*) | **Mandatory supplement:** *"provided in addition to the text"* + WCAG 1.1.1 text alternatives + figure numbers referenced in prose. |
| **W3C COGA (*Making Content Usable*)** | [Pattern o7p02](https://www.w3.org/WAI/WCAG2/supplemental/patterns/o7p02-alternative-content/) | Multi-step processes (*"a flow chart of steps in a process"*), complex information, numeric comparisons, choice trade-offs | **$>300$ words** triggers mandatory easy-to-understand summary + semantic headings + $\ge 2$ emphasized keywords (no diagram-specific numeric trigger) | Redundant multimodal support; warns a diagram can *increase* complexity for some users unless paired with *"text 'asides' providing explanation and help for diagrams."* |
| **ISO 24495-1:2023 (*Plain Language*)** | [ISO 24495-1 Preview](https://cdn.standards.iteh.ai/samples/78907/d194fac21d6a45f38bfcfec9657f7498/ISO-24495-1-2023.pdf) | Clause 3.6 (`image`: chart, diagram, flowchart, graph, map, table), Clause 3.7 (`information design`: *"makes the structure and content visual"*), Clause 5.2.3 (prominence, proximity, similarity), Clause 5.3.6 (*Consider including images and multimedia*) | **Explicitly rejects mechanical formulas** in Introduction (*"focuses on how successfully readers can use the document rather than on mechanical measures such as readability formulas"*). Zero numeric thresholds. | Refers digital authors to WCAG and EN 301 549 (Scope Note 2). |
| **US Federal Plain Language Guidelines (2011)** | [PLAIN 2011 PDF](https://dev.eac.gov/sites/default/files/eac_assets/1/6/FederalPLGuidelines.pdf) | • **III.d.3 (Tables):** Multiple conditions & consequences $\rightarrow$ **"if-then" tables** (e.g., 25 CFR 163.25)<br>• **III.d.4 (Illustrations):** Spatial boundaries, geographic zones, physical/calibration apparatus<br>• **III.d.2 (Lists):** Sequential steps $\rightarrow$ numbered vertical lists | • **Cross-references (III.d.6):** *"keep them to **no more than one in each section**"* (multiple cross-refs overtax working memory)<br>• **Layout (III.d.7):** Don't nest *"lists within lists"*; 5–6 sections per printed page. | Tables/lists/visuals clarify structure; warns against overusing vertical lists. |
| **Google Technical Writing Two & Style Guide** | [Tech Writing Two: Illustrating](https://developers.google.com/tech-writing/two/illustrations); [Style Guide: Images](https://developers.google.com/style/images) | *"Information that is otherwise difficult to express with words"*—data structures, system architectures, flows, callout-focused UIs | • **Diagram scope cap:** *"don't put **more than one paragraph's worth** of information in a single diagram"* / *"avoid illustrations that require **more than five bulleted items** to explain"* (split into overview + subsystem diagrams)<br>• **Alt text cap:** $\le 155$ chars; longer details go in a prose figure description. | **Strict text parity:** *"Any new information should be conveyed through text and not introduced in a figure or image."* Always introduce with a complete sentence. |
| **GitHub Docs (*Creating Diagrams*)** | [GitHub Docs Guide](https://docs.github.com/en/contributing/writing-for-github-docs/creating-diagrams-for-github-docs) | 3 explicit families:<br>• **Time:** Flowchart (steps + decisions), Gantt (overlapping/concurrent tasks), Journey map (state over time)<br>• **Arrangement:** Block diagram (containment), Concept map (relationships), Hierarchy<br>• **Context:** Continuum, Quadrant, Venn | • **Label length cap:** $\le 25$ characters per diagram label.<br>• **Asset cap:** $\le 250$ KB static PNG; no animated GIFs. | **Mandatory text parity & anti-pattern:** *"All information in diagrams must be also conveyed in text accompanying the diagrams."* *"Do not add a diagram to try to simplify or fix an article that is confusing."* |
| **Microsoft Writing Style Guide** | [Step-by-Step Instructions](https://learn.microsoft.com/en-us/style-guide/procedures-instructions/writing-step-by-step-instructions) | Numbered lists for multi-step linear procedures; inline `>` paths for simple UI sequences | Qualitative cap: *"Try to fit all the steps on the same screen."* No diagram-trigger count. | Screen-reader warning on `>` abbreviations. |

### Key Structural Distinction Across Standards

Comparing PlainLanguage.gov, GitHub Docs, Microsoft Style Guide, and WCAG G103 exposes a clean **4-way representational taxonomy**. This taxonomy prevents overlap with existing `cogload` metrics:

| Content Structure | Recommended Representation | Standards & Empirical Basis | Existing `cogload` Coverage |
| :--- | :--- | :--- | :--- |
| **Flat sequential steps** | **Numbered list** | Microsoft Style Guide; PlainLanguage.gov III.d.2 | Partially signaled by *List-as-Prose / Enumeration Density* and *Requirement / Action Density*. |
| **Flat multi-attribute comparisons or stateless condition$\rightarrow$outcome mappings** | **Markdown / if-then table** | PlainLanguage.gov III.d.3 | Covered by *Prose Comparison & Pseudo-Table Density*. |
| **Non-linear structure** (branching/looping control flow, multi-actor request/response handoffs, state transitions, concurrency, or multi-layer containment/topology) | **Diagram** (flowchart, sequence, state, or architecture/block diagram) | WCAG G103; GitHub Docs; Larkin & Simon (1987) | Target gap for a diagram-worthiness metric. |
| **Explanatory, conceptual, or rationale narrative** | **Plain prose** | GitHub Docs (explicitly warns against diagramming confusing prose instead of rewriting it) | Negative control (do not flag for diagramming). |

---

## 3. Prose Linters, Readability Tools, and Content-Governance Auditing

A direct audit of primary documentation and source repositories confirms that **no mainstream prose linter or readability tool attempts diagram-worthiness detection**:

| Tool | Primary Source | What It Actually Checks | Diagram-Worthiness Support? | Architectural Reason / Limitation |
| :--- | :--- | :--- | :--- | :--- |
| **Vale** | [Vale Docs Index](https://docs.vale.sh/llms.txt); [`metric`](https://docs.vale.sh/checks/metric.md); [`readability`](https://docs.vale.sh/checks/readability.md); [`vale-cli/Google`](https://github.com/vale-cli/Google); [`vale-cli/Microsoft`](https://github.com/vale-cli/Microsoft) | 12 check types (`existence`, `substitution`, `occurrence`, `repetition`, `consistency`, `conditional`, `capitalization`, `metric`, `readability`, `spelling`, `sequence`, `script`). `metric` exposes only surface counts (`words`, `sentences`, `syllables`, `paragraphs`, `list`, `blockquote`, `pre`, `heading.h{n}`, `sentence_length_sd`, `quote_words`) + 8 grade-level formulas. Audited rule sets: **0 of 36** `Google` rules and **0 of 47** `Microsoft` rules touch diagrams, tables, or visual structure. | **No** | Scope-based regex/surface-count engine; no cross-sentence entity/control-flow graph extraction; no AST inspection for existing images/Mermaid blocks in a section. |
| **write-good** | [GitHub README](https://raw.githubusercontent.com/btford/write-good/master/README.md) | Exactly 9 checks: `passive`, `illusion` (repeated word), `so`, `thereIs`, `weasel`, `adverb`, `tooWordy`, `cliches`, `eprime`. | **No** | Stateless regex/lexical checks on raw string. |
| **proselint** | [Philosophy Docs](https://raw.githubusercontent.com/amperser/proselint/main/docs/philosophy.md) | Curated usage rules (redundancy, clichés, hedging, misuse of symbols, malapropisms, etc.). Explicitly excludes general grammar as *"AI-complete."* | **No** | Optimizes **Lintscore** $T\left(\frac{T}{F+T}\right)^k$ with high $k$: false alarms destroy writer trust (*"Better to be quiet and authoritative than loud and unreliable"*). |
| **Hemingway Editor** | [Readability Docs](https://hemingwayapp.com/help/docs/readability); [Highlighted Issues](https://hemingwayapp.com/help/docs/highlighted-issues) | 5 highlight types: hard/very-hard sentences (grade level), adverbs, passive voice, qualifiers, simpler-word lexicon (+ grammar/AI rewrite in Plus) + word/sentence/paragraph counts. | **No** | Sentence-local readability scoring; explicitly concedes long sentences expressing *"a chain of logic"* can be fine. |
| **Acrolinx (Markup AI)** | [Scannability](https://support.markup.ai/hc/en-us/articles/10228296290194-Scannability); [Clarity](https://support.markup.ai/hc/en-us/articles/10228296403218-Clarity) | Enterprise goals including `Clarity` (Simple/Average/Complex readability presets), `Scannability` (heading/list/paragraph structure; in `Highly structured` XML/HTML preset, checks presence of structural elements like titles, lists, images), `Terminology`, `Tone`, `Inclusive Language`. | **No** (checks visual/structural presence, not semantic diagram-worthiness of prose) | Evaluates document formatting compliance rather than inferring latent graphs/flows from prose semantics. |
| **LanguageTool / Grammarly** | [LanguageTool Rule List](https://community.languagetool.org/rule/list?lang=en); [API `TextLevelRule`](https://languagetool.org/development/api/org/languagetool/rules/package-use.html) | 6,150+ English grammar, spelling, punctuation, style, conciseness, and cross-sentence repetition/consistency rules. | **No** | Rule-based + neural grammatical/clarity error correction; no multimodal representation-choice modeling. |

### Why Linters Avoid Diagram-Worthiness Detection

1. **The Precision Asymmetry Trap (Proselint's Lintscore):** Binary pass/fail linters suffer severe user abandonment when false positives exceed ~10–15%. Whether a passage benefits from a diagram depends on reader familiarity (Ottensooser et al. 2012), document purpose (ISO 24495-1 §5.1.3), and surrounding context. Binary lint alerts ("add a diagram here!") therefore feel nagging and arbitrary. By contrast, `sesame-street-reader cogload` uses **threshold-free quantitative density and worst-offender ranking** (established in [`docs/plans/prose-comparison-density.md`](../plans/prose-comparison-density.md)), avoiding binary-alert fatigue.
2. **Cross-Sentence Structural Blindness:** Diagram-worthiness is a *block- or section-level relational property* (branching/looping control flow, multi-actor handoffs, state transitions, containment hierarchies). Token regexes and sentence-length or syllable formulas cannot observe these cross-sentence structures.
3. **Document-AST Blindness:** A pure-text linter cannot detect whether a Markdown section already includes an image (`![...]`), an SVG, or a diagram code fence (`mermaid`, `plantuml`, `dot`, `d2`, `ditaa`). Without AST inspection, it guarantees false positives on accessible documentation.

---

## 4. What Worked vs. Documented False-Positive Traps

### 4.1 What Worked in Prior Art

1. **Decomposed feature-level signals outperform end-to-end black boxes in low-data regimes:** Both Bellan et al. ([2023](https://arxiv.org/html/2110.03754v2)) and Neuberger et al. ([2023](https://arxiv.org/html/2305.03960v2)) showed that modular pipelines (entity/signal extraction $\rightarrow$ structured aggregation) beat end-to-end neural extraction on PET (`0.31` vs `0.22` F1). Unlike full BPMN synthesis, `cogload` does *not* require exact span boundaries or complete graph reconstruction. Aggregating robust block- and section-level indicators bypasses the `0.82 -> 0.31` F1 error-propagation cliff documented by Neuberger et al.
2. **Coarse-to-fine separation (sentence role before element density):** Qian et al. ([2020](https://arxiv.org/html/1906.02127v3)) showed that separating *action/process sentences* from *control-flow/statement sentences* improves precision. Ferreira et al. ([2017](https://arxiv.org/html/2110.03754v2)) showed that verb tense (present/imperative vs. past) distinguishes active process rules from historical events.
3. **Existing-visual attenuation (mirroring `prose-comparison-density`):** Attenuating block and section scores when a Markdown section already contains a diagram (image/SVG link or diagram code fence like `mermaid`, `plantuml`, `graphviz`/`dot`, `d2`) directly honors WCAG G103, Google Style Guide, and GitHub Docs' text-parity requirement.
4. **High-signal structural indicators across PET, MermaidSeqBench, and 7PMG:**

| Structural Indicator | Empirical / Standards Basis | Representative Cues & `cogload` Connection |
| :--- | :--- | :--- |
| **Control-flow branching & looping** | Highest empirical payoff over prose (Figl 2017; MermaidSeqBench: 89.4% `alt`, 33.3% nested). | `XOR Gateway` + `Condition Specification` + `Same Gateway` pairs (`if...otherwise`, `either...or`, `when...unless`), retry/backoff/loop markers. |
| **Multi-actor / multi-component directional handoffs** | `Actor Performer` $\rightarrow$ `Activity` $\rightarrow$ `Actor Recipient` in PET; 4–7 interacting participants with request/response edges in MermaidSeqBench. | Extends or contrasts `cogload`'s existing `Entity / Layer Churn` with directed interaction/handoff verbs (`sends`, `forwards`, `routes`, `returns`, `triggers`, `notifies`, `calls`, `delegates`, `transitions`) to separate sequence/architecture prose from topic jumping. |
| **State-transition chains & containment/topology cues** | GitHub Docs diagram taxonomy (state over time and arrangement/containment). | State transitions (`pending -> running -> failed`) and spatial/architectural nesting (`contains`, `wraps`, `upstream of`, `downstream of`, `routes through`). |
| **Section-level cross-reference & non-linear jump density** | PlainLanguage.gov III.d.6 (*"no more than one cross-reference per section"*); Larkin & Simon (1987) locational indexing benefit. | Dense cross-clause or cross-section jumps forcing non-linear lookup. |

### 4.2 Documented False-Positive Traps to Design Against

| # | False-Positive Trap | Mechanism & Primary Evidence | Concrete Mitigation |
| :-: | :--- | :--- | :--- |
| 1 | **Accessible prose accompanying an existing diagram** | WCAG G103, Google `/style/images`, and GitHub Docs *require* full prose explaining the diagram. A text-only detector flags compliant, well-illustrated sections as highest-scoring offenders. | Detect Markdown images (`*ast.Image`, HTML `<img>`/`<svg>`) and diagram fenced blocks (`mermaid`, `plantuml`, `dot`, `graphviz`, `d2`, `pikchr`, `ditaa`) in the section AST and apply a **visual-presence attenuation factor** (analogous to `section_table_factor = 0.5` in `prose-comparison-density`), while tracking `DiagramFreeSections`. |
| 2 | **Purely linear step-by-step procedures (List-worthy $\ne$ Diagram-worthy)** | Recipes, CLI setup guides, and UI instructions (Qian et al. COR/MAM; Microsoft Style Guide) are dense in imperatives and temporal markers (`first`, `then`, `next`, `finally`). Empirically, pure sequences are easiest in text/lists (Figl & Laue 2015; Sánchez-González sequentiality $\ge 0.70$). | Do **not** award high diagram-worthiness to linear sequence markers alone; require non-linear structure (branching/nesting, loops/retries, concurrency, state transitions, or $\ge 3$ interacting actors/components with directional handoffs). |
| 3 | **Flat comparisons & stateless `if-then` rules (Table-worthy $\ne$ Diagram-worthy)** | Regulatory/config rules (`If tier is Free, limit is 100; if Pro, 1000`) use `if`/`when` but map flat conditions to static values (PlainLanguage.gov III.d.3 if-then tables; `cogload`'s `Prose Comparison & Pseudo-Table Density`). | Separate **stateless attribute/value mappings** (copula/spec-token slot-value shapes already captured by `prose-comparison-density`) from **stateful/actionable branching flows** (conditional clause + distinct downstream action/state transition/actor handoff). |
| 4 | **Lexical homonyms in contextual / explanatory prose** | `while` (contrast vs. concurrency), `if` (rhetorical *"if you need help..."* or API caveat), `or` (noun-phrase disjunction *"JSON or YAML"* vs. XOR branch), `then` (logical argument *"if X holds, then Y follows"*). Bellan et al. ([2023](https://arxiv.org/html/2110.03754v2)) and van der Aa et al. ([2018](https://aclanthology.org/C18-1236.pdf)) flag contextual-vs-procedural conflation and `AND Gateway` ambiguity (`0.00`–`0.12` F1) as primary precision killers. | Require syntactic/structural co-occurrence (e.g., clause-level conditional markers paired with action/state verbs or multi-branch pairs like `if...else/otherwise`, rather than bare lexical `or`/`while` inside noun phrases); exclude rhetorical second-person framing where possible. |
| 5 | **Entity alias inflation & long-distance coreference breaks** | Van der Aa et al. ([2018](https://aclanthology.org/C18-1236.pdf)) note `"sales department"` vs. `"a member of the sales department"` look like two actors without resolution; Neuberger et al. ([2023](https://arxiv.org/html/2305.03960v2)) show actor mentions average 54.84 tokens apart and relation accuracy drops steeply past ~33 tokens. | Normalize against `sesame-street-reader`'s **Vocabulary Set** (Canonical Preferred Terms / Entities) to collapse aliases, and keep structural signals local to Prose Block / adjacent-sentence windows rather than relying on brittle long-range coreference. |
| 6 | **Micro-snippets & monolithic walls (two-sided complexity window)** | A 1-sentence, 2-branch `if/else` is faster in prose (Larkin & Simon 1987; Ottensooser 2012); conversely, a 50-element monolith exceeds diagram cognitive limits (7PMG $>31$–$50$ nodes; Google Tech Writing $>1$ paragraph / $>5$ bullets). | Require minimum structural mass (e.g., $\ge 2$ distinct branches/transitions or $\ge 3$ interacting entities) to avoid flagging trivial one-liners, and treat extreme section scores as *"decompose into multiple diagrams"* rather than *"draw one huge chart."* |

---

## 5. Evaluation & Benchmark Patterns

### 5.1 How Prior Art Evaluates Detection and Extraction Quality

Surveyed papers use four evaluation families, synthesized from Bellan et al. ([2022](https://arxiv.org/html/2203.04860v2)/[2023](https://arxiv.org/html/2110.03754v2)), Neuberger et al. ([2023](https://arxiv.org/html/2305.03960v2)), Van Woensel & Motie ([2024](https://arxiv.org/html/2409.13738)), DiagramEval ([2025](https://aclanthology.org/2025.emnlp-main.640.pdf)), and MermaidSeqBench ([2026](https://arxiv.org/html/2511.14967v3)):

| Evaluation Family | Representative Works | Core Metrics & Protocol | Key Methodological Lesson |
| :--- | :--- | :--- | :--- |
| **1. Element & Relation Extraction F1** | PET (Bellan et al. 2022/2023); Neuberger et al. (2023); NLP4PBM (2024) | $\pm 1$-token relaxed span match; micro F1 + per-class F1; isolated vs. end-to-end scenarios (S1–S5); pairwise span F1 IAA (Hripcsak & Rothschild 2005). | Strict token-index matching punishes determiner diffs (`"the office"` vs. `"office"`). Micro F1 prevents rare classes (`AND Gateway`, $n=8$ vs. `Activity`, $n=501$) from distorting macro averages, while per-class breakdown keeps `0.00` F1 collapse visible. Vague labels kill IAA: PET hit `0.85` entity / `0.81` relation IAA, dropped to `0.37` on `Further Specification`, and dropped 2 of 47 ambiguous docs. |
| **2. Graph & Behavioral Equivalence** | Friedrich (2011); Qian (2020); DiagramEval (Liang & You 2025) | Graph Edit Distance; Behavioral Profile similarity; Node Alignment F1 + induced-subgraph Path Alignment F1. | Reachability-based Path Alignment beats direct-edge matching because valid diagrams compress intermediate steps (`a -> c` vs. `a -> b -> c`). |
| **3. Hybrid Synthetic Augmentation & Multi-Judge Ranking** | MermaidSeqBench (2026) | SME seeds $\rightarrow$ LLM expansion + SME verification $\rightarrow$ deterministic branch-reordering / name-normalization variations; multi-LLM judge comparison. | DeepSeek-V3 and GPT-OSS judges diverged by up to **24 percentage points** in absolute scores despite agreeing on relative rankings. LLM judges are valid only for relative ranking anchored to human calibration sets. |
| **4. Human Comprehension & Precision-Weighted Linting** | Sánchez-González (2010); Ottensooser (2012); Ferreira et al. (2017); proselint | Comprehension accuracy, time, efficiency (`accuracy / time`); expert Likert ratings with negative distractors; Proselint's Lintscore $T\left(\frac{T}{F+T}\right)^k$. | False positives destroy writer trust far faster than missed borderline cases. |

### 5.2 Recommended Benchmark Design for `sesame-street-reader cogload`

`cogload` outputs a **deterministic, local, threshold-free quantitative density score per Prose Block, Section, and Document** rather than a generated diagram. Span-level extraction F1 is therefore only a secondary diagnostic. The primary benchmark should measure **passage- and section-level ranking plus hard-negative discrimination**.

**1. Stratified Evaluation Corpus (80–120 real + paired Markdown sections):**

Leverage existing repository corpora (`docs/example_bad/`, `docs/legacy_examples/`, `testdata/action_units_benchmark.json`) plus adapted PET and MermaidSeqBench natural-language descriptions as public anchors:

| Stratum | Target Share | Label Role | Content & Discrimination Test |
| :--- | :---: | :--- | :--- |
| **Stratum A — True Diagram-Worthy** | ~35–40% | Positive | Balanced across 4 technical-doc archetypes (GitHub Docs / SciDoc2DiagramBench / PET) *without* existing diagrams: (1) branching/looping workflows & decision trees, (2) multi-actor request/response & protocol sequences, (3) state-machine lifecycles & error/recovery transitions, (4) multi-layer architecture/dataflow topologies. |
| **Stratum B — Already-Diagrammed Accessible Prose** | ~15% | Hard Negative | Exact copies of Stratum A with an adjacent Mermaid block or SVG/PNG image added. Directly tests visual-presence attenuation. |
| **Stratum C — Table-Worthy Prose** | ~15% | Hard Negative | Option comparisons and flat `if-then` config/policy matrices (e.g., from `prose_comparison_test.go` / PlainLanguage.gov). Tests orthogonality to `Prose Comparison & Pseudo-Table Density`. |
| **Stratum D — Linear Step-by-Step Procedures** | ~15% | Hard Negative | Multi-step install, setup, or runbook sequences with zero branching or actor handoffs. Tests list-vs-diagram separation. |
| **Stratum E — Conceptual / Narrative / API-Reference Prose** | ~15–20% | Hard Negative | Explanatory paragraphs with lexical homonyms (`while`, `if`, `or`, `then`, `returns`), historical narratives, and parameter glossaries. Tests lexical false-positive resistance. |

**2. Annotation Protocol & IAA Gate:**

- Have 2–3 human annotators (technical writers or engineers) rate each section on a **4-point ordinal scale**: `0 = prose/list/table strictly better`, `1 = optional/borderline`, `2 = diagram clearly helpful`, `3 = strongly diagram-worthy`.
- Annotators also record the primary diagram archetype (`sequence`, `flowchart`, `state`, `architecture`, `none`).
- Compute **Krippendorff's $\alpha$ (ordinal)** with a target of $\alpha \ge 0.70$ before locking the gold set. Adjudicate or drop genuinely ambiguous passages, following PET's precedent (2 of 47 docs dropped).

**3. Primary Quantitative Metrics:**

- **Ranking quality:** Compute Spearman's $\rho$ and Kendall's $\tau$ against consensus ordinal ratings, plus **nDCG@10** and **Top-K worst-offender precision** within multi-section documents. This matches `cogload`'s worst-offender ranking design.
- **Hard-negative discrimination:** Compute **PR-AUC / ROC-AUC** for separating `{2, 3}` from `{0, 1}`. Also report **per-stratum false-positive rate** (fraction of Strata B/C/D/E scoring above the Stratum A median), enforcing Proselint's precision discipline.
- **Paired perturbation monotonicity tests (deterministic BDD/unit contracts):**
  - Adding a Mermaid fence or image to a section monotonically reduces its score (attenuation invariant).
  - Converting linear steps into nested conditional or loop branches monotonically increases its score.
  - Replacing flat attribute comparisons does *not* falsely spike diagram-worthiness.
- **Component-level ablation (Neuberger S1–S5 / Qian ablation pattern):** Report Spearman's $\rho$ and per-stratum FP rate for each sub-component individually—branching/control-flow, actor/component handoffs, state transitions, topology/containment, and visual attenuation. This verifies that every weighted component adds signal rather than noise.

---

## Primary Sources Cited

1. **Larkin, J. H., & Simon, H. A. (1987).** *Why a Diagram is (Sometimes) Worth Ten Thousand Words.* Cognitive Science, 11(1), 65–100. https://onlinelibrary.wiley.com/doi/10.1111/j.1551-6708.1987.tb00863.x
2. **Moody, D. L. (2009).** *The "Physics" of Notations: Toward a Scientific Basis for Constructing Visual Notations in Software Engineering.* IEEE Transactions on Software Engineering, 35(6), 756–779. https://www.computer.org/csdl/journal/ts/2009/06/tts2009060756/13rRUwInvut
3. **Mendling, J., Reijers, H. A., & van der Aalst, W. M. P. (2010).** *Seven process modeling guidelines (7PMG).* Information and Software Technology, 52(2), 127–136. https://www.sciencedirect.com/science/article/abs/pii/S0950584909001268
4. **Sánchez-González, L., García, F., Mendling, J., & Ruiz, F. (2010).** *Quality Assessment of Business Process Models Based on Thresholds.* OTM 2010, LNCS 6426, 78–95. http://congres.cran.univ-lorraine.fr/2010/OTM%202010/papers/6426/64260078.pdf
5. **Friedrich, F., Mendling, J., & Puhlmann, F. (2011).** *Process Model Generation from Natural Language Text.* CAiSE 2011, LNCS 6741, 482–496. https://link.springer.com/chapter/10.1007/978-3-642-21640-4_36
6. **Ottensooser, A., Fekete, A., Reijers, H. A., Mendling, J., & Menictas, C. (2012).** *Making sense of business process descriptions: An experimental comparison of graphical and textual notations.* Journal of Systems and Software, 85(3), 596–606. https://www.sciencedirect.com/science/article/abs/pii/S0164121211002408
7. **Sung, E., & Mayer, R. E. (2012).** *When graphics improve liking but not learning from online lessons.* Computers in Human Behavior, 28(5), 1618–1625. https://www.sciencedirect.com/science/article/pii/S0747563212000921
8. **Figl, K. (2017).** *Comprehension of Procedural Visual Business Process Models: A Literature Review.* Business & Information Systems Engineering, 59, 41–67. https://link.springer.com/article/10.1007/s12599-016-0460-2
9. **van der Aa, H., Carmona, J., Leopold, H., Mendling, J., & Padró, L. (2018).** *Challenges and Opportunities of Applying Natural Language Processing in Business Process Management.* COLING 2018, 2791–2801. https://aclanthology.org/C18-1236.pdf
10. **Qian, C., Wen, L., Kumar, A., Lin, L., Lin, L., Zong, Z., Li, S., & Wang, J. (2020).** *An Approach for Process Model Extraction by Multi-Grained Text Classification.* CAiSE 2020. https://arxiv.org/html/1906.02127v3
11. **Maatuk, A. M., & Abdelnabi, E. A. (2021).** *Generating UML Use Case and Activity Diagrams Using NLP Techniques and Heuristics Rules.* ICEMIS 2021. https://dl.acm.org/doi/fullHtml/10.1145/3460620.3460768
12. **Bellan, P., van der Aa, H., Dragoni, M., Ghidini, C., & Ponzetto, S. P. (2022/2023).** *PET: An Annotated Dataset for Process Extraction from Natural Language Text Tasks.* BPM 2022 Workshops / LNBIP. https://arxiv.org/html/2203.04860v2 | Dataset: https://huggingface.co/datasets/patriziobellan/PET
13. **Bellan, P., Dragoni, M., Ghidini, C., van der Aa, H., & Ponzetto, S. (2023).** *Process Extraction from Text: Benchmarking the State of the Art and Paving the Way for Future Challenges.* https://arxiv.org/html/2110.03754v2
14. **Neuberger, J., Ackermann, L., & Jablonski, S. (2023).** *Beyond Rule-based Named Entity Recognition and Relation Extraction for Process Model Generation from Natural Language Text.* https://arxiv.org/html/2305.03960v2
15. **Jiang, P., Rayan, J., Dow, S. P., & Xia, H. (2023).** *Graphologue: Exploring Large Language Model Responses with Interactive Diagrams.* UIST 2023. https://dl.acm.org/doi/fullHtml/10.1145/3586183.3606737
16. **Van Woensel, W., & Motie, S. (2024).** *NLP4PBM: A Systematic Review on Process Extraction using Natural Language Processing with Rule-based, Machine and Deep Learning Methods.* Enterprise Information Systems. https://arxiv.org/html/2409.13738
17. **Mondal, I., Li, Z., Hou, Y., Natarajan, A., Garimella, A., & Boyd-Graber, J. (2024).** *SciDoc2Diagrammer-MAF: Towards Generation of Scientific Diagrams from Documents guided by Multi-Aspect Feedback Refinement.* Findings of EMNLP 2024, 13342–13375. https://aclanthology.org/2024.findings-emnlp.780.pdf
18. **Wei, J., et al. (2025).** *From Words to Structured Visuals: A Benchmark and Framework for Text-to-Diagram Generation and Editing.* CVPR 2025. https://openaccess.thecvf.com/content/CVPR2025/papers/Wei_From_Words_to_Structured_Visuals_A_Benchmark_and_Framework_for_CVPR_2025_paper.pdf
19. **Liang, C., & You, J. (2025).** *DiagramEval: Evaluating LLM-Generated Diagrams via Graphs.* EMNLP 2025, 12678–12690. https://aclanthology.org/2025.emnlp-main.640.pdf
20. **Shbita, B., Ahmed, F., & DeLuca, C. (2025/2026).** *MermaidSeqBench: An Evaluation Benchmark for NL-to-Mermaid Sequence Diagram Generation.* IBM Research. https://arxiv.org/html/2511.14967v3
21. **W3C WAI — WCAG 2.2 Technique G103:** *Providing visual illustrations, pictures, and symbols to help explain ideas, events, and processes.* https://www.w3.org/WAI/WCAG22/Techniques/general/G103
22. **W3C WAI — COGA Design Pattern (`o7p02`):** *Provide Alternative Content for Complex Information and Tasks* (*Making Content Usable for People with Cognitive and Learning Disabilities*). https://www.w3.org/WAI/WCAG2/supplemental/patterns/o7p02-alternative-content/
23. **ISO 24495-1:2023:** *Plain language — Part 1: Governing principles and guidelines.* https://www.iso.org/standard/78907.html | Preview: https://cdn.standards.iteh.ai/samples/78907/d194fac21d6a45f38bfcfec9657f7498/ISO-24495-1-2023.pdf
24. **PLAIN (2011):** *Federal Plain Language Guidelines* (Rev. 1, May 2011). https://dev.eac.gov/sites/default/files/eac_assets/1/6/FederalPLGuidelines.pdf
25. **Google Technical Writing Two & Developer Documentation Style Guide:** *Illustrating* (https://developers.google.com/tech-writing/two/illustrations) and *Diagrams, figures, and other images* (https://developers.google.com/style/images).
26. **GitHub Docs:** *Creating diagrams for GitHub Docs.* https://docs.github.com/en/contributing/writing-for-github-docs/creating-diagrams-for-github-docs
27. **Microsoft Writing Style Guide:** *Writing step-by-step instructions.* https://learn.microsoft.com/en-us/style-guide/procedures-instructions/writing-step-by-step-instructions
28. **Prose Linters (Primary Docs & Repos):** Vale ([docs index](https://docs.vale.sh/llms.txt), [`metric`](https://docs.vale.sh/checks/metric.md), [`readability`](https://docs.vale.sh/checks/readability.md), [`vale-cli/Google`](https://github.com/vale-cli/Google), [`vale-cli/Microsoft`](https://github.com/vale-cli/Microsoft)); write-good ([README](https://raw.githubusercontent.com/btford/write-good/master/README.md)); proselint ([Philosophy / Lintscore](https://raw.githubusercontent.com/amperser/proselint/main/docs/philosophy.md)); Hemingway Editor ([Readability](https://hemingwayapp.com/help/docs/readability), [Highlighted Issues](https://hemingwayapp.com/help/docs/highlighted-issues)); Acrolinx / Markup AI ([Scannability](https://support.markup.ai/hc/en-us/articles/10228296290194-Scannability), [Clarity](https://support.markup.ai/hc/en-us/articles/10228296403218-Clarity)); LanguageTool ([Rules](https://community.languagetool.org/rule/list?lang=en)).
