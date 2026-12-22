# Solana builder redirect refusal · December 16, 2026

**The frozen offline selection passed in ordinary and race modes.** It covers two top-level Go declarations: 45 redirect subtests, their parent, and one direct-response control. All 47 named tests ran and passed in each mode. Each stream contains 193 valid JSON events, one package pass, no skips or failures, and no malformed or unexpected named events. Both commands exited 0 with empty stderr.

## What the tests establish

The redirect matrix combines three builder endpoints (`quote`, `swap`, and `tip-floor`), three destination classes (same-origin, cross-origin, and HTTPS-to-HTTP downgrade), and five redirect statuses (301, 302, 303, 307, 308). The injected in-memory transport returns each redirect response. Each case asserts one request to the original endpoint, no request to the redirect destination, the original status in the error, and no credential marker in the error or a redirected request. Jupiter requests use only a dummy API-key marker; the builder has a nil signing key.

The direct-response control accepts synthetic quote and tip-floor responses. Its unsigned synthetic swap transaction is refused at the existing Jupiter V1 intent-validation boundary, and no built transaction is returned. It also checks that a direct tip-floor response supplies 200,000 lamports and that a redirected tip-floor response uses the configured 5,000,000-lamport fallback without contacting the destination. The test does not cross the signing boundary.

## Frozen run record

| Mode | Start–end UTC | Exit | Named tests | JSON events | Stderr |
| --- | --- | ---: | ---: | ---: | ---: |
| Ordinary | 2026-12-16 15:01:02.074779–15:05:08.438039 | 0 | 47 passed | 193 | empty |
| Race | 2026-12-16 15:05:08.439820–15:10:33.030612 | 0 | 47 passed | 193 | empty |

The [scope](scope.json) fixes the command arguments, selectors, toolchain, environment, memory and disk preflight, effects boundary, and source inputs before execution. Its SHA-256 is `860090e60a67ba7226ca942693539a2b59bde7429496d91696e1e911b18e76a0`. The copied [100-entry source manifest](source.sha256) has SHA-256 `ee038483d0de6004853ddb11ea1c8d18456bea89ca581ac360425524e06a8817`. Selected source hashes are recorded in the scope: `internal/exec/solana.go` is `e54aa29ae9d292e0d9e0ad9592f7b82f21d54f72be67e0eba37eead2522236ce`, and `internal/exec/solana_test.go` is `93f446ee4261e65e23c72f32c69398b680b78f0331279c94b8601434f2eba566`.

The two modes used Go 1.27.5 on Linux/amd64, one build slot, two processors and a 512 MiB `GOMEMLIMIT`. At preflight, available memory and free disk each exceeded the 3 GiB minimum. The Go build cache and temporary files were on disk under `/var/tmp`; source and module cache mounts were read-only. The environment was cleared, module and telemetry downloads were disabled, and the network namespace was unshared. Ordinary and race modes ran sequentially against the frozen source inputs.

The [event index](added.tsv) maps every named run/pass event to its source declaration and one-based stream lines. The saved [ordinary](ordinary.stdout) and [race](race.stdout) JSON streams, empty [ordinary stderr](ordinary.stderr) and [race stderr](race.stderr), per-mode [ordinary result](ordinary-result.json) and [race result](race-result.json), expected name set, copied source manifest, frozen scope and runner are all covered by [SHA256SUMS](SHA256SUMS).

## Verify saved files

From the repository root, verify this packet without running Go:

```sh
python3 -B -S docs/evidence/redirects-20261216/verify.py
cd docs/evidence/redirects-20261216
sha256sum -c SHA256SUMS
```

The verifier reads the saved streams, checks frozen source and tool hashes, confirms all 47 expected names and their run/pass order, rejects any skip or failure, and checks the event-index line references. Do not rerun [run.py](run.py): its two recorded modes have completed, and the frozen scope requires preserving the first result without retries.

This receipt is specific to two builder test declarations. It adds coverage for two of the 190 declarations in the December 15 gap artifact; it does not rewrite that historical table. The [test-readiness assessment](../../test-readiness-20261215/README.md) separately distinguishes these December 16 paired receipts from the 14 earlier ordinary/race joins that came from different dates and source snapshots. This packet does not establish whole-suite readiness, close a roadmap gate, or authorize provider access, database work, signing, trading, service operations or deployment.
