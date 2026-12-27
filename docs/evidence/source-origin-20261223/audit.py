#!/usr/bin/env python3
"""Read-only consistency audit of this NEW scope's saved evidence.

No runner/helper imports, commands, network, environment inspection, or writes.
Source coverage is cmd/, internal/, and root go.mod/go.sum (Go/module/SQL).
Receipts and hashes are evidence, not authentication, sandbox attestation,
named-owner acceptance, or a full-project readiness decision.
"""
import sys
sys.dont_write_bytecode = True

import hashlib
import json
import math
import os
import re
import stat
from datetime import datetime, timezone

ROOT = '/home/kiki/Developments/nerau'
REL = 'docs/evidence/source-origin-20261223'
PACKET = ROOT + '/' + REL
OLD = 'docs/evidence/advisor-budget-20261223'
SCRATCH = '/var/tmp/nerau-source-origin-20261223.scratch'
NEW_TEST = 'internal/source/http_origin_contract_test.go'
HEAD = '0bba35fd0ce5e6fb019bd18133571147cb2f71eb'
MODES = ('ordinary', 'race')
NAMES = ['TestFollowup20261223SourceHTTPDirectControl',
         'TestFollowup20261223SourceHTTPReachedRedirect']
PACKAGE = 'nerau/internal/source'
SELECTOR = '^(' + '|'.join(NAMES) + ')$'
GO = ['/usr/bin/go', 'test', '-mod=readonly', '-buildvcs=false', '-vet=off',
      '-json', '-count=1', '-p=1', '-timeout=60s']
SCOPE_KEYS = set(('scope authorization baseline_head frozen_at_utc source_manifest '
                  'source_manifest_sha256 source_entries snapshot scratch '
                  'scratch_filesystem_observed go_test_budget retries_allowed '
                  'environment allowed_writes forbidden expected runs inputs_sha256').split())
TOOLS = {'/usr/bin/' + name for name in ('go', 'gofmt', 'bwrap', 'gcc', 'timeout')}
SYSTEM_INPUTS = TOOLS | {'/usr/lib/go/VERSION'}
FROZEN_INPUTS = SYSTEM_INPUTS | {'go.mod', 'go.sum'} | {
    REL + '/' + name for name in ('PLAN.md', 'baseline-status.txt',
    'source-before.sha256', 'preserved-advisor-packet.sha256',
    'format-result.json', 'review.md', 'run.py')}
OLD_NAMES = set(('PLAN.md README.md audit-command.json audit.json audit.py audit.stderr '
                 'baseline-status.txt change.diff finish-start.json finish.json '
                 'format-result.json ordinary-result.json ordinary-started.json '
                 'ordinary.stderr ordinary.stdout packet.sha256 race-result.json '
                 'race-started.json race.stderr race.stdout references.md review.md '
                 'run.py scope.json source-before.sha256 source.sha256').split())
POINTERS = {'docs/test-readiness-20261215/' + name for name in
            ('README.md', 'research.md', 'tasks/plan.md', 'tasks/todo.md')}
HEX = re.compile(r'[0-9a-f]{64}\Z')
COMPONENT = re.compile(r'[A-Za-z0-9_.-]+\Z')
UTC = re.compile(r'(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.(\d{1,9}))?(?:Z|\+00:00)\Z')
JSON_LIMIT = 2 * 1024 ** 2
STREAM_LIMIT = 16 * 1024 ** 2
HASH_LIMIT = 128 * 1024 ** 2
TOTAL_LIMIT = 1024 ** 3
TOTAL_READ = 0
STAGE = 'initialization'
BOUNDARY = ('Saved-evidence consistency only; no authentication, sandbox attestation, '
            'named-owner acceptance, or full-project readiness claim.')


class Discrepancy(Exception):
    pass


def need(condition, code):
    if not condition:
        raise Discrepancy(code)


def same(left, right):
    """JSON equality without Python's True == 1 shortcut."""
    if type(left) is not type(right):
        return False
    if type(left) is dict:
        return left.keys() == right.keys() and all(same(left[k], right[k]) for k in left)
    if type(left) is list:
        return len(left) == len(right) and all(same(a, b) for a, b in zip(left, right))
    return left == right


def integer(value, code, minimum=0, maximum=2 ** 63 - 1):
    need(type(value) is int and minimum <= value <= maximum, code)
    return value


def text(value, code, limit=8192):
    need(type(value) is str and 0 < len(value) <= limit and value.strip()
         and all(ord(c) >= 32 or c in '\n\t' for c in value), code)
    return value


