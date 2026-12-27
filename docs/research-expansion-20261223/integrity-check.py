#!/usr/bin/env python3
"""One research-only local integrity pass; never imports or runs project code."""
import collections
import datetime
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
from urllib.parse import unquote

ROOT = Path('/home/kiki/Developments/nerau')
HERE = ROOT / 'docs/research-expansion-20261223'
RECEIPT = HERE / 'integration-receipt.json'
SEAL = HERE / 'research.sha256'
if RECEIPT.exists() or SEAL.exists():
    raise SystemExit('Existing research receipt or seal: no rerun/overwrite.')
START = datetime.datetime.now(datetime.timezone.utc).isoformat()
SCOPE = json.loads((HERE / 'integration-scope.json').read_text())
problems = []

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

for rel, expected in SCOPE['input_files'].items():
    p = HERE / rel
    if not p.is_file() or p.is_symlink() or digest(p) != expected:
        problems.append('Frozen research input missing/changed: ' + rel)

baseline = json.loads((HERE / 'integration-baseline.json').read_text())
unchanged = []
for row in baseline['files']:
    p = ROOT / row['path']
    if not p.is_file() or p.is_symlink() or digest(p) != row['sha256']:
        problems.append('Outside-research baseline changed: ' + row['path'])
    else:
        unchanged.append(row['path'])

# These are local Git metadata reads, not project validation or a diff check.
env = {'PATH': os.defpath, 'GIT_OPTIONAL_LOCKS': '0'}
status = subprocess.check_output(['git', '-C', str(ROOT), 'status', '--short'], env=env, text=True)
staged = subprocess.check_output(['git', '-C', str(ROOT), 'diff', '--cached', '--name-only', '-z'], env=env).decode().split('\0')
staged = [p for p in staged if p]
if status != baseline['git_status_short']:
    problems.append('Git short-status differs from the integration baseline; reconcile path ownership.')
if staged:
    problems.append('Staged paths require ownership reconciliation.')

coverage = json.loads((HERE / 'coverage-declarations.json').read_text())
inventory = json.loads((HERE / 'markdown-inventory.json').read_text())
rows = coverage['documents']
keys = [r['path'] for r in rows]
if len(keys) != 148 or len(set(keys)) != 148 or set(keys) != {r['path'] for r in inventory['documents']}:
    problems.append('Coverage is not exactly the original 148-path intake.')
counts = dict(collections.Counter(r['read_status_ceiling'] for r in rows))
if counts != coverage['counts'] or counts != SCOPE['expected_declaration_counts']:
    problems.append('Read-declaration counts do not match the frozen research scope.')
for row in rows:
    p = ROOT / row['path']
    if digest(p) != row['current_sha256_at_integration']:
        problems.append('Current intake bytes drifted after declaration integration: ' + row['path'])
    ds = row['declarations']
    actual = 'full_text_declared' if any(d['extent'] == 'full_text_declared' for d in ds) else 'targeted_text_declared' if ds else 'unattested'
    if actual != row['read_status_ceiling'] or any(d['path'] != row['path'] or d['intake_version_attested'] for d in ds):
        problems.append('Unsupported read/version declaration: ' + row['path'])
report_hashes = {}
for worker in coverage['workers']:
    p = ROOT / worker['report']
    report_hashes[worker['actor']] = digest(p)
    if report_hashes[worker['actor']] != worker['report_sha256'] or worker['status'] != 'completed and closed':
        problems.append('Worker report identity/disposition drifted: ' + worker['actor'])
if set(report_hashes) != set(SCOPE['expected_workers']):
    problems.append('Unexpected or missing worker report.')

links = []
for rel in SCOPE['parent_markdown_link_inputs']:
    p = HERE / rel
    for match in re.finditer(r'\[[^\]\n]*\]\(([^)\n]+)\)', p.read_text()):
        href = match.group(1)
        if href.startswith(('http://', 'https://', 'mailto:', '#')):
            continue
        raw = re.sub(r':\d+(?:[-–]\d+)?$', '', unquote(href.split('#', 1)[0]))
        target = Path(raw) if Path(raw).is_absolute() else p.parent / raw
        exists = target.is_file()
        links.append({'document': rel, 'href': href, 'target_exists': exists})
        if not exists:
            problems.append('Unresolved local research link: ' + rel + ' -> ' + href)

actual_files = {p.name for p in HERE.iterdir() if p.is_file()}
allowed_now = set(SCOPE['input_files']) | {'integration-scope.json'}
if actual_files != allowed_now:
    problems.append('Research output membership differs from the exact frozen scope.')

mem = next((line.split(':', 1)[1].strip() for line in Path('/proc/meminfo').read_text().splitlines() if line.startswith('MemAvailable:')), 'unavailable')
fs = os.statvfs(ROOT)
receipt = {
    'schema': 'nerau.research-integration-integrity.v1',
    'start_utc': START,
    'end_utc': datetime.datetime.now(datetime.timezone.utc).isoformat(),
    'disposition': 'local-file-consistency-established' if not problems else 'local-file-consistency-blocked',
    'scope_sha256': digest(HERE / 'integration-scope.json'),
    'checker_sha256': digest(HERE / 'integrity-check.py'),
    'outside_research_files_unchanged': len(unchanged),
    'outside_research_omitted_candidates_not_opened': len(baseline['omitted']),
    'advisor_packet_files_preserved': sum(p.startswith('docs/evidence/advisor-budget-20261223/') for p in unchanged),
    'source_origin_packet_files_preserved': sum(p.startswith('docs/evidence/source-origin-20261223/') for p in unchanged),
    'worker_report_hashes': report_hashes,
    'declaration_counts': counts,
    'intake_version_differences_retained': coverage['current_intake_hash_mismatches'],
    'parent_local_links_checked': len(links),
    'parent_local_links': links,
    'staged_paths': staged,
    'git_short_status_matches_baseline': status == baseline['git_status_short'],
    'resources_observed_not_a_build_grant': {'mem_available': mem, 'disk_free_bytes': fs.f_bavail * fs.f_frsize},
    'project_commands_added': 0,
    'go_build_test_formatter_vet_invocations_added': 0,
    'old_runners_auditors_invoked': 0,
    'provider_db_service_signing_trading_actions_added': 0,
    'git_diff_check_invocations_added': 0,
    'token_and_billing_totals': 'UNAVAILABLE in accessible provider completion events',
    'problems': problems,
    'limitations': [
        'Local file consistency and read declarations are not authenticated execution, full behavioral coverage, formal reviewer acceptance or readiness.',
        'No Go, project validator, old auditor, test, build, formatter, provider, DB, service, signing or trading command is run by this checker.',
        'Hashes preserve prior packet bytes; their historical experiments and auditors are not re-executed or re-attested.',
        'Read extent does not attest exact earlier intake bytes, and targeted reads never become full through union.',
        'No outside-research file, historical result, gate disposition or 205-row decision is changed.',
    ],
}
RECEIPT.write_text(json.dumps(receipt, indent=2) + '\n')
files = sorted(p for p in HERE.iterdir() if p.is_file() and p != SEAL)
SEAL.write_text(''.join(digest(p) + '  ' + p.name + '\n' for p in files))
print(json.dumps({'disposition': receipt['disposition'], 'outside_files_preserved': len(unchanged), 'advisor_files': receipt['advisor_packet_files_preserved'], 'source_origin_files': receipt['source_origin_packet_files_preserved'], 'worker_reports': len(report_hashes), 'declaration_counts': counts, 'local_links': len(links), 'sealed_payload_files': len(files), 'problems': problems}, indent=2))
sys.exit(1 if problems else 0)
