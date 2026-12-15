"""Audit the saved December 15 receipts. Never execute their recorded commands."""

import csv
import difflib
import hashlib
import json
import math
import re
import sys
import tarfile
from collections import Counter, defaultdict
from datetime import datetime
from pathlib import Path

if not __debug__:
    sys.exit('Run without -O. Verification requires assertions.')

HERE = Path(__file__).resolve().parent
EVIDENCE = HERE.parent
ROOT = EVIDENCE.parents[1]
OLD = EVIDENCE / 'offline-20261214'
PACKETS = ('operator-settings', 'paper-recovery', 'listener', 'market', 'combined',
           'paper-cli', 'position', 'resolution', 'application', 'wallet-study', 'study-edges')
SELECTIONS = {'corrected': 265, 'integrated': 306, 'paper': 21, 'listener': 47,
              'market': 33, 'position': 33, 'resolution': 136}
REGRESSIONS = {'retry': ('corrected', 4), 'bounds-before': ('integrated', 5),
               'listener-before': ('listener', 5), 'market-before': ('market', 6),
               'peak-before': ('position', 1), 'resolution-before': ('resolution', 12)}
HEAD = 'be4582d3589692989b5e17496e05db65007d41fb'


def folder(name):
    return EVIDENCE / (name + '-20261215')


def sha(data):
    return hashlib.sha256(data).hexdigest()


def unique_fields(pairs):
    fields = dict(pairs)
    assert len(fields) == len(pairs), 'duplicate JSON field'
    return fields


def finite_number(raw):
    value = float(raw)
    assert math.isfinite(value), 'nonfinite JSON number'
    return value


def decode(raw):
    return json.loads(raw, object_pairs_hook=unique_fields,
                      parse_float=finite_number, parse_constant=finite_number)


def load(path):
    return decode(path.read_bytes())


def manifest(raw):
    result = {}
    for line in raw.decode().splitlines():
        digest, name = line.split('  ', 1)
        name = name.removeprefix('./')  # The December 14 manifest used ./.
        assert name not in result and re.fullmatch('[0-9a-f]{64}', digest), name
        result[name] = digest
    return result


def verify_checksums(directory, extra=()):
    entries = manifest((directory / 'SHA256SUMS').read_bytes())
    assert not directory.is_symlink() and not (directory / 'SHA256SUMS').is_symlink()
    assert not any(p.is_symlink() for p in directory.rglob('*')), directory
    files = {str(p.relative_to(directory)) for p in directory.rglob('*')
             if p.is_file() and p != directory / 'SHA256SUMS' and '__pycache__' not in p.parts}
    assert set(entries) == files | set(extra), directory
    for path, digest in entries.items():
        target = directory / path
        assert not target.is_symlink() and sha(target.read_bytes()) == digest, path


def verify_sources():
    with tarfile.open(HERE / 'review.tar.gz', 'r:gz') as archive:
        members = archive.getmembers()
        assert len(members) == 38 and all(item.isfile() for item in members)
        data = {item.name: archive.extractfile(item).read() for item in members}
        assert len(data) == len(members)
    assert manifest(data.pop('SHA256SUMS')) == {p: sha(v) for p, v in data.items()}
    intake = manifest(data['intake/input.sha256'])
    before = manifest((OLD / 'source.sha256').read_bytes())
    final = manifest((folder('application') / 'source.sha256').read_bytes())
    assert len(intake) == 283 and len(before) == 161 and len(final) == 168
    assert before.items() <= intake.items() and before.keys() <= final.keys()
    paths = {str(p.relative_to(ROOT)) for p in ROOT.rglob('*')
             if (p.suffix in ('.go', '.sql') or p.name in ('go.mod', 'go.sum'))
             and '.git' not in p.parts and p.is_file() and not p.is_symlink()}
    assert paths == final.keys(), 'The checkout source set changed'
    for name, digest in final.items():
        assert sha((ROOT / name).read_bytes()) == digest, name
    with (HERE / 'source-delta.tsv').open() as stream:
        delta = list(csv.reader(stream, delimiter='\t'))[1:]
    assert delta == [[n, before.get(n, 'new'), h] for n, h in sorted(final.items())
                     if before.get(n) != h] and len(delta) == 28
    variants = set()
    snapshots = {}
    for path in [OLD / 'source.sha256', *(p for key in PACKETS for p in folder(key).glob('*.sha256'))]:
        files = manifest(path.read_bytes())
        assert before.keys() <= files.keys() <= final.keys(), path
        for name, digest in files.items():
            if final[name] != digest:
                key = f'prior/{digest}/{name}'
                assert sha(data[key]) == digest, name
                variants.add(key)
        snapshots[sha(path.read_bytes())] = files
    assert variants == {n for n in data if n.startswith('prior/')} and len(variants) == 30
    assert len(snapshots) == 14  # Includes the intake and deduplicates repeated manifests.
    patch = []
    for name, digest, _ in delta:
        old = b'' if digest == 'new' else data[f'prior/{digest}/{name}']
        new = (ROOT / name).read_bytes()
        patch.extend(difflib.unified_diff(old.decode().splitlines(True), new.decode().splitlines(True),
                                          '/dev/null' if digest == 'new' else 'a/' + name, 'b/' + name))
    assert ''.join(patch).encode() == data['review/source.patch'], 'review patch differs from source delta'
    for name in ('README.md', 'PROGRESS.md'):
        assert sha(data['intake/' + name]) == intake[name]
    return before, snapshots