def keys(value, expected, code):
    need(type(value) is dict and value.keys() == expected, code)


def under(path, base):
    return path == base or path.startswith(base + '/')


def relative(value):
    need(type(value) is str and 0 < len(value) <= 1024 and not value.startswith('/'), 'path.relative')
    parts = value.split('/')
    need(all(COMPONENT.fullmatch(p) and p not in ('.', '..', '.env') for p in parts), 'path.component')
    return value


def absolute(value):
    need(type(value) is str and value.startswith('/') and len(value) <= 2048, 'path.absolute')
    if value != '/':
        relative(value[1:])
    return value


def directory(path):
    """Walk from / with directory fds: no symlink parents or traversal."""
    absolute(path)
    flags = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW | os.O_CLOEXEC
    fd = os.open('/', flags)
    try:
        for part in path.split('/')[1:]:
            if part:
                child = os.open(part, flags, dir_fd=fd)
                os.close(fd)
                fd = child
        return fd
    except BaseException:
        os.close(fd)
        raise


def read_file(path, limit=JSON_LIMIT, hash_only=False):
    """Regular-file-only bounded reads, with concurrent-change detection."""
    global TOTAL_READ
    absolute(path)
    parent = directory(path.rsplit('/', 1)[0] or '/')
    fd = None
    try:
        fd = os.open(path.rsplit('/', 1)[1], os.O_RDONLY | os.O_NOFOLLOW |
                     os.O_NONBLOCK | os.O_CLOEXEC, dir_fd=parent)
        before = os.fstat(fd)
        need(stat.S_ISREG(before.st_mode) and before.st_size <= limit, 'file.type_or_limit')
        size, parts, digest = 0, [], hashlib.sha256()
        while True:
            block = os.read(fd, min(65536, limit - size + 1))
            if not block:
                break
            size += len(block)
            TOTAL_READ += len(block)
            need(size <= limit and TOTAL_READ <= TOTAL_LIMIT, 'file.read_limit')
            digest.update(block)
            if not hash_only:
                parts.append(block)
        after = os.fstat(fd)
        identity = lambda s: (s.st_dev, s.st_ino, s.st_size, s.st_mtime_ns, s.st_ctime_ns)
        need(identity(before) == identity(after) and size == before.st_size, 'file.changed_during_read')
        return digest.hexdigest() if hash_only else b''.join(parts)
    finally:
        if fd is not None:
            os.close(fd)
        os.close(parent)


def file_hash(path, limit=HASH_LIMIT):
    return read_file(path, limit, hash_only=True)


def digest(value):
    need(type(value) is str and HEX.fullmatch(value), 'hash.syntax')
    return value


def no_duplicates(pairs):
    result = {}
    for key, value in pairs:
        need(key not in result, 'json.duplicate_key')
        result[key] = value
    return result


def reject_constant(_):
    raise Discrepancy('json.nonfinite')


def finite_float(value):
    number = float(value)
    need(math.isfinite(number), 'json.nonfinite')
    return number


def small_integer(value):
    need(len(value) <= 32, 'json.integer_limit')
    return int(value)


def decode(raw):
    try:
        return json.loads(raw.decode('utf-8'), object_pairs_hook=no_duplicates,
                          parse_constant=reject_constant, parse_float=finite_float,
                          parse_int=small_integer)
    except (UnicodeError, ValueError, TypeError, RecursionError, OverflowError):
        raise Discrepancy('json.invalid') from None


def saved_json(name):
    return decode(read_file(PACKET + '/' + relative(name)))


def stamp(value):
    """Integer nanoseconds preserve ordering of Go's RFC3339Nano events."""
    need(type(value) is str and len(value) <= 40, 'time.type')
    match = UTC.fullmatch(value)
    need(match is not None, 'time.not_utc')
    try:
        second = datetime.strptime(match[1], '%Y-%m-%dT%H:%M:%S').replace(tzinfo=timezone.utc)
    except ValueError:
        raise Discrepancy('time.invalid') from None
    seconds = (second.toordinal() * 86400 + second.hour * 3600 +
               second.minute * 60 + second.second)
    return seconds * 10 ** 9 + int((match[2] or '').ljust(9, '0'))


def entries(path, maximum=10000, source_root=False):
    fd = directory(path)
    try:
        result, scanned = [], 0
        with os.scandir(fd) as stream:
            for item in stream:
                scanned += 1
                need(scanned <= maximum, 'directory.limit')
                if source_root and not (item.name.endswith(('.go', '.sql')) or
                                        item.name in ('go.mod', 'go.sum')):
                    continue  # Do not open/stat unrelated root files, including .env.
                relative(item.name)
                mode = item.stat(follow_symlinks=False).st_mode
                result.append((item.name, mode))
        return result
    finally:
        os.close(fd)


