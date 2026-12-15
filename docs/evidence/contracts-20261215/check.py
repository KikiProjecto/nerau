"""Reconcile the three-package supplement against both saved December indexes."""

import csv
import sys
import tarfile
from collections import Counter
from datetime import datetime
from pathlib import Path

from framing import HERE, LONG, MODEL, check_stream, previous

SCOPE = '53936671087bb83779030669e454f3c4d42848f3d22f191cb2de71311f32e57d'
PRIOR = 'fe5e768070dc8d0c378110d8b2f18f72b203d3c839720a761f95eb86647768d6'
PACKAGES = {MODEL: 117, 'nerau/internal/render': 2, 'nerau/internal/walletstudy': 19}
MODES = ('ordinary', 'race')


def digest(path):
    return previous.sha(path.read_bytes())


def december14():
    """Compare the intake CSV with all archived test commands, even intermediate runs."""
    history = previous.ROOT / 'docs/test-readiness-20261215/test-evidence.csv'
    with history.open() as stream:
        rows = {(r['package'], r['test']): r for r in csv.DictReader(stream)}
    observed = set()
    final = {mode: set() for mode in MODES}
    with tarfile.open(previous.OLD / 'receipts.tar.gz') as archive:
        for run in previous.load(previous.OLD / 'runs.json')['runs']:
            if run['command'][1:2] != ['test']:
                continue
            raw = archive.extractfile('receipts/' + run['id'] + '.stdout').read()
            assert previous.sha(raw) == run['stdout_sha256'] and '-json' in run['command']
            events = [previous.decode(line) for line in raw.splitlines()]
            observed.update((e['Package'], e['Test'].split('/')[0]) for e in events if 'Test' in e)
            if not run['id'].startswith('final-'):
                continue
            mode = 'race' if '-race' in run['command'] else 'ordinary'
            assert run['exit'] == 0
            for line, event in enumerate(events, 1):
                if event['Action'] not in ('run', 'pass') or 'Test' not in event or '/' in event['Test']:
                    continue
                key = event['Package'], event['Test']
                assert rows[key][mode + '_run_id'] == run['id']
                assert int(rows[key][mode + '_' + event['Action'] + '_line']) == line
                if event['Action'] == 'pass':
                    final[mode].add(key)
    for mode in MODES:
        assert final[mode] == {k for k, r in rows.items() if r[mode + '_status'] == 'matched'}
    assert observed == final['ordinary'] and final['race'] <= observed
    return final


def inventory():
    with (previous.HERE / 'test-index.tsv').open() as stream:
        rows = {('nerau/' + str(Path(r['file']).parent), r['test']): r
                for r in csv.DictReader(stream, delimiter='\t')}
    assert len(rows) == 601
    with (previous.HERE / 'run-index.tsv').open() as stream:
        earlier = set()
        for r in csv.DictReader(stream, delimiter='\t'):
            spec = previous.load(previous.HERE / r['scope'])
            job = spec['runs'][r['run']] if 'runs' in spec else spec
            argv = job if isinstance(job, list) else job['argv']
            if '/usr/bin/go' in argv and argv[argv.index('/usr/bin/go') + 1] == 'test':
                earlier.update((pkg, name.split('/')[0]) for pkg, tests in job['expected_names'].items()
                               for name in tests)
    assert earlier == {k for k, r in rows.items() if r['test_file_match'] != 'unmatched'}
    return rows, earlier


def selection(spec, expected, eligible):
    assert set(expected) == PACKAGES.keys()
    assert all(names == sorted(set(names)) for names in expected.values())
    tops = {(pkg, name) for pkg, tests in expected.items() for name in tests if '/' not in name}
    assert tops == eligible and Counter(p for p, _ in tops) == PACKAGES
    assert sum(map(len, expected.values())) == spec['expected_names_per_mode'] == 1101
    assert spec['expected_declarations'] == len(tops) == 138
    assert spec['prior_test_overlap'] == spec['excluded_g01_overlap'] == 0
    assert spec['excluded_g01_package'] == 'nerau/internal/store' and 'nerau/internal/store' not in expected
    baseline = previous.load(previous.folder('operator-settings') / 'baseline-scope.json')
    assert spec['excluded_g01_names'] == baseline['excluded_g01_names'] == 2885
    assert spec['excluded_g01_stdout_sha256'] == baseline['excluded_g01_stdout_sha256']
    assert set(spec['runs']) == set(MODES)
    for mode, job in spec['runs'].items():
        args = job['argv']
        assert args[:2] == ['/usr/bin/env', '-i'] and '--unshare-net' in args and '--clearenv' in args
        for mount in ('/src', '/modules'):
            assert args[args.index(mount) - 2] == '--ro-bind'
        assert ('-race' in args) == (mode == 'race')
        assert args[args.index('CGO_ENABLED') + 1] == str(int(mode == 'race'))
        assert args[args.index('GOPROXY') + 1] == 'off' and job['expected_exit'] == 0
    return tops