def verify_ledger(paths):
    index = load(ROOT / 'docs/next-phases-20261215/acceptance.json')
    rows = index['rows']
    keys = [r['row_key'] for r in rows]
    assert len(rows) == len(set(keys)) == 205
    assert [r['ordinal'] for r in rows] == list(range(1, 206))
    assert Counter(k.split(':')[0] for k in keys) == {
        'stages': 23, 'named_record_rows': 29, 'mandatory_case_rows': 78,
        'local_control_rows': 54, 'auth_r2': 21}

    def canonical(value):
        return sha(json.dumps(value, sort_keys=True, ensure_ascii=False, separators=(',', ':')).encode())

    assert canonical(keys) == index['ordered_row_keys_sha256']
    plan = ROOT / 'docs/technical-completion-plan-20261129.md'
    assert sha(plan.read_bytes()) == index['inputs_sha256'][plan.name]
    if not paths:
        return '205 indexed keys checked. Original ledgers omitted from this invocation.'
    original, joined = map(Path, paths)
    for path, key in ((original, 'acceptance-ledger-r2.json'),
                      (joined, 'acceptance-ledger-r2-g01-joined-20261129.json')):
        assert sha(path.read_bytes()) == index['inputs_sha256'][key], path
    join = load(joined)
    source = load(original)['rows']
    assert sha(original.read_bytes()) == join['parent_ledger']['sha256']
    assert len(source) == join['unique_original_row_count'] == len(rows)
    preserved = join['preserved_rows']
    assert preserved['all_original_fields_and_nested_historical_rows_retained'] is True
    assert all(preserved[k] == 0 for k in ('row_additions', 'row_deletions', 'row_owner_or_effect_changes', 'new_row_verdicts'))
    assert canonical(keys) == preserved['ordered_row_keys_sha256']
    assert canonical(source) == index['complete_rows_sha256'] == preserved['complete205rows_including_nested_history_sha256']
    indexed = {'dependencies', 'expected', 'fixture', 'required_effect', 'source', 'expected_effect',
               'expected_result', 'input_or_fault', 'contract_source', 'domain'}
    for actual, row in zip(source, rows, strict=True):
        assert (actual['row_key'], actual['status'], canonical(actual)) == (
            row['row_key'], row['status'], row['row_sha256']), row['ordinal']
        assert indexed & actual.keys() == indexed & row.keys(), row['ordinal']
        for key in indexed & actual.keys():
            assert canonical(actual[key]) == canonical(row[key]), (row['ordinal'], key)
    return '205 originals matched by order, key, status and full-row hash against the join and index.'


def test_events(out, job, result):
    expected = job['expected_names']
    argv = job['argv']
    assert argv[argv.index('/usr/bin/go') + 1] == 'test'
    assert '-count=1' in argv and '-json' in argv and '-vet=off' in argv
    assert {'nerau' + p[1:] for p in argv if p.startswith('./')} == expected.keys()
    names = {(p, name) for p, tests in expected.items() for name in tests}
    assert len(names) == sum(map(len, expected.values()))
    selector = argv[argv.index('-run') + 1]
    tops = {n for _, n in names if '/' not in n}
    alternatives = '|'.join(sorted(tops))
    assert selector == f'^({alternatives})$' or (len(tops) == 1 and selector == f'^{alternatives}$')
    assert all((p, n.split('/')[0]) in names for p, n in names)
    # Packages may interleave. Attribute output only while its owner is active.
    status = 'pass' if result['exit'] == 0 else 'fail'
    start, end = (datetime.fromisoformat(result[k + '_utc']) for k in ('start', 'end'))
    last = {}
    active, finished = set(), set()
    output = defaultdict(list)
    for event in map(decode, out.splitlines()):
        pkg, action = event['Package'], event['Action']
        assert pkg in expected
        when = datetime.fromisoformat(event['Time'])
        assert event['Time'].endswith('Z') and last.get(pkg, start) <= when <= end
        last[pkg] = when
        test = event.get('Test')
        key = (pkg, test)
        if 'Test' in event:
            assert key in names and (pkg, None) in active, key
            if '/' in test:
                assert (pkg, test.split('/')[0]) in active, key
        assert ('Output' in event) == (action == 'output')
        if action == 'output':
            assert key in active and isinstance(event['Output'], str), key
            output[key].append(event['Output'])
        elif action == ('run' if test else 'start'):
            assert key not in active and key not in finished, key
            active.add(key)
        else:
            assert key in active and action == status, key
            assert type(event['Elapsed']) in (int, float) and event['Elapsed'] >= 0
            active.remove(key)
            if test is None:
                assert not any(p == pkg for p, _ in active), pkg
            finished.add(key)
    assert not active and finished == names | {(p, None) for p in expected}, result['run']
    return names, {k: ''.join(v) for k, v in output.items()}


