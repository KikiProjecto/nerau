"""Reconcile ordinary and race results by source snapshot without executing stored commands."""

import csv
import io
import sys
import tarfile
from collections import Counter
from contextlib import redirect_stdout
from datetime import datetime
from pathlib import Path

import check_current as prior
from check_current import baseline, digest, original, tsv

HERE = baseline.HERE
PACKET = original.folder('units')
SCOPE = 'e5bfcfbb2754e8c63d0b2f51fa3442a731b7ca99b27c143d0780cd0f0cb23157'
CHECKSUM_LIST = '650089d1f52a06e28e086408d30d83b71196fad5eee2430ac8cfa43cbb580997'
ARCHIVED = {'final-parsers': 17, 'final-pricing': 15, 'final-simulation': 3}
EARLIER = '2026-12-14'
TODAY = '2026-12-15'


def prior_gaps(args):
    """Keep the previous comparison and its original November denominator intact."""
    try:
        show, paths, root = baseline.options(args)
    except SystemExit:
        sys.exit('Usage: report.py [--gaps] [--history ARTIFACT_ROOT | ORIGINAL_LEDGER JOINED_LEDGER]')
    mode = 'history' if root is not None else 'ledgers' if paths else 'portable'
    checks = HERE / 'current-checks'
    original.verify_checksums(checks)
    saved = original.load(checks / 'receipt.json')
    for name, sha in saved['inputs_sha256'].items():
        assert digest(original.ROOT / name) == sha, name
    run, = [r for r in saved['runs'] if r['mode'] == mode]
    assert type(run['exit']) is int and run['exit'] == 0 and run['stderr_sha256'] == original.sha(b'')
    table = (prior.PACKET / 'gaps.tsv').read_bytes()
    expected = ('\n'.join(run['summary']) + '\n').encode() + table
    assert original.sha(expected) == run['stdout_sha256']
    with redirect_stdout(io.StringIO()) as stdout:
        prior.main(args if show else ['--gaps', *args])
    assert stdout.getvalue().encode() == expected, 'prior comparison differs'
    return run, list(csv.reader(table.decode().splitlines(), delimiter='\t'))


def inputs():
    assert digest(PACKET / 'scope.json') == SCOPE
    scope = original.load(PACKET / 'scope.json')
    for name, sha in scope['inputs_sha256'].items():
        assert digest(original.ROOT / name) == sha, name
    assert scope['head'] == original.HEAD
    assert scope['excluded_g01_package'] == 'nerau/internal/store'
    assert scope['excluded_g01_overlap'] == scope['prior_mode_overlap'] == 0
    previous = original.load(prior.PACKET / 'scope.json')
    for field in ('tools', 'toolchain', 'excluded_g01_names', 'excluded_g01_stdout_sha256',
                  'launch_min_available_bytes', 'launch_min_scratch_bytes'):
        assert scope[field] == previous[field], field
    assert digest(PACKET / 'expected.json') == scope['expected_sha256']
    assert digest(PACKET / 'source.sha256') == scope['source_sha256']
    app = original.manifest((original.folder('application') / 'source.sha256').read_bytes())
    source = original.manifest((PACKET / 'source.sha256').read_bytes())
    assert len(source) == scope['source_count'] == 100
    assert source == {p: h for p, h in app.items() if p in ('go.mod', 'go.sum')
                      or p.startswith(('internal/ai/', 'internal/exec/', 'internal/model/', 'internal/source/'))
                      or (p.startswith(('internal/config/', 'internal/store/')) and not p.endswith('_test.go'))}
    for name, sha in source.items():
        path = original.ROOT / name
        assert not path.is_symlink() and digest(path) == sha, name
    expected = original.load(PACKET / 'expected.json')
    assert set(scope['runs']) == set(expected) == {'ordinary', 'race'}
    assert all(scope['excluded_g01_package'] not in group for group in expected.values())
    return scope, expected, source


def line_refs(raw, stream):
    """Index already validated events including children. Orders can differ across modes."""
    starts, pairs = {}, {}
    for line, event in enumerate(map(original.decode, raw.splitlines()), 1):
        if 'Test' not in event or event['Action'] not in ('run', 'pass'):
            continue
        key = event['Package'], event['Test']
        if event['Action'] == 'run':
            assert key not in starts and key not in pairs
            starts[key] = str(line)
        else:
            assert key in starts
            pairs[key] = (stream, starts.pop(key), str(line))
    assert not starts
    return pairs


