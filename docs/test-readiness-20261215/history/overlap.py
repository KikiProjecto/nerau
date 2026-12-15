"""Join the two November paper selections to the December declaration index, read only."""

import csv
import hashlib
import json
import re
from collections import Counter
from pathlib import Path

from wp11 import check as wp11

HERE = Path(__file__).resolve().parent
LEDGERS = 'fixed-provider-auth-integration-r2-20261128'
V1 = 'paper-journal-acceptance-20261128'
V2 = 'helius-v2-offline-implementation-20261129'
MODES = ('ordinary', 'race')
V2_STREAM = {wp11.TESTS[tag]: str(i) for i, tag in enumerate(('S', 'J', 'C'))}
SKIP = 'TestPaperJournalPJ29FilesystemRefusal/foreign-uid'
OLD = ('nerau/cmd/nerau-paper', 'TestPaperCLIPartialCaptureErrorStaysUnknownHold')
HEADER = ['package', 'test', 'file', 'line', 'december', 'controls',
          'v1_ordinary', 'v1_race', 'v1_test_file', 'v2_ordinary', 'v2_race', 'v2_test_file', 'skipped_child']


def ledger_paths(root):
    return [root / LEDGERS / name for name in ('acceptance-ledger-r2.json',
                                                'acceptance-ledger-r2-g01-joined-20261129.json')]


def stream_lines(streams, count, skips=(), packages=wp11.PACKAGES):
    """Validate every event first, then retain the package and both top-level line numbers."""
    wp11.named_passes(streams, count, skips, packages)
    runs, passed, skipped = {}, {}, {}
    for number, raw in enumerate(streams):
        for line, event in enumerate(map(json.loads, raw.splitlines()), 1):
            name = event.get('Test', '')
            if not name:
                continue
            key = event['Package'], name
            if event['Action'] == 'skip':
                skipped[key] = line
            elif '/' not in name:
                if event['Action'] == 'run':
                    runs[key] = number, line
                elif event['Action'] == 'pass':
                    start_stream, start = runs.pop(key)
                    assert number == start_stream and key not in passed
                    passed[key] = f'{number}:{start}-{line}'
    assert not runs
    return passed, skipped


def extract(root, index, selectors):
    """Read the digest-bound offline streams and their receipts, never the prior HTTP response."""
    ledger = ledger_paths(root)[0]
    original = json.loads(wp11.checked(ledger, index['inputs_sha256'][ledger.name]))
    for row in original['rows'][130:184]:
        assert selectors[row['row_key']] == row['evidence']['selectors']
    prior = json.loads(wp11.checked(root / V1 / 'final-readback.json',
                                   original['source_bindings']['offline_readback']['sha256']))
    assert prior['manifest_sha256'] == wp11.V1
    v1 = wp11.packet(root / V1, 'evidence-manifest.json', wp11.V1, 135)
    v2 = wp11.packet(root / V2, 'freeze-manifest.json', wp11.V2, 109)
    assert v2['parent_R2_manifest_sha256'] == wp11.POLICY

    def reader(folder, manifest):
        hashes = {e['path']: e['sha256'] for e in manifest.get('files', manifest.get('entries'))}

        def read(name):
            return json.loads(wp11.checked(root / folder / name, hashes[name]))
        return read

    first, second = reader(V1, v1), reader(V2, v2)
    bindings = second('candidate-bindings.json')['files']
    assert prior['source_hashes'] == {f: b['base_sha256'] for f, b in bindings.items()}
    sources = {'v1': prior['source_hashes'], 'v2': {f: b['sha256'] for f, b in bindings.items()}}
    for version, folder in [('v1', 'baseline'), ('v2', 'candidate')]:
        for name, digest in sources[version].items():
            wp11.checked(root / V2 / folder / name, digest)
    traces = {'v1': {}, 'v2': {}}
    for mode in MODES:
        receipt = first(f'final-{mode}.receipt.json')
        assert receipt['exit_code'] == 0 and ('-race' in receipt['command']) == (mode == 'race')
        raw = wp11.checked(root / V1 / f'final-{mode}.log', receipt['log_sha256'])
        lines, skipped = stream_lines([raw], 529, [SKIP])
        assert skipped == {('nerau/internal/paperjournal', SKIP): 1776}
        traces['v1'][mode] = lines

        receipt = second(f'logs/{mode}-candidate-v1.json')
        assert receipt['mode'] == mode and len(receipt['results']) == 3
        streams = []
        for i, job in enumerate(receipt['results']):
            assert job['exit'] == 0 and job['six_source_sha256'] == sources['v2']
            assert ('-race' in job['argv']) == (mode == 'race')
            prefix = f'logs/{mode}-candidate-v1-{i}'
            streams.append(wp11.checked(root / V2 / (prefix + '.stdout.jsonl'), job['stdout_sha256']))
            assert wp11.checked(root / V2 / (prefix + '.stderr'), job['stderr_sha256']) == b''
        traces['v2'][mode], _ = stream_lines(streams, 132)
    return sources, traces