def paper_children(output):
    source = (ROOT / 'cmd/nerau-paper/main_linux_test.go').read_text()
    literals = re.findall(r'^\s*"(valid|refusal)":\s+\{(.*)\},$', source, re.M)
    fixtures = {label: json.loads('[' + raw + ']') for label, raw in literals}
    preflight = dict(re.findall(r'^\s*"(CREDENTIAL_\w+)":\s+(".*"),$', source, re.M))
    # The lost-output tests and the ordinary round trips each own their own
    # reconcile and resume receipts. Identical totals cannot substitute for them.
    expected = {'TestPaperCLIV2BoundaryIsolation': [('missing', None, False), ('invalid', None, False)]}
    for label, test in [('valid', 'TestPaperCLIV2OrderedFixture'),
                        ('refusal', 'TestPaperCLIV2FirstRefusalFreshProcess')]:
        recovery = [('forbidden', label, False), ('forbidden', label, True)]
        expected[test] = [(label, label, True), *recovery]
        expected['TestPaperCLIV2LostOutputRecoversWithoutCollecting/' + label] = recovery
    receipts = []
    for (pkg, test), text in output.items():
        if 'fixture=' not in text:
            continue
        assert pkg == 'nerau/cmd/nerau-paper' and test in expected, test
        found = re.findall(r'fixture=(\w+) exit=(\d+) stdout=(\{.*?\})\s+stderr_hex= counters=(\{.*?\})', text)
        assert len(found) == text.count('fixture=')
        receipts.extend(zip(found, expected.pop(test), strict=True))
    assert not expected and len(receipts) == 12
    pids = set()
    for (mode, code, raw, counts), (wanted, label, ack) in receipts:
        report, calls = decode(raw), decode(counts)
        assert mode == wanted and report['durable_ack'] is ack
        assert code == '20' and report['result'] == 'HOLD' and report['action_allowed'] is False
        assert all(type(calls[k]) is int for k in ('loader', 'collector', 'HTTP'))
        assert calls['HTTP'] == 0 and calls['collector_kind'] == 'INJECTED_RECORD_ONLY'
        assert calls['loader'] == int(mode != 'forbidden') and calls['collector'] == int(mode in fixtures)
        assert type(calls['pid']) is int and calls['pid'] > 0
        pids.add(calls['pid'])
        if mode in ('missing', 'invalid'):
            # v2CLIPreflightStable omits execution metadata. Check it separately.
            assert report.pop('measurement_mode') == 'LOCAL_OFFLINE'
            times = report.pop('elapsed_us')
            assert set(times) == {'credential_preflight', 'input_parse', 'total_before_output'}
            assert all(type(t) is int and t >= 0 for t in times.values())
            assert report == json.loads(json.loads(preflight['CREDENTIAL_' + mode.upper()]))
            continue
        inp, record, journal, head, state = fixtures[label]
        assert json.loads(inp)[2] == report['run_id'] and report['observations'] == [json.loads(record)]
        assert report['input_digest'] == json.loads(journal.splitlines()[0])[7][0]
        assert report['journal_bytes_sha256'] == sha(journal.encode())
        assert report['journal_head_digest'] == head and report['state_digest'] == state
        assert report['observed_status'] == json.loads(record)[1] and report['reason_codes'] == json.loads(record)[2]
        assert report['cash_lamports'] is None and report['source_bytes_verified'] is False
        assert report['measurement_mode'] == ('LOCAL_OFFLINE' if mode == 'forbidden' else 'SYNTHETIC_CAPTURE_FIXTURE')
        assert report['state_available'] is True and report['source_bytes_retained'] is False
        assert report['durability_status'] == ('SYNC_CONFIRMED_CURRENT_PROCESS' if ack else 'NOT_ESTABLISHED_READ_ONLY')
        assert report['receipt_scope'] == ('DURABLE_PAPER_RECEIPT' if ack else 'MODEL_VALIDATION_ONLY')
    assert len(pids) == 12


def read_runs(before, snapshots):
    """Join by packet and explicit scope. A repeated output name is not a second receipt."""
    runs, scopes, exits = {}, {}, Counter()
    tools = load(folder('application') / 'application-scope.json')['tools']
    excluded = load(folder('operator-settings') / 'baseline-scope.json')['excluded_g01_stdout_sha256']
    for packet in PACKETS:
        directory = folder(packet)
        names = set()
        for path in sorted(directory.glob('*-scope.json')):
            tag = path.name.removesuffix('-scope.json')
            spec = load(path)
            scopes[packet, tag] = spec
            if 'head' in spec:
                assert spec['head'] == HEAD, path
            go_scope = 'manifest' not in spec
            if go_scope:
                assert spec['tools'] == tools and spec['excluded_g01_overlap'] == 0, path
                source = spec.get('input_manifest_sha256', spec.get('source_sha256'))
                local = tag if 'changed' in spec else 'source'
                assert sha((directory / (local + '.sha256')).read_bytes()) == source, path
                if 'changed' in spec:
                    assert spec['baseline'] == '../offline-20261214/source.sha256'
                    assert spec['excluded_g01_names'] == 2885 and spec['excluded_g01_stdout_sha256'] == excluded
                    changes = {n for n, h in snapshots[source].items() if before.get(n) != h}
                    assert sorted(spec['changed']) == sorted(changes), path
            else:
                source = spec['manifest']
            assert source in snapshots, path
            frozen = datetime.fromisoformat(spec['frozen_at_utc'])
            for name, job in spec.get('runs', {tag: spec}).items():
                assert re.fullmatch('[a-z-]+', name), path
                if isinstance(job, list):  # The two build batches store argument arrays directly.
                    job = {'argv': job, 'expected_exit': 0}
                argv = job['argv']
                assert argv[:2] == ['/usr/bin/env', '-i'] and '--unshare-net' in argv, name
                if go_scope:
                    mounted = {'combined': 'market', 'application': 'resolution'}.get(tag, tag)
                    assert argv[argv.index('/src') - 1].endswith('/' + mounted), name
                    assert all(argv[argv.index(dest) - 2] == '--ro-bind' for dest in ('/src', '/modules')), name
                    assert argv[argv.index('GOPROXY') + 1] == 'off' and './...' not in argv
                    if name.endswith('format'):
                        prior = before if packet != 'application' else manifest((folder('combined') / 'source.sha256').read_bytes())
                        changed = {n for n, h in snapshots[source].items() if prior.get(n) != h}
                        args = argv[argv.index('/usr/bin/gofmt') + 1:]
                        assert args[0] == '-l' and sorted(args[1:]) == sorted(changed), name
                    elif name.endswith('vet'):
                        targets = {'combined': {'./internal/source', './cmd/nerau-paper'},
                                   'application': {'./internal/pipeline', './internal/source'}}
                        assert argv[argv.index('/usr/bin/go') + 1] == 'vet'
                        assert {a for a in argv if a.startswith('./')} == targets[packet]
                else:
                    assert '--clearenv' in argv
                if (packet, tag, name) == ('operator-settings', 'corrected', 'build'):
                    assert '-trimpath' in argv
                    continue
                assert name not in names, (path, name)
                names.add(name)
                result = load(directory / (name + '-result.json'))
                if 'changed' in spec:
                    assert result['scope'] == path.name and result['run'] == name, name
                    assert job['stdout'] == name + '.stdout' and job['stderr'] == name + '.stderr'
                start, end = (datetime.fromisoformat(result[k + '_utc']) for k in ('start', 'end'))
                assert frozen <= start <= end and all(t.utcoffset().total_seconds() == 0 for t in (frozen, start, end)), name
                out, err = ((directory / (name + '.' + s)).read_bytes() for s in ('stdout', 'stderr'))
                assert (sha(out), sha(err)) == (result['stdout_sha256'], result['stderr_sha256']), name
                if tag == 'baseline':
                    assert name == 'before' and job['expected_exit'] == 1 and result['exit'] == 124
                    assert '480s' in argv and (end - start).total_seconds() >= 480 and not out and not err
                else:
                    assert result['exit'] == job['expected_exit'], name
                if go_scope:
                    assert not err and (job.get('expected_names') or not out), name
                assert type(result['exit']) is int
                exits[result['exit']] += 1
                runs[packet, name] = (tag, job, result, out, err)
        for suffix in ('-result.json', '.stdout', '.stderr'):
            assert names == {p.name.removesuffix(suffix) for p in directory.glob('*' + suffix)}, directory
    assert len(scopes) == 22 and len(runs) == 46
    assert exits == {0: 33, 1: 7, 20: 3, 30: 2, 124: 1}, exits
    return scopes, runs


