# Target Value tuning execution

**Epic:** `ssr-brp`. **Base:** `main` at `7c9e07e`. **Branch:** `orchestrate/ssr-brp`.

The [specification](target-value-tuning.md) defines the experience. [ADR 0008](../adr/0008-serve-target-value-tuning-on-loopback.md) defines delivery. The approved mockup is design evidence, not runtime code or a source of measurements.

## Delivery order

| Bead | Depends on | Observable result |
| --- | --- | --- |
| `.1` | — | Start and close the Maple Library session. |
| `.2` | `.1` | Request, measure, and recover a live rewrite. |
| `.3` | `.2` | Teach the benefits and tune Sentence Pacing. |
| `.4` | `.3` | Compare the remaining Beginner settings. |
| `.5` | `.3` | Review and save an exact Beginner diff. |
| `.6` | `.5` | Find the same fact and choose an outcome. |
| `.7` | `.4` | Fine-tune in Advanced and open fixed lessons. |
| `.8` | `.5`, `.7` | Resume personal values and edit exact proposals. |
| `.9` | `.6`, `.8` | Use a granted Original and example Documents. |
| `.10` | `.6`, `.8` | Restore a try and its own Review draft. |
| `.11` | `.5` | Discover the same tuning skill from each entry point. |
| `.12` | `.9`, `.10`, `.11` | Verify the release on each host and platform claimed. |

An **Original** is the unchanged source used for each rewrite. A **Tuning Dial** groups related rewrite goals. A selected goal and a measured score are not saved Target Values. Only the reader's exact Confirm can authorize a User Preferences write.

## Contracts and gates

- **Session:** `mise exec -- go test ./features -run '^TestTuningSession$' -count=1`. Exercise the built stdio server and its loopback HTTP and SSE routes. Test the 30-minute cutoff with a controlled clock, not a wall-clock wait.
- **Sample:** Measure the shipped Markdown with `sesame-street-reader cogload --json` using the shipped models and built-in Vocabulary Sets. Follow the [fact and cue checks](../wayfinder/target-value-tuning/issues/09-dial-strata-and-explanations.md#release-checks-for-the-sample-and-lessons).
- **Later contracts:** Extend the same process and browser seams as each bead adds behavior. Check the exact file diff on Save. Claim a host or platform only after checking that combination.
- **Verification:** Check formatting with `gofmt -l` on changed Go files. Run `golangci-lint run`, `go test`, and `govulncheck` on affected packages and their direct callers. Also run each slice's browser or CLI contract. The repository's full gate is `mise run ci`.
- **Review and delivery:** Main owns the executable contract and gates. The implementer changes product code. An independent reviewer checks the full candidate. Push the reviewed commit before closing its bead. Review the combined flow before closing the epic.
