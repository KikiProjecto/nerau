"""Compare the dated portfolio map with saved source. No Go or SQL execution."""

import hashlib
import json
import re
import sys
from pathlib import Path

if not __debug__:
    sys.exit('Run without -O. Verification requires assertions.')

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
SOURCE = '4d45660174a478f1f121d34aca61ed33cc9c329942993904cfc182974ede5700'
INDEX = '47bc370bfa94b7899ccc3b4fa4c3d7fa3db065fa870b4be333135e06153b93e1'
# Frozen descriptions, parent hashes and claim limits. Calls and bindings are derived below.
CONTEXT = '97514f29c3633e39c488a5fd053bf2b4787d1b5a1c28a736756a4708087f7541'
WRITERS = (
    ('createIntentTx', 'nerau_order_journal', ('snapshot', 'projection')),
    ('saveJournal', 'nerau_order_journal', ('snapshot',)),
    ('RecordEvidence', 'nerau_order_conflicts', ('claim',)),
    ('admitBuyTx', 'nerau_buy_admissions', ('binding',)),
    ('ApplyOutcome', 'trades', ('usd_quote',)),
    ('ApplyOutcome', 'positions', ('entry_usd_quote',)),
    ('SaveTrade', 'trades', ('usd_quote',)),
    ('OpenPosition', 'positions', ('entry_usd_quote',)),
)
MEMBERS = set('''NewPostgres NewBalanceReader NewSolanaBuilder NewRPCVerifier NewJitoExecutor
    settings Settings LookupSettings UpdateSetting Positions OpenPosition ClosePosition
    UpdatePositionPeak UpdatePositionQuantity RealizedPnL PnL SaveTrade Buy Sell Balance
    Reconcile OperatorSettings SimulatedPortfolio Stats ProcessStats CreateIntent AdmitBuy
    ClaimBuyPreparation Prepare FenceBeforeSend RequireReconciliation RecordEvidence ApplyOutcome
    ReadBuyAuthorization AdmissionSnapshot RecoveryInventory OpenOrderJournal MigrateOrderJournal
    MigrateBuyAdmission createIntentTx admitBuyTx attemptFlatten attemptExit'''.split())
FUNCTION = re.compile(r'^func (?:\([^)]*\) )?(\w+)\(')
WRITER = re.compile(r'\b(?:INSERT INTO (?:nerau_order_journal|nerau_order_conflicts|nerau_buy_admissions|'
                    r'trades|positions)\s*\(|UPDATE nerau_order_journal SET snapshot=)', re.I)


def checked(path, expected):
    assert not path.is_symlink() and path.is_file(), path
    raw = path.read_bytes()
    assert hashlib.sha256(raw).hexdigest() == expected, path
    return raw


def unique(pairs):
    obj = dict(pairs)
    assert len(obj) == len(pairs), 'duplicate inventory field'
    return obj


def invalid_number(value):
    raise ValueError(f'inventory requires integer line numbers, got {value}')


def inventory(raw=None):
    if raw is None:
        raw = (HERE / 'inventory.json').read_bytes()
    return json.loads(raw, object_pairs_hook=unique, parse_float=invalid_number, parse_constant=invalid_number)


def source_files():
    manifest = checked(ROOT / 'docs/evidence/application-20261215/source.sha256', SOURCE)
    rows = [row.split('  ', 1) for row in manifest.decode().splitlines()]
    files = {name: digest for digest, name in rows}
    assert len(files) == len(rows) == 168
    paths = {str(p.relative_to(ROOT)) for tree in ('cmd', 'internal') for p in (ROOT / tree).rglob('*')
             if p.suffix in ('.go', '.sql')} | {'go.mod', 'go.sum'}
    return load_sources(files, paths)


def load_sources(files, paths):
    assert paths == files.keys(), 'source set changed'
    code = {}
    for name, digest in files.items():
        raw = checked(ROOT / name, digest)
        if name.endswith('.go') and not name.endswith('_test.go'):
            code[name] = raw.decode().splitlines()
    assert len(code) == 73
    return files, code


def scan(code):
    """Lexical locations for the particular source style in this manifest."""
    calls, writes = {}, set()
    for path, lines in code.items():
        caller = None
        for line, text in enumerate(lines, 1):
            if text.lstrip().startswith('//'):
                continue
            function = FUNCTION.match(text)
            if function:
                caller = function[1]
            if WRITER.search(text):
                writes.add((path, caller, line))
            if not function and re.search(r'\bsaveJournal\(', text):
                calls.setdefault(path, {}).setdefault(caller, {}).setdefault('saveJournal', []).append(line)
            for member in re.findall(r'\.(\w+)\s*\(', text):
                if member in MEMBERS:
                    calls.setdefault(path, {}).setdefault(caller, {}).setdefault(member, []).append(line)
    return calls, writes