def run_rows(scopes, runs):
    rows = []
    for (packet, name), (tag, job, result, _, _) in runs.items():
        spec = scopes[packet, tag]
        source = next(spec[k] for k in ('input_manifest_sha256', 'source_sha256', 'manifest') if k in spec)
        prefix = '../' + folder(packet).name + '/'
        rows.append([result['start_utc'], result['end_utc'], name, str(job['expected_exit']),
                     str(result['exit']), source, prefix + tag + '-scope.json', prefix + name + '-result.json',
                     prefix + name + '.stdout', prefix + name + '.stderr'])
    return [['start_utc', 'end_utc', 'run', 'expected_exit', 'exit', 'manifest_sha256', 'scope',
             'result', 'stdout', 'stderr'], *sorted(rows)]


def verify_tests(scopes, runs, snapshots):
    passed, failed, images = {}, {}, {}
    baseline = scopes['operator-settings', 'baseline']
    retry = scopes['operator-settings', 'retry']
    assert baseline['input_manifest_sha256'] == retry['input_manifest_sha256']
    assert baseline['runs']['before']['expected_names'] == retry['runs']['before-retry']['expected_names']
    for (packet, name), (tag, job, result, out, _) in runs.items():
        if not job.get('expected_names') or tag == 'baseline':
            continue
        names, output = test_events(out, job, result)
        race = '-race' in job['argv']
        if tag in REGRESSIONS:
            assert not race and result['exit'] == 1 and tag not in failed
            failed[tag] = names, result['end_utc']
            continue
        assert result['exit'] == 0 and race == name.endswith('race')
        assert len(names) == SELECTIONS[tag] and (tag, race) not in passed, name
        if tag == 'paper':
            paper_children(output)
        passed[tag, race] = names
        images[tag] = snapshots[scopes[packet, tag]['input_manifest_sha256']]
    assert failed.keys() == REGRESSIONS.keys()
    for original, (fixed, count) in REGRESSIONS.items():
        names, end = failed[original]
        assert len(names) == count and names <= passed[fixed, False], original
        target = next(spec for (_, tag), spec in scopes.items() if tag == fixed)
        assert datetime.fromisoformat(end) < datetime.fromisoformat(target['frozen_at_utc'])
    for tag in SELECTIONS:
        assert passed[tag, False] == passed[tag, True], tag
    assert passed['corrected', False] < passed['integrated', False]
    names = set.union(*passed.values())
    top = {(p, n) for p, n in names if '/' not in n}
    assert len(names) == 576 and len(top) == 135
    return {k: [tag for tag in SELECTIONS if k in passed[tag, False]] for k in top}, images


def declaration_rows(tests, images):
    """Index the checkout separately from the December 14 CSV, preserving all gaps."""
    history = ROOT / 'docs/test-readiness-20261215/test-evidence.csv'
    with history.open() as stream:
        prior = {(r['package'], r['test']) for r in csv.DictReader(stream)}
    current, same = set(), set()
    rows = [['file', 'line', 'test', 'at_intake', 'ordinary_and_race_scopes', 'test_file_match']]
    for path in sorted(ROOT.rglob('*_test.go')):
        name = str(path.relative_to(ROOT))
        digest = sha(path.read_bytes())
        for line, text in enumerate(path.read_text().splitlines(), 1):
            found = re.match(r'^func (Test\w+)\(', text)
            if not found:
                continue
            key = ('nerau/' + str(Path(name).parent), found[1])
            assert key not in current, key
            current.add(key)
            tags = tests.get(key, [])
            if any(images[t][name] == digest for t in tags):
                same.add(key)
            state = 'current' if key in same else 'earlier' if tags else 'unmatched'
            rows.append([name, str(line), key[1], 'yes' if key in prior else 'no', ','.join(tags), state])
    assert len(prior) == 573 and len(current) == 601 and prior <= current and tests.keys() <= current
    assert current - prior <= same and len(same) == 132
    assert tests.keys() - same == {('nerau/internal/source', 'TestListenerSession' + suffix) for suffix in (
        'ReleasesCancellationOnEveryDisconnect', 'MessageLimitIncludesFragments', 'CancellationClosesQuietRead')}
    return rows


