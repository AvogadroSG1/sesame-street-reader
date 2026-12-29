# Preference Elicitation Prior Art for Target Value Tuning

**Reader Takeaway:** No single method fits 15 partly linked keys. Measure documents the user likes to get a first set of numbers. Then let the user refine a few grouped dials against live samples. Use "which do you prefer" pairs only to settle doubts. Do not ask for absolute ratings of isolated samples.

**Research Question:** How do other tools and published studies turn a person's reactions into numeric settings? Which methods suit about 15 numeric, partly correlated keys? How many reactions does each need, and how does each fail?

**Bottom Line:**

- **Choice beats rating.** Forced-choice pairs gave the smallest measurement variance in a four-method comparison ([Mantiuk 2012][mantiuk]).
- **Choice is slow per answer.** One pair yields only a relative order, so pure pairwise search needs many rounds ([Koyama 2017][sls]).
- **Budgets are small.** Published flows stop at about 10 to 20 reactions ([Sawtooth][cbc], [Nielsen][nielsen], [Koyama 2020][sg]).
- **Those budgets cover few dimensions.** The verified cases tune 3 to 12 parameters, not 15 from a cold start.
- **Exemplars cost zero judgments.** Linters and writing tools infer settings from existing files ([RuboCop][rubocop], [whatstyle][whatstyle]).
- **Preferences are built, not read out.** The elicitation method itself shapes the answer ([Slovic 1995][slovic]).
- **Recommendation:** combine the approaches as (b) seed, then (c) refine, then (a) as pairs only.

## Source Status

All sources were fetched or searched on 2026-12-29.

| Source | How it was checked |
| --- | --- |
| [Koyama 2017][sls], [Koyama 2020][sg], [Mantiuk 2012][mantiuk], [Alves 2010][alves] | Full PDF text read. |
| [Sawtooth CBC][cbc], [Apple][apple], [Widex article][widex], [GATE][gate] | Page fetched and read. |
| [RuboCop][rubocop], [whatstyle][whatstyle], [Microsoft HDR][hdr], [Sawtooth ACBC][acbc] | Search summary of the official page. Not read in full. |
| [Nielsen][nielsen], [Funke 2011][funke], [Liu and Conrad 2019][liu], [Slovic][slovic], [Ariely][ariely], [Nisbett][nisbett] | Abstract or abstract snippet only. |
| [Claude Styles][styles], [Jasper Brand Voice][jasper], [ESLint][eslint], [Chen and Pu][chenpu], [De Clercq][declercq] | Search snippet only. The page fetch failed or was skipped. |

**Not found:** I found no study that elicits numeric prose-metric targets from readers. Every link from prior art to this tool below is my inference.

## The Four Method Families

| Family | What the person does | What it yields | Evidence base |
| --- | --- | --- | --- |
| Pairwise or pick-best choice | Picks the better of 2 to 4 options | A relative order | Conjoint analysis, psychophysics, hearing-aid fitting |
| Rating scale | Scores one item on a Likert scale or slider | An absolute score | Survey research |
| Exemplar inference | Points at things they already like | Measured values | Linter config generators, brand-voice tools |
| Live adjustment | Moves a control and watches the result change | A chosen point | Display calibration, interactive Bayesian optimisation |

### Pairwise Choice

- **Accuracy:** Forced choice "results in the smallest measurement variance" of four methods. It was also the most time-efficient for a moderate number of conditions ([Mantiuk 2012][mantiuk]).
- **Information rate:** A pair gives "very limited information", so reaching an optimum "requires many iterations" ([Koyama 2017][sls]).
- **Budget in market research:** Sawtooth recommends 8 to 15 choice tasks. Six is the floor for individual estimates, and about 10 gives robust ones ([Sawtooth][cbc]).
- **Attribute limit:** Concepts with more than about eight attributes "have the potential to confuse respondents" ([Sawtooth][cbc]).
- **Hearing aids:** Ten to twenty pairwise judgments, about 5 to 10 minutes, personalised up to four parameters ([Nielsen][nielsen]).
- **Widex SoundSense Learn:** It tunes three bands and claims an optimum "in 20 steps or less". This is a vendor-reported figure ([Widex][widex]).
- **Apple Headphone Accommodations:** "You'll listen to audio samples and choose which ones sound better to you" ([Apple][apple]).
- **Prose:** One readability study used pairwise comparison to level out reader background ([De Clercq][declercq]).