def streams(spec, expected):
    note = previous.load(HERE / 'framing.json')
    assert note['scope_sha256'] == SCOPE and note['oversized_name_sha256'] == previous.sha(LONG.encode())
    assert note['checker_sha256'] == digest(HERE / 'framing.py')
    assert note['ordinary_result_sha256'] == digest(HERE / 'ordinary-result.json')
    assert (note['observed_structured'], note['expected_total']) == (1100, 1101)
    times = [spec['frozen_at_utc']]
    pairs, lines = {}, {}
    for mode in MODES:
        job = spec['runs'][mode]
        result = previous.load(HERE / job['result'])
        assert result['scope'] == 'scope.json' and result['scope_sha256'] == SCOPE and result['run'] == mode
        if mode == 'race':
            times.append(note['recorded_at_utc'])
            assert result['framing_sha256'] == digest(HERE / 'framing.json')
        times.extend((result['start_utc'], result['end_utc']))
        for key in ('available_bytes', 'tmp_free_bytes'):
            assert result['preflight'][key] > spec['launch_min_' + key]
        raw = (HERE / job['stdout']).read_bytes()
        assert result['stderr_sha256'] == digest(HERE / job['stderr']) == previous.sha(b'')
        pairs[mode] = check_stream(raw, job, result, expected)
        for i, event in enumerate(map(previous.decode, raw.splitlines()), 1):
            if 'Test' in event and '/' not in event['Test'] and event['Action'] in ('run', 'pass'):
                lines[event['Package'], event['Test'], mode, event['Action']] = str(i)
    clocks = [datetime.fromisoformat(t) for t in times]
    assert all(t.utcoffset().total_seconds() == 0 for t in clocks) and clocks == sorted(clocks)
    assert pairs['ordinary'] == pairs['race'] and len(lines) == 138 * 4
    return lines


def joined_index():
    assert digest(HERE / 'scope.json') == SCOPE and digest(previous.HERE / 'SHA256SUMS') == PRIOR
    spec = previous.load(HERE / 'scope.json')
    assert spec['head'] == previous.HEAD and spec['previous_packet_sha256'] == PRIOR
    for name, key in [('source.sha256', 'source'), ('expected.json', 'expected')]:
        assert digest(HERE / name) == spec[key + '_sha256']
    app = previous.folder('application') / 'source.sha256'
    assert digest(app) == spec['application_sha256']
    source = previous.manifest((HERE / 'source.sha256').read_bytes())
    current = previous.manifest(app.read_bytes())
    assert len(source) == 52 and source == {n: h for n, h in current.items()
        if n in ('go.mod', 'go.sum') or 'nerau/' + str(Path(n).parent) in PACKAGES}
    old = december14()
    rows, earlier = inventory()
    eligible = {k for k in rows if k[0] in PACKAGES} - earlier - old['ordinary']
    expected = previous.load(HERE / 'expected.json')
    new = selection(spec, expected, eligible)
    lines = streams(spec, expected)
    result = [['file', 'line', 'test', 'dec14', 'dec15_original', 'dec15_contracts',
               'ordinary_run', 'ordinary_pass', 'race_run', 'race_pass', 'december']]
    for (pkg, name), row in rows.items():
        key = pkg, name
        old_mode = 'paired' if key in old['race'] else 'ordinary' if key in old['ordinary'] else ''
        refs = [lines.get((pkg, name, mode, action), '') for mode in MODES for action in ('run', 'pass')]
        assert all(bool(ref) == (key in new) for ref in refs)
        union = 'paired' if key in new or key in earlier else old_mode or 'unmatched'
        result.append([row['file'], row['line'], name, old_mode, row['test_file_match'],
                       'paired' if key in new else '', *refs, union])
    assert len(new | earlier) == 273
    assert len(old['ordinary'] | earlier | new) == 388 and len(old['race'] | earlier | new) == 374
    return result


if __name__ == '__main__':
    previous.verify_checksums(HERE)
    previous.main(sys.argv[1:])
    with (HERE / 'declarations.tsv').open() as table:
        assert list(csv.reader(table, delimiter='\t')) == joined_index()
    print('Supplement verified. 138 top-level pairs and 1100 structured names per mode, plus one text-only child.')
    print('December 15 union: 273 top-level pairs. Both days: 374 paired, 14 ordinary only, 213 unmatched.')