def verify_builds(scopes, runs):
    expected = (OLD / 'self-test.json').read_bytes()
    binaries = {}
    paths = {}

    def check_mount(argv, target, digest):
        executable = '/' + target
        i = argv.index(executable)
        assert argv[i - 2:i] == ['--ro-bind', paths[digest]]
        start = argv.index('--clearenv') + 1
        assert argv[start:start + 3] == ['--chdir', '/', executable]

    for packet, build, scenario in [('operator-settings', 'build', 'compiled'),
                                    ('combined', 'cli-builds', 'scenario'),
                                    ('application', 'app-build', 'scenario')]:
        tag, job, result, _, _ = runs[packet, build]
        spec = scopes[packet, tag]
        assert job['argv'][job['argv'].index('/usr/bin/go') + 1] == 'build'
        if packet == 'operator-settings':
            assert tag == 'integrated' and '-trimpath' not in job['argv']
        source = spec.get('input_manifest_sha256', spec.get('source_sha256'))
        outputs = result['binaries'] if packet == 'combined' else {'nerau': result['binary_sha256']}
        argv = job['argv']
        assert set(outputs) == {Path(arg).name for arg in argv if arg.startswith('./cmd/')}
        scratch = Path(argv[argv.index('/scratch') - 1])
        dest = argv[argv.index('-o') + 1]
        for target, digest in outputs.items():
            assert re.fullmatch('[0-9a-f]{64}', digest) and digest not in binaries
            binaries[digest] = (packet, target, source, datetime.fromisoformat(result['end_utc']))
            path = scratch / Path(dest).relative_to('/scratch')
            paths[digest] = str(path / target if dest.endswith('/') else path)
        _, command, receipt, out, err = runs[packet, scenario]
        assert command['argv'][-2:] == ['/nerau', 'self-test'] and command['manifest'] == source
        assert command['sha256'] == receipt['binary_sha256'] == outputs['nerau']
        check_mount(command['argv'], 'nerau', command['sha256'])
        assert binaries[outputs['nerau']][3] <= datetime.fromisoformat(command['frozen_at_utc'])
        assert sha(expected) == command['expected_stdout_sha256'] and out == expected
        assert re.fullmatch(rb'[0-9/ :]+INFO pipeline starting wallets=3 workers=1 chain=solana\n', err)
    assert len(binaries) == 4
    for packet, origin, app in [('paper-cli', 'combined', 'nerau-paper'), ('wallet-study', 'application', 'nerau'),
                                ('study-edges', 'application', 'nerau')]:
        spec = scopes[packet, packet]
        owner, target, source, built = binaries[spec['binary_sha256']]
        assert (owner, target, source) == (origin, app, spec['manifest'])
        assert built <= datetime.fromisoformat(spec['frozen_at_utc'])
        pids = set()
        for name in spec['runs']:
            _, job, receipt, _, _ = runs[packet, name]
            assert receipt['binary_sha256'] == spec['binary_sha256']
            check_mount(job['argv'], app, receipt['binary_sha256'])
            assert receipt['launcher_pid'] > 0 and receipt['launcher_pid'] not in pids
            pids.add(receipt['launcher_pid'])


def verify_paper(spec, runs):
    directory = folder('paper-cli')
    fixture = ROOT / 'internal/paperjournal/journal_linux_test.go'
    assert spec['fixture'] == str(fixture.relative_to(ROOT)) and spec['filesystem'] == 'tmpfs'
    assert sha(fixture.read_bytes()) == spec['fixture_sha256']
    literals = dict(re.findall(rb'^const (literalInput|literalJournal) = `([^`]+)`', fixture.read_bytes(), re.M))
    inp, full = (directory / 'input.json').read_bytes(), (directory / 'completed.jsonl').read_bytes()
    assert inp == literals[b'literalInput'] and sha(inp) == spec['input_sha256']
    assert full == literals[b'literalJournal'] and sha(full) == spec['literal_journal_sha256']
    frames = full.splitlines(keepends=True)
    assert [decode(f)[6] for f in frames] == ['PAPER_OPEN', 'PAPER_BUY', 'PAPER_SELL', 'PAPER_CLOSE']
    initial = {'closed': None, 'open': frames[0] + frames[1], 'torn': full[:-1],
               'mismatch': full.replace(b'"-600"', b'"-601"', 1)}
    expected_order = ['closed-new'] + [case + '-' + mode for case in initial for mode in ('reconcile', 'resume')]
    assert list(spec['runs']) == expected_order
    last_end = datetime.fromisoformat(spec['frozen_at_utc'])
    for case, data in initial.items():
        if data is not None:
            assert data == (directory / (case + '.initial.jsonl')).read_bytes()
        for name in (n for n in expected_order if n.startswith(case + '-')):
            _, job, receipt, out, err = runs['paper-cli', name]
            assert not err and len(out.splitlines()) == 1 and job['case'] == case, name
            assert last_end <= datetime.fromisoformat(receipt['start_utc'])
            last_end = datetime.fromisoformat(receipt['end_utc'])
            assert receipt['input_sha256'] == sha(inp)
            assert job['before_sha256'] == (None if data is None else sha(data)), name
            mode = name.split('-')[1]
            argv = job['argv']
            readonly = mode == 'reconcile'
            assert argv[argv.index('/data') - 2] == ('--ro-bind' if readonly else '--bind')
            assert Path(argv[argv.index('/data') - 1]).name == case
            assert argv[argv.index('/input.json') - 2] == '--ro-bind'
            action = ['reconcile'] if readonly else ['run', '--' + mode]
            assert argv[argv.index('--chdir') + 3:] == action + ['--input', '/input.json', '--journal-dir', '/data/paper-contract-001']
            if not readonly and case in ('closed', 'open'):
                data = full
            assert sha(data) == job['after_sha256'] == receipt['after_sha256'], name
            report = decode(out)
            assert report['action_allowed'] is False and report['measurement_mode'] == 'LOCAL_OFFLINE'
            assert receipt['exit'] == {'PASS': 0, 'HOLD': 20, 'FAIL': 30}[report['result']]
            times = report.pop('elapsed_us')
            assert all(type(t) is int and t >= 0 for t in times.values())
            stages = {'input_parse', 'journal_open_replay', 'total_before_output'}
            if case in ('open', 'closed'):
                if not readonly:
                    stages.add('decision_journal_completion')
                assert report['durable_ack'] is (not readonly)
                assert report['journal_bytes_sha256'] == sha(data)
                assert report['input_digest'] == decode(frames[0])[7][0]
                assert [report['state_digest'], report['journal_head_digest']] == decode(data.splitlines()[-1])[8:]
                amounts = [report[k] for k in ('cash_lamports', 'network_fees_lamports', 'realized_paper_pnl_lamports')]
                assert amounts == (['9400', '200', '-600'] if data == full else ['8900', '100', '0'])
                observations = report.pop('observations')
                assert [o['observation_id'] for o in observations] == [v[0] for v in decode(inp)[4]]
                assert all(o['network'] == 'SYNTHETIC_NO_NETWORK' for o in observations)
            else:
                assert report['state_available'] is False and report['durable_ack'] is False
                assert report['reason_codes'] == ['TORN_TAIL' if case == 'torn' else 'LOG_SEMANTIC_MISMATCH']
            assert set(times) == stages and report == job['expected_fields'], name