def check_bindings(row, lines):
    # Match only the two source forms in this snapshot. Never search into a later call.
    start = row['sql_line']
    assert type(start) is int and type(row['bind_line']) is int and 1 <= start <= len(lines)
    source = '\n'.join(lines[start - 1:])
    if row['group'] == 'P0':
        pattern = r'[ \t]*const q = `([^`]+)`\n[^\n]*?p\.pool\.Exec\(ctx, q, '
    else:
        pattern = r'[^`\n]*?tx\.(?:Exec|QueryRow)\(ctx, `([^`]+)`, '
    call = re.match(pattern, source)
    assert call and start + call[0].count('\n') == row['bind_line'], row['id']
    sql = call[1]
    # Scalars, one-field conversions and a single equality comparison are the only arguments here.
    argument = r'[\w.]+(?:\([\w.]+\)| == [\w.]+)?'
    match = re.match(fr'({argument}(?:,\s*{argument})*)\)(?=\n|\.Scan\(|; err )', source[call.end():])
    assert match, row['id']
    args = [arg.strip() for arg in match[1].split(',')]
    assert {int(n) for n in re.findall(r'\$(\d+)', sql)} == set(range(1, len(args) + 1)), row['id']
    if sql.startswith('INSERT'):
        insert = re.match(r'INSERT INTO (\w+)\s*\(([^)]+)\)\s*VALUES\s*\(([^)]+)\)', sql)
        assert insert, row['id']
        table, columns, params = insert.groups()
        bindings = unique(list(zip((c.strip() for c in columns.split(',')),
                                   (v.strip().split('::')[0] for v in params.split(',')), strict=True)))
    else:
        assert sql.startswith('UPDATE nerau_order_journal SET snapshot=$1,')
        table, bindings = 'nerau_order_journal', {'snapshot': '$1'}
    for target, value in zip(row['columns'], row['arguments'], strict=True):
        relation, column = target.split('.')
        assert relation == table and column in bindings, row['id']
        param = bindings[column]
        assert re.fullmatch(r'\$[1-9]\d*', param), row['id']
        assert value == f'{param}={args[int(param[1:]) - 1]}', row['id']


def check_map(data, code):
    calls, writes = scan(code)
    assert calls == data['calls'], 'missing or misplaced caller'
    rows = data['writers']
    assert [r['id'] for r in rows] == [f'W{i}' for i in range(1, 9)]
    assert len(writes) == 8 and writes == {(r['file'], r['method'], r['sql_line']) for r in rows}
    callers = {}
    for group in calls.values():
        for caller, methods in group.items():
            for method in methods:
                callers.setdefault(method, set()).add(caller)
    for i, (row, (method, table, columns)) in enumerate(zip(rows, WRITERS, strict=True)):
        assert set(row) == set('id group file sql_line bind_line method columns arguments payload via'.split())
        assert row['method'] == method and row['columns'] == [f'{table}.{c}' for c in columns], row['id']
        assert row['group'] == ('P1' if i < 6 else 'P0')
        assert row['payload'] == ('local' if i < 4 else 'driver')
        check_bindings(row, code[row['file']])
        dispatch = []
        for caller in callers[method]:
            if caller in ('admitBuyTx', 'attemptExit', 'attemptFlatten'):
                dispatch.extend(f'{parent}/{caller}' for parent in callers[caller])
            else:
                dispatch.append(caller)
        assert sorted(dispatch) == sorted(row['via']), row['id']
    return sum(len(lines) for group in calls.values() for methods in group.values() for lines in methods.values())


def check_limits(data):
    context = {k: v for k, v in data.items() if k not in ('writers', 'calls')}
    encoded = json.dumps(context, sort_keys=True, separators=(',', ':')).encode()
    assert hashlib.sha256(encoded).hexdigest() == CONTEXT, 'changed scope, sources or claim limits'
    assert data['source_manifest_sha256'] == SOURCE
    claim = data['claim']
    assert all(claim[k] is None for k in ('selected', 'target', 'observed_dispatch', 'selected_codec'))
    assert data['observed_principals'] is None and claim['history'] == 'UNKNOWN'
    assert all(claim[k] is False for k in ('typed_only_requires_upstream_raw_capture',
               'new_capture_authorized', 'G06_closed', 'full_readiness'))
    assert claim['original_bytes_or_duplicate_origin_requires_pre_normalization_evidence'] is True
    assert claim['conditional_on_origin_or_import'] == ['E2', 'E3.raw', 'N1', 'N2']
    assert claim['required_for_either_path'] == ['E1', 'E3.dispatch', 'E4', 'E5', 'N3', 'N4', 'N5']
    assert list(data['principal_groups']) == [f'P{i}' for i in range(5)]
    assert list(data['domains']) == [f'D{i}' for i in range(6)]
    assert data['domains']['D2'].startswith('JSON payload bytes')
    assert data['domains']['D3'] == 'Selected encoded JSONB parameter only'
    assert data['parameter_cases'] == {'non_null_text': 'D2', 'non_null_binary': '0x01 + D2', 'SQL_NULL': None}