def projected(table):
    """Recover only the historical references from the portable table. Recompute the other fields."""
    assert table[0] == HEADER
    rows = [dict(zip(HEADER, row, strict=True)) for row in table[1:]]
    return {v: {m: {(r['package'], r['test']): r[v + '_' + m] for r in rows if r[v + '_' + m] != '-'}
                for m in MODES} for v in ('v1', 'v2')}


def comparison(rows, gaps, selectors, sources, traces):
    tests = set(wp11.TESTS.values())
    files = tests | {f.replace('_test.go', '.go') for f in tests}
    current = {f: hashlib.sha256((wp11.ROOT / f).read_bytes()).hexdigest() for f in files}
    for version, expected in [('v1', files), ('v2', {wp11.TESTS['C']})]:
        assert sources[version].keys() == files
        assert {f for f in files if sources[version][f] != current[f]} == expected
        assert traces[version]['ordinary'].keys() == traces[version]['race'].keys()

    missing = {(file, line, name): status for status, file, line, name in gaps}
    assert len(missing) == len(gaps) == 209
    local = {('nerau/' + str(Path(r['file']).parent), r['test']): (r['file'], r['line'])
             for r in rows if r['file'] in tests}
    v1, v2 = (set(traces[v]['ordinary']) for v in ('v1', 'v2'))
    assert (len(local), len(v1), len(v2), len(v1 & v2)) == (64, 46, 24, 8)
    assert (v1 | v2) - local.keys() == {OLD}
    selected = {}
    for control, names in selectors.items():
        for name in names:
            if name.startswith('Test'):
                key, = [k for k in local if k[1] == name]
                assert key in v1
                selected.setdefault(key, []).append(control.split(':')[1])
    assert len(selected) == 39

    result = [HEADER]
    unmatched, hits = set(), set()
    for key in sorted(local.keys() | v1 | v2):
        pkg, name = key
        file, line = local.get(key, ('-', '-'))
        status = missing.get((file, line, name), 'paired') if key in local else 'absent'
        if status == 'unmatched':
            unmatched.add(key)
            if key in v1 | v2:
                hits.add(key)
        cells = [pkg, name, file, line, status, ','.join(selected.get(key, [])) or '-']
        for version in ('v1', 'v2'):
            if key not in traces[version]['ordinary']:
                cells.extend(['-'] * 3)
                continue
            for mode in MODES:
                ref = traces[version][mode][key]
                match = re.fullmatch(r'([012]):([1-9]\d*)-([1-9]\d*)', ref)
                assert match and int(match[2]) < int(match[3]), key
                assert match[1] == ('0' if version == 'v1' else V2_STREAM[file])
                cells.append(ref)
            cells.append('absent' if file == '-' else 'same' if sources[version][file] == current[file] else 'changed')
        cells.append(SKIP + '@1776/1776' if key == ('nerau/internal/paperjournal', SKIP.split('/')[0]) else '-')
        result.append(cells)
    assert unmatched - hits == {('nerau/cmd/nerau-paper', name) for name in
                                ('TestPaperCLIPartialCaptureErrorWithholdsState', 'TestPaperCLIV2Child')}
    assert Counter(p for p, _ in hits) == {'nerau/internal/paperjournal': 27, 'nerau/internal/source': 21,
                                           'nerau/cmd/nerau-paper': 6}
    assert (len(hits & (v1 - v2)), len(hits & (v2 - v1)), len(hits & v1 & v2)) == (35, 12, 7)
    assert len(hits & selected.keys()) == 37
    assert sum(r[4] == 'unmatched' and r[11] == 'same' for r in result) == 18
    return result


def verify(rows, gaps, root=None):
    index = json.loads(wp11.checked(wp11.ROOT / 'docs/next-phases-20261215/acceptance.json', wp11.INDEX))
    selectors, _ = wp11.local_controls(index)
    sources = json.loads((HERE / 'sources.json').read_bytes())
    with (HERE / 'overlap.tsv').open() as stream:
        table = list(csv.reader(stream, delimiter='\t'))
    traces = projected(table)
    if root is not None:
        assert extract(root, index, selectors) == (sources, traces), 'November stream or source mismatch'
    assert table == comparison(rows, gaps, selectors, sources, traces)