def verify_study(spec, runs):
    directory = folder('wallet-study') / 'fixtures'
    hashes = {p.name: sha(p.read_bytes()) for p in directory.iterdir()}
    assert len(hashes) == 11 and hashes == spec['inputs']
    doc = load(directory / 'manifest.json')
    policy = load(directory / 'policy.json')
    assert policy['synthetic'] is True and policy['study_id'] == doc['study_id']
    assert [policy[k] for k in ('minimum_resolved', 'win_numerator', 'win_denominator')] == ['30', '7', '10']
    admissions = {a['wallet']: a for a in policy['admissions']}
    assert len(admissions) == len(policy['admissions']) == 6
    for ref in [doc['policy'], *doc['captures'], *doc['candidates']]:
        assert hashes[ref['path']] == ref['sha256']
    wrong = load(directory / 'wrong-digest.json')
    assert wrong == dict(doc, captures=[{'path': 'capture.json', 'sha256': 'f' * 64}])
    assert set(spec['runs']) == {'screen', 'changed'}
    for name, target in [('screen', 'manifest.json'), ('changed', 'wrong-digest.json')]:
        _, job, result, out, err = runs['wallet-study', name]
        assert job['argv'][job['argv'].index('/study') - 2] == '--ro-bind'
        assert job['argv'][-3:] == ['wallet-study', '--manifest', '/study/' + target]
        assert result['after_inputs'] == hashes
        if name == 'changed':
            assert result['exit'] == 1 and out == job['expected_stdout'].encode() == b''
            assert job['expected_error'] == 'wallet-study: evidence unavailable or changed'
            assert re.fullmatch(r'[0-9/ :]+ERROR fatal err="' + re.escape(job['expected_error']) + r'"\n', err.decode())
        else:
            assert not err and result['exit'] == 0
            study = decode(out)
            assert study['schema'] == 'nerau-wallet-study-report-v1'
            checks = job['expected_wallets']
            assert [study[k] for k in ('wallet_count', 'qualified', 'unqualified', 'unknown')] == job['expected_counts'] == ['7', '1', '4', '2']
    assert study['manifest_sha256'] == hashes['manifest.json'] and study['policy_sha256'] == hashes['policy.json']
    reports = study['reports']
    assert [r['wallet'] for r in reports] == sorted(checks) and len(checks) == 7
    assert {v['label'] + '.json' for v in checks.values()} == {v['path'] for v in doc['candidates']}
    assert Counter(r['status'] for r in reports) == {'qualified': 1, 'unqualified': 4, 'unknown': 2}
    for record in [study, *reports]:
        assert record['synthetic'] is True and record['study_id'] == doc['study_id']
        assert all(record[k] is False for k in ('activation_eligible', 'live_chain_authenticated', 'paper_review_eligible'))
    for report in reports:
        expected = checks[report['wallet']]
        label = expected['label']
        assert hashes[label + '.json'] == report['evidence_sha256']
        candidate = load(directory / (label + '.json'))
        assert candidate['wallet'] == report['wallet'] and candidate['synthetic'] is True
        assert candidate['capture_sha256'] == report['capture_sha256'] == hashes['capture.json']
        assert all(report[k] == policy[k] for k in ('policy_id', 'window_start', 'active_start', 'cutoff', 'frozen_at'))
        if label == 'unadmitted':
            assert report['wallet'] not in admissions
        else:
            admission = admissions[report['wallet']]
            assert all(admission[k] == report[k] for k in ('evidence_sha256', 'capture_sha256'))
        assert all(report[k] == expected[k] for k in ('status', 'wins', 'resolved', 'open', 'evidence_sha256')), label
        criteria = {v['name']: v['state'] for v in report['criteria']}
        net = expected['period_net']
        known = label not in ('gap', 'unadmitted')
        assert len(report['criteria']) == 5 and criteria == {
            'admitted_complete_reconstruction': 'pass' if known else 'unknown',
            'minimum_resolved': expected['minimum_resolved'], 'closed_rate': expected['closed_rate'],
            'positive_period_net': ('pass' if int(net) > 0 else 'fail') if known else 'unknown',
            'active_finalized_swap': 'pass' if known else 'unknown'}, label
        assert report['period_net_realized_gross_basis_minus_current_expenses'] == {
            'numerator': net, 'denominator': '1' if net else ''}, label
        assert report['counts_complete'] is known
        if label == 'partial':
            episode, = report['episodes']
            assert episode['gross_basis_remaining'] == {'numerator': '60', 'denominator': '1'}
            assert episode['raw_remaining'] == '2' and episode['net_lamports'] == '' and net == '7'
        elif label == 'flat':
            episode, = report['episodes']
            assert episode['net_lamports'] == net == '-5' and report['losses'] == '1'
        elif label == 'gap':
            assert 'coverage_gaps' in report['reasons'] and report['wallet_costs_lamports'] == ''
        elif label == 'unadmitted':
            assert 'no_independent_policy_admission' in report['reasons']
        else:
            wins, closed = int(report['wins']), int(report['resolved'])
            assert int(net) == 2 * wins - (closed - wins)
            assert (report['status'] == 'qualified') == (closed >= 30 and wins * 10 >= 7 * closed)