def manifest(path, count):
    raw = read_file(path, 128 * 1024)
    need(raw.endswith(b'\n') and b'\r' not in raw, 'manifest.lines')
    try:
        lines = raw.decode('utf-8').splitlines()
    except UnicodeError:
        raise Discrepancy('manifest.encoding') from None
    need(len(lines) == count, 'manifest.count')
    result = {}
    for line in lines:
        need(len(line) > 66 and line[64:66] == '  ', 'manifest.syntax')
        checksum, name = digest(line[:64]), relative(line[66:])
        need(name not in result, 'manifest.duplicate_path')
        result[name] = checksum
    need(list(result) == sorted(result), 'manifest.order')
    return result


def source_path(name):
    return name in ('go.mod', 'go.sum') or (
        name.startswith(('cmd/', 'internal/')) and name.endswith(('.go', '.sql')))


def inventory(base):
    found, visited = {'go.mod', 'go.sum'}, 0
    stack = [('cmd', 0), ('internal', 0)]
    while stack:
        rel, depth = stack.pop()
        need(depth <= 24, 'source.depth')
        for name, mode in entries(base + '/' + rel):
            visited += 1
            need(visited <= 10000, 'source.inventory_limit')
            child = rel + '/' + name
            need(not stat.S_ISLNK(mode), 'source.symlink')
            if stat.S_ISDIR(mode):
                stack.append((child, depth + 1))
            else:
                need(stat.S_ISREG(mode), 'source.special_file')
                if name.endswith(('.go', '.sql')) or name in ('go.mod', 'go.sum'):
                    found.add(child)
    # Root source/module additions cannot hide outside the two source trees.
    for name, mode in entries(base, source_root=True):
        if name.endswith(('.go', '.sql')) or name in ('go.mod', 'go.sum'):
            need(stat.S_ISREG(mode), 'source.root_type')
            found.add(name)
    return found


def check_write_scope(values):
    # The frozen scope uses these four exact labels; PLAN.md (itself hashed)
    # supplies their concrete paths. Reject any different prose before mapping.
    declared = ['new assigned Go test before freeze', 'this packet',
                'four assigned readiness documents', 'this scope disk scratch/cache']
    need(same(values, declared), 'scope.write_labels')
    values = [NEW_TEST, REL, SCRATCH] + sorted(POINTERS)
    need(type(values) is list and 0 < len(values) <= 64, 'scope.allowed_writes')
    seen, has_test, has_packet, has_scratch = set(), False, False, False
    for item in values:
        text(item, 'scope.write_path', 2048)
        base = item[:-3] if item.endswith('/**') else item[:-2] if item.endswith('/*') else item
        base = base.rstrip('/')
        if base.startswith('/'):
            absolute(base)
            target = base
        else:
            target = ROOT + '/' + relative(base)
        need(target not in seen, 'scope.duplicate_write_path')
        seen.add(target)
        is_test = target == ROOT + '/' + NEW_TEST and not item.endswith(('/*', '/**'))
        is_packet, is_scratch = under(target, PACKET), under(target, SCRATCH)
        need(is_test or is_packet or is_scratch or target in {ROOT + '/' + p for p in POINTERS},
             'scope.write_outside_assignment')
        has_test |= is_test
        has_packet |= is_packet
        has_scratch |= is_scratch
    need(has_test and has_packet and has_scratch, 'scope.write_coverage')


def check_environment(env):
    need(type(env) is dict, 'environment.object')
    required = {'GOPROXY': 'off', 'GOSUMDB': 'off', 'GOTOOLCHAIN': 'local',
                'GOTELEMETRY': 'off', 'GOENV': 'off', 'GOWORK': 'off',
                'GOMAXPROCS': '2', 'GOMEMLIMIT': '512MiB', 'GOROOT': '/usr/lib/go'}
    extras = {'PATH', 'HOME', 'TMPDIR', 'GOTMPDIR', 'GOCACHE', 'GOMODCACHE',
              'GOPATH', 'CC', 'LANG', 'LC_ALL', 'TZ', 'GOFLAGS', 'GOVCS', 'GOGC'}
    need(set(required) <= env.keys() <= set(required) | extras, 'environment.keys')
    need(all(type(v) is str and len(v) <= 2048 and '\x00' not in v for v in env.values()),
         'environment.values')
    need(all(env.get(k) == v for k, v in required.items()), 'environment.safety_settings')
    need({'PATH', 'HOME', 'TMPDIR', 'GOCACHE', 'GOMODCACHE'} <= env.keys(), 'environment.paths')
    need(env['PATH'] in ('/usr/bin:/bin', '/usr/bin', '/usr/lib/go/bin:/usr/bin:/bin'), 'environment.path')
    need(env.get('CC', 'gcc') in ('gcc', '/usr/bin/gcc'), 'environment.compiler')
    need(env.get('GOFLAGS', '') == '' and env.get('GOVCS', '*:off') == '*:off', 'environment.go_flags')
    need(env.get('TZ', 'UTC') == 'UTC', 'environment.timezone')
    for name in ('HOME', 'TMPDIR', 'GOTMPDIR', 'GOCACHE', 'GOMODCACHE', 'GOPATH'):
        if name in env:
            absolute(env[name])
            need(env[name] != '/', 'environment.root_path')


