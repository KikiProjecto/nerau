"""Check the observation and paper tables against saved records without running Nerau."""

import base64
import hashlib
import json
import re
import sys
from collections import Counter
from pathlib import Path

if not __debug__:
    sys.exit('Verification requires assertions. Run without -O.')

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
EVIDENCE = ROOT / 'docs/evidence'
TESTS = {'S': 'internal/source/observation_test.go',
         'C': 'cmd/nerau-paper/main_linux_test.go',
         'J': 'internal/paperjournal/journal_linux_test.go'}
INDEX = '47bc370bfa94b7899ccc3b4fa4c3d7fa3db065fa870b4be333135e06153b93e1'
V1 = '38036dcb9097ba245a04d4f3526a670f4e41f6e012ae1acf0b546cb5efe9e0ce'
POLICY = '1725e98f1396b1ecfe50223e307da647ac7a3e7d51b1f83fa72e2601e3d0dea6'
V2 = 'e4aeb4113c28eb74e971c473ab2d68688821d554e1f027bbf2fa177bc1b8f2d0'
# From the original ledger, keyed by the 54 row IDs. Includes the non-test selectors.
SELECTORS = 'f1e644d91197191ab0a9e4ea5afaee794c35173f7ec09d2e3252aad9e915b224'
PACKAGES = {'nerau/' + file.rsplit('/', 1)[0] for file in TESTS.values()}
ORDINARY = 'EXECUTED_SCOPED_OFFLINE_CONTROLS'
EXTRAS = {
    'V': ['vertical-verification.json'], 'R': ['vertical-receipts.json'],
    'A': ['additional-oracle-receipts.json'], 'M': ['pj37-mode-mapping.json'],
    'X': ['all-byte-suffix-reconcile.jsonl', 'additional-oracle-verification.json'],
    'T': ['reviews/troy-jtest-01-closed.md'], 'D': [],
    'B': ['repository-build.receipt.json', 'nonlinux-exclusion.receipt.json',
          'portable-observation-darwin.receipt.json', 'nonlinux-build.timeout.json'],
}


def checked(path, digest):
    assert not path.is_symlink() and path.is_file(), path
    data = path.read_bytes()
    assert hashlib.sha256(data).hexdigest() == digest, path
    return data


def read_table(text, expected):
    lines = [line for line in text.splitlines() if re.match(r'^\| \d+ \|', line)]
    keys = re.findall(r'\b(?:local_control_rows|auth_r2):\w+', text)
    assert keys == [r['row_key'] for r in expected], 'missing, duplicated or reordered control'
    result = {}
    for line, row in zip(lines, expected, strict=True):
        ordinal, key, *cells = [part.strip() for part in line.split('|')[1:-1]]
        assert (ordinal, key) == (str(row['ordinal']), f"`{row['row_key']}`"), ordinal
        assert all(cells), ordinal
        if key.startswith('`auth_r2:'):
            assert len(cells) == 3 and cells[0] == f"`{row['status']}`", ordinal
        else:
            assert len(cells) == 2, ordinal
            exception = re.match(r'^`([A-Z_0-9]+)`\.', cells[1])
            assert (exception[1] if exception else ORDINARY) == row['status'], ordinal
            result[row['row_key']] = cells[0].split()
    return result