### Rating Scales

- **Ratings drift.** "Unless crowd workers are familiar with the entire design space, ratings are unlikely to be consistent" ([Koyama 2017][sls]).
- **Ratings saturate.** Near the optimum, every answer is the top score, which tells the optimiser nothing ([Koyama 2017][sls]).
- **Sliders cost completions.** One web experiment reported far higher break-off for sliders than for radio buttons, with an odds ratio of 6.9 ([Funke 2011][funke]).
- **Slider defaults leak.** On 101-point scales, defaults of 25, 50, 75, or 100 drew extra answers at those exact values ([Liu and Conrad 2019][liu]).

### Exemplar Inference

| Product | Input | How it sets values | Source |
| --- | --- | --- | --- |
| RuboCop `--auto-gen-config` | The existing codebase | Sets each Metrics `Max` just high enough that no offence fires | [RuboCop][rubocop] |
| whatstyle | Representative source files | Tries option combinations and keeps the smallest diff | [whatstyle][whatstyle] |
| ESLint `--init` (legacy) | "Inspect your JavaScript file(s)" | Inferred rules from files. The option was later slated for removal | [ESLint][eslint] |
| SIG maintainability model | A benchmark of 100 systems | Takes the 70%, 80%, and 90% points of the pooled distribution | [Alves 2010][alves] |
| Jasper Brand Voice | Up to 8 text samples, files, or URLs | Analyses tone and style | [Jasper][jasper] |
| Claude Styles | Uploaded or pasted writing | Generates a matching style | [Styles][styles] |

Two patterns matter here.

- **Worst case versus percentile.** RuboCop records the worst case, which makes a ratchet and not a preference. Alves picks percentiles so that outliers do not set the bar.
- **Prose tools skip numbers.** Jasper and Claude Styles produce a description, not numeric settings. I found no writing tool that shows inferred numbers to the user.

### Live Adjustment

- **Objective criterion:** Windows HDR Calibration shows three test patterns. The user drags each slider "until the test pattern is no longer visible" ([Microsoft][hdr]).
- **Many sliders fail:** Tuning is hard "because the parameters may affect the design in combination" ([Koyama 2020][sg]).
- **One slider at a time works:** Sequential Line Search turns an n-dimensional task into single-slider tasks. Its 6-dimensional photo results used 15 rounds, and most gain came in the first 4 or 5 ([Koyama 2017][sls]).
- **A 2D grid works better:** Sequential Gallery tuned 12 photo parameters. Six users, five of them novices, were satisfied after a mean of 5.36 rounds at 14.8 seconds each ([Koyama 2020][sg]).
- **Three or more dimensions per step fail:** The authors expect such subtasks to be "unreasonably tedious" ([Koyama 2020][sg]).
- **Critiquing:** Showing attractive options lets users "incrementally construct and refine" their preference model ([Chen and Pu][chenpu]).
- **Agent-led questions:** Users said model-led elicitation "requires less effort than prompting or example labeling". It also raised points they had not thought of ([GATE][gate]).

## Reactions Needed

