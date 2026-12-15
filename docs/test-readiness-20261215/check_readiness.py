"""Check December results and November references without replaying any command."""

import csv
import re
import sys
from collections import Counter
from datetime import datetime
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / 'evidence/contracts-20261215'))
import check as contracts
from framing import previous as original

PACKET = original.folder('boundaries')
SCOPE = '192706a02f0a6179723204f7b0542338f12d7224484593cc4cc8c5c09bc62d14'
CHECKSUM_LIST = 'a18882674cc342d1202887bbc74a9dd97a82db9e62673e905fa082acc47b46c0'
STUDIES = {
    'portfolio': 'd01468bfd5f293a293432f21b5e44b9db7fd805752ef726b674dd8eba6604446',
    'wp11': '0e2df29e28ae4d4e464b855e0e737a870416ca1fbfcd6471b97f2a788cd73634',
    'detection': 'efea3fb66fc66eb9a4174fc839743f7393d24a5e23caf1aa30f11e6fc6b79194',
    'simulation': 'ee3d9755b464d186a9f33b17a9160d465f52f69678dda0bbe714c5f54a6806a3',
    'restart': '1d66e4dc442e4dd9641276be66f54ec3416e9ca38c521969593700e496df98cc',
    'history': '01f5d96dc4abfbec7354c3f87f7f289cc431dcf5f14c0d0a6706876c0d14eb96',
    'inventory': '2ecc6416d5133f3a0a105e3c89b52d001b07b354c7b9f5887300e16bccbfb41f',
}


def timeline(*timestamps):
    values = [datetime.fromisoformat(value) for value in timestamps]
    assert all(t.utcoffset().total_seconds() == 0 for t in values)
    assert all(first < second for first, second in zip(values, values[1:]))


def check_studies():
    for name, digest in STUDIES.items():
        assert contracts.digest(HERE / name / 'SHA256SUMS') == digest, name
        original.verify_checksums(HERE / name)
    check_examples(HERE / 'simulation', [44, 79, 80, 81, 82], 10)
    check_examples(HERE / 'restart', [11, 94, 95, 113], 6)
    check_examples(HERE / 'inventory', [75, 94, 95, 105, 113, 123], 9)


def check_examples(folder, ordinals, count):
    scope = original.load(folder / 'scope.json')
    receipt = original.load(folder / 'receipt.json')
    assert receipt['scope_sha256'] == contracts.digest(folder / 'scope.json')
    assert scope['head'] == original.HEAD
    timeline(scope['frozen_at_utc'], receipt['start_utc'], receipt['end_utc'])
    for path, digest in scope['source_refs_sha256'].items():
        assert contracts.digest(original.ROOT / path) == digest, path
    rows = original.load(HERE.parent / 'next-phases-20261215/acceptance.json')['rows']
    assert [r['ordinal'] for r in scope['rows']] == ordinals
    for row in scope['rows']:
        assert set(row) == {'ordinal', 'row_key', 'row_sha256', 'status'}
        assert row.items() <= rows[row['ordinal'] - 1].items()
    inputs = {p: contracts.digest(folder / p) for p in scope['inputs_sha256']}
    assert inputs == scope['inputs_sha256'] == receipt['inputs_after_sha256']
    assert type(receipt['exit']) is int and receipt['exit'] == scope['expected']['exit'] == 0
    assert receipt['stdout_sha256'] == original.sha(b'')
    results = (folder / 'results.txt').read_bytes()
    assert receipt['stderr_sha256'] == original.sha(results)
    lines = results.decode().splitlines(keepends=True)
    names = re.findall(r'^(test_\w+) \(.*\) \.\.\. ok$', ''.join(lines[:count]), re.M)
    assert len(set(names)) == count and names == receipt['names'] == scope['expected']['names']
    assert re.fullmatch(rf'\n-+\nRan {count} tests in \d+\.\d+s\n\nOK\n', ''.join(lines[count:]))


def check_inputs():
    assert contracts.digest(PACKET / 'scope.json') == SCOPE
    spec = original.load(PACKET / 'scope.json')
    assert spec['head'] == original.HEAD
    manifest = original.folder('application') / 'source.sha256'
    for path, key in [(manifest, 'application'), (PACKET / 'source.sha256', 'source'),
                      (PACKET / 'expected.json', 'expected'), (contracts.HERE / 'SHA256SUMS', 'contracts'),
                      (contracts.HERE / 'declarations.tsv', 'declarations')]:
        assert contracts.digest(path) == spec[key + '_sha256'], path
    app = original.manifest(manifest.read_bytes())
    source = original.manifest((PACKET / 'source.sha256').read_bytes())
    assert len(source) == spec['source_count'] == 74
    assert source == {p: h for p, h in app.items()
                      if p in ('go.mod', 'go.sum') or p.startswith(('internal/exec/', 'internal/source/'))
                      or (p.startswith(('internal/model/', 'internal/store/', 'internal/config/'))
                          and not p.endswith('_test.go'))}
    expected = original.load(PACKET / 'expected.json')
    assert {p: len(names) for p, names in expected.items()} == {
        'nerau/internal/source': 34, 'nerau/internal/exec': 37,
    }
    prior = original.load(contracts.HERE / 'scope.json')
    for key in ('excluded_g01_names', 'excluded_g01_package', 'excluded_g01_stdout_sha256', 'tools'):
        assert spec[key] == prior[key]
    assert spec['excluded_g01_package'] not in expected
    return spec, expected


