# Partial capture, HTTP redirects and advisor requests · December 15, 2026

**Three previously unmatched tests passed in both modes.** Each stream contains 24 JSON events, three named run/pass pairs, three package passes and no skips. Both commands exited 0 with empty stderr. The [three rows](added.tsv) give one-based source and event lines. The [206 remaining gaps](gaps.tsv) preserve the order of the [209-row baseline](../../test-readiness-20261215/checks/gaps.tsv).

## What the fixtures establish

| Scenario | Test and event lines in each mode | Observed through the test assertions | Next distinguishing check |
| --- | --- | --- | --- |
| C18 | [Partial paper capture](../../../cmd/nerau-paper/main_linux_test.go) line 215, events 2–5 | The in-process CLI returns 30. State and durable acknowledgment are false, the cash lookup returns nil, actions are disabled and the journal contains one newline. | Count collector calls and compare the full opening frame with an independent expected value. A newline count alone cannot rule out trailing bytes. |
| C08 | [Redirect refusal](../../../internal/source/http_test.go) line 261, events 10–13 | The client reports an error without the synthetic marker. The redirect destination receives zero requests. | Count requests to the first server too. Require one origin request and a refusal attributable to HTTP 302. An earlier transport failure would also leave the destination untouched. |
| C09 | [Advisor request](../../../internal/ai/xingchi_test.go) line 22, events 18–21 | The loopback server receives one POST. The request disables tools, storage and streaming, sets a 600-token output limit and omits the two synthetic environment markers. The immediate second call fails. | Control the clock and the first call's outcome. Test the interval boundary, concurrent attempts and admission after delayed advice separately. |

The [CLI error branch](../../../cmd/nerau-paper/main_linux.go) closes the journal before recording an observation when the injected collector returns data together with an error. The test uses a populated fixture. It does not prove how a real collector obtained partial data. [Lost output after completion](../../test-readiness-20261215/research.md#paper-process-evidence) also returns 30 to its caller, but the completed journal can be recovered by another process. The new test launches no child. `TestPaperCLIV2Child` remains in the gap list.

## Execution record

| Mode | Start and end on December 15 UTC | Exit and preflight | Streams |
| --- | --- | --- | --- |
| Ordinary | 08:16:05–08:19:35 | [Result](ordinary-result.json) | [stdout](ordinary.stdout) · [stderr](ordinary.stderr) |
| Race | 08:19:56–08:25:04 | [Result](race-result.json) | [stdout](race.stdout) · [stderr](race.stderr) |

The [scope](scope.json), [expected names](expected.json) and [55 inputs](source.sha256) were frozen before compilation. The scope SHA-256 is `8d8784fc8fec1edaab5df3fc77008f12198a8079fbd0beb1c39942dd02cb35cc`. The inputs match the [application snapshot](../application-20261215/source.sha256). They include the three selected packages, non-test model, configuration and paper journal code, and the module files. The store package is absent.

Each launch had more than 3 GiB available RAM and more than 3 GiB free disk. The pair used one fresh disk-backed cache under `/var/tmp`, read-only source and modules, private networking, a cleared environment, disabled downloads and disabled telemetry. Go 1.27.5 used one build slot, two processors, a 512 MiB soft limit per Go process and a 120-second test timeout inside a 1,500-second deadline. Times include compilation. The ordinary receipt passed verification before the race run began.

Use the [current checker](../../test-readiness-20261215/check_current.py) and [verification instructions](../../test-readiness-20261215/README.md#verify-the-saved-evidence) to verify the [checksums](SHA256SUMS), exact event lines and gap list without executing any archived command. This selection excludes vet, full-suite validation, G01, real credentials, provider access, database operations, signing, trading and service restarts. All gate decisions retain their earlier status.