def local_controls(index):
    controls = (HERE / 'controls.md').read_text()
    observations = (HERE / 'observation.md').read_text()
    assert ORDINARY in controls and all(d in observations for d in (V1, POLICY, V2))
    rows = index['rows']
    routes = read_table(controls, rows[130:184])
    read_table(observations, rows[184:])
    tests = {}
    for tag, file in TESTS.items():
        for line, code in enumerate((ROOT / file).read_text().splitlines(), 1):
            name = re.match(r'^func (Test\w+)\(', code)
            if name:
                tests[tag + str(line)] = name[1]
    selectors = {}
    for key, refs in routes.items():
        selectors[key] = [name for ref in refs for name in ([tests[ref]] if ref in tests else EXTRAS[ref])]
    encoded = json.dumps(selectors, sort_keys=True, separators=(',', ':')).encode()
    assert hashlib.sha256(encoded).hexdigest() == SELECTORS, 'selector assigned to wrong row'
    assert len({n for group in selectors.values() for n in group if n.startswith('Test')}) == 39
    assert routes['local_control_rows:OB12'] == ['D']
    source = (ROOT / TESTS['S']).read_text()
    literal, = re.findall(r'^const v2NegativeCases = (.*)$', source, re.M)
    cases = json.loads(json.loads(literal))
    assert len({case['id'] for case in cases}) == len(cases) == 54
    assert Counter(case['expected'].get('stop_slot') for case in cases) == {
        1: 21, 2: 14, 3: 4, 4: 7, None: 8}
    return selectors, cases


def packet(directory, filename, digest, count):
    manifest = json.loads(checked(directory / filename, digest))
    entries = manifest.get('files', manifest.get('entries'))
    assert len(entries) == len({r['path'] for r in entries}) == count
    for row in entries:
        path = directory / row['path']
        assert path.resolve().is_relative_to(directory.resolve()), path
        assert len(checked(path, row['sha256'])) == row['bytes'], path
    return manifest


def named_passes(streams, expected_count, skips=(), packages=PACKAGES):
    """These frozen streams contain no parallel pause/continue or benchmark events."""
    finished, passed, skipped = set(), set(), []
    for raw in streams:
        active = set()
        for event in map(json.loads, raw.splitlines()):
            pkg, action = event['Package'], event['Action']
            assert pkg in packages, pkg
            test = event.get('Test')
            key = (pkg, test)
            if 'Test' in event:
                assert test and (pkg, None) in active, key
                if '/' in test:
                    assert (pkg, test.split('/')[0]) in active, key
            if action == 'output':
                assert key in active and isinstance(event['Output'], str), key
            elif action == ('run' if test else 'start'):
                assert key not in active and key not in finished, key
                active.add(key)
            else:
                assert key in active and action in ('pass', 'skip'), key
                active.remove(key)
                finished.add(key)
                if not test:
                    assert action == 'pass' and not any(p == pkg for p, _ in active), pkg
                elif action == 'skip':
                    skipped.append(test)
                else:
                    assert test not in passed, test
                    passed.add(test)
        assert not active, 'unterminated package or test'
    assert {p for p, t in finished if t is None} == packages
    assert skipped == list(skips) and len(passed) == expected_count
    return passed


def verify_prefixes(journal, transcript):
    # Each row removes a different nonempty suffix of the same synthetic journal.
    assert len(journal) == 1360 and journal.endswith(b'\n') and journal.count(b'\n') == 4
    for size, line in zip(range(len(journal)), transcript.splitlines(), strict=True):
        entry = json.loads(line)
        prefix = journal[:size]
        assert entry['retained_bytes'] == size and entry['exit'] == 20
        assert entry['retained_sha256'] == hashlib.sha256(prefix).hexdigest(), size
        report = entry['report']
        complete = prefix.endswith(b'\n')
        reason = 'RUN_INCOMPLETE' if complete else 'TORN_TAIL' if size else 'INITIALIZATION_UNKNOWN'
        assert report['reason_codes'] == [reason] and report['state_available'] is complete, size
        assert report['durable_ack'] is False and report['action_allowed'] is False, size


