# Lost output in observation mode · WP11

[Evidence index](../verification-20261215/README.md) · [Source](paper.sha256) · [Scope](paper-scope.json) · [Checksums](SHA256SUMS)

The [Linux CLI test](../../../cmd/nerau-paper/main_linux_test.go) injects a synthetic observation and an output writer that fails after accepting 17 bytes. The partial JSON is unusable. `runWith` returns 30 while the complete journal remains available. Both an ordered fixture and a first-request refusal recover by reconciliation and resume in fresh children. No external observation was attempted.

| Selection | Names | V2 child reports |
| --- | ---: | ---: |
| [Ordinary result](paper-ordinary-result.json) · [events](paper-ordinary.stdout) | 8 top-level, 21 total | 12 |
| [Race result](paper-race-result.json) · [events](paper-race.stdout) | 8 top-level, 21 total | 12 |

Each stream contains two injected initial observations, eight recovery children (four after lost output) and two credential preflight refusals. Each child reported HOLD, exit 20 and `action_allowed=false`. Recovery recorded zero loader, collector and default HTTP transport calls. The HTTP counter is an atomic rejecting probe. It measures only the instrumented transport. The [verifier](../verification-20261215/verify.py) checks the literal observation, journal hash, head, state, reason codes and receipt scope. Preflight measurement metadata is checked separately from the stable literal.

The children run the test executable. [Compiled V1 paper replay](../paper-cli-20261215/README.md) has its own receipts. Neither experiment establishes real capture eligibility, storage after power loss or recovery of the application portfolio.
