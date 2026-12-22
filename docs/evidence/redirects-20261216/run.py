"""One-shot verifier for the frozen redirect selection; preserve results and stop on any discrepancy."""
import hashlib, json, subprocess, sys
from datetime import datetime, timezone
from pathlib import Path
ROOT=Path("/home/kiki/Developments/nerau")
PACKET=ROOT/"docs/evidence/redirects-20261216"
def sha(b): return hashlib.sha256(b).hexdigest()
def now(): return datetime.now(timezone.utc).isoformat()
def write_once(path, data):
    with path.open("xb") as f: f.write(data)
scope_raw=(PACKET/"scope.json").read_bytes(); scope=json.loads(scope_raw); scope_sha=sha(scope_raw)
for rel,want in scope["inputs_sha256"].items():
    if rel.startswith("/"): raw=Path(rel).read_bytes()
    else: raw=(ROOT/rel).read_bytes()
    if sha(raw)!=want: raise SystemExit("frozen input drift: "+rel)
manifest=(ROOT/scope["source_manifest"]).read_text().splitlines()
for line in manifest:
    want,rel=line.split("  ",1)
    if sha((ROOT/rel).read_bytes())!=want: raise SystemExit("source manifest drift: "+rel)
expected=set(scope["expected"]["names"]); package=scope["expected"]["package"]
for mode in ("ordinary","race"):
    job=scope["runs"][mode]; started=now()
    proc=subprocess.run(job["argv"],stdin=subprocess.DEVNULL,capture_output=True,env={},timeout=1510,check=False)
    ended=now(); out=proc.stdout; err=proc.stderr
    write_once(PACKET/(mode+".stdout"),out); write_once(PACKET/(mode+".stderr"),err)
    events=[]; malformed=[]
    for lineno,line in enumerate(out.splitlines(),1):
        try: events.append((lineno,json.loads(line)))
        except Exception: malformed.append(lineno)
    named={name:{"run":[],"pass":[],"skip":[],"fail":[]} for name in expected}
    unexpected=[]; package_pass=[]; package_fail=[]
    for lineno,event in events:
        if event.get("Package")==package and event.get("Action")=="pass" and "Test" not in event: package_pass.append(lineno)
        if event.get("Package")==package and event.get("Action")=="fail" and "Test" not in event: package_fail.append(lineno)
        name=event.get("Test"); action=event.get("Action")
        if name is None: continue
        if name not in named:
            if action in ("run","pass","skip","fail"): unexpected.append((lineno,name,action))
            continue
        if action in named[name]: named[name][action].append(lineno)
    valid=(proc.returncode==job["expected_exit"] and not err and not malformed and not unexpected and not package_fail and len(package_pass)==1 and not any(v["skip"] or v["fail"] or len(v["run"])!=1 or len(v["pass"])!=1 or v["run"][0]>=v["pass"][0] for v in named.values()) and sum(len(v["run"])+len(v["pass"]) for v in named.values())==job["expected_run_pass_events"])
    record={"mode":mode,"scope_sha256":scope_sha,"source_manifest_sha256":scope["source_manifest_sha256"],"start_utc":started,"end_utc":ended,"exit":proc.returncode,"stdout_sha256":sha(out),"stderr_sha256":sha(err),"stdout_bytes":len(out),"stderr_bytes":len(err),"json_events":len(events),"malformed_json_lines":malformed,"package_pass_lines":package_pass,"package_fail_lines":package_fail,"named_test_count":len(named),"named_run_pass_events":sum(len(v["run"])+len(v["pass"]) for v in named.values()),"unexpected_named_events":unexpected,"results":named,"passed_scope_validation":bool(valid)}
    write_once(PACKET/(mode+"-result.json"),(json.dumps(record,indent=2,sort_keys=True)+"\n").encode())
    print(json.dumps({"mode":mode,"exit":proc.returncode,"passed_scope_validation":bool(valid),"names":len(named),"events":record["json_events"],"stderr_bytes":len(err)},sort_keys=True),flush=True)
    if not valid:
        sys.exit(1)
print("Both frozen offline modes passed; no recorded command was retried.",flush=True)
