# Rollback Runbook

Roll back a release when the Parity Gate fails after publishing, or when a user
reports that a Release Artifact prints different numbers on Windows and macOS.

## Decide Whether to Roll Back

Rolling back is cheap, but it is not free. Compare the two options before you
act:

| Option | Cost | When to choose it |
| --- | --- | --- |
| Roll back | One revert and one new release | A metric value or digit changed |
| Patch forward | One fix and one new release | Only a path or label changed |

A changed metric value is worse than a changed label, because readers act on
values. Prefer a rollback when values moved, and prefer a patch when only text
moved.

## Roll Back the Release

First, revert the merge commit on main. Then add the patch release label to the
revert pull request, and merge it once the checks pass. The release workflow
tags the revert, builds a new Release Artifact, and updates the Homebrew Formula.
After that, it dispatches the parity workflow with the new tag.

Do not delete the bad tag. Immutable releases keep the old zip archive and the
old tarball, so users can still compare them against the new ones.

## Confirm the Fix

Open the new parity run and check that both runners report every metric as ok.
Then check that the compare job reports zero differences. If the Sidecar failed
to load spaCy or GLiNER on either runner, rerun the job once, because a cold
model cache can time out on the first try.

If the second run also fails, file a bug with the captures attached, and assign
it to the maintainer who owns the Sidecar. Keep the rollback in place until the
bug is fixed and a new release passes the Parity Gate.