def wrapper(argv, mode, scope):
    """Interpret a finite, shell-free timeout/bwrap wrapper, never execute it."""
    need(type(argv) is list and 1 <= len(argv) <= 256 and
         all(type(v) is str and len(v) <= 4096 and '\x00' not in v for v in argv), 'argv.type')
    tail = GO + (['-race'] if mode == 'race' else []) + ['-run', SELECTOR, './internal/source']
    need(len(argv) > len(tail) and argv[-len(tail):] == tail, 'argv.go_tail')
    prefix = argv[:-len(tail)]
    need(prefix[0] == '/usr/bin/timeout', 'wrapper.timeout')
    i, timeout_options = 1, {}
    while i < len(prefix) and prefix[i].startswith('-'):
        option = prefix[i]
        if '=' in option:
            key, value = option.split('=', 1)
            i += 1
        else:
            need(option in ('-k', '--kill-after', '-s', '--signal') and i + 1 < len(prefix),
                 'wrapper.timeout_option')
            key, value = option, prefix[i + 1]
            i += 2
        key = {'-k': '--kill-after', '-s': '--signal'}.get(key, key)
        need(key in ('--kill-after', '--signal') and key not in timeout_options, 'wrapper.timeout_option')
        timeout_options[key] = value
    need(timeout_options.get('--kill-after') in ('5', '5s') and
         timeout_options.get('--signal', 'TERM') in ('TERM', 'SIGTERM', '15'), 'wrapper.deadline')
    need(i + 1 < len(prefix) and prefix[i] in ('600', '600s') and
         prefix[i + 1] == '/usr/bin/bwrap', 'wrapper.deadline')
    i += 2
    flags, values, env, mounts, destinations = set(), {}, {}, [], set()
    booleans = {'--die-with-parent', '--new-session', '--clearenv', '--unshare-all',
                '--unshare-net', '--unshare-user', '--unshare-pid', '--unshare-ipc',
                '--unshare-uts', '--unshare-cgroup', '--unshare-cgroup-try', '--disable-userns'}
    arity = {'--cap-drop': 1, '--chdir': 1, '--uid': 1, '--gid': 1, '--hostname': 1,
             '--setenv': 2, '--ro-bind': 2, '--bind': 2, '--tmpfs': 1, '--dir': 1,
             '--proc': 1, '--dev': 1, '--symlink': 2}
    while i < len(prefix):
        option = prefix[i]
        i += 1
        if option == '--':
            need(i == len(prefix), 'wrapper.extra_command')
            break
        if option in booleans:
            need(option not in flags, 'wrapper.duplicate_flag')
            if option == '--clearenv':
                need(not env, 'wrapper.environment_order')
            flags.add(option)
            continue
        need(option in arity and i + arity[option] <= len(prefix), 'wrapper.unknown_option')
        args = prefix[i:i + arity[option]]
        i += arity[option]
        if option == '--setenv':
            need(args[0] not in env, 'wrapper.duplicate_environment')
            env[args[0]] = args[1]
        elif option in ('--ro-bind', '--bind', '--tmpfs', '--proc', '--dev'):
            src = absolute(args[0]) if len(args) == 2 else None
            dest = absolute(args[-1])
            need(dest not in destinations, 'wrapper.duplicate_mount')
            need(not any(dest == '/' or under(old, dest) for old in destinations),
                 'wrapper.mount_order')
            destinations.add(dest)
            mounts.append((option, src, dest))
        elif option == '--dir':
            absolute(args[0])
        elif option == '--symlink':
            need((args[0], args[1]) in {
                ('usr/bin', '/bin'), ('/usr/bin', '/bin'), ('usr/lib', '/lib'),
                ('/usr/lib', '/lib'), ('usr/lib64', '/lib64'), ('/usr/lib64', '/lib64'), ('usr/lib', '/lib64')},
                 'wrapper.symlink')
        else:
            need(option not in values, 'wrapper.duplicate_option')
            values[option] = args[0]
    need({'--die-with-parent', '--new-session', '--clearenv'} <= flags, 'wrapper.process_isolation')
    need('--unshare-all' in flags or {'--unshare-net', '--unshare-user', '--unshare-pid',
         '--unshare-ipc', '--unshare-uts'} <= flags, 'wrapper.namespace_options')
    need(values.get('--cap-drop') == 'ALL', 'wrapper.capabilities')
    need(all(values.get(k, '0') == '0' for k in ('--uid', '--gid')), 'wrapper.identity_options')
    expected_env = dict(scope['environment'], CGO_ENABLED='1' if mode == 'race' else '0')
    need(same(env, expected_env), 'wrapper.environment_disagrees')
    chdir = absolute(values.get('--chdir', ''))
    need(chdir not in ('/', '/usr', '/bin', '/lib', '/lib64', '/proc', '/dev', '/tmp'),
         'wrapper.source_destination')
    safe_system = {'/usr', '/bin', '/sbin', '/lib', '/lib64', '/etc/ld.so.cache'}
    reserved = ('/usr', '/bin', '/sbin', '/lib', '/lib64', '/etc', '/proc', '/dev')
    need(not any(under(p, r) for p in (chdir, env['GOMODCACHE']) for r in reserved),
         'wrapper.input_destination')
    snapshots, modules, writable = [], [], []
    for kind, src, dest in mounts:
        if kind == '--ro-bind':
            if src == scope['snapshot']:
                snapshots.append(dest)
            elif dest == env['GOMODCACHE']:
                need(src.endswith('/pkg/mod') or under(src, SCRATCH), 'wrapper.module_source')
                modules.append(dest)
            else:
                need(src in safe_system and dest == src, 'wrapper.host_read_exposure')
        elif kind == '--bind':
            need(under(src, SCRATCH) and not under(src, scope['snapshot']) and
                 not under(scope['snapshot'], src) and dest != '/' and
                 not any(under(dest, r) for r in reserved), 'wrapper.host_write_exposure')
            writable.append((src, dest))
        elif kind == '--proc':
            need(dest == '/proc', 'wrapper.proc')
        elif kind == '--dev':
            need(dest == '/dev', 'wrapper.dev')
        else:
            need(dest in ('/', '/tmp', '/run'), 'wrapper.tmpfs')
    need(snapshots == [chdir] and len(modules) == 1 and writable, 'wrapper.mount_coverage')

    def covering(path):
        candidates = [m for m in mounts if under(path, m[2]) or m[2] == '/']
        need(candidates, 'wrapper.unmounted_path')
        return max(candidates, key=lambda m: len(m[2]))

    need(covering(chdir) == ('--ro-bind', scope['snapshot'], chdir), 'wrapper.source_mount')
    need(covering(env['GOMODCACHE'])[0] == '--ro-bind', 'wrapper.module_mount')
    # No additional mount may shadow any part of either read-only input tree.
    need(not under(chdir, env['GOMODCACHE']) and not under(env['GOMODCACHE'], chdir),
         'wrapper.overlapping_input_trees')
    need(not any((dest != chdir and under(dest, chdir)) or
                 (dest != env['GOMODCACHE'] and under(dest, env['GOMODCACHE']))
                 for _, _, dest in mounts), 'wrapper.overmounted_readonly_tree')
    for name in ('GOCACHE', 'TMPDIR', 'GOTMPDIR'):
        if name in env:
            mount = covering(env[name])
            need(mount[0] == '--bind' and under(mount[1], SCRATCH), 'wrapper.disk_backed_build_paths')
    for name in ('HOME', 'GOPATH'):
        if name in env:
            need(covering(env[name])[0] in ('--bind', '--tmpfs'), 'wrapper.private_home_or_gopath')