def verify_v1(directory, rows, selectors):
    packet(directory, 'evidence-manifest.json', V1, 135)
    for row in rows[130:184]:
        names = row['evidence']['selectors']
        assert selectors[row['row_key']] == names, row['id']
    for mode in ('ordinary', 'race'):
        receipt = json.loads((directory / f'final-{mode}.receipt.json').read_bytes())
        assert receipt['exit_code'] == 0
        raw = checked(directory / f'final-{mode}.log', receipt['log_sha256'])
        names = named_passes([raw], 529, ['TestPaperJournalPJ29FilesystemRefusal/foreign-uid'])
        assert sum('/' not in name for name in names) == 46
        assert all(n in names for group in selectors.values() for n in group if n.startswith('Test'))
    suffixes = json.loads((directory / 'additional-oracle-verification.json').read_bytes())
    assert suffixes['commands_exit20'] == suffixes['all_byte_suffixes_tested'] == 1360
    assert suffixes['physical_bytes_unchanged_each'] and suffixes['no_durable_ack_each']
    verify_prefixes((directory / 'runs/synthetic/paper-contract-001/journal.jsonl').read_bytes(),
                    checked(directory / 'all-byte-suffix-reconcile.jsonl', suffixes['transcript_sha256']))
    vertical = json.loads((directory / 'vertical-verification.json').read_bytes())
    assert vertical['literal_process_exits'] == [0, 0, 0, 20, 30, 20, 20, 20]
    assert not vertical['actual_capture_executed'] and vertical['capture_fixture_uses_test_binary_only']
    for file in EXTRAS['B'][:-1]:
        assert json.loads((directory / file).read_bytes())['exit_code'] == 0
    timeout = json.loads((directory / 'nonlinux-build.timeout.json').read_bytes())
    assert timeout['observed_exception'] == 'subprocess.TimeoutExpired'
    assert timeout['whole_application_darwin_compatibility'] == 'NOT_ESTABLISHED'


def verify_v2(directory, freeze, baseline, cases):
    policy = packet(freeze, 'freeze-manifest.json', POLICY, 85)
    candidate = packet(directory, 'freeze-manifest.json', V2, 109)
    assert candidate['parent_R2_manifest_sha256'] == POLICY
    files = json.loads((directory / 'candidate-bindings.json').read_bytes())['files']
    assert {k: v['base_sha256'] for k, v in files.items()} == baseline
    hashes = {k: v['sha256'] for k, v in files.items()}
    assert len(files) == 6
    intake = (EVIDENCE / 'offline-20261214/source.sha256').read_text()
    for name, digest in hashes.items():
        assert f'{digest}  ./{name}\n' in intake
        checked(directory / 'candidate' / name, digest)
    changed = {n for n in files if (ROOT / n).read_bytes() != (directory / 'candidate' / n).read_bytes()}
    assert changed == {TESTS['C']}, changed

    frozen_cases = json.loads((freeze / 'negative-oracles.json').read_bytes())['cases']
    for case in frozen_cases:
        if 'body' in case:
            body = case.pop('body')
            data = checked(freeze / body['path'], body['sha256'])
            case['body_base64'] = base64.b64encode(data).decode()
    assert frozen_cases == cases, 'source fixtures differ from independent literals'
    for mode in ('ordinary', 'race'):
        logs = directory / 'logs'
        receipt = json.loads((logs / f'{mode}-candidate-v1.json').read_bytes())
        streams = []
        for i, cmd in enumerate(receipt['results']):
            assert cmd['exit'] == 0 and cmd['six_source_sha256'] == hashes
            prefix = f'{mode}-candidate-v1-{i}'
            streams.append(checked(logs / (prefix + '.stdout.jsonl'), cmd['stdout_sha256']))
            assert checked(logs / (prefix + '.stderr'), cmd['stderr_sha256']) == b''
        names = named_passes(streams, 132)
        assert len(streams) == 3 and sum('/' not in n for n in names) == 24
        assert all(c['selector'] + '/' + c['id'] in names for c in cases)

    proof = json.loads((directory / 'offline-proof.json').read_bytes())
    assert proof['six_source_sha256'] == hashes and len(proof['commands']) == 16
    assert proof['public_HTTP'] == proof['real_credential_or_account_actions'] == proof['actual_provider_facts'] == 0
    assert [command['exit'] for command in proof['commands']] == [0] * 4 + [20] * 11 + [30]
    assert [entry['case'] for entry in proof['cases']] == ['refusal', 'valid', 'interrupted']
    for case in proof['cases']:
        name = case['case']
        data = json.loads((directory / 'runs' / name / 'input.json').read_bytes())
        assert data[4] == policy['profile_digest_unchanged']
        checked(directory / 'runs' / name / data[2] / 'journal.jsonl', case['journal_bytes_sha256'])
        reports = [json.loads((directory / 'logs' / f'{name}-{m}.stdout').read_bytes())
                   for m in ('reconcile', 'resume')]
        for read_only, report in zip((True, False), reports):
            assert report['journal_bytes_sha256'] == case['journal_bytes_sha256']
            assert report['result'] == 'HOLD' and report['action_allowed'] is False
            assert report['durable_ack'] is (not read_only) and report['evidence_policy'] == 'NORMALIZED_ONLY'
            assert report['receipt_scope'] == ('MODEL_VALIDATION_ONLY' if read_only else 'DURABLE_PAPER_RECEIPT')
            assert report['observed_status'] == ('OBSERVED_HOLD' if name == 'valid' else 'UNKNOWN_HOLD')
            assert all(report[field] is None for field in ('position', 'cash_lamports', 'realized_paper_pnl_lamports'))
            slots = report['observations'][0][3]
            assert [s[4] for s in slots] == {
                'valid': ['COMPLETED'] * 4, 'refusal': ['HTTP_ERROR'] + ['NOT_ATTEMPTED'] * 3,
                'interrupted': ['UNKNOWN_AFTER_CRASH'] * 4}[name]
            assert report['source_bytes_retained'] is False and report['source_bytes_verified'] is False
        for field in ('journal_head_digest', 'state_digest', 'observations', 'reason_codes'):
            assert reports[0][field] == reports[1][field], (name, field)


