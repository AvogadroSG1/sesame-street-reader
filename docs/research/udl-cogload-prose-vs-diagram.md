# Empirical Foundations: When Technical Prose Is Better Represented as a Diagram

**Research Issue:** `ssr-dxe.1` (Map: Diagram-Worthy Prose Detection in `cogload`)  
**Scope:** Primary-source synthesis across Universal Design for Learning (CAST UDL 3.0), Cognitive Load Theory (Sweller et al.), Cognitive Theory of Multimedia Learning (Mayer), Dual Coding Theory (Paivio), and Diagrammatic Reasoning (Larkin & Simon, Hegarty, Stenning & Oberlander, Shimojima, Cheng, Vessey, Ainsworth), mapped to `sesame-street-reader`'s **Reading Load Posture** and **Audience Persona** framework.

## Reader Takeaway

Empirical evidence gives a structural—not stylistic—answer to when technical prose should become a diagram. Diagrams reduce cognitive load when prose encodes high relational element interactivity across entities, states, or branches. They *harm* comprehension when interactivity is low, rules are abstract or indeterminate, text duplicates the diagram, or labels are spatially split. Because reader capacity fluctuates with domain schemas and situational fatigue rather than fixed "learning styles," any `cogload` metric must stay posture-neutral.

---

## Executive Summary

Across cognitive psychology, instructional design, and diagrammatic reasoning, empirical findings converge on four structural conclusions:

1. **Diagrams win when linear text hides high relational *element interactivity*.** Multi-hop topologies, branching control flows, state transitions, causal pipelines, and layered hierarchies force readers to reconstruct 2D relationships in working memory. Two-dimensional spatial indexing eliminates cross-sentence label search and offloads effortful working-memory tracking (Type 2) onto rapid perceptual recognition and inference (Type 1) (Larkin & Simon, 1987; Cheng, 2004; Sweller, 2010; Hegarty, 2011; Padilla et al., 2018; Chen, Paas, & Sweller, 2023).
2. **Diagrams *hurt* under five replicated conditions:**
   - *Low element interactivity:* Simple facts, isolated definitions, and 2-step sequences gain nothing from visual parsing.
   - *High abstraction or indeterminacy:* Disjunctive, negated, or normative policy rules suffer misleading commitments under graphical specificity (Stenning & Oberlander, 1995).
   - *Verbatim redundancy:* Duplicating self-contained prose forces wasteful cross-checking (Chandler & Sweller, 1991).
   - *Spatial split-attention or visual clutter:* Disconnected labels and extraneous detail inflate extraneous load (Chandler & Sweller, 1992; Butcher, 2006; Schroeder & Cenkci, 2018).
   - *Expertise reversal or unfamiliar conventions:* Scaffolds that help novices impede experts, and unfamiliar notation blocks comprehension (Kalyuga et al., 2003; Petre & Green, 1993).
3. **Working-memory budget, domain schemas, and situational depletion—not VARK "learning styles"—govern reader variability.** VARK matching has weak, inconsistent support, showing only a small overall effect, low study quality, and rare crossover interactions (Pashler et al., 2008; Clinton-Lisell & Litzinger, 2024). Instead, UDL, CLT, and Cognitive Fit explain why the *same* prose can fit a rested domain expert while overwhelming a fatigued engineer, cross-functional executive, L2 reader, or neurodivergent reader (Sweller et al., 2019; Le Cunff et al., 2024; CAST, 2024).
4. **Implication for `sesame-street-reader cogload`:** Any new metric must stay **posture-neutral**. Measure *objective structural relational density*—how heavily a Prose Block or Section serializes multi-entity topology, state transitions, branching flows, or layered dependencies—discounted when a diagram already exists in the Section. Do not prescribe universal diagram rules or model "learning styles."

---

## 1. CAST UDL Guidelines (3.0) & Empirical Evidence for Diverse Readers

### 1.1 Relevant CAST UDL Guidelines 3.0 Considerations