def scope_contract(scope):
    keys(scope, SCOPE_KEYS, 'scope.keys')
    text(scope['scope'], 'scope.name', 256)
    text(scope['authorization'], 'scope.authorization')
    need(scope['baseline_head'] == HEAD, 'scope.baseline_head')
    frozen = stamp(scope['frozen_at_utc'])
    need(integer(scope['source_entries'], 'scope.source_entries') == 170, 'scope.source_entries')
    need(integer(scope['go_test_budget'], 'scope.budget') == 2 and
         integer(scope['retries_allowed'], 'scope.retries') == 0, 'scope.allowance')
    need(scope['scratch'] == SCRATCH, 'scope.scratch')
    snapshot = absolute(scope['snapshot'])
    need(under(snapshot, SCRATCH) and snapshot != SCRATCH, 'scope.snapshot')
    source = relative(scope['source_manifest'])
    need(source.startswith(REL + '/') and '/' not in source[len(REL) + 1:] and
         source.endswith('.sha256') and source not in FROZEN_INPUTS, 'scope.source_manifest')
    digest(scope['source_manifest_sha256'])
    observed = scope['scratch_filesystem_observed']
    if type(observed) is dict:
        candidates = [observed[k] for k in ('fstype', 'type', 'filesystem') if k in observed]
        need(len(candidates) == 1, 'scope.filesystem_observation')
        observed = candidates[0]
    need(type(observed) is str and observed.lower() in {
        'ext2', 'ext3', 'ext4', 'ext2/ext3', 'ext2/ext3/ext4', 'btrfs', 'xfs', 'zfs',
        'overlay', 'overlayfs', 'f2fs', 'bcachefs'}, 'scope.disk_filesystem_observation')
    check_write_scope(scope['allowed_writes'])
    forbidden = scope['forbidden']
    need(type(forbidden) is list and 0 < len(forbidden) <= 64, 'scope.forbidden')
    for item in forbidden:
        text(item, 'scope.forbidden_item', 2048)
    need(len(forbidden) == len(set(forbidden)), 'scope.forbidden_duplicate')
    check_environment(scope['environment'])
    keys(scope['expected'], {'package', 'names'}, 'scope.expected_keys')
    need(same(scope['expected'], {'package': PACKAGE, 'names': NAMES}), 'scope.expected')
    keys(scope['runs'], set(MODES), 'scope.modes')
    for mode in MODES:
        run = scope['runs'][mode]
        keys(run, {'argv', 'expected_exit', 'expected_named_count', 'expected_run_pass_events'}, 'scope.run_keys')
        for key, value in (('expected_exit', 0), ('expected_named_count', 2), ('expected_run_pass_events', 4)):
            need(integer(run[key], 'scope.run_integer') == value, 'scope.run_expectation')
        wrapper(run['argv'], mode, scope)
    keys(scope['inputs_sha256'], FROZEN_INPUTS, 'scope.frozen_input_set')
    need(len(FROZEN_INPUTS) == 15, 'audit.input_contract')
    for name, checksum in scope['inputs_sha256'].items():
        digest(checksum)
        if name in SYSTEM_INPUTS:
            # Only explicitly allowlisted installed tools may use distro symlinks.
            path = os.path.realpath(name, strict=True)
            need(under(path, '/usr'), 'input.system_target_containment')
        else:
            path = ROOT + '/' + relative(name)
        need(file_hash(path) == checksum, 'input.hash_mismatch')
    return frozen