| Method | Verified case | Dimensions | Reactions | Source |
| --- | --- | --- | --- | --- |
| Choice-based conjoint | Market survey | Up to about 8 attributes | 8 to 15 tasks | [Sawtooth][cbc] |
| Adaptive conjoint | Build-your-own, screen, tournament | 14 to 16 in vendor anecdotes | 7 to 9 screens plus a tournament | [ACBC][acbc] |
| Pairwise with a Gaussian process | Hearing aid | Up to 4 | 10 to 20 | [Nielsen][nielsen] |
| Single-slider line search | Photo colour | 6 | 15, most gain by 5 | [Koyama 2017][sls] |
| 2D gallery search | Photo enhancement | 12 | About 5, capped at 15 | [Koyama 2020][sg] |
| Exemplar measurement | Linter config | All keys at once | 0 judgments | [RuboCop][rubocop] |

**Inference:** A session of 10 to 20 reactions and 5 to 10 minutes is the safe budget. Choice alone cannot place 15 keys inside it. The flow needs a seed, a grouping of keys, or both.

## Known Failure Modes

| Failure | Evidence | Hits which approach |
| --- | --- | --- |
| Constructed preferences | Equivalent methods "give rise to systematically different responses" ([Slovic][slovic]) | All three |
| Anchoring | Arbitrary anchors shifted first valuations. Later answers stayed coherent around them ([Ariely][ariely]) | (c) start values, (a) first sample |
| Weak introspection | People may have "little or no direct introspective access" to why they prefer something ([Nisbett][nisbett]) | (c) when it asks about one metric alone |
| Interacting parameters | See Live Adjustment above ([Koyama 2020][sg]) | (c) with 15 dials |
| Fatigue | Sawtooth caps tasks at 8 to 15. Sliders raise break-off ([Sawtooth][cbc], [Funke 2011][funke]) | (a) and (c) |
| Inconsistent ratings | See Rating Scales above ([Koyama 2017][sls]) | (a) with a scale |
| Exemplars describe, not prescribe | RuboCop's output is a to-do file, not a style ([RuboCop][rubocop]) | (b) |

## What Makes These 15 Keys Hard

These points combine repository facts with my inference.

- **Linked keys:** `flesch_kincaid_grade` contains words per sentence, so it moves with `mean_sentence_length`. `mean_t_unit_length` and `clauses_per_t_unit` are also linked.
- **Fewer real dimensions:** A large text-metric suite reduced to five main factors ([Graesser 2011][cohmetrix]). I could not verify the variance figure. I expect the 15 keys to behave like 4 to 6 groups.
- **Small samples hide most keys:** `docs/plans/metric-preferences.md` applies 2 keys at sentence level, 7 at block level, and all 15 only at document level. A one-paragraph sample cannot show `mtld`, the two `max` keys, or entity churn.
- **Mixed direction:** Fourteen keys are lower-is-lighter, and `mtld` is asymmetric. A single "simpler to denser" dial would hide that.

## Implications for the Three Approaches

| Approach | Strength | Weakness | Verdict |
| --- | --- | --- | --- |
| (a) Rate small samples | Low effort per answer | Scale ratings are inconsistent. Small samples show few keys | Keep as pairs or pick-best, never as a scale |
| (b) Point at documents | Zero judgments. All 15 keys at once. Real documents carry the links between keys | Describes what exists. Topic can drive liking | Use as the seed |
| (c) Explain and dial | Teaches what a metric means. Gives control | 15 dials overload. Start values anchor | Use for refinement, with grouped dials |

### Combination

```mermaid
flowchart LR
    B["(b) Measure liked documents"] --> S["Seed values"]
    S --> C["(c) Refine 4 to 6 grouped dials"]
    C --> A["(a) Pairs to settle doubts"]
    A --> W["Write only confirmed keys"]
```

1. **Seed with (b).** Run `cogload` on liked documents. Show each key as a range, not one number.
2. **Pick a statistic per key.** Use a middle value for mean keys and a high percentile for `max` keys, as Alves does. Do not copy the worst case, as RuboCop does.
3. **Use disliked documents as contrast.** A key that separates liked from disliked documents matters to this user. This is my inference. I found no source for it.
4. **Refine with (c) by group.** Offer 4 to 6 dials that each move linked keys together. Show one or two dials per step, as Sequential Gallery limits each step to two dimensions.
5. **Show real text.** Display a before and after pair from the user's own document. Measure every regenerated sample and show its actual numbers.
6. **Settle doubts with (a) as pairs.** Ask "which reads better" only where the seed range is wide. Stop at about 10 to 15 reactions in total.
7. **Write only confirmed keys.** This keeps ADR 0005's rule of zero built-in Target Values.

