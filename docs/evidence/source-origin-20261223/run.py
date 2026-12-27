"""One-shot execution of only the new source-origin contract scope.

Never imports or executes another packet's runner. An existing start marker
consumes the mode even after interruption; first failures are never retried.
"""
import hashlib
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import sys
from datetime import datetime, timezone

ROOT = Path('/home/kiki/Developments/nerau')
PACKET = ROOT / 'docs/evidence/source-origin-20261223'
MODES = ('ordinary', 'race')


def stamp():
    return datetime.now(timezone.utc).isoformat()


def digest(path):
    value = hashlib.sha256()
    with path.open('rb') as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b''):
            value.update(block)
    return value.hexdigest()


def write_once(path, raw):
    with path.open('xb') as stream:
        stream.write(raw)


def write_json(path, data):
    write_once(path, (json.dumps(data, sort_keys=True, indent=2) + '\n').encode())


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def validate_stream(stdout, stderr, code, scope):
    expected = scope['expected']['names']
    names = {name: {kind: [] for kind in ('run', 'pass', 'fail', 'skip')} for name in expected}
    package_pass = []
    problems = []
    total = 0
    if code != 0:
        problems.append('nonzero process exit')
    if stderr:
        problems.append('nonempty stderr')
    for number, line in enumerate(stdout.splitlines(), 1):
        try:
            item = json.loads(line)
            if not isinstance(item, dict):
                raise ValueError('non-object event')
        except (ValueError, TypeError):
            problems.append('invalid JSON event at line ' + str(number))
            continue
        total += 1
        if item.get('Package') != scope['expected']['package']:
            problems.append('unexpected package at line ' + str(number))
            continue
        name, action = item.get('Test'), item.get('Action')
        if name is None:
            if action == 'pass':
                package_pass.append(number)
            if action in ('fail', 'skip'):
                problems.append('package ' + action)
            continue
        if name not in names:
            problems.append('unexpected test name at line ' + str(number))
        elif action in names[name]:
            names[name][action].append(number)
    if len(package_pass) != 1:
        problems.append('expected one package pass')
    for name, result in names.items():
        if (len(result['run']) != 1 or len(result['pass']) != 1 or result['fail'] or result['skip']
                or (result['run'] and result['pass'] and result['run'][0] >= result['pass'][0])):
            problems.append('named RUN/PASS multiset/order mismatch: ' + name)
    return {'passed_scope_validation': not problems, 'problems': problems,
            'json_events': total, 'named_test_count': len(names),
            'named_run_pass_events': sum(len(v['run']) + len(v['pass']) for v in names.values()),
            'package_pass_lines': package_pass, 'results': names}


if len(sys.argv) != 2 or sys.argv[1] not in MODES:
    raise SystemExit('usage: run.py ordinary|race (no retries)')
mode = sys.argv[1]
scope_path = PACKET / 'scope.json'
scope = json.loads(scope_path.read_bytes())
record = {'mode': mode, 'start_utc': stamp(), 'scope_sha256': digest(scope_path),
          'source_manifest_sha256': scope['source_manifest_sha256']}
write_json(PACKET / (mode + '-started.json'), record)
proc = None
stdout, stderr = b'', b''
try:
    require(scope['go_test_budget'] == 2 and scope['retries_allowed'] == 0, 'unexpected budget')
    if mode == 'race':
        previous = json.loads((PACKET / 'ordinary-result.json').read_bytes())
        require(previous.get('passed_scope_validation') is True
                and previous.get('scope_sha256') == record['scope_sha256'], 'ordinary did not pass this scope')
    require(subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT).decode().strip()
            == scope['baseline_head'], 'HEAD drift')
    for rel, expected in scope['inputs_sha256'].items():
        path = Path(rel) if rel.startswith('/') else ROOT / rel
        require(digest(path) == expected, 'frozen input drift: ' + rel)
    require(digest(ROOT / scope['source_manifest']) == scope['source_manifest_sha256'], 'manifest drift')
    for line in (ROOT / scope['source_manifest']).read_text().splitlines():
        expected, rel = line.split('  ', 1)
        require(digest(ROOT / rel) == expected, 'source drift: ' + rel)
        require(digest(Path(scope['snapshot']) / rel) == expected, 'snapshot drift: ' + rel)
    for line in (PACKET / 'preserved-advisor-packet.sha256').read_text().splitlines():
        expected, rel = line.split('  ', 1)
        require(digest(ROOT / rel) == expected, 'prior packet drift: ' + rel)
    memory = {line.split(':', 1)[0]: int(line.split(':', 1)[1].strip().split()[0])
              for line in Path('/proc/meminfo').read_text().splitlines()}
    observed = {'mem_available_kib': memory['MemAvailable'],
                'scratch_disk_free_bytes': shutil.disk_usage(scope['scratch']).free}
    record['resources_before'] = observed
    require(observed['mem_available_kib'] >= 2 * 1024 * 1024, 'available RAM below 2 GiB')
    require(observed['scratch_disk_free_bytes'] >= 2 * 1024 ** 3, 'available disk below 2 GiB')
    record['argv'] = scope['runs'][mode]['argv']
    record['command_started_utc'] = stamp()
    proc = subprocess.Popen(record['argv'], cwd=ROOT, env={}, stdin=subprocess.DEVNULL,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE, start_new_session=True)
    record['launcher_pid'] = proc.pid
    try:
        stdout, stderr = proc.communicate(timeout=620)
    except BaseException:
        os.killpg(proc.pid, signal.SIGKILL)
        stdout, stderr = proc.communicate()
        raise
    record['exit'] = proc.returncode
    record.update(validate_stream(stdout, stderr, proc.returncode, scope))
except BaseException as error:
    record['passed_scope_validation'] = False
    record['runner_failure'] = type(error).__name__ + ': ' + str(error)
    if proc is not None:
        record['exit'] = proc.returncode
finally:
    record['end_utc'] = stamp()
    write_once(PACKET / (mode + '.stdout'), stdout)
    write_once(PACKET / (mode + '.stderr'), stderr)
    record.update({'stdout_sha256': digest(PACKET / (mode + '.stdout')),
                   'stderr_sha256': digest(PACKET / (mode + '.stderr')),
                   'stdout_bytes': len(stdout), 'stderr_bytes': len(stderr)})
    write_json(PACKET / (mode + '-result.json'), record)
print(json.dumps({key: record.get(key) for key in ('mode', 'exit', 'passed_scope_validation',
                 'named_test_count', 'runner_failure')}, sort_keys=True))
raise SystemExit(0 if record.get('passed_scope_validation') else 1)