def check_sources(scope):
    before = manifest(PACKET + '/source-before.sha256', 169)
    path = ROOT + '/' + scope['source_manifest']
    need(file_hash(path) == scope['source_manifest_sha256'], 'source.manifest_hash')
    current = manifest(path, 170)
    need(all(source_path(n) for n in before) and all(source_path(n) for n in current), 'source.manifest_path')
    need(set(current) - set(before) == {NEW_TEST} and not (set(before) - set(current)), 'source.added_or_removed')
    need(all(current[n] == h for n, h in before.items()), 'source.baseline_changed')
    for base in (ROOT, scope['snapshot']):
        need(inventory(base) == set(current), 'source.inventory_incomplete')
        for name, checksum in current.items():
            need(file_hash(base + '/' + name, 16 * 1024 ** 2) == checksum, 'source.file_hash_mismatch')
    preserved = manifest(PACKET + '/preserved-advisor-packet.sha256', 26)
    need(set(preserved) == {OLD + '/' + name for name in OLD_NAMES}, 'preserved.exact_file_set')
    old_entries = entries(ROOT + '/' + OLD)
    need({n for n, _ in old_entries} == OLD_NAMES and
         all(stat.S_ISREG(m) for _, m in old_entries), 'preserved.directory_drift')
    for name, checksum in preserved.items():
        # Hash every old file INCLUDING its packet.sha256 seal. Never import it.
        need(file_hash(ROOT + '/' + name) == checksum, 'preserved.hash_mismatch')


