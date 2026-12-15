"""Verify the frozen December report and apply the three later offline results in memory."""

import csv
import io
import sys
from collections import Counter
from contextlib import redirect_stdout
from pathlib import Path

import check_readiness as baseline
from check_readiness import original

digest = baseline.contracts.digest
CHECKS = baseline.HERE / 'checks'
PACKET = original.folder('offline-boundaries')
PRIOR_CHECKSUMS = 'e10e16852473220bc110cd9099a62080009cdfa5950fd1387aec3a27bfa8f55a'
CHECKSUM_LIST = 'f18b2c133651928fcb559f8b329aa03955aa308975efc1ee5596864734187be7'
SCOPE = '8d8784fc8fec1edaab5df3fc77008f12198a8079fbd0beb1c39942dd02cb35cc'
MODES = ('ordinary', 'race')
EXPECTED = {
    'nerau/cmd/nerau-paper': ['TestPaperCLIPartialCaptureErrorWithholdsState'],
    'nerau/internal/source': ['TestHTTPDoesNotFollowRedirectOrEchoCredentials'],
    'nerau/internal/ai': ['TestXingchiRequestIsToollessAndBounded'],
}


def prior_report(args):
    """Require the exact saved output for the selected ledger and history mode."""
    try:
        show_gaps, paths, root = baseline.options(args)
    except SystemExit:
        sys.exit('Usage: check_current.py [--gaps] [--history ARTIFACT_ROOT | ORIGINAL_LEDGER JOINED_LEDGER]')
    mode = 'history' if root is not None else 'ledgers' if paths else 'portable'
    assert digest(CHECKS / 'SHA256SUMS') == PRIOR_CHECKSUMS
    original.verify_checksums(CHECKS)
    record = original.load(CHECKS / 'receipt.json')
    for name, sha in record['source_sha256'].items():
        assert digest(original.ROOT / name) == sha, name
    run, = [r for r in record['runs'] if r['mode'] == mode]
    gaps = (CHECKS / 'gaps.tsv').read_bytes()
    assert original.sha(gaps) == record['gaps_sha256']
    expected = ('\n'.join(run['summary']) + '\n').encode() + gaps
    assert original.sha(expected) == run['stdout_sha256']
    # The earlier checker also verifies November against its original 209 rows.
    with redirect_stdout(io.StringIO()) as report:
        baseline.main(args if show_gaps else ['--gaps', *args])
    assert report.getvalue().encode() == expected, 'December baseline differs'
    return run, list(csv.reader(gaps.decode().splitlines(), delimiter='\t'))


def check_inputs():
    assert digest(PACKET / 'scope.json') == SCOPE
    scope = original.load(PACKET / 'scope.json')
    application = original.folder('application') / 'source.sha256'
    assert scope['baseline_sha256'] == {
        'application': digest(application), 'checks': PRIOR_CHECKSUMS,
        'boundaries': baseline.CHECKSUM_LIST, 'gaps': digest(CHECKS / 'gaps.tsv'),
    }
    previous = original.load(baseline.PACKET / 'scope.json')
    for field in ('head', 'tools', 'toolchain', 'excluded_g01_package', 'excluded_g01_names',
                  'excluded_g01_stdout_sha256', 'launch_min_available_bytes', 'launch_min_scratch_bytes'):
        assert scope[field] == previous[field], field
    assert scope['excluded_g01_package'] not in EXPECTED
    assert scope['prior_test_overlap'] == scope['excluded_g01_overlap'] == 0
    assert scope['expected_names_per_mode'] == scope['expected_declarations'] == len(EXPECTED)
    assert digest(PACKET / 'expected.json') == scope['expected_sha256']
    assert original.load(PACKET / 'expected.json') == EXPECTED
    assert digest(PACKET / 'source.sha256') == scope['source_sha256']
    manifest = original.manifest((PACKET / 'source.sha256').read_bytes())
    assert len(manifest) == scope['source_count'] == 55
    deps = {'internal/model', 'internal/config', 'internal/paperjournal'}
    app = original.manifest(application.read_bytes())
    assert manifest == {name: sha for name, sha in app.items()
                        if name in ('go.mod', 'go.sum') or 'nerau/' + str(Path(name).parent) in EXPECTED
                        or (str(Path(name).parent) in deps and not name.endswith('_test.go'))}
    assert set(scope['runs']) == set(MODES)
    return scope


def read_mode(mode, scope, result, raw, stderr):
    job = scope['runs'][mode]
    args = job['argv']
    assert ('-race' in args) == (mode == 'race')
    assert args[:2] == ['/usr/bin/env', '-i'] and '--unshare-net' in args and '--clearenv' in args
    for mount in ('/src', '/modules'):
        assert args[args.index(mount) - 2] == '--ro-bind'
    for key, value in {'CGO_ENABLED': str(int(mode == 'race')), 'GOPROXY': 'off', 'GOTELEMETRY': 'off',
                       'GOMAXPROCS': '2', 'GOMEMLIMIT': '512MiB', 'GOCACHE': '/scratch/cache'}.items():
        assert args[args.index(key) + 1] == value
    assert '-p=1' in args and '-mod=readonly' in args
    assert result['run'] == mode and result['scope_sha256'] == SCOPE
    assert result['source_sha256'] == scope['source_sha256']
    for field in ('available_bytes', 'scratch_bytes'):
        assert result['preflight'][field] > scope['launch_min_' + field]
    assert type(result['exit']) is int and result['exit'] == job['expected_exit'] == 0
    assert original.sha(raw) == result['stdout_sha256']
    assert not stderr and original.sha(stderr) == result['stderr_sha256']
    original.test_events(raw, dict(job, expected_names=EXPECTED), result)
    return {(e['Package'], e['Test'], e['Action']): str(i)
            for i, e in enumerate(map(original.decode, raw.splitlines()), 1)
            if 'Test' in e and e['Action'] in ('run', 'pass')}