def check_guide(data, text):
    """Keep both the human dispatch table and the original case expectations in sync."""
    writers = [line for line in text.splitlines() if re.match(r'^\| W\d+ \|', line)]
    for row, line in zip(data['writers'], writers, strict=True):
        site = f"{Path(row['file']).name}:{row['sql_line']}/{row['bind_line']}"
        cells = [row['id'], row['group'], f'`{site}`']
        for field in ('columns', 'arguments', 'via'):
            cells.append(', '.join(f'`{item}`' for item in row[field]))
        assert line == '| ' + ' | '.join(cells) + ' |', row['id']

    index = json.loads(checked(ROOT / 'docs/next-phases-20261215/acceptance.json', INDEX))
    rows = index['rows'][88:96] + index['rows'][107:130]
    cases = [line for line in text.splitlines() if re.match(r'^\| [DAC]\d+ \|', line)]
    for row, line in zip(rows, cases, strict=True):
        key, expected, experiment = line.split('|')[1:-1]
        assert row['row_key'] == 'mandatory_case_rows:' + key.strip() and experiment.strip(), row['ordinal']
        assert expected.strip() == row['expected'] and row['status'] == 'OPEN_UNACCEPTED_SEMANTIC_V2_ROW'
    return len(cases)


def history(data, files, packet, review, pgtype):
    old = {name: checked(packet / name, data['parents'][name])
           for name in ('inventory.json', 'inventory.md', 'source-bindings.json', 'readback.json')}
    report = checked(review, data['parents']['review.md'])
    assert all(f'G06-DOC-{n}'.encode() in report for n in (1, 2, 3))
    readback = json.loads(old['readback.json'])
    assert readback['artifact_hashes'] == {k: data['parents'][k] for k in old if k != 'readback.json'}
    assert readback['G06_closed'] is False and readback['writer_SQL_sites'] == 8
    prior = json.loads(old['inventory.json'])
    for earlier, current in zip(prior['writers'], data['writers'], strict=True):
        assert (earlier['id'], earlier['columns']) == (current['id'], current['columns'])
    sources = json.loads(old['source-bindings.json'])
    assert any(m.startswith('internal/pipeline/positions.go:348:') and 'SaveTrade(' in m
               for search in sources['searches'] for m in search['matches'])
    # Historical absolute filenames are labels. Only read the three named files under the supplied directory.
    for file in ('json.go', 'jsonb.go', 'pgtype_default.go'):
        name = '/home/kiki/go/pkg/mod/github.com/jackc/pgx/v5@v5.11.0/pgtype/' + file
        checked(pgtype / file, sources['source_files'][name]['sha256'])
    prefix = '/home/kiki/Developments/nerau/'
    bound = {n.removeprefix(prefix): info['sha256'] for n, info in sources['source_files'].items()
             if n.startswith(prefix)}
    assert len(bound) == 75 and len(sources['source_files']) == 78 and bound.keys() <= files.keys()
    changed = {name for name, digest in bound.items() if files[name] != digest}
    assert len(changed) == 17 and all(n.endswith('.go') and not n.endswith('_test.go') for n in changed)
    assert {n for n in files.keys() - bound.keys() if not n.endswith('_test.go')} == {
        'cmd/nerau/app.go', 'cmd/nerau/selftest.go', 'internal/pipeline/selftest.go',
        'internal/source/listener_subscription.go'}
    print('Matched four inventory files, the review and three driver files. 58 project inputs unchanged, 17 changed.')


if __name__ == '__main__':
    if len(sys.argv) not in (1, 4):
        sys.exit('Usage: python3 -B check.py [old-inventory-directory review-file pgtype-directory]')
    data = inventory()
    files, code = source_files()
    check_limits(data)
    count = check_map(data, code)
    cases = check_guide(data, (HERE / 'README.md').read_text())
    print(f'{len(files)} inputs matched. {len(code)} non-test Go files, {count} selected calls, 8 JSONB writer sites.')
    print(f'Guide matches the writer table and {cases} open case keys and expected codes.')
    if len(sys.argv) == 4:
        history(data, files, *map(Path, sys.argv[1:]))
    print('Source review only. Target, actors and actual dispatch unknown. No application or database operation.')