def check_format(frozen):
    records = saved_json('format-result.json')
    need(type(records) is list and len(records) == 2, 'format.count')
    previous = None
    for record, option in zip(records, ('-w', '-l')):
        keys(record, {'argv', 'start_utc', 'end_utc', 'exit', 'stdout', 'stderr'}, 'format.keys')
        need(same(record['argv'], ['/usr/bin/gofmt', option, NEW_TEST]), 'format.argv')
        need(integer(record['exit'], 'format.exit') == 0 and
             record['stdout'] == '' and record['stderr'] == '', 'format.result')
        start, end = stamp(record['start_utc']), stamp(record['end_utc'])
        need(start <= end <= frozen and (previous is None or previous <= start), 'format.time_order')
        previous = end


def reconstruct(raw, start, end):
    need(raw and raw.endswith(b'\n') and b'\r' not in raw, 'stream.framing')
    lines = raw.split(b'\n')[:-1]
    need(1 <= len(lines) <= 50000, 'stream.event_limit')
    results = {name: {'run': [], 'pass': [], 'fail': [], 'skip': []} for name in NAMES}
    package_pass, previous, package_started, done, active, index = [], start, False, False, None, 0
    for number, line in enumerate(lines, 1):
        need(0 < len(line) <= 256 * 1024, 'stream.line_limit')
        event = decode(line)
        need(type(event) is dict and {'Time', 'Action', 'Package'} <= event.keys() <=
             {'Time', 'Action', 'Package', 'Test', 'Output', 'Elapsed'}, 'stream.event_schema')
        need(event['Package'] == PACKAGE, 'stream.package')
        when = stamp(event['Time'])
        need(previous <= when <= end, 'stream.time_order')
        previous = when
        action = event['Action']
        need(type(action) is str and action in ('start', 'run', 'output', 'pass'), 'stream.action')
        need(not done, 'stream.after_package_pass')
        if 'Elapsed' in event:
            elapsed = event['Elapsed']
            need(type(elapsed) in (int, float) and math.isfinite(elapsed) and
                 0 <= elapsed <= 620 and action == 'pass', 'stream.elapsed')
        if action == 'output':
            need(type(event.get('Output')) is str, 'stream.output_type')
        else:
            need('Output' not in event, 'stream.output_on_wrong_action')
        if 'Test' not in event:
            if action == 'start':
                need(number == 1 and not package_started, 'stream.package_start')
                package_started = True
            elif action == 'pass':
                need(package_started and active is None and index == len(NAMES), 'stream.package_pass_order')
                package_pass.append(number)
                done = True
            else:
                need(package_started and action == 'output', 'stream.package_action')
            continue
        name = event['Test']
        need(type(name) is str and name in NAMES and package_started, 'stream.test_name')
        if action == 'run':
            need(active is None and index < len(NAMES) and name == NAMES[index] and
                 not results[name]['run'], 'stream.named_run_order')
            results[name]['run'].append(number)
            active = name
        elif action == 'pass':
            need(active == name and not results[name]['pass'], 'stream.named_pass_order')
            results[name]['pass'].append(number)
            active = None
            index += 1
        else:
            need(action == 'output' and active == name, 'stream.named_action_order')
    need(done and len(package_pass) == 1 and package_pass[0] == len(lines) and
         all(len(r['run']) == len(r['pass']) == 1 for r in results.values()), 'stream.missing_events')
    return {'passed_scope_validation': True, 'problems': [], 'json_events': len(lines),
            'named_test_count': len(results),
            'named_run_pass_events': sum(len(r['run']) + len(r['pass']) for r in results.values()),
            'package_pass_lines': package_pass, 'results': results}


