# Linguistic & NLP Signals for Diagram-Worthy Engineering Prose

> **Bead:** `ssr-dxe.2` (Map: Diagram-Worthy Prose Detection in `cogload`)  
> **Scope:** Primary-source linguistic, discourse, and NLP evidence on measurable signals that distinguish diagram-worthy engineering prose from ordinary explanatory prose, mapped directly against `sesame-street-reader`'s current pure-Go and Python `Sidecar` capabilities and offline model alternatives.

## Reader Takeaway

Diagram-worthy prose differs from explanatory prose along four structural axes: directed multi-entity interactions, sequential pipelines, branching depth, and explicit state transitions. Lexical keyword scans alone fail because common connectives are highly ambiguous. The existing local `Sidecar` (`en_core_web_trf` + `urchade/gliner_medium-v2.1`) and Go Vocabulary `[entities]` already compute almost every required syntactic and entity signal at near-zero added cost. No new model weights or ADR are justified today.

---

## 1. Executive Summary

**Four orthogonal axes distinguish diagram-worthy prose from ordinary explanatory prose:**

1. **Directed multi-entity interactions:** One Entity acts on or transfers control to another Entity, forming connected edges or `O→S` handoff chains rather than isolated mentions.
2. **Explicit procedural and temporal sequencing:** Prose encodes ordered stages, triggers, parallel forks, and retry loops.
3. **Conditional branching depth and sibling alternatives:** Sentences contain nested `advcl` conditions, compound boolean guards, or `if`/`else`/`otherwise`/`unless` forks.
4. **Explicit state transitions:** Prose specifies `from <STATE> to <STATE>` frames, state-driven `while <state>, when <trigger>` rules, or lifecycle predicates.

**Dependency syntax resolves lexical ambiguity.**