def archived_pairs():
    from wp11.check import named_passes

    pairs = {}
    with tarfile.open(original.OLD / 'receipts.tar.gz', 'r:gz') as archive:
        for run in original.load(original.OLD / 'runs.json')['runs']:
            name = run['id']
            if name not in ARCHIVED:
                continue
            assert type(run['exit']) is int and run['exit'] == 0 and '-race' not in run['command']
            assert run['start_utc'][:10] == run['end_utc'][:10] == EARLIER
            baseline.timeline(run['start_utc'], run['end_utc'])
            assert run['source_manifest_sha256'] == digest(original.OLD / 'source.sha256')
            raw = archive.extractfile(f'receipts/{name}.stdout').read()
            err = archive.extractfile(f'receipts/{name}.stderr').read()
            assert original.sha(raw) == run['stdout_sha256']
            assert not err and original.sha(err) == run['stderr_sha256']
            start, end = (datetime.fromisoformat(run[k]) for k in ('start_utc', 'end_utc'))
            for event in map(original.decode, raw.splitlines()):
                assert event['Time'].endswith('Z') and start <= datetime.fromisoformat(event['Time']) <= end
            named_passes([raw], ARCHIVED[name], packages=set(run['packages']))
            refs = line_refs(raw, name)
            assert not pairs.keys() & refs.keys()
            pairs.update(refs)
    assert Counter(label for label, _, _ in pairs.values()) == ARCHIVED
    return pairs


def read_mode(mode, scope, names, result, raw, err):
    job = scope['runs'][mode]
    args = job['argv']
    assert ('-race' in args) == (mode == 'race')
    assert args[args.index('CGO_ENABLED') + 1] == str(int(mode == 'race'))
    assert '--unshare-net' in args and '--clearenv' in args and '-p=1' in args
    assert args[:2] == ['/usr/bin/env', '-i'] and '-mod=readonly' in args
    for mount in ('/src', '/modules'):
        assert args[args.index(mount) - 2] == '--ro-bind'
    for key, value in {'GOPROXY': 'off', 'GOTELEMETRY': 'off', 'GOMAXPROCS': '2',
                       'GOMEMLIMIT': '512MiB', 'GOCACHE': '/scratch/cache'}.items():
        assert args[args.index(key) + 1] == value
    assert result['run'] == mode and result['scope_sha256'] == SCOPE
    assert result['start_utc'][:10] == result['end_utc'][:10] == TODAY
    assert result['source_sha256'] == scope['source_sha256']
    assert type(result['exit']) is int and result['exit'] == job['expected_exit'] == 0
    assert original.sha(raw) == result['stdout_sha256']
    assert not err and original.sha(err) == result['stderr_sha256']
    for key in ('available_bytes', 'scratch_bytes'):
        assert result['preflight'][key] > scope['launch_min_' + key]
    matched, _ = original.test_events(raw, dict(job, expected_names=names), result)
    assert len(matched) == job['expected_names_count']
    assert sum('/' not in name for _, name in matched) == job['expected_declarations']
    refs = line_refs(raw, job['stdout'])
    assert refs.keys() == matched
    return refs


def read_modes(scope, expected):
    refs = {}
    times = [scope['frozen_at_utc']]
    for mode in ('ordinary', 'race'):
        job = scope['runs'][mode]
        result = original.load(PACKET / job['result'])
        times.extend([result['start_utc'], result['end_utc']])
        refs[mode] = read_mode(mode, scope, expected[mode], result,
                               (PACKET / job['stdout']).read_bytes(), (PACKET / job['stderr']).read_bytes())
    baseline.timeline(*times)
    return refs


def join(gaps, refs, earlier, source):
    """Keep the original ordinary stream for each cross-date pair and record each child."""
    ordinary, race = refs['ordinary'], refs['race']
    assert not ordinary.keys() & earlier.keys()
    assert ordinary.keys() | earlier.keys() == race.keys()
    assert (len(earlier), len(ordinary), len(race)) == (35, 16, 51)
    top = {(pkg, name) for pkg, name in race if '/' not in name}
    assert len(top) == 16
    assert len(gaps) == 207 and gaps[0] == ['december', 'file', 'line', 'test']
    assert len({(Path(f).parent, name) for _, f, _, name in gaps[1:]}) == len(gaps) - 1
    archived = original.manifest((original.OLD / 'source.sha256').read_bytes())
    matched = [['file', 'line', 'test', 'ordinary_date', 'ordinary_stream', 'ordinary_run',
                'ordinary_pass', 'race_stream', 'race_run', 'race_pass']]
    remaining = [gaps[0]]
    for status, file, line, name in gaps[1:]:
        key = 'nerau/' + str(Path(file).parent), name
        if key not in top:
            assert status == 'unmatched'
            remaining.append([status, file, line, name])
            continue
        top.remove(key)
        assert digest(original.ROOT / file) == source[file]
        assert int(line) > 0
        assert (original.ROOT / file).read_text().splitlines()[int(line) - 1].startswith('func ' + name + '(')
        if key in earlier:
            assert status == 'ordinary' and archived[file] == source[file]
            date, pairs = EARLIER, earlier
        else:
            assert status == 'unmatched'
            date, pairs = TODAY, ordinary
        for child in sorted(k for k in race if (k[0], k[1].split('/')[0]) == key):
            assert child in pairs
            assert pairs[child][0] in (ARCHIVED if date == EARLIER else ('ordinary.stdout',))
            assert race[child][0] == 'race.stdout'
            matched.append([file, line, child[1], date, *pairs[child], *race[child]])
    assert not top and len(matched) == 52 and len(remaining) == 191
    return matched, remaining