def read_pair():
    scope = check_inputs()
    clocks = [scope['frozen_at_utc']]
    refs = {}
    for mode in MODES:
        job = scope['runs'][mode]
        result = original.load(PACKET / job['result'])
        clocks.extend([result['start_utc'], result['end_utc']])
        refs[mode] = read_mode(mode, scope, result, (PACKET / job['stdout']).read_bytes(),
                               (PACKET / job['stderr']).read_bytes())
    baseline.timeline(*clocks)
    return refs


def merge(table, refs):
    """Only a previously unmatched declaration with both run/pass pairs can leave the table."""
    assert table[0] == ['december', 'file', 'line', 'test'] and len(table) == 210
    pending = {(pkg, name) for pkg, (name,) in EXPECTED.items()}
    required = {(*key, action) for key in pending for action in ('run', 'pass')}
    assert set(refs) == set(MODES) and all(set(refs[m]) == required for m in MODES)
    added = [['file', 'line', 'test', 'ordinary_run', 'ordinary_pass', 'race_run', 'race_pass']]
    remaining, seen = [table[0]], set()
    for status, file, line, name in table[1:]:
        key = 'nerau/' + str(Path(file).parent), name
        assert key not in seen, key
        seen.add(key)
        if key not in pending:
            remaining.append([status, file, line, name])
            continue
        assert status == 'unmatched' and int(line) > 0, key
        assert (original.ROOT / file).read_text().splitlines()[int(line) - 1].startswith(f'func {name}(')
        pending.remove(key)
        lines = [refs[mode][(*key, op)] for mode in MODES for op in ('run', 'pass')]
        added.append([file, line, name, *lines])
    assert not pending and Counter(r[0] for r in remaining[1:]) == {'ordinary': 14, 'unmatched': 192}
    return added, remaining


def tsv(rows):
    return ''.join('\t'.join(row) + '\n' for row in rows)


def check_tables(table, refs):
    added, remaining = merge(table, refs)
    for filename, rows in [('added.tsv', added), ('gaps.tsv', remaining)]:
        assert (PACKET / filename).read_bytes() == tsv(rows).encode(), filename
    return remaining


def check_history(remaining):
    """A historical pass or a child invocation cannot replace a December test pair."""
    with (baseline.HERE / 'history/overlap.tsv').open() as stream:
        prior = [row for row in csv.DictReader(stream, delimiter='\t')
                 if row['december'] == 'unmatched' and (row['v1_ordinary'] != '-' or row['v2_ordinary'] != '-')]
    earlier = {(row['file'], row['line'], row['test']) for row in prior}
    assert len(earlier) == 54 and sum(row['v2_test_file'] == 'same' for row in prior) == 18
    missing = {(file, line, test) for status, file, line, test in remaining[1:] if status == 'unmatched'}
    assert earlier <= missing
    others = missing - earlier
    assert ('cmd/nerau-paper/main_linux_test.go', '538', 'TestPaperCLIV2Child') in others
    assert Counter(str(Path(file).parent) for file, _, _ in others) == {
        'cmd/nerau-paper': 1, 'internal/exec': 76, 'internal/store': 61,
    }
    return len(earlier)


def coverage(remaining):
    """Derive the two daily totals and cross-check the complement of the gap table."""
    with (baseline.contracts.HERE / 'declarations.tsv').open() as stream:
        declarations = {(r['file'], r['line'], r['test']): r for r in csv.DictReader(stream, delimiter='\t')}
    assert len(declarations) == 601
    day = {key for key, r in declarations.items() if r['dec15_original'] != 'unmatched' or r['dec15_contracts']}
    for packet in (baseline.PACKET, PACKET):
        with (packet / 'added.tsv').open() as stream:
            for row in csv.DictReader(stream, delimiter='\t'):
                key = row['file'], row['line'], row['test']
                assert key not in day and declarations[key]['december'] == 'unmatched'
                day.add(key)
    same = sum(declarations[key]['dec15_original'] != 'earlier' for key in day)
    statuses = {key: 'paired' if key in day else row['dec14'] or 'unmatched'
                for key, row in declarations.items()}
    assert remaining[1:] == [[s, *key] for key, s in statuses.items() if s != 'paired']
    return len(day), same, Counter(statuses.values())


def main(args):
    run, table = prior_report(args)
    assert digest(PACKET / 'SHA256SUMS') == CHECKSUM_LIST
    original.verify_checksums(PACKET)
    remaining = check_tables(table, read_pair())
    historical = check_history(remaining)
    day, same, counts = coverage(remaining)
    print('Verified the saved December baseline and three supplements. No recorded command executed.')
    print(run['summary'][1])
    print(f'December 15 covers {day} pairs across snapshots. {same} match current test files.')
    print(f"December 14–15 cover {counts['paired']} paired, {counts['ordinary']} ordinary only "
          f"and {counts['unmatched']} unmatched declarations of {sum(counts.values())}.")
    evidence = 'original streams' if run['mode'] == 'history' else 'saved references only'
    print(f'November comparison ({evidence}) found {historical} earlier pairs among the {len(remaining) - 1} remaining gaps.')
    if args[:1] == ['--gaps']:
        print(tsv(remaining), end='')


if __name__ == '__main__':
    main(sys.argv[1:])
