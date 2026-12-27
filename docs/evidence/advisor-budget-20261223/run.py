"""One-shot runner for the NEW advisory-budget scope; never retries a mode."""
import hashlib
import json
import os
from pathlib import Path
import signal
import shutil
import subprocess
import sys
from datetime import datetime, timezone

ROOT = Path("/home/kiki/Developments/nerau")
PACKET = ROOT / "docs/evidence/advisor-budget-20261223"

def stamp():
    return datetime.now(timezone.utc).isoformat()

def digest(raw):
    return hashlib.sha256(raw).hexdigest()

def write_once(path, raw):
    with path.open("xb") as output:
        output.write(raw)

def write_json(path, value):
    write_once(path, (json.dumps(value, indent=2, sort_keys=True) + "\n").encode())

def resources(scratch):
    memory = {}
    for line in Path("/proc/meminfo").read_text().splitlines():
        key, value = line.split(":", 1)
        memory[key] = int(value.strip().split()[0])
    return {"mem_available_kib": memory["MemAvailable"],
            "scratch_disk_free_bytes": shutil.disk_usage(scratch).free}

def check_events(out, err, code, scope):
    expected = scope["expected"]["names"]
    package = scope["expected"]["package"]
    names = {name: {action: [] for action in ("run", "pass", "fail", "skip")} for name in expected}
    problems = []
    package_pass = []
    events = 0
    if code != 0:
        problems.append("nonzero process exit")
    if err:
        problems.append("nonempty stderr")
    for number, line in enumerate(out.splitlines(), 1):
        try:
            event = json.loads(line)
            if not isinstance(event, dict):
                raise ValueError("not an object")
        except (ValueError, TypeError):
            problems.append("invalid JSON event at line " + str(number))
            continue
        events += 1
        if event.get("Package") != package:
            problems.append("unexpected package at line " + str(number))
            continue
        name, action = event.get("Test"), event.get("Action")
        if name is None:
            if action == "pass":
                package_pass.append(number)
            if action in ("fail", "skip"):
                problems.append("package " + action)
            continue
        if name not in names:
            problems.append("unexpected test name: " + str(name))
            continue
        if action in names[name]:
            names[name][action].append(number)
    if len(package_pass) != 1:
        problems.append("expected exactly one package pass")
    for name, actions in names.items():
        if (len(actions["run"]) != 1 or len(actions["pass"]) != 1 or
                actions["fail"] or actions["skip"] or
                (actions["run"] and actions["pass"] and actions["run"][0] >= actions["pass"][0])):
            problems.append("name multiset/order mismatch: " + name)
    return {"passed_scope_validation": not problems, "problems": problems,
            "named_test_count": len(names), "named_run_pass_events": sum(
                len(v["run"]) + len(v["pass"]) for v in names.values()),
            "json_events": events, "package_pass_lines": package_pass, "results": names}

if len(sys.argv) != 2 or sys.argv[1] not in ("ordinary", "race"):
    raise SystemExit("usage: run.py ordinary|race")
mode = sys.argv[1]
raw_scope = (PACKET / "scope.json").read_bytes()
scope = json.loads(raw_scope)
record = {"mode": mode, "scope_sha256": digest(raw_scope), "start_utc": stamp(),
          "source_manifest_sha256": scope["source_manifest_sha256"]}
write_json(PACKET / (mode + "-started.json"), record)
proc = None
out, err = b"", b""
try:
    if mode == "race":
        prior = json.loads((PACKET / "ordinary-result.json").read_text())
        if not prior.get("passed_scope_validation") or prior.get("scope_sha256") != record["scope_sha256"]:
            raise RuntimeError("ordinary phase did not pass this exact scope")
    head = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT).decode().strip()
    if head != scope["baseline_head"]:
        raise RuntimeError("HEAD drift")
    for rel, want in scope["inputs_sha256"].items():
        path = Path(rel) if rel.startswith("/") else ROOT / rel
        if digest(path.read_bytes()) != want:
            raise RuntimeError("frozen input drift: " + rel)
    manifest = (ROOT / scope["source_manifest"]).read_bytes()
    if digest(manifest) != scope["source_manifest_sha256"]:
        raise RuntimeError("source manifest drift")
    for line in manifest.decode().splitlines():
        want, rel = line.split("  ", 1)
        if digest((ROOT / rel).read_bytes()) != want:
            raise RuntimeError("source drift: " + rel)
        if digest((Path(scope["snapshot"]) / rel).read_bytes()) != want:
            raise RuntimeError("snapshot drift: " + rel)
    observed = resources(scope["scratch"])
    record["resources_before"] = observed
    if observed["mem_available_kib"] < 2 * 1024 * 1024 or observed["scratch_disk_free_bytes"] < 2 * 1024**3:
        raise RuntimeError("resource floor not met")
    job = scope["runs"][mode]
    record["argv"] = job["argv"]
    record["command_started_utc"] = stamp()
    proc = subprocess.Popen(job["argv"], cwd=ROOT, env={}, stdin=subprocess.DEVNULL,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
    record["launcher_pid"] = proc.pid
    try:
        out, err = proc.communicate(timeout=620)
    except BaseException:
        os.killpg(proc.pid, signal.SIGKILL)
        out, err = proc.communicate()
        raise
    record["exit"] = proc.returncode
    record.update(check_events(out, err, proc.returncode, scope))
except BaseException as failure:
    record["passed_scope_validation"] = False
    record["runner_failure"] = type(failure).__name__ + ": " + str(failure)
    if proc is not None:
        record["exit"] = proc.returncode
finally:
    record["end_utc"] = stamp()
    record.update({"stdout_sha256": digest(out), "stderr_sha256": digest(err),
                   "stdout_bytes": len(out), "stderr_bytes": len(err)})
    write_once(PACKET / (mode + ".stdout"), out)
    write_once(PACKET / (mode + ".stderr"), err)
    write_json(PACKET / (mode + "-result.json"), record)
print(json.dumps({k: record.get(k) for k in ("mode", "exit", "passed_scope_validation", "named_test_count", "runner_failure")}, sort_keys=True))
raise SystemExit(0 if record.get("passed_scope_validation") else 1)