def check_tables(gaps, refs, earlier, source):
    added, remaining = join(gaps, refs, earlier, source)
    for name, rows in [('added.tsv', added), ('gaps.tsv', remaining)]:
        assert (PACKET / name).read_bytes() == tsv(rows).encode(), name
    return remaining


def check_history(remaining):
    """Preserve every older match and the unpaired process helper in the December list."""
    with (HERE / 'history/overlap.tsv').open() as stream:
        history = [r for r in csv.DictReader(stream, delimiter='\t') if r['december'] == 'unmatched'
                   and (r['v1_ordinary'] != '-' or r['v2_ordinary'] != '-')]
    keys = {(r['file'], r['line'], r['test']) for r in history}
    assert len(keys) == len(history) == 54 and sum(r['v2_test_file'] == 'same' for r in history) == 18
    gaps = {(f, line, name) for status, f, line, name in remaining[1:] if status == 'unmatched'}
    assert len(gaps) == len(remaining) - 1 and keys <= gaps
    assert ('cmd/nerau-paper/main_linux_test.go', '538', 'TestPaperCLIV2Child') in gaps - keys
    assert Counter(str(Path(f).parent) for f, _, _ in gaps) == {
        'cmd/nerau-paper': 7, 'internal/exec': 74, 'internal/paperjournal': 27,
        'internal/source': 21, 'internal/store': 61,
    }
    return len(keys)


def previous_names(mode):
    """Count only structured passes from successful, already verified December 15 selections."""
    with (original.HERE / 'run-index.tsv').open() as stream:
        paths = [original.HERE / r['stdout'] for r in csv.DictReader(stream, delimiter='\t')
                 if r['exit'] == '0' and r['run'].split('-')[-1] == mode]
    assert len(paths) == len(original.SELECTIONS)
    paths.extend(folder / (mode + '.stdout') for folder in (baseline.contracts.HERE, baseline.PACKET, prior.PACKET))
    # The corrected settings selection is a subset of the integrated selection.
    names = {(e['Package'], e['Test']) for path in paths for e in map(original.decode, path.read_bytes().splitlines())
             if e['Action'] == 'pass' and 'Test' in e}
    assert len(names) == 1750
    return names


def coverage(gaps, remaining, refs):
    """Join on package and declaration. Compare same-day and two-day evidence independently."""
    previous_day, previous_same, counts = prior.coverage(gaps)
    earlier = previous_names('ordinary')
    assert earlier == previous_names('race')
    assert earlier.isdisjoint(refs['ordinary']) and earlier.isdisjoint(refs['race'])
    names = {mode: earlier.union(refs[mode]) for mode in prior.MODES}
    top = {mode: {(pkg, name) for pkg, name in values if '/' not in name} for mode, values in names.items()}
    day = top['ordinary'] & top['race']
    cross = top['race'] - day
    assert len(day) == previous_day + 2 and len(cross) == counts['ordinary'] == 14
    with (baseline.contracts.HERE / 'declarations.tsv').open() as stream:
        index = {('nerau/' + str(Path(r['file']).parent), r['test']): r
                 for r in csv.DictReader(stream, delimiter='\t')}
    assert len(index) == 601 and (day | cross) <= index.keys()
    assert cross == {k for k, r in index.items() if r['december'] == 'ordinary'}
    same = sum(index[k]['dec15_original'] != 'earlier' for k in day)
    assert same == previous_same + 2
    ordinary = top['ordinary'] | {k for k, r in index.items() if r['dec14']}
    race = top['race'] | {k for k, r in index.items() if r['dec14'] == 'paired'}
    assert ordinary == race and len(race) == counts['paired'] + 16
    assert remaining == [gaps[0], *[['unmatched', r['file'], r['line'], r['test']]
                                   for k, r in index.items() if k not in race]]
    return len(day), same, len(cross), len(ordinary), len(names['ordinary']), len(names['race'])


def main(args):
    scope, expected, source = inputs()
    assert digest(PACKET / 'SHA256SUMS') == CHECKSUM_LIST
    original.verify_checksums(PACKET)
    run, gaps = prior_gaps(args)
    refs = read_modes(scope, expected)
    remaining = check_tables(gaps, refs, archived_pairs(), source)
    historical = check_history(remaining)
    day, same, cross, paired, ordinary_names, race_names = coverage(gaps, remaining, refs)
    missing = len(remaining) - 1
    evidence = 'original streams' if run['mode'] == 'history' else 'saved references only'
    print('Verified the saved December results without executing recorded commands.')
    print(run['summary'][1])
    print(f'December 15 covers {day} pairs across snapshots. {same} match current test files.')
    print(f'December 15 structured names include {ordinary_names} ordinary and {race_names} race passes.')
    print(f'December 14–15 cover {paired} paired declarations of {paired + missing}, including {cross} '
          f'cross-date pairs. No single-mode results remain. {missing} declarations are unmatched.')
    print(f'November comparison ({evidence}) found {historical} earlier pairs among the {missing} remaining gaps.')
    if args[:1] == ['--gaps']:
        print(tsv(remaining), end='')


if __name__ == '__main__':
    main(sys.argv[1:])