def check_edge_report(spec, name, out):
    """Compare one C19 historical report to the predeclared per-wallet expectations."""
    directory = folder('study-edges') / 'fixtures'
    job = spec['runs'][name]
    hashes = spec['inputs']
    manifest_name = name + '-manifest.json'
    doc = load(directory / manifest_name)
    policy = load(directory / (name + '-policy.json'))
    refs = [doc['policy'], *doc['captures'], *doc['candidates']]
    assert len({ref['path'] for ref in refs}) == len(refs)
    assert all(hashes[ref['path']] == ref['sha256'] for ref in refs)
    assert doc['policy']['path'] == name + '-policy.json'
    capture, = doc['captures']
    assert capture['path'] == name + '-capture.json'
    assert policy['synthetic'] is True and policy['study_id'] == doc['study_id']
    assert [policy[k] for k in ('minimum_resolved', 'win_numerator', 'win_denominator')] == ['30', '7', '10']
    admissions = {a['wallet']: a for a in policy['admissions']}
    expected = job['expected_wallets']
    assert len(admissions) == len(policy['admissions']) == len(expected) and admissions.keys() == expected.keys()
    assert {v['label'] + '.json' for v in expected.values()} == {r['path'] for r in doc['candidates']}
    study = decode(out)
    assert study['schema'] == 'nerau-wallet-study-report-v1'
    assert study['manifest_sha256'] == hashes[manifest_name] and study['policy_sha256'] == doc['policy']['sha256']
    reports = study['reports']
    assert [r['wallet'] for r in reports] == sorted(expected)
    statuses = Counter(r['status'] for r in reports)
    counts = ['qualified', 'unqualified', 'unknown']
    assert [study[k] for k in ['wallet_count', *counts]] == job['expected_counts']
    assert job['expected_counts'] == [str(len(reports)), *(str(statuses[k]) for k in counts)]
    for record in [study, *reports]:
        assert record['synthetic'] is True and record['study_id'] == doc['study_id']
        assert all(record[k] is False for k in ('activation_eligible', 'live_chain_authenticated', 'paper_review_eligible'))
    for report in reports:
        wallet = report['wallet']
        want = expected[wallet]
        label = want['label']
        candidate = load(directory / (label + '.json'))
        assert candidate['wallet'] == wallet and candidate['synthetic'] is True
        assert candidate['capture_sha256'] == report['capture_sha256'] == capture['sha256']
        assert report['evidence_sha256'] == hashes[label + '.json']
        assert all(admissions[wallet][k] == report[k] for k in ('evidence_sha256', 'capture_sha256', 'review_reference'))
        assert all(report[k] == policy[k] for k in ('policy_id', 'window_start', 'active_start', 'cutoff', 'frozen_at'))
        assert report['captured_at'] == candidate['captured_at'] and report['declared_coverage'] == candidate['coverage']
        assert report['counts_complete'] is want['counts_complete']
        fields = ('status', 'started', 'resolved', 'wins', 'losses', 'open', 'reasons', 'failed_attempts')
        assert all(report[k] == want[k] for k in fields), label
        assert report['wallet_costs_lamports'] == want['costs'] and report['failed_costs_lamports'] == want['failed_costs'], label
        assert report['duplicate_events'] == want['duplicates'] and report['liquidation_value_lamports'] == ''
        assert [c['name'] for c in report['criteria']] == spec['criteria_order']
        assert [c['state'] for c in report['criteria']] == want['criteria'], label
        period = report['period_net_realized_gross_basis_minus_current_expenses']
        assert [period['numerator'], period['denominator']] == want['period'], label
        assert len(report['episodes']) == int(want['started'])
        last = report['episodes'][-1]
        disposed, remaining = last['disposed_gross_basis'], last['gross_basis_remaining']
        assert [last['status'], last['raw_remaining'], disposed['numerator'], disposed['denominator'],
                remaining['numerator'], remaining['denominator'], last['net_lamports']] == want['last_episode'], label


