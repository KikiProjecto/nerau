# Static diff receipt interpretation — no retry

The parent exported the new-file patch with `git diff --no-index`, exit 1
(expected new-file difference). A separate single VCS whitespace readback used
`git diff --no-index --check`; its exact receipt is
[static-diff.json](/home/kiki/Developments/nerau/docs/evidence/paper-partial-capture-20261223/static-diff.json):
**exit 1, empty stdout, empty stderr**. The parent wrapper incorrectly expected
zero and stopped. It was not retried, rewrapped or repaired by another check.
No candidate edit followed that stop.

Subsequent local-manual reading only found that `--no-index` implies
`--exit-code`, while `--check` documents incompatibility with `--exit-code`.
Source: installed `/usr/share/man/man1/git-diff.1.gz`; no alternative Git check
was executed. Therefore this packet does **not** call that result a successful
whitespace check, formatting result, Go failure or test result. The raw nonzero
receipt is preserved rather than relabeled as a PASS. The empty diagnostics and
local-manual explanation are bounded observations, not a replacement validator.

Go compilation/tests/race/formatter/vet/project-validator executions remain
zero. Future execution still needs a fresh exact authorization. Source review,
receipt finalization and scoped preservation readback continue without changing
the candidate or its reviewed hash.
