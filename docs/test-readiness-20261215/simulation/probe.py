"""Compare two proposed request policies on C11 symbols. No wire codec or approval path."""

import hashlib
import json
from pathlib import Path

FIXTURE = 'f0cafd902f8f74f4ab6a4cd0d30536ff4b397811209a29fd551d2b713c3be84d'
MODES = ('position', 'occurrence')


def examples():
    data = Path(__file__).with_name('cases.json').read_bytes()
    if hashlib.sha256(data).hexdigest() != FIXTURE:
        raise ValueError('C11 examples changed')
    return json.loads(data)


def request_check(profile, request, needs_c, mode):
    """Determine scope without seeing any observations. This is a finite example."""
    if mode not in MODES:
        raise ValueError('unknown comparison')
    message = ['A', 'N'] if profile == 'native' else ['B', 'C', 'A']
    plans = {'pair': ['A', 'B'], 'zero': [], 'repeated': ['A', 'A', 'B'], 'native': ['A', 'N']}
    if profile == 'conditional':
        if needs_c is None:
            return 'unknown:condition'
        if type(needs_c) is not bool:
            return 'reject:condition'
        required = ['A', 'B', 'C'] if needs_c else ['A', 'B']
    elif type(profile) is str and profile in plans and needs_c is None:
        required = plans[profile]
    else:
        return 'reject:profile'
    if request is None:
        return 'unknown:request'
    if type(request) is not list or any(type(k) is not str for k in request):
        return 'reject:request'
    if len(request) > len(message):
        return 'reject:count'
    if any(key not in message for key in request):
        return 'reject:membership'
    if request != required:
        if len(request) < len(required) and request == required[:len(request)]:
            return 'unknown:role'
        return 'reject:plan'
    return None


def context_check(case):
    if case.get('independent') is None or case['independent'] is False:
        return 'unknown:source'
    if case['independent'] is not True:
        return 'reject:source'
    if case.get('message') is None:
        return 'unknown:message'
    if case['message'] != 'm1':
        return 'reject:message'
    if 'err' not in case:
        return 'unknown:err'
    if case['err'] is not None:
        return 'reject:simulation'
    for field in ('slot', 'units', 'fee'):
        value = case.get(field)
        if value is None:
            return 'unknown:' + field
        if type(value) is not int or not 0 <= value < 2**64:
            return 'reject:' + field
    if case['slot'] < 800:
        return 'reject:slot'
    if case.get('inner') is None:
        return 'unknown:inner'
    if case['inner'] == []:
        return 'unknown:movement'
    if case['inner'] != ['movement']:
        return 'reject:trace'
    return None


def account_check(case, observations, mode):
    request, accounts = case['request'], case.get('accounts')
    if accounts is None:
        return 'unknown:accounts'
    if type(accounts) is not list:
        return 'reject:accounts'
    repeated = len(set(request)) != len(request)
    if mode == 'position':
        if not request:
            return 'reject:empty'
        if repeated:
            return 'reject:repeat'
    if len(accounts) > len(request):
        return 'reject:extra'
    binding = case.get('binding')
    if binding in (None, 'none') or (repeated and binding == 'position'):
        return 'unknown:binding'
    if binding not in MODES:
        return 'reject:binding'

    # Index and observation identity are independent witnesses in this experiment.
    # Never fill either one by copying the requested key into a returned account.
    seen_indexes, seen_ids = set(), set()
    closure = None
    for position, label in enumerate(accounts):
        if label is None:
            continue
        if type(label) is not str or label not in observations:
            return 'reject:observation'
        key, index, event, state = observations[label]
        if type(index) is not int or not 0 <= index < len(request) or index in seen_indexes:
            return 'reject:index'
        if key != request[index]:
            return 'reject:key'
        if index != position and (mode == 'position' or binding == 'position'):
            return 'reject:order'
        if type(event) is not str or not event or event in seen_ids:
            return 'reject:reuse'
        seen_ids.add(event)
        seen_indexes.add(index)
        if key == 'N':
            closure = 'hold:representation' if state == 'close-witness' else 'unknown:closure'
        elif state == 'close-witness':
            return 'reject:closure'
        elif state != 'state':
            return 'unknown:state'
    if len(seen_indexes) != len(request):
        return 'unknown:account'
    return closure or 'match'


def compare(case, observations, mode):
    issue = request_check(case.get('profile'), case.get('request'), case.get('needsC'), mode)
    return issue or context_check(case) or account_check(case, observations, mode)
