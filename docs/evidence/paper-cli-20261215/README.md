# Compiled paper replay · WP11

[Evidence index](../verification-20261215/README.md) · [Build receipt](../combined-20261215/cli-builds-result.json) · [Scope and expected fields](paper-cli-scope.json) · [Checksums](SHA256SUMS)

Nine separate invocations used the same `nerau-paper` executable and [V1 input](input.json). Each case had a private directory. The initial images come from the [literal fixture](../../../internal/paperjournal/journal_linux_test.go). Reconciliation mounted the data read-only. Every report disabled action. Each result file records the actual exit, launcher PID, stream hashes, input and binary digests and final journal digest.

| Starting state | Command reports and exits | Expected final bytes |
| --- | --- | --- |
| No journal | [New](closed-new.stdout) 0, [reconcile](closed-reconcile.stdout) 0, [resume](closed-resume.stdout) 0 | [Four frames](completed.jsonl) after each invocation |
| [Open and buy](open.initial.jsonl) | [Reconcile](open-reconcile.stdout) 20, [resume](open-resume.stdout) 0 | Same prefix on HOLD, then exactly the completed journal |
| [Missing final newline](torn.initial.jsonl) | [Reconcile](torn-reconcile.stdout) 20, [resume](torn-resume.stdout) 20 | Unchanged, `TORN_TAIL`, no usable state |
| [Realized result changed to −601](mismatch.initial.jsonl) | [Reconcile](mismatch-reconcile.stdout) 30, [resume](mismatch-resume.stdout) 30 | Unchanged, `LOG_SEMANTIC_MISMATCH`, no usable state |

The synthetic opening balance was 10,000 lamports. The entry cost 1,000 plus 100 in fees, leaving 8,900. Exit returned 600 less another 100. The completed reports show cash 9,400, fees 200, realized result −600 and no position. Read-only results made no durable acknowledgment. The completed writes report sync in their own process. The filesystem was tmpfs. Power-loss persistence, the deployment filesystem and application restart remain unverified. See [the separate V2 output-loss experiment](../paper-recovery-20261215/README.md).
