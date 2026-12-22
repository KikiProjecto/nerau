#!/usr/bin/env python3
"""Read-only verifier for the frozen redirect packet; never runs Go or a service."""
import csv
import hashlib
import json
import re
from datetime import datetime, timezone
from pathlib import Path

PACKET = Path(__file__).resolve().parent
ROOT = PACKET.parents[2]
def sha(data):
    return hashlib.sha256(data).hexdigest()
def require(ok, message):
    if not ok:
        raise SystemExit("verification failed: " + message)

scope_raw = (PACKET / "scope.json").read_bytes()
scope = json.loads(scope_raw)
scope_sha = sha(scope_raw)
source_manifest = ROOT / scope["source_manifest"]
source_raw = source_manifest.read_bytes()
require(sha(source_raw) == scope["source_manifest_sha256"], "frozen source manifest")
require((PACKET / "source.sha256").read_bytes() == source_raw, "packet source manifest copy")
for line in source_raw.decode().splitlines():
    expected_hash, rel = line.split("  ", 1)
    require(sha((ROOT / rel).read_bytes()) == expected_hash, "source manifest entry " + rel)
for rel, expected_hash in scope["inputs_sha256"].items():
    path = Path(rel) if rel.startswith("/") else ROOT / rel
    require(path.is_file() and sha(path.read_bytes()) == expected_hash, "frozen input " + rel)
for rel, expected_hash in scope["selected_source_sha256"].items():
    require(sha((ROOT / rel).read_bytes()) == expected_hash, "selected source " + rel)
require(sha((PACKET / "run.py").read_bytes()) == scope["runner_sha256"], "one-shot runner hash")

expected = set(scope["expected"]["names"])
require(len(expected) == 47 and len(scope["expected"]["names"]) == 47, "expected name uniqueness/count")
parent = "TestSolanaBuilderRefusesRedirects"
children = {
    f"{parent}/{endpoint}/{destination}/{status}"
    for endpoint in ("quote", "swap", "tip-floor")
    for destination in ("same-origin", "cross-origin", "downgrade")
    for status in (301, 302, 303, 307, 308)
}
require(children <= expected and len(children) == 45, "redirect matrix")
require(expected - children == {parent, "TestSolanaBuilderDirectResponsesAndTipRedirectFallback"}, "top-level selection")
source = (ROOT / "internal/exec/solana_test.go").read_text()
declaration_lines = {}
for number, line in enumerate(source.splitlines(), 1):
    match = re.match(r"func (TestSolanaBuilderRefusesRedirects|TestSolanaBuilderDirectResponsesAndTipRedirectFallback)\(", line)
    if match:
        declaration_lines[match.group(1)] = number
require(declaration_lines == {parent: 95, "TestSolanaBuilderDirectResponsesAndTipRedirectFallback": 172}, "source declaration lines")

summaries = {}
for mode in ("ordinary", "race"):
    result = json.loads((PACKET / f"{mode}-result.json").read_text())
    stdout = (PACKET / f"{mode}.stdout").read_bytes()
    stderr = (PACKET / f"{mode}.stderr").read_bytes()
    require(result["mode"] == mode and result["exit"] == 0 and result["passed_scope_validation"], mode + " result")
    require(result["scope_sha256"] == scope_sha and result["source_manifest_sha256"] == scope["source_manifest_sha256"], mode + " scope binding")
    require(sha(stdout) == result["stdout_sha256"] and len(stdout) == result["stdout_bytes"], mode + " stdout digest/size")
    require(sha(stderr) == result["stderr_sha256"] and len(stderr) == result["stderr_bytes"] == 0, mode + " empty stderr")
    events = []
    for number, line in enumerate(stdout.splitlines(), 1):
        try:
            events.append((number, json.loads(line)))
        except Exception as exc:
            raise SystemExit(f"verification failed: malformed {mode} JSON event at line {number}: {exc}")
    require(len(events) == result["json_events"] == 193, mode + " event count")
    observed = {name: {action: [] for action in ("run", "pass", "skip", "fail")} for name in expected}
    package_pass = []
    package_fail = []
    for number, event in events:
        require(event.get("Package") in (None, scope["expected"]["package"]), mode + " package identity")
        test_name = event.get("Test")
        action = event.get("Action")
        if test_name is not None and action in ("run", "pass", "skip", "fail"):
            require(test_name in expected, mode + " unexpected test " + test_name)
            observed[test_name][action].append(number)
        if event.get("Package") == scope["expected"]["package"] and test_name is None:
            if action == "pass":
                package_pass.append(number)
            elif action == "fail":
                package_fail.append(number)
    require(package_pass == result["package_pass_lines"] and len(package_pass) == 1, mode + " package pass")
    require(not package_fail and not result["package_fail_lines"], mode + " package failure")
    require(set(result["results"]) == expected, mode + " receipt name set")
    for name in expected:
        rec = result["results"][name]
        require(observed[name]["run"] == rec["run"] and observed[name]["pass"] == rec["pass"], mode + " line mapping " + name)
        require(len(rec["run"]) == len(rec["pass"]) == 1 and rec["run"][0] < rec["pass"][0], mode + " run/pass " + name)
        require(not rec["skip"] and not rec["fail"] and not observed[name]["skip"] and not observed[name]["fail"], mode + " skip/fail " + name)
    require(result["named_test_count"] == 47 and result["named_run_pass_events"] == 94, mode + " selected event totals")
    summaries[mode] = {
        "start_utc": result["start_utc"], "end_utc": result["end_utc"],
        "exit": result["exit"], "named_tests": result["named_test_count"],
        "run_pass_events": result["named_run_pass_events"], "json_events": result["json_events"],
        "package_pass_line": package_pass[0], "stdout_sha256": result["stdout_sha256"],
        "stderr_sha256": result["stderr_sha256"],
    }
require(summaries["ordinary"]["end_utc"] <= summaries["race"]["start_utc"], "mode ordering")

with (PACKET / "added.tsv").open(newline="") as f:
    table = list(csv.DictReader(f, delimiter="\t"))
require(len(table) == 47 and {row["test"] for row in table} == expected, "event index name set")
for row in table:
    name = row["test"]
    line = str(declaration_lines[parent] if name == parent or name.startswith(parent + "/") else declaration_lines["TestSolanaBuilderDirectResponsesAndTipRedirectFallback"])
    require(row["file"] == "internal/exec/solana_test.go" and row["line"] == line, "event index source " + name)
    require(row["ordinary_date"] == "2026-12-16" and row["ordinary_stream"] == "ordinary.stdout" and row["race_stream"] == "race.stdout", "event index streams " + name)
    for mode, run_col, pass_col in (("ordinary", "ordinary_run", "ordinary_pass"), ("race", "race_run", "race_pass")):
        rec = json.loads((PACKET / f"{mode}-result.json").read_text())["results"][name]
        require(row[run_col] == str(rec["run"][0]) and row[pass_col] == str(rec["pass"][0]), "event index lines " + mode + " " + name)

print(json.dumps({
    "status": "passed",
    "mode": "saved_receipt_integrity_only",
    "verified_at_utc": datetime.now(timezone.utc).isoformat(),
    "go_or_service_started": False,
    "scope_sha256": scope_sha,
    "source_manifest_sha256": scope["source_manifest_sha256"],
    "selected_declarations": 2,
    "named_tests_per_mode": 47,
    "redirect_children": 45,
    "modes": summaries,
    "checks": ["frozen inputs", "source and runner hashes", "JSON event streams", "exact selected names", "run/pass order", "no skips/failures", "event index lines", "mode order"],
}, indent=2, sort_keys=True))