def check_mode(mode, scope, scope_hash, earliest):
    started, result = saved_json(mode + '-started.json'), saved_json(mode + '-result.json')
    start_keys = {'mode', 'start_utc', 'scope_sha256', 'source_manifest_sha256'}
    validation_keys = {'passed_scope_validation', 'problems', 'json_events', 'named_test_count',
                       'named_run_pass_events', 'package_pass_lines', 'results'}
    result_keys = start_keys | validation_keys | {'resources_before', 'argv', 'command_started_utc',
        'launcher_pid', 'exit', 'end_utc', 'stdout_sha256', 'stderr_sha256', 'stdout_bytes', 'stderr_bytes'}
    keys(started, start_keys, 'receipt.start_keys')
    keys(result, result_keys, 'receipt.result_keys')
    need(started['mode'] == mode and started['scope_sha256'] == scope_hash and
         started['source_manifest_sha256'] == scope['source_manifest_sha256'], 'receipt.start_binding')
    need(all(same(started[k], result[k]) for k in start_keys), 'receipt.start_result_disagree')
    start = stamp(started['start_utc'])
    command, end = stamp(result['command_started_utc']), stamp(result['end_utc'])
    need(earliest < start <= command < end and end - command <= 620 * 10 ** 9, 'receipt.time_order')
    need(same(result['argv'], scope['runs'][mode]['argv']), 'receipt.argv')
    need(integer(result['exit'], 'receipt.exit') == 0, 'receipt.nonzero_exit')
    integer(result['launcher_pid'], 'receipt.pid', 1, 2 ** 31 - 1)
    resources = result['resources_before']
    keys(resources, {'mem_available_kib', 'scratch_disk_free_bytes'}, 'receipt.resource_keys')
    need(integer(resources['mem_available_kib'], 'receipt.memory') >= 2 * 1024 ** 2 and
         integer(resources['scratch_disk_free_bytes'], 'receipt.disk') >= 2 * 1024 ** 3,
         'receipt.resource_floor')
    streams = {}
    for suffix in ('stdout', 'stderr'):
        raw = read_file(PACKET + '/' + mode + '.' + suffix, STREAM_LIMIT)
        need(integer(result[suffix + '_bytes'], 'receipt.stream_size') == len(raw), 'receipt.stream_size')
        need(digest(result[suffix + '_sha256']) == hashlib.sha256(raw).hexdigest(), 'receipt.stream_hash')
        streams[suffix] = raw
    need(streams['stderr'] == b'', 'receipt.nonempty_stderr')
    reconstructed = reconstruct(streams['stdout'], command, end)
    need(all(same(result[k], v) for k, v in reconstructed.items()), 'receipt.runner_disagrees')
    return end, {'named_test_count': reconstructed['named_test_count'],
                 'named_run_pass_events': reconstructed['named_run_pass_events'],
                 'json_events': reconstructed['json_events'], 'package_pass_count': 1}


def audit():
    global STAGE
    need(len(sys.argv) == 1, 'audit.arguments_not_supported')
    STAGE = 'packet_inventory'
    packet_entries = entries(PACKET)
    need({n for n, _ in packet_entries if n.endswith('-started.json')} ==
         {'ordinary-started.json', 'race-started.json'}, 'packet.start_marker_set')
    need({n for n, _ in packet_entries if n.endswith('-result.json')} ==
         {'format-result.json', 'ordinary-result.json', 'race-result.json'}, 'packet.result_marker_set')
    STAGE = 'scope'
    scope_raw = read_file(PACKET + '/scope.json')
    scope_hash = hashlib.sha256(scope_raw).hexdigest()
    scope = decode(scope_raw)
    frozen = scope_contract(scope)
    STAGE = 'format'
    check_format(frozen)
    STAGE = 'sources_and_preservation'
    check_sources(scope)
    summaries, earliest = {}, frozen
    for mode in MODES:
        STAGE = mode
        earliest, summaries[mode] = check_mode(mode, scope, scope_hash, earliest)
    STAGE = 'final_scope_binding'
    need(file_hash(PACKET + '/scope.json', JSON_LIMIT) == scope_hash, 'scope.changed_during_audit')
    need(file_hash(ROOT + '/' + scope['source_manifest'], 128 * 1024) ==
         scope['source_manifest_sha256'], 'source.manifest_changed_during_audit')
    return {'ok': True, 'scope': 'source-origin-20261223', 'scope_sha256': scope_hash,
            'source_entries': 170, 'unchanged_baseline_entries': 169,
            'added_source_files': [NEW_TEST], 'preserved_packet_files': 26,
            'frozen_input_count': 15, 'modes': summaries, 'boundary': BOUNDARY}


def main():
    try:
        result, status = audit(), 0
    except Discrepancy as error:
        result, status = {'ok': False, 'stage': STAGE, 'error': error.args[0], 'boundary': BOUNDARY}, 1
    except (OSError, ValueError, TypeError, KeyError, IndexError, OverflowError, RecursionError):
        # Never echo exception messages, JSON values, output events, or file data.
        result, status = {'ok': False, 'stage': STAGE, 'error': 'unreadable_or_malformed_evidence',
                          'boundary': BOUNDARY}, 1
    except Exception:
        result, status = {'ok': False, 'stage': STAGE, 'error': 'audit_internal_error',
                          'boundary': BOUNDARY}, 1
    print(json.dumps(result, sort_keys=True, separators=(',', ':'), allow_nan=False))
    return status


if __name__ == '__main__':
    sys.exit(main())