def history(root, index, selectors, cases):
    def original(name, digest):
        return json.loads(checked(root / name, digest))

    ledger = 'acceptance-ledger-r2.json'
    old = original('fixed-provider-auth-integration-r2-20261128/' + ledger, index['inputs_sha256'][ledger])
    bindings = old['source_bindings']
    prior = original('paper-journal-acceptance-20261128/final-readback.json', bindings['offline_readback']['sha256'])
    assert prior['manifest_sha256'] == V1
    verify_v1(root / 'paper-journal-acceptance-20261128', old['rows'], selectors)
    actual = original('paper-observation-read-20261128/final-readback.json', bindings['actual_read_readback']['sha256'])
    delta = original('paper-observation-read-20261128/acceptance-delta.json', bindings['actual_read_delta']['sha256'])
    assert delta['row'] == 'OB12' and delta['current_status'] == old['rows'][183]['status']
    assert actual['capture_grant_consumed'] and not actual['successful_chain_or_market_data_accepted']
    assert actual['attempted_http_requests_from_record'] == 1 and actual['not_attempted_slots'] == 3
    assert actual['fresh_offline_processes'] == 2 and actual['literal_exits'] == [20, 20, 20]
    verify_v2(root / 'helius-v2-offline-implementation-20261129', root / 'helius-v2-literal-freeze-r2-20261129',
              prior['source_hashes'], cases)


if __name__ == '__main__':
    if len(sys.argv) > 2:
        sys.exit('Usage: python3 -B check.py [historical-artifact-root]')
    index = json.loads(checked(ROOT / 'docs/next-phases-20261215/acceptance.json', INDEX))
    selectors, cases = local_controls(index)
    print('Matched 54 controls, 21 observation rows, 39 current test names and 54 negative fixture IDs.')
    if len(sys.argv) == 2:
        history(Path(sys.argv[1]), index, selectors, cases)
        print('Matched 135 V1 entries, 85 policy entries, 109 V2 entries and both pairs of test streams.')
    else:
        print('Historical files omitted. No execution or acceptance inferred.')
