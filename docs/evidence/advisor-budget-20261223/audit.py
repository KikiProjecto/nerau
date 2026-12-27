#!/usr/bin/env python3
"""Read saved Task15b evidence only; never import the runner or launch a command.

Run only after both Go phases. Missing evidence fails immediately (no polling).
The JSON verdict concerns saved-file consistency, not execution provenance,
whole-project readiness, or independent proof of the claimed sandbox/resources.
Only regular, allowlisted local files are read; no credentials are consulted.
"""

import hashlib
import json
import math
import re
import stat
from datetime import datetime
from pathlib import Path, PurePosixPath

ROOT = Path("/home/kiki/Developments/nerau")
REL = "docs/evidence/advisor-budget-20261223"
PACKET = ROOT / REL
MODES = ("ordinary", "race")
PACKAGE = "nerau/internal/ai"
TOP_LEVEL = (
    "TestXingchiBudgetExactMinuteBoundary",
    "TestXingchiBudgetFailureRetainsAttempt",
    "TestXingchiBudgetInvalidIdentityDoesNotReserve",
    "TestXingchiBudgetCancellationRetainsAttempt",
    "TestXingchiBudgetConcurrentSingleAttempt",
)
SELECTOR = "^(" + "|".join(TOP_LEVEL) + ")$"
INPUT_PATHS = {
    "/usr/bin/bwrap", "/usr/bin/gcc", "/usr/bin/go", "/usr/bin/gofmt",
    "/usr/lib/go/VERSION", "go.mod", "go.sum",
} | {REL + "/" + name for name in (
    "PLAN.md", "format-result.json", "run.py", "source-before.sha256",
)}
SHA256 = re.compile(r"[0-9a-f]{64}")
DOCUMENT_LIMIT = 1024 * 1024
STREAM_LIMIT = 8 * 1024 * 1024


class Discrepancy(Exception):
    """An actionable saved-evidence discrepancy, without stream contents."""


def require(condition, where, reason):
    if not condition:
        raise Discrepancy((str(where) + ": " + reason)[:500])


def identical(actual, expected):
    # Python's ordinary equality would accept false as exit 0 or true as line 1.
    if type(actual) is not type(expected):
        return False
    if isinstance(expected, dict):
        return actual.keys() == expected.keys() and all(
            identical(actual[key], value) for key, value in expected.items())
    if isinstance(expected, list):
        return len(actual) == len(expected) and all(
            identical(a, b) for a, b in zip(actual, expected))
    return actual == expected


def expect(record, key, expected, where):
    require(identical(record.get(key), expected), where,
            key + " disagrees with the scoped or independently reconstructed value")


def local_file(path, tool=False):
    try:
        resolved = path.resolve(strict=True)
        if tool:
            require(Path("/usr") in resolved.parents, path, "tool target escapes /usr")
        else:
            require(resolved == path, path, "symlinked evidence/source is not accepted")
        require(stat.S_ISREG(resolved.stat().st_mode), path, "not a regular file")
        return resolved
    except (OSError, RuntimeError) as error:
        raise Discrepancy(str(path) + ": unavailable (" + type(error).__name__ + ")") from None


def read_bytes(path, limit=DOCUMENT_LIMIT):
    try:
        with local_file(path).open("rb") as stream:
            raw = stream.read(limit + 1)
    except OSError as error:
        raise Discrepancy(str(path) + ": read failed (" + type(error).__name__ + ")") from None
    require(len(raw) <= limit, path, "file exceeds the audit size limit")
    return raw


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def file_digest(path, tool=False):
    hasher = hashlib.sha256()
    try:
        with local_file(path, tool=tool).open("rb") as stream:
            for block in iter(lambda: stream.read(1024 * 1024), b""):
                hasher.update(block)
    except OSError as error:
        raise Discrepancy(str(path) + ": hash read failed (" + type(error).__name__ + ")") from None
    return hasher.hexdigest()


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate JSON object key")
        result[key] = value
    return result


def reject_constant(_value):
    raise ValueError("nonfinite JSON number")


def finite_float(text):
    value = float(text)
    if not math.isfinite(value):
        raise ValueError("nonfinite JSON number")
    return value


def json_object(raw, where):
    try:
        value = json.loads(raw.decode("utf-8"), object_pairs_hook=unique_object,
                           parse_constant=reject_constant, parse_float=finite_float)
    except (ValueError, UnicodeError, RecursionError):
        raise Discrepancy(str(where) + ": malformed/duplicate-key/nonfinite JSON") from None
    require(type(value) is dict, where, "expected one JSON object")
    return value