- *Finding (PDTB):* Only 11 of 100 explicit discourse connectives act as discourse markers >90% of the time ([Pitler & Nenkova, 2009](https://aclanthology.org/P09-2004.pdf)). Connective strings alone reach **75.33% F1** on discourse versus non-discourse disambiguation. Adding syntactic parse features raises performance to **94.19% F1** and **94.15% sense accuracy**, matching the 94% human agreement ceiling ([Pitler & Nenkova, 2009](https://aclanthology.org/P09-2004.pdf)).
- *Finding (Requirements):* Across 14,983 sentences in 53 software requirements documents, regex cue-phrase baselines reach only **0.65–0.66 F1** ([Fischbach et al., 2021](https://arxiv.org/abs/2101.10766)). High-frequency cues like `as` (AF 0.32), `while` (0.44), and `for` (0.31) are heavily ambiguous.

**Structural compounding separates diagram candidates from routine prose.**

- A single `if` or `then` is ordinary prose.
- Robust discriminators require compounding structure within a diagram-free Markdown Section: **conditional nesting depth ≥ 2**, **multi-branch sibling conditions**, **≥ 3-hop entity-handoff or sequential chains**, or **high directed entity-edge density**.

**The existing `Sidecar` already computes nearly every needed signal.**

- `en_core_web_trf`, `urchade/gliner_medium-v2.1`, and Go Vocabulary `[entities]` cover the core syntax and entity requirements at near-zero incremental cost.
- Alternative offline models do not justify a new model weight or ADR today:
  - Full RST parsers drop below 50% F1 out-of-domain.
  - PDTB implicit classifiers score 39.2% out-of-domain.
  - AllenNLP SRL is archived.
  - GLiREL carries a non-commercial CC BY-NC-SA 4.0 license.
  - Small NLI and GLiClass classifiers sacrifice explainable `BASIS` attribution.

---

## 2. Repo Capability Baseline (`sesame-street-reader`)

Any new metric must obey the repo's established architectural constraints ([`docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`](../adr/0002-expand-sidecar-and-gliner-for-new-metrics.md), [`docs/plans/cognitive-load-new-metrics.md`](../plans/cognitive-load-new-metrics.md), [`docs/plans/prose-comparison-density.md`](../plans/prose-comparison-density.md)):

- **100% local, offline, deterministic, and quantitative** (no cloud LLMs, no pass/fail thresholds or exit codes).
- **Single semantics per metric (ADR 0002)**: when a required model is absent, dependent metrics report `unavailable` rather than silently degrading to weaker heuristics.
- **Independent capability degradation**: Sidecar reports `capabilities.spacy` and `capabilities.gliner` independently.

### What Is Already Computed Today

| Layer | Libraries / Models in Repo | Already Extracted Signals | Free / Low-Cost Extensions (No New Models) |
| :--- | :--- | :--- | :--- |
| **Pure-Go Markdown & Lexical** (`internal/cogload/`, `internal/vocabulary/`) | `goldmark` v1.8.5 (GFM), `prose/v3` v3.3.3 (averaged-perceptron Penn POS tagger, ~3 MB, no dependency parser; [jdkato/prose](https://github.com/jdkato/prose)), `golem/v4` lemmatizer, 3-layer TOML Vocabulary (`[entities]`, `[canonical]`, `immutable`, `identifiers`, `entity_ignore`) | Sections & headings, `Prose Block`s (`paragraph`, `list_item` + `listGroup`), Sentences, Words, Code Spans/URLs (`syntaxText` + `code_spans`), Markdown `Section.Tables` attenuation (`1.0` vs. `0.5`), `ComparisonMarkers`, `RepeatedAttributeSlots`, `SpecTokens` | **Section diagram-presence attenuation** from `goldmark` AST: fenced code blocks with diagram info-strings (`mermaid`, `plantuml`, `puml`, `dot`, `graphviz`, `d2`, `ditaa`, `svg`, `pikchr`, `nomnoml`, `blockdiag`, `seqdiag`, `actdiag`, `nwdiag`, `erd`, `c4`) and `*ast.Image` nodes; **Code Span / ALL_CAPS state token** detection; **ordered vs. unordered list** metadata; explicit **User Story / BDD** templates (`As a ... I want ...`, `Given/When/Then`) |
| **Sidecar — spaCy** (`internal/sidecar/tunits.py`) | `spacy==3.8.8`, `en_core_web_trf==3.8.0` (RoBERTa-base, 436 MB, MIT; `TAG_ACC` 98.12%, `DEP_UAS` 95.19%, `DEP_LAS` 93.84%; [release notes](https://github.com/explosion/spacy-models/releases/tag/en_core_web_trf-3.8.0)). Active components: `transformer`, `tagger`, `parser`, `attribute_ruler`, `lemmatizer` (`EXCLUDED = ["ner"]`). | T-units, Clauses (`is_clause`, `is_finite`, `is_imperative`), Action Units (`count_action_units`), 3+ item Inline Enumerations (`find_inline_enumerations`), root `nsubj_span`, `NNS` head lemmatization | Full 45-label ClearNLP dependency tree (`advcl`, `mark`, `ccomp`, `xcomp`, `nsubj`, `nsubjpass`, `dobj`, `dative`, `prep`, `pobj`, `agent`, `conj`, `cc`, `neg`, `aux`, `auxpass`, `relcl`, `acl`, `advmod`, `parataxis`) + Penn POS (`tag_`) + `lemma_` are **already computed on every Sentence**. Walking `doc` in Python adds ~1–3 ms/doc. |
| **Sidecar — GLiNER + Go Entity Merge** | `gliner==0.2.21`, `urchade/gliner_medium-v2.1` (DeBERTa-v3-base, 195M params, Apache-2.0, pinned SHA; [HF model card](https://huggingface.co/api/models/urchade/gliner_medium-v2.1)), labels `["software system", "architectural layer", "platform", "service", "actor"]`, threshold `0.5`, 90s batch budget; merged in Go with Vocabulary `[entities]` + `entity_ignore`. | Per-Sentence canonical/normalized entity spans `[start, end)`, `primary_entity` (root `nsubj`/`nsubjpass` overlap or first mention), per-block `distinct_entities`, adjacent-sentence `transitions`, `transition_rate` | **Entity grammatical role tagging** (`S` = `nsubj`/`nsubjpass`, `O` = `dobj`/`dative`, `P:<prep>` = `prep`+`pobj` or `agent`) for *every* entity span in each Sentence (currently only root `nsubj_span` is returned). Enables **intra-sentence directed edges** (`Entity_A --[verb+prep]--> Entity_B`) and **cross-sentence `O→S` handoff chains** with zero extra GLiNER inference. |

**Key existing gap:** Today, `Entity / Layer Churn` tracks only **one `primary_entity` per Sentence**. It increments whenever adjacent sentences switch primary entities. Because it ignores grammatical roles, it cannot distinguish three different structures:

- An unorganized topic-jumping paragraph (`A ... B ... C ... D` with no relation between entities).
- A clean multi-actor sequence handoff (`A sends X to B; B validates X and forwards it to C; C writes to D`).
- An architectural topology description (`Gateway routes requests to Auth and Billing; Billing persists invoices in Postgres`).

Returning grammatical-role spans for all entities (or predicate-argument entity links) closes this gap directly.

---

## 3. Signal Taxonomy by Diagram Family

Each diagram family corresponds to a distinct underlying relational graph or control-flow structure. Below are the primary-source lexical, syntactic, and discourse signals for all six engineering diagram families.

### 3.1 Sequences & Actor Handoffs (Sequence Diagrams / Message Sequence Charts)

**Target cognitive structure:** Time-ordered message or control exchanges across $\ge 2$ distinct actors, services, or components.

**Primary literature:**

- **Message Sequence Chart (MSC) extraction ([Palshikar et al., NAACL 2019](https://aclanthology.org/N19-2017.pdf)):** Extracts `<sender, message_label, receiver>` tuples from software use cases. The `sender` occupies grammatical subject position (left argument), while the `receiver` is a valid actor in object or prepositional-object position. Valid actors include people, systems, persistent components, daemons, and UI components, explicitly *excluding* transient data artifacts like "request", "response", or "flag". The extractor also captures conditions (`copula+ADJP`, `auxpass+nsubjpass`, `remains+xcomp`), alt-boxes (`if`/`in case`/`else`/`otherwise`), and timers (`within 10 seconds`).
  - *Empirical result & caveat:* Across 5 real SRS use cases, the system achieved **0.78–0.94 F1** on actors and **0.58–0.93 F1** on complete messages. Crucially, automatic coreference resolution *degraded* complete-message F1 from **74% to 45%** due to false coreference merges ([Palshikar et al., NAACL 2019](https://aclanthology.org/N19-2017.pdf)).
- **Centering Theory & Entity Grids ([Grosz, Joshi & Weinstein, 1995](https://aclanthology.org/J95-2003.pdf); [Barzilay & Lapata, 2008](https://direct.mit.edu/coli/article/34/1/1/1969/Modeling-Local-Coherence-An-Entity-Based-Approach)):** Models adjacent-sentence entity roles as `{S, O, X, -}` transitions. Descriptive prose about one system is dominated by `S→S` (*Continue*). An **actor handoff sequence** instead shows `Entity_A(S) → verb → Entity_B(O/P)` in Sentence $i$, followed by `Entity_B` promoted to `S` in Sentence $i+1$ (`O→S` or `P→S` **relay chain**). Request–response ping-pong (`A→B`, `B→A`) often returns to `Entity_A` in Sentence $i+2$.

**Measurable signals:**

| Signal | Runtime Tier | Linguistic Pattern / Cues | Limitation / Scope |
| :--- | :--- | :--- | :--- |
| Directed transfer predicates | Sidecar (`spaCy` + `GLiNER`/Vocab) | `Entity_A` in `nsubj` (or passive `agent`) + interaction verb (`send`, `call`, `request`, `forward`, `pass`, `notify`, `reply`, `respond`, `return`, `emit`, `publish`, `dispatch`, `invoke`, `trigger`, `redirect`, `handoff`, `submit`, `acknowledge`, `deliver`, `push`, `pull`, `fetch`, `poll`) + distinct `Entity_B` in `dobj`, `dative`, or `prep(to\|from\|with\|against\|via) + pobj`. | Requires distinct architectural Entities (`Entity_A ≠ Entity_B`). |
| Relay handoff transition (`O/P → S`) | Sidecar (`spaCy` + `GLiNER`/Vocab) | `Entity_B` appears as receiver (`O`/`P`) in clause $i$ and becomes subject (`S`) in clause $i+1$. | Local to adjacent clauses or sentences. |
| Ping-pong / round-trip pair | Sidecar (`spaCy` + `GLiNER`/Vocab) | `A→B` followed within 1–2 sentences by `B→A` (explicit request/response loop). | Requires resolved entity names across the pair. |
| Temporal / timeout bounds | Sidecar (`spaCy`) | `prep(within\|after\|for)` + duration Spec Token (e.g., `within 5s`, `after 30ms`) attached to interaction verbs (Palshikar et al. MSC timer cue). | Must attach to an interaction predicate. |
| Lexical sequence cues | Pure-Go | Interaction verbs + temporal cues (`first`, `then`, `next`, `returns`, `replies`, `responds to`) and duration tokens (`within 200ms`). | Cannot verify subject and object are distinct architectural entities rather than data nouns (*"the function sends a JSON payload"* has only 1 actor). |

### 3.2 Process Flows & Pipelines (Flowcharts / Activity Diagrams / BPMN)

**Target cognitive structure:** Ordered stages, transformations, parallel forks/joins, and retry or iteration loops. Unlike multi-actor sequence charts, process flows are often single-actor or pipeline-stage oriented.

**Primary literature:**

- **Process Model Generation & PET dataset ([Friedrich, Mendling & Puhlmann, CAiSE 2011](https://link.springer.com/chapter/10.1007/978-3-642-21640-4_36); benchmarked in [Bellan et al., 2023](https://arxiv.org/html/2110.03754v2); [Bellan et al., 2022](https://arxiv.org/abs/2203.04860)):** Maps prose to BPMN Activities (active/passive verb phrases), Actors (`nsubj`/`agent`), Sequence Flows (temporal/order markers), Gateways, and Loops (`repeat`, `retry`, `until`, `again`, `loop back`). XOR gateways use `if`, `else`, `otherwise`, `either...or`, and `alternatively`. AND/parallel gateways use `meanwhile`, `in parallel`, `simultaneously`, `at the same time`, and `while ... also`. Friedrich et al. achieved **0.77 graph edit distance similarity** on 47 process descriptions.
- **Verb tense discriminator ([Ferreira et al., 2017](https://arxiv.org/html/2110.03754v2)):** Present, future, and modal verbs (`VB`, `VBP`, `VBZ`, `MD`) predominantly express reusable process activities. Past and present-perfect verbs (`VBD`, `have+VBN`) express completed historical events. Across 56 manuals, this distinction helped achieve **0.807–0.927 F1** on activity, event, and gateway extraction.
- **PDTB 3.0 Temporal & Contingency senses ([Webber et al., 2019](https://catalog.ldc.upenn.edu/docs/LDC2019T05/PDTB3-Annotation-Manual.pdf)):**
  - `TEMPORAL.ASYNCHRONOUS.PRECEDENCE`: `then`, `next`, `afterward`, `subsequently`, `finally`, `before`.
  - `TEMPORAL.ASYNCHRONOUS.SUCCESSION`: `after`, `once`, `as soon as`, `following`.
  - `TEMPORAL.SYNCHRONOUS`: `meanwhile`, `simultaneously`, `in parallel`, `while`.
  - `CONTINGENCY.CAUSE.RESULT`: `triggers`, `leads to`, `results in`, `produces`, `therefore`, `consequently`.

**Measurable signals:**

| Signal | Runtime Tier | Linguistic Pattern / Cues | Limitation / Scope |
| :--- | :--- | :--- | :--- |
| Clausal temporal / sequential connectives | Sidecar (`spaCy`) | `advcl` headed by `mark` $\in$ `{after, before, once, until, as soon as}`, or `advmod` sequence markers at clause onset (`first`, `second`, `next`, `then`, `afterward`, `subsequently`, `finally`, `meanwhile`, `simultaneously`, `in parallel`). | Distinguishes clausal ordering from prepositional time phrases. |
| Sequential action chain density | Sidecar (`spaCy`) | $\ge 3$ ordered dynamic action predicates (reusing `count_action_units`'s non-copular action verb logic) linked by temporal connectives or consecutive imperative/present-tense pipeline steps. | Applies inside a single **narrative paragraph** (not already formatted as a numbered list). |
| Loop / retry / termination cues | Sidecar (`spaCy`) | `until` (`mark` on `advcl` or `prep` on event), `repeat`/`retry` + backoff or limit (`up to N times`, `until <condition>`), `loop back to`, `re-enqueue`. | Requires an actionable predicate or termination condition. |
| Parallelism / fork-join cues | Sidecar (`spaCy`) | `in parallel`, `concurrently`, `simultaneously`, `meanwhile`, `waits for all`, `fans out`, `fans in`. | Rare in real corpora; check alongside clausal structure. |
| Multi-word sequence / loop markers | Pure-Go | `first ... then ... finally`, `in parallel`, `as soon as`, `followed by`, `step 1 ... step 2`, `stage 1 ... stage 2`, `retry`, `backoff`, `until`. | Conflates prepositional modifiers (*"after 2024"*, *"before launch"*) with clausal ordering (*"after the parser validates the schema, it emits..."*) and cannot separate `once` ("formerly") from temporal `once`. |

### 3.3 Decision Trees & Branching Logic (Decision Trees / Swimlane Gateways)

**Target cognitive structure:** Conditional forks, nested guards, compound boolean criteria, and exception or fallback paths. Working-memory load grows exponentially with nesting depth.

**Primary literature:**

- **CiRA — Causality in Requirement Artifacts ([Fischbach et al., REFSQ 2021](https://arxiv.org/abs/2101.10766)):** Empirically analyzed **14,983 sentences** across 53 real requirements documents in 18 domains:
  - **28.1%** of all requirement sentences encode causal or conditional system behavior.
  - **84.6%** are *marked* by an explicit cue phrase, **89.4%** are *explicit* (stating both cause and effect), and **92.8%** occur within a single sentence.
  - **19.1%** contain multiple causes (2–3 causes joined by `and`/`or`), **20.8%** contain multiple effects, and **6.9%** form multi-step event chains.
- **EARS — Easy Approach to Requirements Syntax ([Mavin et al., IEEE RE 2009](https://ieeexplore.ieee.org/document/5328509); [official EARS guide](https://alistairmavin.com/EARS/)):** Codifies behavioral branching into five syntactic templates:
  - *State-driven:* `While <precondition>`
  - *Event-driven:* `When <trigger>`
  - *Optional feature:* `Where <feature>`
  - *Unwanted behavior:* `If <trigger>, then`
  - *Complex requirements:* Combine multiple keywords (`While <precondition>, when <trigger>, if <fault>, then ...`), directly corresponding to nested decision nodes.
- **PDTB 3.0 ([Webber et al., 2019](https://aclanthology.org/W19-0411.pdf)):** Separates `CONTINGENCY.CONDITION` (`if`, `when`, `in case`, `provided that`, `as long as`, plus auxiliary inversion *"had it not been..."*), `CONTINGENCY.NEGATIVE-CONDITION` (`unless`, `otherwise`, `or else`), `EXPANSION.DISJUNCTION` (`either ... or`, `alternatively`), and `EXPANSION.EXCEPTION` (`except`, `unless`, `otherwise`).

**Measured Cue Ambiguity Factor** ($\text{AF} = P(\text{Causal} \mid \text{cue})$ in CiRA; [Fischbach et al., 2021](https://arxiv.org/abs/2101.10766)):

| Precision Band | Cue Phrases & Measured AF |
| :--- | :--- |
| **High precision ($\text{AF} \ge 0.80$)** | `whenever` (1.00), `as long as` (0.92), `because` (0.92), `therefore` (0.91), `if` (0.90), `in the absence of` (0.89), `in the event of` (0.88), `in this case` (0.86), `unless` (0.85), `when` (0.84), `in order to` (0.81), `in case of` (0.81), `thus` (0.80) |
| **High ambiguity ($\text{AF} < 0.70$)** | `as` (0.32), `but` (0.33), `for` (0.31), `with` (0.30), `by` (0.30), `while` (0.44), `so (that)` (0.51), `where` (0.59), `since` (0.67), `before` (0.67) |

**Measurable signals:**

| Signal | Runtime Tier | Linguistic Pattern / Cues | Limitation / Scope |
| :--- | :--- | :--- | :--- |
| True conditional clause | Sidecar (`spaCy`) | `advcl` with child `mark` $\in$ `{if, unless, when, whenever, provided, assuming, whether}` (NOT governed as `ccomp`; see §4.2), or prepositional condition phrase `prep` (`in case of`, `in the event of`, `on failure`, `upon error`, `in the absence of`). | Eliminates indirect-question `if` complements. |
| Conditional Nesting Depth | Sidecar (`spaCy`) | Maximum chain length of nested conditional `advcl` ancestors in a Sentence's dependency tree (e.g., `ROOT` $\leftarrow$ `advcl(if A)` $\leftarrow$ `advcl(if B)` = depth 2; *"If the token is expired, refresh it unless the revocation flag is set, in which case return 401"*). | Gold-standard structural signal; requires dependency parse. |
| Compound Boolean Guard Complexity | Sidecar (`spaCy`) | Count of `cc`/`conj` (`and`, `or`) coordinating predicates or subjects *inside* a conditional `advcl` (*"if the cache misses **and** the circuit is closed **or** force-refresh is set"* $\rightarrow$ 3 boolean conditions in one branch). | Isolates guard logic from ordinary noun coordination. |
| Explicit Branching / Alternative Forks | Sidecar (`spaCy`) | `otherwise`, `else`, `if not`, `if instead`, `on failure`, `fall back to`, `in all other cases`, or $\ge 2$ parallel conditional sentences/clauses in one Prose Block (*"If status is 200, ... If status is 429, ... If status is 5xx, ..."*). | Block-level aggregation captures multi-sentence branches. |
| High-AF conditional cues | Pure-Go | `if`, `unless`, `otherwise`, `else`, `in case of`, `in the event of`, `provided that`, `fallback`. | Cannot measure conditional nesting depth, reject `ccomp` `if` (*"check if the file exists"*), or isolate boolean `and`/`or` inside a guard clause. |

### 3.4 State Machines & Lifecycles (State Diagrams)

**Target cognitive structure:** Finite states or modes of an entity, explicit transitions between states, and event or guard triggers governing each transition.

**Primary literature:**

- **EARS State-Driven & Event-Driven templates ([Mavin et al., 2009](https://alistairmavin.com/EARS/)):** `While <in state S>, when <trigger E>, <system> shall <transition to S'>`.
- **Formalizing state and mode requirements ([Palshikar et al., 2019](https://aclanthology.org/N19-2017.pdf); [Salari et al., 2023](https://sites.mdu.se/download/18.3f19ad5f18d548ea2e0187ba/1707230632933/An%20Experiment%20in%20Requirements%20Engineering%20and%20Testing%20using%20EARS%20Notation%20for%20PLC%20Systems.pdf)):** State predicates take three syntactic forms:
  - `nsubj + copula + ADJP/state-NP` (*"the job is pending"*).
  - `nsubjpass + auxpass + VBN` (*"the order is cancelled"*).
  - Linking or change-of-state verbs (`becomes`, `remains`, `enters`, `transitions`).

**Measurable signals:**

| Signal | Runtime Tier | Linguistic Pattern / Cues | Limitation / Scope |
| :--- | :--- | :--- | :--- |
| Explicit `from X to Y` transition frame | Sidecar (`spaCy`) | Verb (`transition`, `move`, `change`, `switch`, `shift`, `promote`, `demote`, `escalate`, `revert`, `advance`, `progress`, `pass`, `go`, `fall back`) governing both `prep("from") + pobj` and `prep("to"\|"into") + pobj`. | Must exclude numeric or unit quantities (filtering out *"latency dropped from 200ms to 50ms"*). |
| Change-of-state / lifecycle verbs | Sidecar (`spaCy`) | State-complement verbs (`enter`, `exit`, `become`, `remain`, `stay`, `mark as`, `set to`, `expire`, `terminate`, `suspend`, `resume`, `drain`, `quarantine`, `archive`, `activate`, `deactivate`, `retry`, `timeout`). | Stronger when paired with named states or code tokens. |
| Guard + state-change pairing | Sidecar (`spaCy`) | `advcl(when\|if\|after\|once\|while)` attached to a change-of-state root verb (*"When all checks pass, the deployment moves to `READY`"*). | Links transition triggers directly to target states. |
| Status / state code tokens | Pure-Go (unusually strong) | Inline Code Spans or `ALL_CAPS`/`SCREAMING_SNAKE_CASE` tokens (`PENDING`, `RUNNING`, `FAILED`, `CLOSED`, `OPEN`, `HALF_OPEN`, `DRAFT`, `PUBLISHED`) co-occurring with `state`, `status`, `phase`, `stage`, `mode`, `lifecycle`, or transition prepositions (`from <CODE> to <CODE>`, `<CODE> -> <CODE>`). | Works without Python models when authors format state constants consistently. |
| Closed-set lifecycle vocabulary density | Pure-Go | $\ge 3$ distinct status-like tokens or state transitions within one Prose Block. | Misses lowercase prose-only state names without syntax frames. |

**GLiNER note:** `GLINER_LABELS` (`software system`, `architectural layer`, `platform`, `service`, `actor`) targets **actors and components**, not states. State detection therefore relies on **spaCy syntactic frames and Markdown Code Spans/state lexicons**, not GLiNER.

### 3.5 System & Architecture Topology (Component / C4 / Data-Flow Diagrams)

**Target cognitive structure:** Persistent structural or data-flow graphs rather than temporal step-by-step choreography. Nodes represent services, stores, queues, layers, and external platforms; directed edges represent network, data, or dependency relationships.

**Primary literature:**

- **Conceptual and domain model extraction ([Arora et al., 2016](https://orbilu.uni.lu/bitstream/10993/28067/1/paper.pdf); [Lucassen et al., 2017](https://link.springer.com/article/10.1007/s00766-017-0270-1)):** Entity-relationship graphs derive from **transitive verbs and verb+preposition predicates linking two distinct domain entities** (`Entity_1 --[verb (+ prep)]--> Entity_2`). Containment and composition predicates (`consists of`, `contains`, `comprises`, `hosts`, `runs inside`, `deployed on`, `backed by`, `sits behind`, `sits in front of`) capture boundaries and nesting.
- **Distinction from Sequence Diagrams:** Architecture topology uses **present-tense habitual or structural predicates** (*"The API Gateway proxies traffic to Auth and Billing, which read from Postgres and cache in Redis"*). It shows high entity-graph connectivity (fan-out, fan-in, layering, containment) with low temporal connective density. Sequences instead pair entity edges with temporal progression (`first`, `then`, `replies`, `after`).

**Measurable signals:**

| Signal | Runtime Tier | Linguistic Pattern / Cues | Limitation / Scope |
| :--- | :--- | :--- | :--- |
| Topological relation triples `(Entity_A, rel_verb, Entity_B)` | Sidecar (`spaCy` + `GLiNER`/Vocab) | `nsubj`/`nsubjpass` + topology/data-flow/containment verb (`route`, `proxy`, `forward`, `call`, `query`, `read`, `write`, `store`, `persist`, `cache`, `publish`, `subscribe`, `consume`, `ingest`, `stream`, `replicate`, `sync`, `connect`, `depend`, `rely`, `authenticate`, `wrap`, `embed`, `host`, `contain`, `comprise`, `back`, `front`, `expose`, `mediate`, `orchestrate`) + `dobj` or `prep(to\|from\|in\|into\|on\|through\|via\|against\|behind\|over) + pobj`. Includes `conj` fan-out (*"routes to A, B, and C"* yields 3 directed edges). | Requires `Entity_A ≠ Entity_B`. |
| Entity-Graph Edge Density & hub degree | Sidecar (`spaCy` + `GLiNER`/Vocab) | Count of unique directed `(Entity_A, Entity_B)` edges per Prose Block, plus max out-degree or in-degree $\ge 2$, or connected component size $\ge 3$ distinct Entities. | Separates connected topology from unlinked entity mentions. |
| Containment / layering cues | Sidecar (`spaCy` + `GLiNER`/Vocab) | `sits behind`, `sits between`, `deployed in/on`, `runs on`, `backed by`, `downstream of`, `upstream of`, `layer`, `tier`, `boundary`, `zone`, `VPC`, `cluster`. | Captures architectural nesting and boundaries. |
| Vocabulary-only entity pairs | Pure-Go | Vocabulary `[entities]` pairs around topology verbs. | Misses unlisted services and components entirely, violating ADR 0002's open-vocabulary requirement. |

### 3.6 User Stories & Multi-Step Interaction Workflows (User Journey / Use-Case Flows)

**Target cognitive structure:** Role-driven interactions alternating between human personas/actors and system capabilities, with triggers, goals, and outcomes.

**Primary literature:**

- **Visual Narrator & Quality User Story Framework ([Lucassen et al., Requirements Engineering 2017](https://link.springer.com/article/10.1007/s00766-017-0270-1)):** Roughly 70% of agile practitioners use the Connextra template: `As a <functional role>, I want <means: verb + object> [so that <ends>]`. NLP extraction parses `role` (persona), `means` (main verb + direct object), and `ends` (`so that` purpose clause), then links stories via shared entities and roles to reveal dependencies and workflows.
- **BDD / Gherkin & Use-Case scenarios ([Palshikar et al., 2019](https://aclanthology.org/N19-2017.pdf)):** Follow `Given <precondition>, when <user action>, then <system response>` or alternating `<user/role> <action> ... <system> <response>` turns.

**Measurable signals:**

| Signal | Runtime Tier | Linguistic Pattern / Cues | Limitation / Scope |
| :--- | :--- | :--- | :--- |
| Connextra user-story clauses | Pure-Go (high precision) | `As a(n) <role>, I want/need/can ... [so that ...]`, especially when $\ge 2$ stories appear consecutively or form a dependency chain in a Section. | Template-dependent. |
| BDD flow blocks | Pure-Go (high precision) | `Given ... When ... Then ...` sequences. | Template-dependent. |
| Human-Actor $\leftrightarrow$ System alternation | Sidecar (`spaCy` + `GLiNER`) | Alternating `actor(S) → system(O/P)` and `system(S) → actor(O/P)` sentences within a Prose Block, using GLiNER's `"actor"` label versus `"software system"`, `"service"`, or `"platform"`. | `tunits.py` currently drops `entity["label"]` in `_format_gliner_entities`; keeping it is a 1-line change that unlocks turn alternation. |

---

## 4. Discourse Relations (PDTB 3.0 / RST) & Depth vs. Occurrence

### 4.1 Mapping PDTB 3.0 & RST Relations to Diagram Families

From the **PDTB 3.0 Sense Hierarchy** ([Webber, Prasad, Lee & Joshi, 2019](https://catalog.ldc.upenn.edu/docs/LDC2019T05/PDTB3-Annotation-Manual.pdf); [Webber et al., 2019](https://aclanthology.org/W19-0411.pdf)) and **RST** ([Mann & Thompson, 1988](https://www.degruyterbrill.com/document/doi/10.1515/text.1.1988.8.3.243/html)):

| PDTB 3.0 Sense (Level-1 / Level-2) | Closest RST Relation | Diagram Family Signal | Already Covered in `cogload`? |
| :--- | :--- | :--- | :--- |
| `COMPARISON.CONTRAST` / `SIMILARITY` | `Contrast` | Comparison **Table** (not a diagram) | **Yes** — `ProseComparisonDensity` (`prose_comparison.go`) |
| `EXPANSION.CONJUNCTION` (3+ items) | `List` / `Joint` | Bulleted **List** (not a diagram) | **Yes** — `ListAsProse` (`find_inline_enumerations`) |
| `TEMPORAL.ASYNCHRONOUS.{PRECEDENCE,SUCCESSION}` | `Sequence` | **Process Flow / Sequence** | No |
| `TEMPORAL.SYNCHRONOUS` | `Sequence` / `Joint` (concurrent) | **Parallel Flow / State-driven (`While`)** | Partial (`while` is currently over-counted as Comparison in pure-Go!) |
| `CONTINGENCY.CONDITION` & `NEGATIVE-CONDITION` | `Condition` / `Otherwise` / `Unless` | **Decision Tree / Branching / State Guard** | No |
| `CONTINGENCY.CAUSE.{RESULT,REASON}` | `Result` / `Cause` | **Process / Causal Chain** (when chained $\ge 2$ hops) | No |
| `CONTINGENCY.PURPOSE` (`in order to`, `so that`) | `Purpose` | **User Story** (`so that`) or explanatory rationale (often non-diagrammable!) | No |
| `EXPANSION.DISJUNCTION` / `EXCEPTION` | `Otherwise` / `Antithesis` | **Decision Branch / Fallback** | No |
| `EXPANSION.ELABORATION` / `INSTANTIATION` / `LEVEL-OF-DETAIL` | `Elaboration` / `Background` | **Ordinary explanatory prose** (negative control!) | No |

This mapping aligns cleanly with `sesame-street-reader`'s existing metrics:

- `ListAsProse` catches `EXPANSION.CONJUNCTION` (needs a bullet list).
- `ProseComparisonDensity` catches `COMPARISON.CONTRAST` + repeated slots (needs a Markdown table).
- **Diagram-worthy prose** covers the remaining quadrant: **`TEMPORAL` + `CONTINGENCY.{CONDITION,NEGATIVE-CONDITION,CAUSE}` + directed multi-entity relation graphs**.

### 4.2 Why Syntax Beats Lexical Scanning: Connective Ambiguity & False-Positive Traps

[Pitler & Nenkova (2009)](https://aclanthology.org/P09-2004.pdf) established two landmark empirical results on PDTB:

- **Discourse vs. non-discourse usage:** Only **11 of 100** PDTB connectives function as discourse connectives >90% of the time (`although`, `in turn`, `afterward`, `consequently`, `additionally`, `alternatively`, `whereas`, `on the contrary`, `if and when`, `lest`, `on the one hand...on the other hand`). Common words like `or` act as discourse connectives only **2.8%** of the time.
- **Syntactic disambiguation gain:** Connective strings alone reached **75.33% F1** (85.86% accuracy). Adding syntactic tree features (self, parent, left-sibling, and right-sibling categories plus `VP` in the right sibling) jumped to **94.19% F1** (96.26% accuracy)—a **+18.9 F1** gain ([Pitler & Nenkova, 2009](https://aclanthology.org/P09-2004.pdf)).
- **Top-level 4-way sense disambiguation:** Connective plus syntax achieved **94.15% accuracy**, matching the **94%** human inter-annotator agreement ceiling ([Pitler & Nenkova, 2009](https://aclanthology.org/P09-2004.pdf)).

[Webber, Prasad & Lee (2019)](https://aclanthology.org/W19-0411.pdf) cataloged **six connective ambiguity types**: usage, sense, POS (`since`/`before`/`however`), multi-word (`or otherwise`, `but then`, `only to`), scope (`to`-clauses under modals), and semantic role. In engineering Markdown, these produce concrete **false-positive traps** that `en_core_web_trf`'s ClearNLP dependency parse filters cleanly:

| False-Positive Trap | Ordinary Prose Example | True Diagram-Worthy Counterpart | Pure-Go Fails Because… | `en_core_web_trf` Syntactic Filter |
| :--- | :--- | :--- | :--- | :--- |
| **Interrogative / complement `if`** | *"Check **if** the cache contains the key."* / *"Verify **whether** TLS is enabled."* | *"**If** the cache misses, query Postgres."* | Sees token `if` | **Reject** `mark` whose head has `dep_ == "ccomp"` (clausal complement of `check`, `see`, `ask`, `know`, `verify`, `determine`); **accept** `dep_ == "advcl"`. |
| **Hedging / meta-prose `if`** | *"**If** you want, read ADR 0002."* / *"Use flags **if** needed."* | *"**If** the signature fails, reject the request."* | Sees token `if` | Filter 2nd-person/meta hedges (`nsubj` = `you`/`we` + mental/preference verb `want`/`prefer`/`like`/`wish`) and verbless/participial hedges (`if needed`, `if possible`, `if applicable`, `if any`). |
| **Non-discourse `once`** | *"This service **once** ran on Heroku."* | *"**Once** the job finishes, emit an event."* | Sees token `once` | **Reject** `dep_ == "advmod"` (`tag_ == "RB"`); **accept** `dep_ == "mark"` on `advcl` (`tag_ == "IN"`). ([Pitler & Nenkova, 2009](https://aclanthology.org/P09-2004.pdf)) |
| **Prepositional vs. clausal `before` / `after` / `since`** | *"Deprecated **since** v2.0."* / *"Logs expire **after** 30 days."* | *"**After** the worker commits, it acks the broker."* | Sees `after`/`since` | **Reject** `prep` + non-event `pobj` (dates, versions, durations, numbers); **accept** `mark` on `advcl`, `pcomp` (gerund clause: *"after validating"*), or `prep` + nominalized event/stage. ([Webber et al., 2019](https://aclanthology.org/W19-0411.pdf)) |
| **Contrastive vs. state/temporal `while`** | *"Go is compiled, **while** Python is interpreted."* | *"**While** the circuit is open, requests fail fast."* | Sees `while` (note: `prose_comparison.go` already flags all `while` as Comparison) | Fronted `while` (`advcl` preceding `ROOT`, especially with progressive `VBG` or state predicate) strongly favors temporal/state-driven EARS (`While <state>, ...`); postposed `while` with parallel subjects/antonym predicates favors `COMPARISON.CONTRAST` (in PDTB-3, 97% of concessive `while` is preposed/postposed differently — check tense/aspect + entity alignment). |
| **Numeric `from X to Y` range** | *"Latency dropped **from** 200ms **to** 50ms."* / *"Supports **from** 1 **to** 10 nodes."* | *"The job transitions **from** `QUEUED` **to** `RUNNING`."* | Regex `from .* to .*` matches numbers | **Reject** when `pobj` head has `pos_ == "NUM"`, `like_num`, or matches a Spec Token unit/quantity; **accept** when `pobj` is a state/code token or Entity. |
| **Historical narrative / postmortem prose** | *"At 14:02 we **restarted** the pod, then we **noticed** spikes, and finally we **rolled back**."* | *"The controller **restarts** the pod, **waits** for readiness, and **routes** traffic."* | Sequence words `then`, `finally` match | `tag_ == "VBD"` (past tense) vs. `VBP`/`VBZ`/`VB`/`MD` (present/imperative/modal), per [Ferreira et al. (2017)](https://arxiv.org/html/2110.03754v2). **Design nuance:** Past-tense incident timelines in postmortems *may* legitimately want a timeline/sequence diagram, whereas past-tense background/history paragraphs ("We first built X in 2021, then migrated in 2023") usually do not — requiring entity-handoff or step density rather than blanket past-tense exclusion. |
| **Single-entity data transfer** | *"The parser **sends** an error message."* | *"The Gateway **sends** an error response **to** the Client."* | Interaction verb `sends` matches | Require **two distinct Entities** (`Entity_A ≠ Entity_B`) in subject and object/prepositional-object positions ([Palshikar et al., 2019](https://aclanthology.org/N19-2017.pdf)). |
| **Static glossary / entity listing** | *"Our stack uses Go, Postgres, Redis, and Kafka."* | *"API reads from Redis, falls back to Postgres, and emits to Kafka."* | 4 entities in 1 block (`distinct_entities = 4`) | `ListAsProse` already catches the bare `conj` enumeration; topology requires **relational predicates connecting distinct Entities** (edges $\ge 2$), not mere co-mention. |

### 4.3 Structural Depth & Density vs. Raw Occurrence

Isolated single cues are normal in clear prose (*"If you pass `--json`, the command outputs JSON."* has 1 shallow condition and needs no diagram). Research on working-memory locality ([Gibson, 1998/2000](https://web.mit.edu/e_gibson/www/papers/Gibson1998.pdf)), EARS Complex requirements ([Mavin et al., 2009](https://alistairmavin.com/EARS/)), and CiRA complexity distributions ([Fischbach et al., 2021](https://arxiv.org/abs/2101.10766)) shows cognitive overload jumps nonlinearly with **structural compounding**:

| Diagram Family | Routine Prose (Single Occurrence) | Diagram-Worthy Compounding Threshold |
| :--- | :--- | :--- |
| **Decision Trees** (Conditional Nesting & Fan-out) | Depth 1 (single `if A, then B`). | **Depth $\ge 2$** (`if A, then if/unless B, ...`), **boolean guard arity $\ge 2$** (`if A and B or C`), or **$\ge 2$ conditional branches / `if ... else/otherwise` forks** inside one Prose Block. |
| **Sequences & Flows** (Chain Length & Relay Handoffs) | 1 hop (`A → B`), an ordinary transitive sentence. | **$\ge 3$ ordered steps** in a prose paragraph (not an ordered list) OR **$\ge 2$ consecutive entity-to-entity handoffs** (`A→B`, `B→C`, or round-trip `A→B→A`). |
| **Architecture / Topology** (Edge Density & Hub Degree) | Multiple entities mentioned without directed verbs (already measured by Entity Churn or Enumeration). | **$\ge 2$ distinct directed `(Entity_A, rel, Entity_B)` edges** in a Prose Block, or a **connected component of $\ge 3$ distinct Entities**. |
| **Lifecycles** (State-Transition Count) | 1 status mention (`"returns 404"`), a routine spec detail. | **$\ge 2$ state transitions** or **$\ge 3$ distinct states** linked by transition or guard predicates in a Prose Block or Section. |

**Section-Level Diagram-Presence Attenuation (Mirroring `ProseComparisonDensity`):**

- [`internal/cogload/prose_comparison.go`](../../internal/cogload/prose_comparison.go) attenuates Section scores by `0.5` when `Section.Tables > 0`, because prose explaining an adjacent table imposes lower extraneous load than table-free prose.
- A diagram-worthiness metric should detect existing visuals in the same Markdown Section via `goldmark` (`FencedCodeBlock` with diagram info-strings such as `mermaid`, `plantuml`, `dot`, `d2`, `graphviz`, plus `*ast.Image` nodes) and apply an analogous attenuation factor or report `DiagramFreeSections`.

---

## 5. Offline Runtime Feasibility Comparison

We evaluated three architectural tiers against `sesame-street-reader`'s constraints (offline, deterministic, CPU-only viable, Apache-2.0/MIT compatible, bounded install size & latency, explainable `BASIS` diagnostics).

### 5.1 Option Comparison Matrix

| Option | Models / Packages | Disk / RAM Footprint | CPU Latency (approx.) | Determinism & License | Strengths for Diagram-Worthy Prose | Critical Limitations / Verdict |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **(A) Pure-Go Heuristics** | `goldmark` v1.8.5 + `prose/v3` + `golem/v4` + Vocabulary | **0 MB added** (single binary) | **< 5 ms / doc** | 100% deterministic; MIT/BSD | Diagram-presence detection (`goldmark`), explicit templates (`As a ... I want`, `Given/When/Then`), Code Span state tokens, unambiguous multi-word markers (`in case of`, `otherwise`, `in parallel`). | **No dependency parser**, no open-vocabulary entities. Suffers severe false positives on `if` (`ccomp` vs `advcl`), `while`, `once`, `since`, `after`, `from X to Y`, and cannot measure conditional nesting depth or SVO actor handoffs (0.65–0.75 F1 ceiling per CiRA / Pitler & Nenkova). **Verdict: Use for Markdown structure/attenuation and lexical helpers; insufficient alone for core syntax/entity metrics.** |
| **(B) Existing Local `Sidecar`** | `en_core_web_trf` 3.8.0 (RoBERTa-base, 436 MB) + `urchade/gliner_medium-v2.1` (DeBERTa-v3-base, 195M params) + Go Vocabulary | **0 MB added** (already installed & cached in `SESAME_MODEL_CACHE`) | **~1–3 ms / doc added** (pure Python graph/tree walk over already-parsed `Doc` + existing GLiNER spans) | 100% deterministic; MIT + Apache-2.0 | **93.84% LAS / 98.12% POS** unlocks Pitler & Nenkova syntactic disambiguation (~94% F1/acc), exact conditional nesting depth, boolean guard arity, active/passive SVO entity triples, `O→S` handoff chains, entity-graph edge density, `from X to Y` state frames, and `actor` vs `service/system` distinction (via existing GLiNER `label`). | Misses purely *implicit* (unmarked) cross-sentence discourse relations and requires coreference-free lexical/alias matching (though Palshikar et al. 2019 showed off-the-shelf coreference actually *hurt* MSC F1 from 74% → 45%). Also cannot recognize non-entity states via GLiNER without adding labels (which would slow GLiNER). **Verdict: RECOMMENDED primary engine — zero new models, no new ADR needed.** |
| **(C1) Offline RST Discourse Parser** | [`isanlp_rst`](https://github.com/tchewik/isanlp_rst) / `DMRST` (`tchewik/isanlp_rst_v3`, XLM-RoBERTa / DeBERTa) | **+1.0–2.2 GB** + `isanlp` git dep | Slow on CPU (multi-pass tree decoding over full doc) | Deterministic; MIT | Produces full hierarchical RST trees (`Condition`, `Sequence`, `Cause`, `Elaboration`). | **Severe accuracy & OOD failure**: best Full-tree F1 is **53.9%** on news (`RST-DT`), **47.4–48.7%** on `GUM`, and collapses to **18.7–26.3%** on unseen/smaller English genres (`eng.rst.sts`, `eng.rst.umuc`, `eng.rst.oll`; [isanlp_rst benchmarks](https://github.com/tchewik/isanlp_rst); [Braud et al., 2023](https://aclanthology.org/2023.disrpt-1.1.pdf)). **Verdict: REJECT.** |
| **(C2) Offline PDTB Shallow Discourse Parser** | [`DiscoPy`](https://github.com/rknaebel/discopy) (CODI 2021) / DISRPT-2023 fine-tuned transformers (`HITS`, `DiscReT`) | **+450 MB–1.5 GB** (BERT/RoBERTa per stage) | High on CPU (3–4 neural stages: connective, arg1/arg2, explicit, implicit) | Deterministic; MIT (research repo) | Explicitly classifies PDTB senses including implicit relations. | **Implicit accuracy collapses OOD**: DISRPT 2023 winning system (HITS) gets **87.2% explicit / 57.9% implicit** on WSJ news (`eng.pdtb.pdtb`), dropping to **83.2% explicit / 39.2% implicit** OOD (`eng.pdtb.tedm`; [Braud et al., 2023](https://aclanthology.org/2023.disrpt-1.1.pdf)). Explicit relations are already handled near human ceiling by spaCy syntax; implicit relations are too noisy for a deterministic linter. No maintained PyPI pretrained PDTB-3 package. **Verdict: REJECT.** |
| **(C3) Neural SRL (Semantic Role Labeling)** | [`AllenNLP`](https://github.com/allenai/allennlp) (`structured-prediction-srl-bert`) | **+440 MB–1.3 GB** | High on CPU | Apache-2.0 | Explicit `ARG0`/`ARG1`/`ARG2`/`ARGM-TMP`/`ARGM-CAU` frames. | **Archived / unmaintained since Dec 2022**; incompatible with Python 3.11–3.13 / PyTorch 2.6. In engineering prose, ClearNLP `nsubj`/`nsubjpass`/`dobj`/`dative`/`prep+pobj`/`agent` from `en_core_web_trf` already covers >90% of needed predicate-argument edges. **Verdict: REJECT.** |
| **(C4) Zero-Shot Relation Extraction** | [`GLiREL`](https://github.com/jackboyla/GLiREL) (NAACL 2025, `jackboyla/glirel-large-v0`) | **+1.5 GB** (DeBERTa-v3-large) | High on CPU (quadratic in entity pairs) | **CC BY-NC-SA 4.0 (Non-Commercial!)** | Zero-shot relation classification between GLiNER entity spans. | **License blocker (non-commercial)**, large footprint, trained on Wikidata/DocRED biographical/encyclopedic triples rather than software architecture/sequence flows. **Verdict: REJECT.** |
| **(C5) Small Zero-Shot / Fine-Tuned Block Classifier** | [`GLiClass`](https://github.com/knowledgator/gliclass) (`gliclass-small-v1.0`, Apache-2.0) or [`MoritzLaurer/DeBERTa-v3-xsmall-mnli-fever-anli-ling-binary`](https://huggingface.co/api/models/MoritzLaurer/DeBERTa-v3-xsmall-mnli-fever-anli-ling-binary) (MIT, ~140 MB, ONNX) or fine-tuned `CiRA` BERT | **+140–500 MB** | `DeBERTa-v3-xsmall`: ~6 texts/sec CPU (per-label cross-encoder); `GLiClass`: ~10× faster single-pass | Deterministic; MIT / Apache-2.0 | Could classify whole Prose Blocks into diagram families (`sequence`, `flowchart`, `decision_tree`, `state_machine`, `architecture`) even with implicit cues. | **Opaque & uncalibrated**: produces a black-box probability without pinpointing the exact clauses/edges/branches for `cogload`'s `BASIS` diagnostics; prompt-sensitive; zero engineering-Markdown benchmark proving superiority over structured spaCy+GLiNER features; adds a 3rd model capability & cache weight. **Verdict: DEFER (do not add in v1; revisit only if an annotated engineering-doc eval shows structural features hit a hard recall ceiling).** |

### 5.2 Signal-by-Runtime Capability Matrix

| Signal / Feature | Diagram Family | Pure-Go Only | Sidecar: spaCy Only (`en_core_web_trf`) | Sidecar: spaCy + GLiNER + Vocab |
| :--- | :--- | :---: | :---: | :---: |
| Existing diagram detection (`mermaid`/`plantuml`/`dot`/`d2`/images per Section) | All (attenuation) | **Exact** | Exact (Go) | Exact (Go) |
| Explicit User Story (`As a… I want…`) & BDD (`Given/When/Then`) templates | User Stories | **High** | High | High |
| Code Span / `ALL_CAPS` state token runs (`PENDING` → `RUNNING`) | State Machine | **Moderate–High** | **High** (with `from/to` syntax) | **High** |
| Conditional clause detection (`advcl`+`mark`, rejecting `ccomp` `if` & hedges) | Decision Tree | Low (high FP) | **High (~94% F1)** | **High** |
| **Conditional nesting depth** & compound boolean guard arity | Decision Tree | Not possible | **Exact on parse** | **Exact on parse** |
| Multi-branch sibling conditionals (`if … else/otherwise/unless`) | Decision Tree | Moderate | **High** | **High** |
| Clausal temporal/sequential connectives (`after`/`once`/`before`/`until` disambiguated) | Process Flow | Low (high FP) | **High** | **High** |
| Sequential action chains + verb-tense filtering (present/modal vs. past) | Process Flow | Low | **High** | **High** |
| `from X to Y` state transitions (filtering numeric/unit ranges) | State Machine | Low–Moderate | **High** | **High** |
| **Directed Entity→Verb→Entity edges** (`A --[calls/routes/sends]--> B`) | Sequence / Topology | Vocab-only (low recall) | Subject/object NPs only (noisy) | **High** (open-vocab + Vocab override) |
| **Relay handoff chains (`O/P → S`) & round-trips (`A→B→A`)** | Sequence | Not possible | Noisy without entity typing | **High** |
| **Entity-graph edge density, fan-out/fan-in degree, connected components** | Architecture / Topology | Vocab-only | Noisy without entity typing | **High** |
| **Actor $\leftrightarrow$ System turn alternation** (using GLiNER `actor` vs. `service`/`system` label) | User Stories / Sequence | Vocab-only | Not possible | **High** (1-line exposure of GLiNER `label`) |

---

## 6. Architectural Implications for `cogload` Design

### Natural Two-Tier Sidecar Split (ADR 0002 Alignment)

The required signals split cleanly across ADR 0002's existing capability flags without adding model weights:

- **Tier 1 — `spacy`-only signals (`capabilities.spacy`):** Covers conditional branching depth, compound guards, sibling branches, disambiguated sequential/temporal connectives, loop/parallel markers, and syntactic `from X to Y` state transitions. These rely only on `en_core_web_trf` (already parsed for T-units, Action Units, and Inline Enumerations). They never degrade when GLiNER is unavailable or hits its 90s budget.
- **Tier 2 — `spacy` + `gliner` signals (`capabilities.spacy && capabilities.gliner`):** Covers directed multi-entity edges `(Entity_A, verb+prep, Entity_B)`, relay handoff chains (`O/P → S`), round-trip ping-pongs (`A→B→A`), architecture topology edge density and fan-out, and actor-vs-system turn alternation. These reuse the GLiNER and Vocabulary `[entities]` spans already computed for `Entity / Layer Churn`.

Tier 2 requires only two small Sidecar protocol extensions:

1. Preserve GLiNER's existing `label` field (`"actor"`, `"service"`, `"software system"`, `"platform"`, `"architectural layer"`) on each returned `EntitySpan`, requiring zero extra inference.
2. Return lightweight per-Sentence **predicate-argument / syntactic-role spans** (verb lemma, tense, and character spans of `nsubj`/`nsubjpass`/`agent`, `dobj`/`dative`, and `prep+pobj` dependents). Go can then bind Vocabulary `[entities]` and GLiNER spans deterministically into directed edges and handoff chains, preserving Go's single ownership of Vocabulary Set resolution.

### Clean Separation from Existing Metrics

- Do **not** double-count static `COMPARISON` cues (`ProseComparisonDensity`) or flat 3+ item lists (`ListAsProse`) as diagram-worthy prose.
- Because `prose_comparison.go` currently counts all `while` tokens as Comparison Markers (a documented pure-Go limit), any Sidecar-backed state or branching metric should disambiguate fronted state/temporal `while` syntactically (`advcl` + progressive or state predicate).

### Avoid Coreference Resolution

- Rely on `sesame-street-reader`'s deterministic Vocabulary `[entities]` aliases and normalized GLiNER spans rather than adding neural coreference.
- In [Palshikar et al. (2019)](https://aclanthology.org/N19-2017.pdf), Stanford CoreNLP coreference cut complete-message MSC F1 from **74% to 45%**.
- [Barzilay & Lapata (2008)](https://direct.mit.edu/coli/article/34/1/1/1969/Modeling-Local-Coherence-An-Entity-Based-Approach) showed that lexical and canonical entity matching provides consistent cross-domain coherence signals.

### Benchmark Calibration Before Finalizing Formulas

Build a small hand-labeled engineering Markdown benchmark first, mirroring `testdata/action_units_benchmark.json` and `sidecar/tests/test_action_units_benchmark.py`. Use it to calibrate weights and verify false-positive rates across all 6 diagram families plus hard negative controls:

- Ordinary explanatory prose.
- `check if` clausal complements.
- Numeric `from X to Y` ranges.
- Static entity lists.
- Contrastive `while` clauses.
- Narrative history paragraphs.
- Sections that already contain a `mermaid` diagram.

---

## 7. Primary Sources

1. **Pitler, E. & Nenkova, A. (2009).** *Using Syntax to Disambiguate Explicit Discourse Connectives in Text.* ACL-IJCNLP 2009, pp. 13–16. https://aclanthology.org/P09-2004.pdf
2. **Webber, B., Prasad, R., Lee, A., & Joshi, A. (2019).** *The Penn Discourse Treebank 3.0 Annotation Manual.* LDC2019T05, University of Pennsylvania. https://catalog.ldc.upenn.edu/docs/LDC2019T05/PDTB3-Annotation-Manual.pdf
3. **Webber, B., Prasad, R., & Lee, A. (2019).** *Ambiguity in Explicit Discourse Connectives.* IWCS 2019. https://aclanthology.org/W19-0411.pdf
4. **Mann, W. C. & Thompson, S. A. (1988).** *Rhetorical Structure Theory: Toward a functional theory of text organization.* Text, 8(3), 243–281. https://www.degruyterbrill.com/document/doi/10.1515/text.1.1988.8.3.243/html
5. **Braud, C., Liu, Y. J., Metheniti, E., Muller, P., Rivière, L., Rutherford, A. T., & Zeldes, A. (2023).** *The DISRPT 2023 Shared Task on Elementary Discourse Unit Segmentation, Connective Detection, and Relation Classification.* DISRPT @ ACL 2023, pp. 1–21. https://aclanthology.org/2023.disrpt-1.1.pdf
6. **Grosz, B. J., Joshi, A. K., & Weinstein, S. (1995).** *Centering: A Framework for Modeling the Local Coherence of Discourse.* Computational Linguistics, 21(2), 203–225. https://aclanthology.org/J95-2003.pdf
7. **Barzilay, R. & Lapata, M. (2008).** *Modeling Local Coherence: An Entity-Based Approach.* Computational Linguistics, 34(1), 1–34. https://direct.mit.edu/coli/article/34/1/1/1969/Modeling-Local-Coherence-An-Entity-Based-Approach
8. **Fischbach, J., Frattini, J., Spaans, A., Kummeth, M., Vogelsang, A., Mendez, D., & Unterkalmsteiner, M. (2021).** *Automatic Detection of Causality in Requirement Artifacts: The CiRA Approach.* REFSQ 2021 / arXiv:2101.10766. https://arxiv.org/abs/2101.10766
9. **Mavin, A., Wilkinson, P., Harwood, A., & Novak, M. (2009).** *Easy Approach to Requirements Syntax (EARS).* IEEE RE 2009, pp. 317–322. https://ieeexplore.ieee.org/document/5328509 and official syntax reference https://alistairmavin.com/EARS/
10. **Palshikar, G. K., Ramrakhiyani, N., Patil, S., Pawar, S., Hingmire, S., Varma, V., & Bhattacharyya, P. (2019).** *Extraction of Message Sequence Charts from Software Use-Case Descriptions.* NAACL-HLT 2019 (Industry), pp. 130–137. https://aclanthology.org/N19-2017.pdf
11. **Friedrich, F., Mendling, J., & Puhlmann, F. (2011).** *Process Model Generation from Natural Language Text.* CAiSE 2011, LNCS 6741, pp. 482–496. https://link.springer.com/chapter/10.1007/978-3-642-21640-4_36
12. **Bellan, P., van der Aa, H., Dragoni, M., Ghidini, C., & Ponzetto, S. P. (2022/2023).** *PET: An Annotated Dataset for Process Extraction from Natural Language Text* (arXiv:2203.04860) and *Process Extraction from Text: Benchmarking the State of the Art and Paving the Way for Future Challenges* (arXiv:2110.03754v2). https://arxiv.org/abs/2203.04860 · https://arxiv.org/html/2110.03754v2
13. **Lucassen, G., Robeer, M., Dalpiaz, F., van der Werf, J. M. E. M., & Brinkkemper, S. (2017).** *Extracting conceptual models from user stories with Visual Narrator.* Requirements Engineering, 22, 339–358. https://link.springer.com/article/10.1007/s00766-017-0270-1
14. **Explosion / spaCy `en_core_web_trf` 3.8.0 Release & Benchmarks.** https://github.com/explosion/spacy-models/releases/tag/en_core_web_trf-3.8.0
15. **GLiNER (`urchade/gliner_medium-v2.1`, Zaratiana et al. NAACL 2024).** https://huggingface.co/api/models/urchade/gliner_medium-v2.1
16. **`jdkato/prose` v3 Documentation.** https://github.com/jdkato/prose
17. **Evaluated Alternative Offline Models:** `isanlp_rst` (https://github.com/tchewik/isanlp_rst), `DiscoPy` (https://github.com/rknaebel/discopy), `AllenNLP` (https://github.com/allenai/allennlp), `GLiREL` (https://github.com/jackboyla/GLiREL), `GLiClass` (https://github.com/knowledgator/gliclass), `MoritzLaurer/DeBERTa-v3-xsmall-mnli-fever-anli-ling-binary` (https://huggingface.co/api/models/MoritzLaurer/DeBERTa-v3-xsmall-mnli-fever-anli-ling-binary).
18. **Repository Architectural Baselines:** `internal/cogload/prose_comparison.go`, `internal/sidecar/tunits.py`, `internal/sidecar/sidecar.go`, `docs/adr/0002-expand-sidecar-and-gliner-for-new-metrics.md`, `docs/plans/cognitive-load-new-metrics.md`, `docs/plans/prose-comparison-density.md`.
