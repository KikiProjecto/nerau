# Auditor integration notes · December 23, 2026

Aristotle authored the independent saved-evidence auditor while scope.json was
not yet present. Before executing it, the parent read the complete script and
reconciled five schema/wrapper assumptions against the already frozen scope:

- Require the four exact allowed-write labels and map them only to the concrete
  test, packet, scratch and four readiness paths in the hash-bound PLAN.md.
- Require the actual base GOROOT setting; CGO_ENABLED is mode-specific, not a
  common environment value.
- Compare wrapper environment to the base plus CGO_ENABLED=0 for ordinary or 1
  for race; no extra environment values are permitted.
- Recognize the present --disable-userns safety flag as a boolean wrapper flag.
- Recognize the installed layout's exact usr/lib -> /lib64 symlink.

Only audit.py was adapted, before its first execution. No scope, runner, source,
command, result or consumed allowance was changed to fit the checker. Stream
reconstruction, strict data/path/number checks, frozen inputs, source and prior
packet preservation, timestamps, resource floors and name/exit expectations
remain independently checked. This is static compatibility integration, not
another Go invocation, an auditor rerun or authenticated execution provenance.
The auditor's parsing was checked statically with ast.parse; that is not an
execution PASS. Actual audit outcome requires its later saved invocation.