def utc_stamp(value, where):
    require(type(value) is str and re.fullmatch(
        r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?(?:Z|\+00:00)", value),
        where, "missing or malformed UTC timestamp")
    try:
        return datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError:
        raise Discrepancy(str(where) + ": invalid UTC timestamp") from None


def validate_scope(scope):
    expect(scope, "go_test_budget", 2, "scope")
    expect(scope, "retries_allowed", 0, "scope")
    expect(scope, "source_entries", 169, "scope")
    expect(scope, "source_manifest", REL + "/source.sha256", "scope")
    require(type(scope.get("source_manifest_sha256")) is str and
            SHA256.fullmatch(scope["source_manifest_sha256"]), "scope", "invalid manifest hash")
    expected = scope.get("expected")
    require(type(expected) is dict, "scope.expected", "expected an object")
    expect(expected, "package", PACKAGE, "scope.expected")
    names = expected.get("names")
    require(type(names) is list and len(names) == 23 and all(
        type(name) is str and len(name) <= 200 and re.fullmatch(
            r"Test[A-Za-z0-9_]+(?:/[A-Za-z0-9_]+)*", name) for name in names),
        "scope.expected.names", "expected exactly 23 well-formed names")
    require(len(set(names)) == 23, "scope.expected.names", "duplicate expected test name")
    require({name.split("/")[0] for name in names} == set(TOP_LEVEL) and
            set(TOP_LEVEL) <= set(names), "scope.expected.names", "five frozen top-level names differ")
    for name in names:
        require("/" not in name or name.rsplit("/", 1)[0] in names,
                "scope.expected.names", "subtest has no expected parent: " + name)
    inputs = scope.get("inputs_sha256")
    require(type(inputs) is dict and set(inputs) == INPUT_PATHS,
            "scope.inputs_sha256", "frozen input path set differs; no unlisted path will be read")
    require(all(type(value) is str and SHA256.fullmatch(value) for value in inputs.values()),
            "scope.inputs_sha256", "invalid input hash")
    runs = scope.get("runs")
    require(type(runs) is dict and set(runs) == set(MODES), "scope.runs", "expected ordinary and race only")
    for mode in MODES:
        job = runs[mode]
        require(type(job) is dict, "scope.runs." + mode, "expected an object")
        for key, value in (("expected_exit", 0), ("expected_named_count", 23),
                           ("expected_run_pass_events", 46)):
            expect(job, key, value, "scope.runs." + mode)
        argv = job.get("argv")
        require(type(argv) is list and all(type(arg) is str for arg in argv) and
                argv.count("/usr/bin/go") == 1, "scope.runs." + mode, "invalid scoped argv")
        tail = ["/usr/bin/go", "test", "-mod=readonly", "-buildvcs=false", "-vet=off",
                "-json", "-count=1", "-p=1", "-timeout=60s"]
        tail += (["-race"] if mode == "race" else []) + ["-run", SELECTOR, "./internal/ai"]
        require(argv[argv.index("/usr/bin/go"):] == tail, "scope.runs." + mode,
                "Go argv does not use the exact frozen selection/mode/options")
    return names


def manifest(raw, count, where):
    require(raw.endswith(b"\n") and b"\r" not in raw, where, "expected newline-terminated LF manifest")
    try:
        lines = raw.decode("ascii").splitlines()
    except UnicodeError:
        raise Discrepancy(where + ": non-ASCII manifest") from None
    require(len(lines) == count, where, "expected exactly " + str(count) + " entries")
    entries = {}
    for number, line in enumerate(lines, 1):
        at = where + ":" + str(number)
        match = re.fullmatch(r"([0-9a-f]{64})  (.+)", line)
        require(match is not None, at, "malformed SHA-256 manifest entry")
        want, rel = match.groups()
        path = PurePosixPath(rel)
        require(len(rel) <= 240 and path.parts and path.as_posix() == rel and not path.is_absolute() and
                not {".", ".."}.intersection(path.parts) and "\\" not in rel and
                (rel in ("go.mod", "go.sum") or (
                    path.parts[0] in ("cmd", "internal") and path.suffix in (".go", ".sql"))),
                at, "entry is outside the permitted source paths")
        require(rel not in entries, at, "duplicate source path")
        entries[rel] = want
    return entries


def verify_sources(scope):
    raw = read_bytes(PACKET / "source.sha256")
    require(digest(raw) == scope["source_manifest_sha256"], "source.sha256", "scoped hash mismatch")
    before_raw = read_bytes(PACKET / "source-before.sha256")
    require(digest(before_raw) == scope["inputs_sha256"][REL + "/source-before.sha256"],
            "source-before.sha256", "scoped baseline hash mismatch")
    current = manifest(raw, 169, "source.sha256")
    baseline = manifest(before_raw, 168, "source-before.sha256")
    removed = set(baseline) - set(current)
    added = set(current) - set(baseline)
    changed = {rel for rel in set(baseline) & set(current) if baseline[rel] != current[rel]}
    require(not removed, "source manifests", "original source paths were removed")
    require(added == {"internal/ai/xingchi_budget_test.go"}, "source manifests", "added path set differs")
    require(changed == {"internal/ai/xingchi.go"}, "source manifests", "changed path set differs")
    # Detect unmanifested files too, without reading their contents or traversing links.
    found = {"go.mod", "go.sum"}
    for directory in (ROOT / "cmd", ROOT / "internal"):
        require(directory.is_dir() and directory.resolve() == directory,
                directory, "missing or symlinked source directory")
        for path in directory.rglob("*"):
            require(not path.is_symlink(), path, "source-tree symlink is not accepted")
            if not path.is_dir():
                found.add(path.relative_to(ROOT).as_posix())
    require(found == set(current), "current source tree", "file inventory differs from source.sha256")
    for rel, want in sorted(current.items()):
        require(file_digest(ROOT / rel) == want, rel, "current source bytes differ from frozen manifest")
    return {"source_entries": len(current), "baseline_entries": len(baseline),
            "changed": sorted(changed), "added": sorted(added), "removed": []}


def audit_events(raw, names, mode):
    where = mode + ".stdout"
    require(raw and raw.endswith(b"\n") and b"\r" not in raw, where, "empty, truncated or non-LF stream")
    results = {name: {action: [] for action in ("run", "pass", "fail", "skip")} for name in names}
    states = dict.fromkeys(names, "pending")
    package_start, package_pass = [], []
    lines = raw.splitlines()
    require(len(lines) <= 4096, where, "too many events for this frozen scope")
    for number, line in enumerate(lines, 1):
        at = where + ":" + str(number)
        require(len(line) <= 65536, at, "event exceeds size limit")
        event = json_object(line, at)
        require(set(event) <= {"Time", "Action", "Package", "Test", "Elapsed", "Output", "OutputType"},
                at, "unknown event fields")
        utc_stamp(event.get("Time"), at)
        expect(event, "Package", PACKAGE, at)
        action = event.get("Action")
        require(type(action) is str and action in ("start", "run", "output", "pause", "cont", "pass"),
                at, "fail/skip/unknown or malformed action")
        require((action == "pass") == ("Elapsed" in event), at, "elapsed field/action mismatch")
        if "Elapsed" in event:
            require(type(event["Elapsed"]) in (int, float) and event["Elapsed"] >= 0,
                    at, "invalid elapsed value")
        require((action == "output") == ("Output" in event), at, "output field/action mismatch")
        if action == "output":
            require(type(event["Output"]) is str, at, "non-string output")
        if "OutputType" in event:
            # Go 1.27 marks normal framing output; error/error-continue cannot pass.
            require(action == "output" and event["OutputType"] == "frame",
                    at, "error or malformed output-type diagnostic")
        require(not package_pass, at, "event occurs after package completion")
        if "Test" not in event:
            require(action in ("start", "output", "pass"), at, "invalid package-level action")
            if action == "start":
                require(number == 1 and not package_start, at, "duplicate or late package start")
                package_start.append(number)
            else:
                require(package_start == [1], at, "missing package start")
                if action == "pass":
                    require(all(state == "done" for state in states.values()), at,
                            "package pass precedes a required named pass")
                    package_pass.append(number)
            continue
        name = event["Test"]
        require(type(name) is str and name in results, at, "unexpected or malformed test name")
        require(package_start == [1], at, "named event precedes package start")
        require(action != "start", at, "named package-start action")
        if action in ("run", "pass"):
            results[name][action].append(number)
        if action == "run":
            require(states[name] == "pending", at, "duplicate or out-of-order RUN for " + name)
            if "/" in name:
                require(states[name.rsplit("/", 1)[0]] == "running", at, "subtest outside parent RUN/PASS")
            states[name] = "running"
        elif action == "pass":
            require(states[name] == "running", at, "PASS without active RUN for " + name)
            require(all(states[child] == "done" for child in names if child.startswith(name + "/")),
                    at, "parent PASS precedes a required subtest PASS")
            states[name] = "done"
        elif action == "pause":
            require(states[name] == "running", at, "PAUSE without active RUN")
            states[name] = "paused"
        elif action == "cont":
            require(states[name] == "paused", at, "CONT without PAUSE")
            states[name] = "running"
        else:
            require(states[name] in ("running", "paused"), at, "output outside named RUN/PASS")
    require(len(package_pass) == 1 and package_pass[0] == len(lines), where,
            "expected exactly one final package pass after all named passes")
    for name, actions in results.items():
        require(len(actions["run"]) == len(actions["pass"]) == 1 and
                actions["run"][0] < actions["pass"][0] and states[name] == "done",
                where, "expected one ordered RUN/PASS pair for " + name)
    return {"named_test_count": len(results), "named_run_pass_events": sum(
                len(actions["run"]) + len(actions["pass"]) for actions in results.values()),
            "json_events": len(lines), "package_pass_lines": package_pass, "results": results}


def audit_mode(mode, scope, scope_hash, names):
    start = json_object(read_bytes(PACKET / (mode + "-started.json")), mode + "-started.json")
    result = json_object(read_bytes(PACKET / (mode + "-result.json")), mode + "-result.json")
    require(set(start) == {"mode", "scope_sha256", "source_manifest_sha256", "start_utc"},
            mode + "-started.json", "start receipt must contain one scope/mode identity only")
    for record, suffix in ((start, "-started.json"), (result, "-result.json")):
        for key, value in (("mode", mode), ("scope_sha256", scope_hash),
                           ("source_manifest_sha256", scope["source_manifest_sha256"])):
            expect(record, key, value, mode + suffix)
    expect(result, "start_utc", start.get("start_utc"), mode)
    started = utc_stamp(start.get("start_utc"), mode + " start")
    launched = utc_stamp(result.get("command_started_utc"), mode + " command start")
    ended = utc_stamp(result.get("end_utc"), mode + " end")
    require(utc_stamp(scope.get("frozen_at_utc"), "scope freeze") <= started <= launched <= ended,
            mode, "freeze/start/command/end timestamps are out of order")
    expect(result, "argv", scope["runs"][mode]["argv"], mode)
    expect(result, "exit", 0, mode)
    require("runner_failure" not in result, mode, "runner recorded a failure")
    require(type(result.get("launcher_pid")) is int and result["launcher_pid"] > 0,
            mode, "missing/invalid launcher PID receipt")
    resources = result.get("resources_before")
    require(type(resources) is dict, mode, "missing pre-command resource receipt")
    for key, floor in (("mem_available_kib", 2 * 1024 * 1024),
                       ("scratch_disk_free_bytes", 2 * 1024 ** 3)):
        require(type(resources.get(key)) is int and resources[key] >= floor,
                mode, "missing/insufficient recorded " + key)
    streams = {}
    for channel in ("stdout", "stderr"):
        streams[channel] = read_bytes(PACKET / (mode + "." + channel), STREAM_LIMIT)
        expect(result, channel + "_bytes", len(streams[channel]), mode)
        expect(result, channel + "_sha256", digest(streams[channel]), mode)
    require(not streams["stderr"], mode + ".stderr", "must be exactly empty")
    observed = audit_events(streams["stdout"], names, mode)
    for key, value in observed.items():
        expect(result, key, value, mode + "-result.json")
    # These are checked only as consistency claims, never used as proof of passing.
    expect(result, "problems", [], mode)
    expect(result, "passed_scope_validation", True, mode)
    return {key: value for key, value in observed.items() if key != "results"}, (started, ended)


def main():
    summary = {"audit": "saved-task15b-evidence", "ok": False, "modes": {}, "problems": [],
               "limitations": ["Consistency of local saved files is not authenticated execution provenance.",
                               "No commands run; sandbox, historical source/tool state and readiness are not attested."]}
    try:
        raw_scope = read_bytes(PACKET / "scope.json")
        scope = json_object(raw_scope, "scope.json")
        scope_hash = digest(raw_scope)
        summary["scope_sha256"] = scope_hash
        names = validate_scope(scope)
        for rel, want in sorted(scope["inputs_sha256"].items()):
            path = Path(rel) if rel.startswith("/") else ROOT / rel
            require(file_digest(path, tool=rel.startswith("/usr/")) == want,
                    rel, "frozen input hash mismatch")
        summary["input_hashes_verified"] = len(INPUT_PATHS)
        summary["sources"] = verify_sources(scope)
        summary["source_manifest_sha256"] = scope["source_manifest_sha256"]
        for pattern, wanted in (
            ("*-started.json", {mode + "-started.json" for mode in MODES}),
            ("*-result.json", {"format-result.json"} | {mode + "-result.json" for mode in MODES}),
        ):
            require({path.name for path in PACKET.glob(pattern)} == wanted, pattern,
                    "missing or extra receipt filenames; exactly one per command mode is required")
        timings = {}
        for mode in MODES:
            summary["modes"][mode], timings[mode] = audit_mode(mode, scope, scope_hash, names)
        require(timings["ordinary"][1] <= timings["race"][0], "command chronology",
                "race start precedes ordinary completion")
        summary["ok"] = True
    except Discrepancy as error:
        summary["problems"].append(str(error)[:500])
    except Exception as error:
        # Bound unexpected parser/I/O failures too; never dump captured data or a traceback.
        summary["problems"].append("Audit could not finish (" + type(error).__name__ +
                                   "); parent must inspect the auditor/evidence. No passing verdict.")
    print(json.dumps(summary, sort_keys=True))
    return 0 if summary["ok"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