Without liked documents, the flow falls back to the adaptive-conjoint order: build your own, screen, then choose ([ACBC][acbc]). That path needs more reactions and should set fewer keys.

### Anchoring Guidance

- **Start from the seed.** Open each dial at the user's measured value, never at an arbitrary midpoint. The seed is an anchor with a reason behind it.
- **Avoid round defaults.** They attract answers ([Liu and Conrad 2019][liu]).
- **Say that the tool has no recommended value.** Otherwise users read the start position as advice. This is my inference from the anchoring studies.

## Open Questions

| Question | Why it is open |
| --- | --- |
| How do the 15 keys group? | The repository has no correlation data. A corpus run would answer it. |
| Can an agent write samples that hit exact targets? | No source found. The flow must measure each sample to know. |
| How many liked documents make a stable seed? | Jasper suggests 3 to 5 samples for voice ([Jasper][jasper]). No source covers numeric metrics. |
| Do users trust inferred numbers they did not pick? | Writing tools hide the numbers, so prior art is silent. |

[sls]: https://koyama.xyz/project/sequential_line_search/download/preprint.pdf
[sg]: https://arxiv.org/abs/2005.04107
[mantiuk]: https://www.cl.cam.ac.uk/~rkm38/pdfs/mantiuk12cfms.pdf
[alves]: https://list.inf.unibe.ch/hyperkitty/list/moose-dev@list.inf.unibe.ch/message/5JKRBNHFQI3AFFUZJELPGASSYK4HWQPO/attachment/4/Alves101.pdf
[cbc]: https://sawtoothsoftware.com/help/lighthouse-studio/manual/cbc-number-of-attributes-levels-tasks.html
[acbc]: https://sawtoothsoftware.com/help/lighthouse-studio/manual/sections-and-flow-for-adaptive-cbc.html
[apple]: https://support.apple.com/en-us/102663
[widex]: https://hearinghealthmatters.org/hearing-technologies/2018/soundsense-learn-machine-learning-widex-evoke-hearing-aid/
[gate]: https://arxiv.org/abs/2310.11589
[rubocop]: https://docs.rubocop.org/rubocop/usage/auto_gen_config.html
[whatstyle]: https://pypi.org/project/whatstyle/
[hdr]: https://support.microsoft.com/en-gb/windows/hardware/display-graphics/calibrate-your-hdr-display-using-the-windows-hdr-calibration-app
[nielsen]: https://search.isc.ac/Inventory/49/75630.htm
[funke]: https://iscience.uni-konstanz.de/wp-content/uploads/2011/09/2011FunkeReipsThomas_final.pdf
[liu]: https://doi.org/10.1177/0894439318755336
[slovic]: https://scholarsbank.uoregon.edu/items/8bfbe1ef-a008-470a-a730-625bfc00c192
[ariely]: https://www.cmu.edu/dietrich/sds/docs/loewenstein/CoherentArbit.pdf
[nisbett]: https://doi.org/10.1037/0033-295X.84.3.231
[styles]: https://support.claude.com/en/articles/10181068
[jasper]: https://help.jasper.ai/hc/en-us/articles/18618693085339-Brand-Voice
[eslint]: https://eslint.org/docs/user-guide/migrating-from-jscs
[chenpu]: https://www.comp.hkbu.edu.hk/~lichen/download/tochi-final-version.pdf
[declercq]: https://doi.org/10.1017/S1351324912000344
[cohmetrix]: https://eric.ed.gov/?id=EJ930947