CAST released **UDL Guidelines 3.0** in July 2024. The framework centers *learner agency* and targets barriers built into single-mode environments rather than locating deficits in learners (CAST, 2024, [About Guidelines 3.0](https://udlguidelines.cast.org/more/about-guidelines-3-0/)). Under **Design Multiple Means of Representation**, three Considerations govern prose-versus-diagram choices in technical documentation:

| UDL 3.0 Guideline & Consideration | Core Principle | Direct Implication for Technical Markdown & `cogload` |
| --- | --- | --- |
| **Guideline 1 (Perception) — Consideration 1.2:** *Support multiple ways to perceive information* | Notes that visuals excel at showing relationships between objects, actions, numbers, or events, **yet visual representations are not equally accessible to all readers** (e.g., blind/low-vision readers or readers unfamiliar with a diagram convention). Requires non-visual text equivalents for all graphics. ([CAST 1.2](https://udlguidelines.cast.org/representation/perception/ways-perceive-information/)) | Diagrams must **never** be the sole carrier of critical invariants without accessible text equivalents (concise prose takeaway, structured source such as readable Mermaid, or alt-description). |
| **Guideline 2 (Language & Symbols) — Consideration 2.5:** *Illustrate through multiple media* | Text-only presentation of concepts and processes creates barriers, especially for readers with text-/language-related disabilities or readers working outside their dominant language. Recommends pairing key concepts with diagrams, tables, or models **and explicitly clarifying links between text and diagram**. ([CAST 2.5](https://udlguidelines.cast.org/representation/language-symbols/multiple-media/)) | Flags text-only serialization of complex concepts/processes; also requires explicit text–diagram cross-referencing so readers can map labels cleanly without split-attention. |
| **Guideline 3 (Building Knowledge) — Consideration 3.2:** *Highlight and explore patterns, critical features, big ideas, and relationships* | Identifies a primary expert–novice gap as distinguishing critical structural features from irrelevant detail; recommends graphic organizers, outlines, and concept/relationship routines to make relational structure salient. ([CAST 3.2](https://udlguidelines.cast.org/representation/building-knowledge/patterns-features/)) | Supports simplified, structure-highlighting diagrams (conceptual fidelity over visual clutter) that expose architecture boundaries, causal pathways, and decision forks. |

### 1.2 Empirical Evidence Across Reader Populations

Meta-analytic and experimental studies confirm that structured graphics measurably improve comprehension. They also establish clear boundary conditions across neurodivergent, non-native (L2), and high-load readers:

| Reader Population | Primary Studies & Sample | Key Empirical Finding | Boundary Condition / Mechanism |
| :--- | :--- | :--- | :--- |
| **General readers** (static graphics + text vs. text-only) | **Guo, Zhang, Wright, & McTigue (2020)**: 39 experimental studies ($N = 2,103$, 1985–2018). | Moderate positive effect (**Hedges' $g = 0.39$**, $p < .001$, 95% CI $[0.26, 0.51]$; Trim-and-Fill adjusted $g = 0.28$, $p < .001$). Held across all age/grade levels, including adult and college readers. | Larger gains on **open-ended / short-answer** ($\beta = 0.58, p < .001$) and **mixed-format** assessments ($\beta = 0.55, p < .001$) than true/false checks, showing support for *deep relational and inferential comprehension*. **Mixed/cluttered graphics performed significantly worse** than cohesive single-type visuals ($\beta = -0.31, p = .039$). |
| **Learning disabilities (LD)** | **Dexter & Hughes (2011)**: 16 experimental/quasi-experimental studies ($N = 808$, 55 effect sizes). **Urton et al. (2025)**: three-level meta-analysis of single-case studies. | Moderate-to-large positive effects of graphic organizers (semantic maps, flowcharts, matrices, Venn diagrams) on comprehension, vocabulary, and inferential knowledge across core subjects including science and math. | Benefits span both near and far transfer when organizers make conceptual structure explicit. |
| **Autism Spectrum Disorder (ASD)** | **Lee, Quinn, & Jiang (2025)**: meta-analysis of pictorial and graphic representations (PGR: flowcharts, semantic maps) in reading-comprehension interventions. | Moderate-to-strong positive effects (**Tau-U = 0.85**). | Grounded in **Weak Central Coherence** theory (Frith, 1989; Frith & Happé, 1994; Happé & Frith, 2006): detail-oriented processing retains local text details well but struggles to integrate implicit global structures across paragraphs unless rendered explicitly. |
| **Neurodivergent university learners** (ADHD, ASD, dyslexia) | **Le Cunff, Giampietro, & Dommett (2024)**: focus-group comparison of neurodivergent ($n = 12$: ADHD, ASD, dyslexia) and neurotypical ($n = 14$) university students. | Both groups cited the *same sources* of extraneous cognitive load: dense walls of text without visual aids, unclear structural navigation, and sustained-reading fatigue. | Neurodivergent students experienced these barriers at **markedly higher intensity** and highlighted visual formats, chunking, and upfront structural overviews as high-value load reducers. |
| **Non-native / Second-Language (L2) readers** | CAST 2.5 cites **Chun & Plass (1996)** and **Jones & Plass (2002)**. **Plass, Chun, Mayer, & Leutner (2003)** ($N = 152$ L2 German readers). **Mayer (2021, 2023)**. | Permanent printed verbal labels paired with graphics outperform transient spoken narration for L2 readers (Mayer, 2021, 2023). | *Critical nuance:* Adding *visual-only annotations for isolated vocabulary words* **impaired text comprehension for all learners** and degraded word recall for low-verbal and low-spatial learners because visual lookup competed with lexical decoding (Plass et al., 2003). Diagrams help L2 readers by offloading *relational/structural* tracking across clauses, not by adding visual decoding to simple lexical terms. |

**Methodological rigor caveat on UDL:** A meta-analysis of UDL interventions (**King-Sears et al., 2023**) found positive overall achievement effects. However, critical reviews (**Boysen, 2024**) note that individual UDL checkpoints vary widely in direct empirical backing. `sesame-street-reader` should therefore use UDL 3.0 as its *accessibility and posture-neutrality frame*, while grounding quantitative detection in the replicated experimental mechanisms of **CLT**, **CTML**, and **diagrammatic reasoning**.

---

## 2. Cognitive Load Theory (Sweller) & Element Interactivity

### 2.1 Human Cognitive Architecture & Element Interactivity

Cognitive Load Theory (CLT) models the interaction between two memory systems. **Working memory** is severely limited in capacity and duration (~4 interacting chunks for novel information; Miller, 1956; Cowan, 2001). **Long-term memory** is virtually unlimited and stores hierarchically chunked schemas (Sweller, van Merriënboer, & Paas, 1998, 2019; Ericsson & Kintsch, 1995). Once a group of interacting concepts becomes a schema in long-term memory, it enters working memory as a *single element*, bypassing working-memory bottlenecks.

**Element interactivity** unifies intrinsic and extraneous cognitive load (Sweller, 2010; Chen, Paas, & Sweller, 2023):

- **Task difficulty vs. task complexity:** Memorizing 20 independent definitions or CLI flags is *difficult* (high volume) but **low in element interactivity** ($EI \approx 1$ per item), because each item is intelligible in isolation. Tracing a 5-component distributed request cycle with retry and fallback branches has **high element interactivity**: no single component or transition can be evaluated without holding the others simultaneously in working memory (Chen et al., 2023).
- **Intrinsic vs. extraneous element interactivity:**
  - *Intrinsic cognitive load* reflects the domain material's inherent relational coupling relative to the reader's existing schemas.
  - *Extraneous cognitive load* reflects **unnecessary element interactivity imposed by presentation format** (Sweller, 2010; Chen et al., 2023).
  - *Germane processing* is no longer modeled as an independent additive load. It reflects reallocating finite working-memory capacity from extraneous search toward intrinsic schema construction (Sweller et al., 2019).
- **Working Memory Resource Depletion:** **Chen, Castro-Alonso, Paas, & Sweller (2018)** and **Sweller et al. (2019)** show that effective working-memory capacity is **not fixed for an individual**. Capacity temporarily depletes under sustained cognitive exertion, fatigue, stress, or uncertainty (Choi, van Merriënboer, & Paas, 2014). This mechanism grounds `sesame-street-reader`'s **Reading Load Posture**: even a senior domain expert operates with lower effective capacity during fatigue or an on-call incident.

### 2.2 When Sequential Prose Imposes High Extraneous Load

Natural-language prose is strictly **one-dimensional and linear**. Technical prose often encodes multi-dimensional structures—service topologies, cross-layer request/response handoffs, finite state machines, branching decision trees, or feedback loops. When reading those structures in linear prose, the reader must:

1. Parse each sentence serially while holding earlier entities, roles, and conditions in working memory.
2. Search backward and forward across clauses to bind co-referring symbolic names (such as matching `"the gateway"` in sentence 1 with `"it"` or `"the proxy"` in sentence 5).
3. Build and maintain a mental 2D relational model of connections, cycles, and alternatives while ingesting new constraints.

Every cross-sentence search-and-bind step adds **extraneous interacting elements** (Sweller, 2010; Chen et al., 2023). In `sesame-street-reader`, high **Entity / Layer Churn** and **Clauses per T-Unit** capture parts of this penalty. Neither metric alone distinguishes *independent entity mentions* from *structured relational graphs, state transitions, or branching control flows* where spatialization removes extraneous search.

### 2.3 When a Diagram Actually *Hurts*: Five Empirically Established Failure Modes

Empirical CLT and multimedia studies show that diagrams are **not** universally beneficial. Diagrams measurably lower comprehension or raise mental effort in five documented regimes:

1. **The Expertise Reversal Effect (Kalyuga, Ayres, Chandler, & Sweller, 2003; Chen, Kalyuga, & Sweller, 2017):**
   - *Mechanism:* Instructional scaffolds that help novices lose effectiveness and **reverse** for high-expertise readers, harming performance and raising mental load.
   - *Evidence:* **Kalyuga, Chandler, & Sweller (1998, 2000)** found that novice electrical and manufacturing trainees required physically integrated text+diagram explanations. Experienced trainees performed **significantly better with lower mental effort** using a *diagram-only* format without explanatory prose. Overlapping text that duplicates an expert's schema forces wasteful working-memory cross-referencing.
   - *Design implication:* Never layer a diagram *on top of* full explanatory prose for an expert audience. Either let a clean schematic **replace** verbose topological prose, or omit diagrams of routine domain patterns.
2. **The Redundancy Effect (Chandler & Sweller, 1991; Sweller et al., 2019; Mayer, 2021):**
   - *Mechanism:* When a diagram and accompanying text are **each self-contained** and carry identical relational information, presenting both is **inferior** to presenting the diagram alone. Readers waste working memory reconciling two identical streams.
   - *Evidence:* Chandler & Sweller (1991) demonstrated this effect with a heart blood-flow diagram paired with prose narrating the exact same flow.
   - *Design implication:* Use a diagram to *replace* serialized topological prose or play a **complementary** role—diagram shows topology and flow, while brief prose states invariants, rationale, and edge cases (Ainsworth, 2006). Never paraphrase a diagram sentence-for-sentence.
3. **The Split-Attention Effect (Tarmizi & Sweller, 1988; Chandler & Sweller, 1992; Ayres & Sweller, 2021):**
   - *Mechanism:* When a diagram and prose are **mutually dependent** (neither intelligible alone) yet spatially separated—such as a cryptically coded diagram followed by four paragraphs decoding each box—visual search inflates extraneous element interactivity.
   - *Evidence:* Chen et al. (2023) measured 8 interacting elements in a split-attention geometry layout versus 2 in an integrated layout. **Schroeder & Cenkci (2018)** meta-analyzed 58 independent comparisons ($n = 2,426$) and found a strong benefit for spatially integrated text+diagram layouts (**Hedges' $g = 0.63, p < .001$**). Mayer (2021, 2023) reports a median **$d = 0.82$** across 9/9 tests for Spatial Contiguity.
   - *Design implication:* A poorly labeled diagram disconnected from prose can perform *worse* than prose alone. Embed concise labels directly on nodes and edges.
4. **Coherence Violations, Visual Clutter, and Task-Structure Mismatch:**
   - *Seductive details (Coherence Principle):* Decorative visuals and irrelevant details reliably hinder comprehension (**Mayer, 2021, 2023**: median **$d = 0.86$** across 18/19 tests; **Sundararajan & Adesope, 2020**).
   - *Over-detailed vs. simplified diagrams:* **Butcher (2006)** compared text-only, text + *simplified schematic diagrams* (high conceptual fidelity), and text + *detailed diagrams* (high physical fidelity) on circulatory-system learning ($N = 74$ in Exp. 1; protocol analysis in Exp. 2). Simplified diagrams highlighting core structural relations beat *both* text-only and detailed diagrams on factual learning and integration.
   - *Task-structure mismatch:* **Schnotz & Bannert (2003)** showed that when a diagram's spatial layout conflicts with the reader's inference task, adding the diagram causes **interference** and lowers performance below *text-only*. This confirms **Vessey's (1991) Cognitive Fit Theory**: mismatched representations force costly mental transformations (Padilla et al., 2018).
   - *Graphical convention & multiple-representation overhead:* **Petre & Green (1993)** showed novices cannot parse abstract schematic conventions (such as circuit or UML secondary notation) that experts read effortlessly. **Rexigel et al. (2024)** meta-analyzed 46 STEM studies (132 effect sizes) comparing $>2$ external representations against 2. Benefits for cognitive load ($g = 0.324$) and performance ($g = 0.118$) emerged **only when explicit translation support between representations was provided**.
5. **The Element Interactivity Boundary Condition (Low-EI Ceiling):**
   - *Evidence:* **Sweller & Chandler (1994)** and **Chen et al. (2023)** showed that cognitive-load format effects (including split-attention and redundancy) **disappear when intrinsic element interactivity is low**.
   - *Design implication:* Simple linear facts, isolated definitions, and 2-step sequences do not strain working memory. Adding a diagram adds visual-parsing overhead with zero cognitive payoff.

---

## 3. Diagrammatic Reasoning, Multimedia Learning, & Dual Coding: Structural Properties

### 3.1 Larkin & Simon (1987) and Cheng (2004): Computational Efficiency

In *"Why a Diagram is (Sometimes) Worth Ten Thousand Words"*, **Larkin & Simon (1987)** separated two types of equivalence between representations:

- **Informational equivalence:** Every fact in representation $A$ can be inferred from representation $B$, and vice versa.
- **Computational equivalence:** Inferences that are fast and easy in $A$ are also fast and easy in $B$.

A diagram and a sentential (prose) description of the same system (such as a pulley network or geometric proof) are often *informationally equivalent* yet radically unequal *computationally*. Larkin & Simon identified **three computational mechanisms** behind diagrammatic advantage:

1. **Locality / 2D Locational Indexing (Search Efficiency):** Prose stores propositions in a 1D sequence ordered by sentence. Gathering scattered facts about one entity requires linear search and symbolic label matching. Diagrams index facts by **2D spatial location**, co-locating interacting elements to shrink search space.
2. **Perceptual Recognition (Rule / Pattern Matching):** Spatially grouped visual configurations let the visual system spot structural patterns—loops, bottlenecks, fan-in/fan-out, symmetry, adjacency, containment—in parallel instead of serially parsing nested clauses.
3. **Perceptual Inference:** Spatial relations trigger automatic perceptual inferences (tracing connectivity, order, or reachability along an edge) rather than multi-step symbolic deduction.

**Empirical confirmation beyond locational indexing — Cheng (2004):** **Cheng (2004)** tested Larkin & Simon's pulley problems with human participants ($N = 36$) across three informationally equivalent formats at three complexity levels:

| Format | Observed Performance (Cheng, 2004) | Cognitive Property | `sesame-street-reader` Metric Role |
| :--- | :--- | :--- | :--- |
| **Diagram** | Up to **6× faster** solutions than prose. | Preserves 2D locality and topological path adjacency for solution-path planning. | Target of diagram-worthiness detection (connectivity, path tracing, state/flow reasoning). |
| **Table** | Did **not** match diagram speed on path-planning tasks. | Groups attributes by row and column, optimizing attribute-by-item lookup rather than path adjacency. | Covered by `Prose Comparison & Pseudo-Table Density`. |
| **Prose** | Slowest baseline across complexity levels. | 1D sequential storage requiring cross-sentence label search. | Default baseline; optimal when element interactivity is low. |

> **Note the "(Sometimes)" caveat:** Larkin & Simon (1987) stressed that a diagram wins computationally *only* under two conditions. First, the domain structure must map meaningfully onto 2D spatial locality. Second, the reader must know the perceptual operators and conventions needed to read it.

### 3.2 Stenning & Oberlander (1995) & Shimojima (1996, 2004, 2015): Specificity, Free Rides, and Over-Specificity

**Stenning & Oberlander (1995)** formalized why graphical and linguistic representations differ logically through **Specificity Theory**:

- **Diagrams restrict abstraction to gain computational tractability ("processibility").** Drawing objects in 2D space forces determinate spatial commitments (inside vs. outside, connected vs. disconnected, before vs. after). Limiting abstraction prunes possible interpretations and keeps inference tractable in working memory.
- **Natural language excels at abstraction, indeterminacy, negation, and disjunction.** Prose cleanly states *"Service A calls B or C, unless feature flag X is unset and the tenant is not migrated"* without enumerating every concrete world-state.

**Shimojima (1996, 2004, 2015)** framed this trade-off as two complementary properties:

- **Free Rides & Auto-Consistency (Diagram Advantage):** When spatial constraints mirror domain constraints (arrows for causal/control order; boxes for ownership boundaries), encoding premises automatically exposes consequential facts (*free rides*), such as cycles or dead-end states. Contradictory topologies become visually impossible (*auto-consistency*).
- **Over-Specificity (Prose Advantage):** When a specification is **abstract, indeterminate, heavily negated, or open-endedly disjunctive**, forcing it into a diagram compels arbitrary visual commitments (*over-specificity*) or combinatorial branching explosion. That actively misleads readers.

### 3.3 Hegarty (2004, 2011) & Padilla et al. (2018): Externalizing Working Memory & Perceptual Offloading

**Hegarty (2004, 2011)** and **Padilla, Creem-Regehr, Hegarty, & Stefanucci (2018)** link diagrammatic reasoning to working memory and dual-process cognition:

- **External memory & leveling individual differences:** External diagrams relieve readers from maintaining complex spatial models internally (**Zhang & Norman, 1994**). In **Hegarty & Steinhoff (1997)**, letting low-spatial-ability readers annotate a static mechanical diagram completely **eliminated the performance gap** between low- and high-spatial readers.
- **Offloading Type 2 reasoning onto Type 1 perception:** **Padilla et al. (2018)** integrate visualization cognition with dual-process theory (Evans & Stanovich, 2013). Effective visual displays convert effortful, working-memory-heavy **Type 2** serial reasoning into fast, autonomous **Type 1** perceptual judgments—*provided* the visual encoding matches the reader's schema (Vessey, 1991).
- **Mental animation & static vs. animated diagrams:** **Hegarty (1992, 2004)** showed that humans reason about dynamic multi-component systems *piece-by-piece along a causal chain* ("mental animation"), not all at once. Well-structured **static diagrams** (sequence diagrams, state machines, step-annotated flowcharts) match causal tracing and avoid the **Transient Information Effect** that impairs animations (Leahy & Sweller, 2011; Sweller et al., 2019).
- **Display taxonomy for technical docs:** Hegarty (2011) distinguishes three display classes:
  - *Iconic displays:* Physical geometry.
  - *Relational/schematic displays:* Abstract relations mapped onto 2D space (flowcharts, architecture topologies, hierarchies, state diagrams).
  - *Data graphs:* Quantitative mappings.
  - Technical Markdown almost exclusively needs **relational/schematic diagrams** when prose encodes non-linear connectivity, sequencing, branching, or containment.

### 3.4 Dual Coding Theory (Paivio) & Cognitive Theory of Multimedia Learning (Mayer)

**Dual Coding Theory — DCT (Paivio, 1986, 1990, 1991):**

- Human cognition uses two distinct, interconnected subsystems: a **verbal system** (*logogens*) specialized for **sequential/linear** processing, and a **nonverbal/imaginal system** (*imagens*) specialized for **synchronous/parallel** spatial organization.
- Abstract technical prose starves the nonverbal system (Sadoski & Paivio, 2013). Adding a structural diagram activates synchronous spatial encoding, builds cross-channel referential links, expands effective working memory, and creates dual retrieval cues.

**Cognitive Theory of Multimedia Learning — CTML (Mayer, 2001, 2017, 2021, 2023):**

CTML combines Paivio's dual channels, Baddeley and Sweller's limited working memory, and active *selecting–organizing–integrating* processing:

| CTML Principle | Core Design Rule | Reported Median Effect Size (Mayer, 2021, 2023) | Corroborating Evidence / Boundary Note |
| :--- | :--- | :--- | :--- |
| **Multimedia Principle** | Pair words with relevant graphics rather than words alone. | **$d = 1.35$** (13 problem-solving transfer comparisons) | Broader reading-comprehension meta-analyses report moderate effects ($g = 0.39$, Guo et al., 2020; Cromley et al., 2025). |
| **Coherence** | Exclude extraneous visual or verbal material. | **$d = 0.86$** (18/19 tests) | Confirmed by seductive-details meta-analysis (Sundararajan & Adesope, 2020). |
| **Spatial Contiguity** | Place text labels directly next to corresponding diagram elements. | **$d = 0.82$** (9/9 tests) | Independent meta-analysis reports **$g = 0.63$** (Schroeder & Cenkci, 2018). |
| **Pre-training** | Introduce key components and terms before relational interactions. | **$d = 0.78$** (10/10 tests) | Echoes Sweller's *Isolated Elements Effect* (Pollock, Chandler, & Sweller, 2002). |
| **Signaling** | Highlight structure and relationships visually and verbally. | **$d = 0.70$** (26/28 tests; visual signaling **$d = 0.71$**) | Guides attention to critical relational structure. |
| **Segmenting** | Chunk complex processes into digestible stages. | **$d = 0.67$** (7/7 tests) | Limits intrinsic load per step. |

- *Individual differences boundary condition:* Multimedia, signaling, spatial contiguity, and pre-training benefits are **strongest for low-prior-knowledge readers and high-complexity material**. Effects diminish for high-knowledge readers or simple material (Mayer, 2001, 2021, 2023).

**DeFT Framework for Multiple Representations (Ainsworth, 2006):** Combining prose and diagrams adds value when the pair serves one of three roles:

1. **Complementary:** The diagram owns topology, sequence, or states; prose owns rationale, invariants, and edge cases.
2. **Constraining:** The diagram disambiguates vague prose, or prose constrains over-specific diagram details.
3. **Constructing deeper understanding:** The pair exposes abstraction and cross-component relationships.

---

### 3.5 Empirical Decision Criteria: When Prose Should Be a Diagram vs. When It Should Not

The table below distills the primary empirical literature into concrete structural criteria directly actionable for `cogload` metric design:

| Structural Property of Technical Prose | Better Representation | Primary Empirical Basis | Why (Cognitive Mechanism) |
| --- | --- | --- | --- |
| **Multi-hop entity interaction / request-response handoffs** ($\ge 3$ actors/components passing messages, data, or control across steps or return paths) | **Diagram** (Sequence / Data-flow / Architecture) | Larkin & Simon (1987); Cheng (2004); Sweller (2010); Hegarty (2011) | Eliminates cross-sentence symbolic label matching; preserves 2D locality and path adjacency (tables fail path tracing, Cheng 2004). |
| **Branching conditional / decision logic** (nested `if/else`, multi-path routing, fallback/retry escalation trees, error recovery paths) | **Diagram** (Flowchart / Decision tree) | Sweller (2010); Padilla et al. (2018); Marewski & Gigerenzer (2012); Chen et al. (2023) | Collapses simultaneous condition tracking (high element interactivity) into visual path tracing (Type 1 perceptual offloading). |
| **State lifecycle & transitions** (entity moving across $\ge 3$ named states with triggers, guards, loops, or terminal states) | **Diagram** (State machine) | Larkin & Simon (1987); Shimojima (2004); Hegarty (1992, 2004) | Free rides expose unreachable states, missing transitions, and cycles automatically; aligns with causal mental animation. |
| **Non-linear topology, containment, or layered architecture** (fan-in/fan-out, cycles, dependency graphs, ownership boundaries, nested layers) | **Diagram** (Component / Layered / Graph / Tree) | Larkin & Simon (1987); Paivio (1991); Butcher (2006); CAST 3.2 | Synchronous 2D layout exposes hierarchy, boundaries, and coupling simultaneously; 1D prose forces high Entity/Layer Churn. |
| **Multi-attribute comparison across options** (comparing $N$ options across $M$ repeated attributes/thresholds without topological flow) | **Markdown Table** (already covered by `Prose Comparison & Pseudo-Table Density`) | Vessey (1991); Cheng (2004); Robinson & Schraw (1994) | Matrix lookup aligns with symbolic attribute comparison; diagrams add unnecessary visual clutter without path topology. |
| **Flat 3+ item enumerations without inter-item topology** (parallel list of criteria, fields, or non-interacting rules) | **Bulleted / Numbered List** (already covered by `List-as-Prose`) | Sweller & Chandler (1994); Chen et al. (2023) | Low element interactivity; elements are processed independently, so 2D diagramming adds overhead with no relational gain. |
| **Low element interactivity / short linear facts** (definitions, 1–2 step instructions, single causal link, brief status summary) | **Keep as Prose** | Sweller & Chandler (1994); Mayer (2021); Chen et al. (2023) | Below working-memory capacity threshold; format effects disappear and redundant visuals add extraneous load. |
| **High-abstraction, indeterminate, negated, or normative/policy prose** (e.g., legal/compliance constraints, universal quantifiers, *"must not unless..."*, open disjunctions, trade-off rationale) | **Keep as Prose** | Stenning & Oberlander (1995); Shimojima (2004, 2015) | Graphical specificity causes **over-specificity** and combinatorial explosion; natural language uniquely handles abstraction and negation. |
| **Prose adjacent to an existing self-contained diagram conveying the exact same topology** | **Do NOT duplicate; prune redundant prose or keep only complementary rationale/invariants** | Chandler & Sweller (1991); Kalyuga et al. (1998, 2003); Ainsworth (2006) | Prevents **Redundancy Effect** and **Expertise Reversal**; text and diagram must complement rather than repeat verbatim. |

---

## 4. Mapping to `Reading Load Posture` and `Audience Persona` (and Why VARK Fails)

### 4.1 Why VARK-Style "Learning Styles" Lack Empirical Support

Popular taxonomies like **VARK** (Visual, Auditory, Read/Write, Kinesthetic; Fleming & Mills, 1992) and **Verbalizer–Visualizer** styles claim learners have fixed sensory traits and learn best when instruction matches their self-reported modality (*the matching/meshing hypothesis*). Empirical reviews contradict that claim:

- **Crossover-interaction standard (Pashler, McDaniel, Rohrer, & Bjork, 2008):** Validating learning styles requires a **crossover interaction**—Style-A learners must outperform under Method A while Style-B learners outperform under Method B on the *same* outcome measure. Pashler et al.'s comprehensive review found **virtually no credible empirical evidence** meeting this criterion.
- **Meta-analytic test (Clinton-Lisell & Litzinger, 2024):** A systematic meta-analysis of the modality matching hypothesis covered 21 studies, 101 effect sizes, and $N = 1,712$ participants. Robust variance estimation found a small overall matching benefit ($g = 0.31$, $SE = 0.12$, 95% CI $[0.05, 0.57]$, $p = 0.02$), yet only **26%** of learning outcome measures showed a crossover interaction (and 25% across 12 additional non-meta-analyzed studies). Given the time, financial cost, and low study quality, the authors concluded that *"the benefits of matching instruction to learning styles are interpreted as too small and too infrequent to warrant widespread adoption."* Learning styles remain weak evidence not worth designing around.
- **Why UDL + CLT + Cognitive Fit succeeds where VARK fails:** Rejecting VARK does **not** mean diagrams fail. As Clinton-Lisell & Litzinger (2024) and Mayer (2017, 2021) emphasize, multimodal representation works through **universal human cognitive architecture** (dual channels and limited working memory). That architecture interacts with **content structure** (element interactivity, relational topology) and **situational reader state** (prior schemas, working-memory depletion, language or neurocognitive load)—not fixed "visual learner" traits.

### 4.2 Designing a Posture-Neutral Metric in `sesame-street-reader cogload`

`sesame-street-reader` treats all metrics as **purely factual, posture-neutral measurements** (`docs/cognitive-load-metrics-reference.md`; `CONTEXT.md`; `skills/cognitive-load-writer/references/reader-profiles.md`). Target interpretation belongs to the reader's **Reading Load Posture** and **Audience Persona**.

To stay faithful to both the empirical literature and the repository contract, a diagram-worthiness metric should follow four principles:

1. **Measure objective *structural serialization load*, not visual preference.** Quantify how heavily a Prose Block or Section packs high-interactivity relational structures into linear prose: multi-actor handoffs and flows, branching conditionals and decision trees, state transitions, and non-linear topologies or layer dependencies. Do *not* penalize abstract policy rationale, flat lists, or tabular comparisons, which already have dedicated metrics.
2. **Account for existing diagrams in the Section (mirroring `Prose Comparison & Pseudo-Table Density`).** `Prose Comparison & Pseudo-Table Density` applies a Section table factor ($1.0$ when no Markdown table exists; $0.5$ when $\ge 1$ table exists). A diagram-worthiness metric should detect existing diagrams in the Section—fenced `mermaid`, `dot`, `plantuml`, or `d2` blocks, or Markdown images—and discount accordingly. It must also respect two empirical guards: flag dense topological prose that still duplicates an adjacent diagram (**Redundancy Effect**), and never penalize concise accessible text summaries accompanying a diagram (**CAST 1.2**).
3. **Inspect at Prose Block and Section granularity.** Relational topologies and multi-step flows typically span multiple sentences inside a Prose Block or across adjacent blocks. **Prose Block** (worst offender) and **Section** (presence or absence of an accompanying diagram) are therefore the cognitively meaningful inspection units.
4. **Enforce empirical diagram-quality guardrails in `cognitive-load-writer`:**
   - *Conceptual fidelity:* Favor simplified structural schematics over visual clutter (Butcher, 2006; Mayer Coherence Principle).
   - *Spatial contiguity:* Label nodes and edges directly instead of forcing lookup in distant prose (Schroeder & Cenkci, 2018).
   - *Complementary pairing:* Let the diagram own topology, flow, or state; keep invariants, rationale, and indeterminate or negated constraints in prose (Stenning & Oberlander, 1995; Ainsworth, 2006; Chandler & Sweller, 1991).
   - *Explicit text–diagram bridges and non-visual accessibility:* Connect labels explicitly and preserve accessible text equivalents (CAST 1.2 & 2.5; Rexigel et al., 2024).

### 4.3 Operational Matrix: Reading Load Posture × Audience Persona

**Reading Load Posture** captures current working-memory budget (modulated by fatigue, time pressure, L2 or neurodivergent load, or domain unfamiliarity). **Audience Persona** captures role, decision context, and familiarity with graphical conventions. Because the two dimensions are orthogonal, the same quantitative score guides different editing actions across combinations:

| Dimension | Level / Role | Empirical Cognitive State | How to Act on High Diagram-Worthy Prose Scores |
| --- | --- | --- | --- |
| **Reading Load Posture** | **Low-bandwidth / scannable** | Reduced effective WM (fatigue/depletion, time pressure, unfamiliar domain, or neurodivergent/L2 load; Chen et al., 2018; Le Cunff et al., 2024) | **Proactively extract** multi-hop flows, branching conditionals, and state lifecycles into a simplified, directly labeled diagram (Butcher, 2006; Schroeder & Cenkci, 2018) paired with a short complementary prose takeaway. |
| **Reading Load Posture** | **Balanced working prose** | Typical working-memory capacity; normal collaborative review | Keep simple linear prose and abstract policy rules as text; introduce diagrams specifically at **high-element-interactivity hotspots** (3+ actor handoffs, nested branching, cyclic states, cross-layer topologies) with explicit text–diagram links (CAST 2.5). |
| **Reading Load Posture** | **Compact / dense reference** | High domain schemas; expert wants tight density without vertical sprawl | Guard against **Expertise Reversal** and **Redundancy** (Kalyuga et al., 2003; Chandler & Sweller, 1991): do *not* add diagrams that duplicate clear expert prose; either keep dense prose for abstract/indeterminate rules, OR let a single self-contained schematic **replace** verbose topological prose (Kalyuga et al., 1998). |
| **Audience Persona** | **Engineering implementer** | High familiarity with schematic notations (sequence, state, architecture, ER); needs full invariants | Use precise relational diagrams (sequence, state machine, component graph) for control/data topology; keep normative constraints, edge cases, and negative/disjunctive invariants in complementary prose (Stenning & Oberlander, 1995; Ainsworth, 2006). |
| **Audience Persona** | **Executive / CPTO** | High-level alignment & risk decisions; limited time; wants rapid Type 1 gestalt (Padilla et al., 2018; CAST 3.2) | Favor **simplified conceptual-fidelity diagrams** (Butcher, 2006) showing ownership boundaries, dependencies, and release gates—strip low-level protocol mechanics. |
| **Audience Persona** | **Product Marketing (PMM)** | Customer-value framing; lower familiarity with internal engineering schematic notations (Petre & Green, 1993) | Avoid dense technical schematics/UML; convert only customer-facing journeys or capability architectures into plain-language simplified diagrams. |
| **Audience Persona** | **Support & Operations** | High-stress, time-pressured triage (stress reduces effective WM; Choi et al., 2014; Sweller et al., 2019) | High payoff from **decision-tree / troubleshooting flowcharts** (Marewski & Gigerenzer, 2012; Padilla et al., 2018) and escalation path diagrams with embedded, self-contained action labels (zero split-attention). |

---

## 5. Primary Source Bibliography

- **Ainsworth, S. (2006).** DeFT: A conceptual framework for considering learning with multiple representations. *Learning and Instruction*, 16(3), 183–198. https://doi.org/10.1016/j.learninstruc.2006.03.001
- **Ayres, P., & Sweller, J. (2021).** The split-attention principle in multimedia learning. In R. E. Mayer & L. Fiorella (Eds.), *The Cambridge Handbook of Multimedia Learning* (3rd ed., Ch. 15). Cambridge University Press. https://www.cambridge.org/core/books/cambridge-handbook-of-multimedia-learning/splitattention-principle-in-multimedia-learning/194CBCD1A3C911116CCB5F403AC7E415
- **Boysen, G. A. (2024).** A critical analysis of the research evidence behind CAST's universal design for learning guidelines. *Policy Futures in Education*. https://doi.org/10.1177/14782103241255428
- **Butcher, K. R. (2006).** Learning from text with diagrams: Promoting mental model development and inference generation. *Journal of Educational Psychology*, 98(1), 182–197. https://doi.org/10.1037/0022-0663.98.1.182
- **CAST. (2024).** *Universal Design for Learning Guidelines version 3.0*. https://udlguidelines.cast.org/ (Specifically: [About Guidelines 3.0](https://udlguidelines.cast.org/more/about-guidelines-3-0/); [Consideration 1.2](https://udlguidelines.cast.org/representation/perception/ways-perceive-information/); [Consideration 2.5](https://udlguidelines.cast.org/representation/language-symbols/multiple-media/) & [Research 2.5](https://udlguidelines.cast.org/representation/language-symbols/multiple-media/multiple-media-research/); [Consideration 3.2](https://udlguidelines.cast.org/representation/building-knowledge/patterns-features/) & [Research 3.2](https://udlguidelines.cast.org/representation/building-knowledge/patterns-features/patterns-features-research/)).
- **Chandler, P., & Sweller, J. (1991).** Cognitive load theory and the format of instruction. *Cognition and Instruction*, 8(4), 293–332.
- **Chandler, P., & Sweller, J. (1992).** The split-attention effect as a factor in the design of instruction. *British Journal of Educational Psychology*, 62(2), 233–246. https://doi.org/10.1111/j.2044-8279.1992.tb01017.x
- **Chen, O., Castro-Alonso, J. C., Paas, F., & Sweller, J. (2018).** Extending cognitive load theory to incorporate working memory resource depletion: Evidence from the spacing effect. *Educational Psychology Review*, 30, 483–501.
- **Chen, O., Kalyuga, S., & Sweller, J. (2017).** The expertise reversal effect is a variant of the more general element interactivity effect. *Educational Psychology Review*, 29, 393–405. https://doi.org/10.1007/s10648-016-9359-1
- **Chen, O., Paas, F., & Sweller, J. (2023).** A cognitive load theory approach to defining and measuring task complexity through element interactivity. *Educational Psychology Review*, 35, Article 63. https://doi.org/10.1007/s10648-023-09782-w
- **Cheng, P. C.-H. (2004).** Why diagrams are (sometimes) six times easier than words: Benefits beyond locational indexing. In A. Blackwell, K. Marriott, & A. Shimojima (Eds.), *Diagrammatic Representation and Inference (Diagrams 2004)*, LNAI 2980, pp. 242–260. Springer.
- **Choi, H.-H., van Merriënboer, J. J. G., & Paas, F. (2014).** Effects of the physical environment on cognitive load and learning: Towards a new model of cognitive load. *Educational Psychology Review*, 26, 225–244.
- **Clinton-Lisell, V., & Litzinger, C. (2024).** Is it really a neuromyth? A meta-analysis of the learning styles matching hypothesis. *Frontiers in Psychology*, 15, 1428732. https://doi.org/10.3389/fpsyg.2024.1428732
- **Cowan, N. (2001).** The magical number 4 in short-term memory: A reconsideration of mental storage capacity. *Behavioral and Brain Sciences*, 24(1), 87–114. https://doi.org/10.1017/S0140525X01003922
- **Cromley, J. G., et al. (2025).** A meta-analysis of Richard Mayer's multimedia learning research: Searching for boundary conditions of design principles across multiple media types. *Educational Research Review*. https://www.sciencedirect.com/science/article/pii/S1747938X25000673
- **Dexter, D. D., & Hughes, C. A. (2011).** Graphic organizers and students with learning disabilities: A meta-analysis. *Learning Disability Quarterly*, 34(1), 51–72. https://doi.org/10.1177/073194871103400104
- **Ericsson, K. A., & Kintsch, W. (1995).** Long-term working memory. *Psychological Review*, 102(2), 211–245. https://doi.org/10.1037/0033-295X.102.2.211
- **Evans, J. S. B., & Stanovich, K. E. (2013).** Dual-process theories of higher cognition: Advancing the debate. *Perspectives on Psychological Science*, 8(3), 223–241.
- **Frith, U. (1989).** A new look at language and communication in autism. *British Journal of Disorders of Communication*, 24(2), 123–150. https://doi.org/10.3109/13682828909011952
- **Frith, U., & Happé, F. (1994).** Autism: Beyond "theory of mind." *Cognition*, 50(1–3), 115–132. https://doi.org/10.1016/0010-0277(94)90024-8
- **Guo, D., Zhang, S., Wright, K. L., & McTigue, E. M. (2020).** Do you get the picture? A meta-analysis of the effect of graphics on reading comprehension. *AERA Open*, 6(1), 1–20. https://doi.org/10.1177/2332858420901696
- **Happé, F., & Frith, U. (2006).** The weak coherence account: Detail-focused cognitive style in autism spectrum disorders. *Journal of Autism and Developmental Disorders*, 36(1), 5–25. https://doi.org/10.1007/s10803-005-0039-0
- **Hegarty, M. (1992).** Mental animation: Inferring motion from static diagrams of mechanical systems. *Journal of Experimental Psychology: Learning, Memory, and Cognition*, 18(5), 1084–1102.
- **Hegarty, M. (2004).** Diagrams in the mind and in the world: Relations between internal and external visualizations. In A. Blackwell, K. Marriott, & A. Shimojima (Eds.), *Diagrammatic Representation and Inference (Diagrams 2004)*, LNAI 2980, pp. 1–13. Springer.
- **Hegarty, M. (2011).** The cognitive science of visual-spatial displays: Implications for design. *Topics in Cognitive Science*, 3(3), 446–474. https://doi.org/10.1111/j.1756-8765.2011.01150.x
- **Hegarty, M., & Steinhoff, K. (1997).** Use of diagrams as external memory in a mechanical reasoning task. *Learning and Individual Differences*, 9(1), 19–42.
- **Kalyuga, S., Ayres, P., Chandler, P., & Sweller, J. (2003).** The expertise reversal effect. *Educational Psychologist*, 38(1), 23–31.
- **Kalyuga, S., Chandler, P., & Sweller, J. (1998).** Levels of expertise and instructional design. *Human Factors*, 40(1), 1–17.
- **Kalyuga, S., Chandler, P., & Sweller, J. (2000).** Incorporating learner experience into the design of multimedia instruction. *Journal of Educational Psychology*, 92(1), 126–136.
- **King-Sears, M. E., Stefanidis, A., Evmenova, A. S., Rao, K., Mergen, R. L., Owen, L. S., & Strimel, M. M. (2023).** Achievement of learners receiving UDL instruction: A meta-analysis. *Teaching and Teacher Education*, 122, 103956. https://doi.org/10.1016/j.tate.2022.103956
- **Larkin, J. H., & Simon, H. A. (1987).** Why a diagram is (sometimes) worth ten thousand words. *Cognitive Science*, 11(1), 65–100. https://doi.org/10.1111/j.1551-6708.1987.tb00863.x
- **Le Cunff, A.-L., Giampietro, V., & Dommett, E. (2024).** Neurodiversity and cognitive load in online learning: A focus group study. *PLOS ONE*, 19(4), e0301932. https://doi.org/10.1371/journal.pone.0301932
- **Leahy, W., & Sweller, J. (2011).** Cognitive load theory, modality of presentation and the transient information effect. *Applied Cognitive Psychology*, 25, 943–951.
- **Lee, S., Quinn, S., & Jiang, Y. (2025).** The use of pictorial or graphic representation in reading comprehension interventions for students with autism spectrum disorders: A meta-analysis. *Journal of Autism and Developmental Disorders*. https://doi.org/10.1007/s10803-025-07014-4
- **Marewski, J. N., & Gigerenzer, G. (2012).** Heuristic decision making in medicine. *Dialogues in Clinical Neuroscience*, 14(1), 77–89.
- **Mayer, R. E. (2001, 2009, 2021).** *Multimedia Learning* (1st, 2nd, & 3rd eds.). Cambridge University Press.
- **Mayer, R. E. (2017).** Using multimedia for e-learning. *Journal of Computer Assisted Learning*, 33(5), 403–423. https://doi.org/10.1111/jcal.12197
- **Mayer, R. E. (2023).** Research-based principles for designing multimedia instruction. In C. E. Overson, C. M. Hakala, L. L. Kordonowy, & V. A. Benassi (Eds.), *In Their Own Words: What Scholars and Teachers Want You to Know About Why and How to Apply the Science of Learning in Your Academic Setting* (pp. 143–157). Division 2, American Psychological Association.
- **Miller, G. A. (1956).** The magical number seven, plus or minus two: Some limits on our capacity for processing information. *Psychological Review*, 63(2), 81–97.
- **Padilla, L. M., Creem-Regehr, S. H., Hegarty, M., & Stefanucci, J. K. (2018).** Decision making with visualizations: A cognitive framework across disciplines. *Cognitive Research: Principles and Implications*, 3, Article 29. https://doi.org/10.1186/s41235-018-0120-9
- **Paivio, A. (1986 / 1990).** *Mental Representations: A Dual Coding Approach*. Oxford University Press. https://doi.org/10.1093/acprof:oso/9780195066661.001.0001
- **Paivio, A. (1991).** Dual coding theory: Retrospect and current status. *Canadian Journal of Psychology / Revue canadienne de psychologie*, 45(3), 255–287. https://doi.org/10.1037/h0084295
- **Pashler, H., McDaniel, M., Rohrer, D., & Bjork, R. (2008).** Learning styles: Concepts and evidence. *Psychological Science in the Public Interest*, 9(3), 105–119. https://doi.org/10.1111/j.1539-6053.2009.01038.x
- **Petre, M., & Green, T. R. G. (1993).** Learning to read graphics: Some evidence that "seeing" an information display is an acquired skill. *Journal of Visual Languages & Computing*, 4(1), 55–70.
- **Plass, J. L., Chun, D. M., Mayer, R. E., & Leutner, D. (2003).** Cognitive load in reading a foreign language text with multimedia aids and the influence of verbal and spatial abilities. *Computers in Human Behavior*, 19(2), 221–243. https://doi.org/10.1016/S0747-5632(02)00015-8
- **Pollock, E., Chandler, P., & Sweller, J. (2002).** Assimilating complex information. *Learning and Instruction*, 12(1), 61–86.
- **Rexigel, E., Kuhn, J., Becker, S., & Malone, S. (2024).** The more the better? A systematic review and meta-analysis of the benefits of more than two external representations in STEM education. *Educational Psychology Review*, 36, Article 124. https://doi.org/10.1007/s10648-024-09958-y
- **Robinson, D. H., & Schraw, G. (1994).** Computational efficiency through visual argument: Do graphic organizers communicate relations in text too effectively? *Contemporary Educational Psychology*, 19(4), 399–415.
- **Sadoski, M., & Paivio, A. (2013).** *Imagery and Text: A Dual Coding Theory of Reading and Writing* (2nd ed.). Routledge.
- **Schnotz, W., & Bannert, M. (2003).** Construction and interference in learning from multiple representation. *Learning and Instruction*, 13(2), 141–156. https://doi.org/10.1016/S0959-4752(02)00017-8
- **Schroeder, N. L., & Cenkci, A. T. (2018).** Spatial contiguity and spatial split-attention effects in multimedia learning environments: A meta-analysis. *Educational Psychology Review*, 30, 679–701. https://doi.org/10.1007/s10648-018-9435-9
- **Shimojima, A. (1996).** *On the Efficacy of Representation* [Doctoral dissertation, Indiana University].
- **Shimojima, A. (2004).** Inferential and expressive capacities of graphical representations: Survey and some generalizations. In A. Blackwell et al. (Eds.), *Diagrams 2004*, LNAI 2980, pp. 18–21. Springer.
- **Shimojima, A. (2015).** *Semantic Properties of Diagrams and Their Cognitive Potentials*. CSLI Publications.
- **Stenning, K., & Oberlander, J. (1995).** A cognitive theory of graphical and linguistic reasoning: Logic and implementation. *Cognitive Science*, 19(1), 97–140. https://doi.org/10.1016/0364-0213(95)90005-5
- **Sundararajan, N., & Adesope, O. (2020).** Keep it coherent: A meta-analysis of the seductive details effect. *Educational Psychology Review*, 32, 707–734. https://doi.org/10.1007/s10648-020-09522-4
- **Sweller, J. (1994).** Cognitive load theory, learning difficulty, and instructional design. *Learning and Instruction*, 4(4), 295–312.
- **Sweller, J. (2010).** Element interactivity and intrinsic, extraneous, and germane cognitive load. *Educational Psychology Review*, 22, 123–138. https://doi.org/10.1007/s10648-010-9128-5
- **Sweller, J., & Chandler, P. (1994).** Why some material is difficult to learn. *Cognition and Instruction*, 12(3), 185–233.
- **Sweller, J., van Merriënboer, J. J. G., & Paas, F. (1998).** Cognitive architecture and instructional design. *Educational Psychology Review*, 10, 251–296.
- **Sweller, J., van Merriënboer, J. J. G., & Paas, F. (2019).** Cognitive architecture and instructional design: 20 years later. *Educational Psychology Review*, 31, 261–292. https://doi.org/10.1007/s10648-019-09465-5
- **Tarmizi, R., & Sweller, J. (1988).** Guidance during mathematical problem solving. *Journal of Educational Psychology*, 80(4), 424–436.
- **Urton, K., Moeyaert, M., Nobel, K., Barwasser, A., Boon, R. T., & Grünke, M. (2025).** Effects of graphic organizers on outcomes for students with disabilities: Three-level meta-analysis of single-case studies. *Exceptionality*, 33(1), 17–39. https://doi.org/10.1080/09362835.2024.2389080
- **Vessey, I. (1991).** Cognitive fit: A theory-based analysis of the graphs versus tables literature. *Decision Sciences*, 22(2), 219–240. https://doi.org/10.1111/j.1540-5915.1991.tb00344.x
- **Zhang, J., & Norman, D. A. (1994).** Representations in distributed cognitive tasks. *Cognitive Science*, 18(1), 87–122.
