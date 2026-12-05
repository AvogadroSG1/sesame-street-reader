# Release Day Runbook

Use this runbook on the day a maintainer cuts a release. It walks through the
Parity Gate, the Release Artifact, and the Homebrew Formula in order.

## Before You Start

First, confirm that the main branch is green. Then check that the release label
is on the pull request. After that, open the parity workflow and confirm that
its last run on main passed on both runners.

If the last run failed, stop here. Do not merge the release pull request until
the Parity Gate is green again.

## Cut the Release

1. Merge the pull request that carries the release label.
2. Wait for the release workflow to tag the merge commit.
3. Watch the release workflow build each Release Artifact.
4. Confirm that the workflow dispatches the parity workflow with the new tag.

When the release workflow finishes, it uploads a zip archive for Windows and a
tarball for macOS. Next, the workflow updates the Homebrew Formula in the tap
repository. Finally, it dispatches the parity workflow, which checks out the
tag, builds the CLI, and runs the corpus on both runners.

## Check the Parity Run

The parity workflow has three jobs. The macos-15 job captures the corpus, and
the windows-2025 job captures the corpus twice: once with LF line endings and
once with CRLF line endings. Then the compare job downloads both captures and
compares them.

If the compare job reports zero differences, the release is done. If it reports
a difference, read the first differing line, then decide whether to roll back.
A difference in a rounded table digit usually means a float drifted, while a
difference in a path usually means a separator leaked into the output.

## Hand Off

After the release, post the tag and the parity run link in the team channel.
The on-call maintainer then owns follow-up bugs for the next week. If a user
reports a mismatch, the maintainer reruns the parity workflow with the tag and
attaches the captures to the bug.