def read_mode(mode, job, receipt, raw, stderr, expected):
    argv = job['argv']
    assert ('-race' in argv) == (mode == 'race')
    assert '--unshare-net' in argv and '--clearenv' in argv and argv[:2] == ['/usr/bin/env', '-i']
    assert argv[argv.index('GOPROXY') + 1] == 'off'
    assert argv[argv.index('CGO_ENABLED') + 1] == str(int(mode == 'race'))
    for path in ('/src', '/modules'):
        assert argv[argv.index(path) - 2] == '--ro-bind'
    assert receipt['run'] == mode and receipt['scope_sha256'] == SCOPE
    assert type(receipt['exit']) is int and receipt['exit'] == job['expected_exit'] == 0
    assert receipt['stdout_sha256'] == original.sha(raw)
    assert not stderr and receipt['stderr_sha256'] == original.sha(stderr)
    pairs, _ = original.test_events(raw, dict(job, expected_names=expected), receipt)
    assert len(pairs) == 71
    lines = {}
    for i, event in enumerate(map(original.decode, raw.splitlines()), 1):
        if event['Action'] in ('run', 'pass') and 'Test' in event:
            lines[event['Package'], event['Test'], event['Action']] = str(i)
    return lines


def read_pair():
    spec, expected = check_inputs()
    times = [spec['frozen_at_utc']]
    references = {}
    for mode in ('ordinary', 'race'):
        job = spec['runs'][mode]
        result = original.load(PACKET / job['result'])
        assert result['source_sha256'] == spec['source_sha256']
        for key in ('available_bytes', 'scratch_bytes'):
            assert result['preflight'][key] > spec['launch_min_' + key]
        times.extend([result['start_utc'], result['end_utc']])
        references[mode] = read_mode(mode, job, result, (PACKET / job['stdout']).read_bytes(),
                                     (PACKET / job['stderr']).read_bytes(), expected)
    timeline(*times)
    assert references['ordinary'].keys() == references['race'].keys()
    return references


def merge(rows, refs):
    """Keep the old table intact and attach exact stream lines only to newly matched tests."""
    updates = [['file', 'line', 'test', 'ordinary_run', 'ordinary_pass', 'race_run', 'race_pass']]
    assert set(refs) == {'ordinary', 'race'} and refs['ordinary'].keys() == refs['race'].keys()
    selected = {(pkg, name) for pkg, name, _ in refs['ordinary'] if '/' not in name}
    assert len(selected) == 18 and len(rows) == 601
    assert len({(Path(row['file']).parent, row['test']) for row in rows}) == len(rows)
    counts, gaps = Counter(), []
    for row in rows:
        path, name = row['file'], row['test']
        key = 'nerau/' + str(Path(path).parent), name
        status = row['december']
        if key in selected:
            assert status == 'unmatched', key
            selected.remove(key)
            status = 'paired'
            lines = [refs[mode][key + (action,)] for mode in ('ordinary', 'race') for action in ('run', 'pass')]
            updates.append([path, row['line'], name, *lines])
        if status != 'paired':
            gaps.append((status, path, row['line'], name))
        counts[status] += 1
    assert not selected and counts == {'paired': 392, 'ordinary': 14, 'unmatched': 195}
    return updates, gaps


def options(args):
    """Select exactly one source for the ledger pair. No implicit archive discovery."""
    show_gaps = args[:1] == ['--gaps']
    paths = args[1:] if show_gaps else args
    if not paths:
        return show_gaps, [], None
    if len(paths) == 2 and paths[1].strip() and not paths[1].startswith('-'):
        if paths[0] == '--history':
            return show_gaps, [], Path(paths[1])
        if paths[0].strip() and not paths[0].startswith('-') and Path(paths[0]) != Path(paths[1]):
            return show_gaps, paths, None
    sys.exit('Usage: check_readiness.py [--gaps] [--history ARTIFACT_ROOT | ORIGINAL_LEDGER JOINED_LEDGER]')


def main(args):
    show_gaps, paths, root = options(args)
    check_studies()
    # Check the pinned history and wp11 files before loading their comparison code.
    from history import overlap

    assert contracts.digest(PACKET / 'SHA256SUMS') == CHECKSUM_LIST
    original.verify_checksums(PACKET)
    original.verify_checksums(contracts.HERE)
    original.main(overlap.ledger_paths(root) if root is not None else paths)
    with (contracts.HERE / 'declarations.tsv').open() as stream:
        table = list(csv.reader(stream, delimiter='\t'))
    assert table == contracts.joined_index()
    rows = [dict(zip(table[0], row, strict=True)) for row in table[1:]]
    updates, gaps = merge(rows, read_pair())
    with (PACKET / 'added.tsv').open() as stream:
        assert updates == list(csv.reader(stream, delimiter='\t'))
    # Historical references explain gaps but can never supply December passes.
    overlap.verify(rows, gaps, root)
    print('Two supplements verified. December 15 covers 291 top-level pairs across source snapshots.')
    print('December 14–15 cover 392 paired, 14 ordinary only and 195 unmatched declarations.')
    print('Seven study manifests and C11, C16 and restart example receipts matched. Persistent recovery remains untested.')
    source = 'original streams' if root is not None else 'saved references only'
    print(f'November comparison ({source}): 54 earlier matches, 18 with identical test files. All 209 December gaps remain.')
    if show_gaps:
        print('december\tfile\tline\ttest')
        for row in gaps:
            print(*row, sep='\t')


if __name__ == '__main__':
    main(sys.argv[1:])