def verify_study_edges(spec, runs):
    packet = folder('study-edges')
    directory = packet / 'fixtures'
    inputs = {f.name: sha(f.read_bytes()) for f in directory.iterdir()}
    assert len(inputs) == 17 and inputs == spec['inputs']
    assert spec['delta_sha256'] == sha((HERE / 'source-delta.tsv').read_bytes())
    assert spec['profile_sha256'] == sha((ROOT / 'docs/wallet-study-v1-profile-20261127.md').read_bytes())
    assert spec['row'] in load(ROOT / 'docs/next-phases-20261215/acceptance.json')['rows']
    assert spec['row']['row_key'] == 'stages:L_LEARNING'
    assert list(spec['runs']) == ['edges', 'correction']
    assert spec['runs']['edges']['expected_counts'] == ['10', '4', '3', '3']
    assert spec['runs']['correction']['expected_counts'] == ['1', '0', '1', '0']
    previous = datetime.fromisoformat(spec['frozen_at_utc'])
    for name in spec['runs']:
        _, job, result, out, err = runs['study-edges', name]
        argv = job['argv']
        assert argv[argv.index('/study') - 2] == '--ro-bind'
        assert argv[-3:] == ['wallet-study', '--manifest', f'/study/{name}-manifest.json']
        assert result['scope_sha256'] == sha((packet / 'study-edges-scope.json').read_bytes())
        assert result['after_inputs'] == inputs and not err and result['exit'] == 0
        assert previous <= datetime.fromisoformat(result['start_utc'])
        previous = datetime.fromisoformat(result['end_utc'])
        check_edge_report(spec, name, out)

    # The historical screen permits evidence known by capture. All seven
    # boundary cases have only 29 completed pairs before the final sale.
    policy = load(directory / 'edges-policy.json')
    active, cutoff = policy['active_start'], policy['cutoff']
    assert (active, cutoff) == ('2026-11-20T00:33:55.773903Z', '2026-11-27T00:33:55.773903Z')
    clocks = {
        'before': ('2026-11-20T00:33:55.773902Z', active), 'at': (active, active),
        'after': ('2026-11-20T00:33:55.773904Z', '2026-11-20T00:33:55.773904Z'),
        'backfilled': (active, '2026-11-27T00:33:55.773904Z'),
        'after-capture': (active, '2026-11-27T01:00:00.000001Z'),
        'inside': ('2026-11-27T00:33:55.773902Z', cutoff), 'at-cutoff': (cutoff, cutoff),
    }
    for label, times in clocks.items():
        candidate = load(directory / (label + '.json'))
        events = candidate['events']
        assert len(events) == 60 and all(e['time'] == '2026-11-19T00:00:00Z' for e in events[:-1])
        assert all((e['kind'], e['token_raw'], e['cost_lamports']) ==
                   ('sell' if i % 2 else 'buy', '1', '0') for i, e in enumerate(events))
        assert (events[-1]['time'], events[-1]['available_at']) == times
        assert events[-1]['kind'] == 'sell' and candidate['captured_at'] == '2026-11-27T01:00:00Z'
    history = load(directory / 'backfilled.json')['events']
    at = datetime.fromisoformat(cutoff)
    visible = [e for e in history if datetime.fromisoformat(e['time']) < at
               and datetime.fromisoformat(e['available_at']) <= at]
    assert visible == history[:-1] and sum(e['kind'] == 'sell' for e in visible) == 29
    assert sum(int(e['token_raw']) * (1 if e['kind'] == 'buy' else -1) for e in visible) == 1

    # Prove the corrected input concerns the same fee, including its duplicate.
    prior, corrected = (load(directory / f'fee-{label}.json') for label in ('unknown', 'corrected'))
    assert prior['wallet'] == corrected['wallet'] and prior['capture_sha256'] != corrected['capture_sha256']
    assert prior['events'][:2] == corrected['events'][:2]
    for candidate in (prior, corrected):
        assert len(candidate['events']) == 4 and candidate['events'][2] == candidate['events'][3]
    old = prior['events'][2]
    assert old['kind'] == 'failed' and old['cost_state'] == 'unknown' and old['cost_lamports'] == ''
    assert corrected['events'][2] == dict(old, cost_state='known', cost_lamports='3', native_delta_lamports='-3')


def main(paths):
    if len(paths) not in (0, 2):
        sys.exit('Usage: python3 -B verify.py [ORIGINAL_LEDGER JOINED_LEDGER]')
    packets = [OLD, *map(folder, PACKETS)]
    extra = ['../' + p.name + '/SHA256SUMS' for p in packets]
    extra.extend(['../../next-phases-20261215/acceptance.json', '../../test-readiness-20261215/test-evidence.csv'])
    verify_checksums(HERE, extra)
    for packet in packets:
        verify_checksums(packet)
    before, snapshots = verify_sources()
    ledger = verify_ledger(paths)
    scopes, runs = read_runs(before, snapshots)
    with (HERE / 'run-index.tsv').open() as stream:
        assert list(csv.reader(stream, delimiter='\t')) == run_rows(scopes, runs)
    tests, images = verify_tests(scopes, runs, snapshots)
    with (HERE / 'test-index.tsv').open() as stream:
        assert list(csv.reader(stream, delimiter='\t')) == declaration_rows(tests, images)
    verify_builds(scopes, runs)
    verify_paper(scopes['paper-cli', 'paper-cli'], runs)
    verify_study(scopes['wallet-study', 'wallet-study'], runs)
    verify_study_edges(scopes['study-edges', 'study-edges'], runs)
    print('Saved evidence verified. No recorded command executed.')
    print(ledger)
    print('14 source manifests including intake, 28 changed paths, 168 current inputs.')
    print('22 scopes, 46 results. Preserved timeout and six failing selections. Corrected-settings build unrun.')
    print('576 unique names in both modes across snapshots. 135 top-level, 132 matching current test files.')
    print('Three self-tests, 24 V2 child receipts, nine paper runs and four wallet-study runs matched.')
    print('Backfilled fixture: 29 sales visible by cutoff, 30 in the historical reconstruction.')


if __name__ == '__main__':
    main(sys.argv[1:])
