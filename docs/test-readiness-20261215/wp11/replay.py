"""Independent C19 examples on sealed synthetic fixtures. No application imports or execution."""

import hashlib
import json
from datetime import datetime

from check import EVIDENCE, checked


STUDY = EVIDENCE / 'study-edges-20261215'
SUMS = '8cbd1e7d2568ca8f69e4db6a3006e5f10606d5921e1ca94dfd1c4ba09f8b4ffd'
TIME_CASES = ('before', 'at', 'after', 'backfilled', 'after-capture', 'inside', 'at-cutoff')


def inputs():
    files = {}
    for line in checked(STUDY / 'SHA256SUMS', SUMS).decode().splitlines():
        digest, name = line.split('  ', 1)
        if name.startswith('fixtures/') or name.endswith('.stdout'):
            files[name] = json.loads(checked(STUDY / name, digest))
    return files


def instant(text):
    # These fixtures have UTC timestamps with at most microsecond precision.
    assert isinstance(text, str) and text.endswith('Z') and len(text) <= 27
    return datetime.fromisoformat(text)


def visible(candidate, policy, decision):
    """Return only visible occurrences. Later closing balances and coverage never enter this view."""
    assert candidate['synthetic'] is True and policy['synthetic'] is True
    start, end = map(instant, (policy['window_start'], policy['cutoff']))
    as_of = min(decision, instant(candidate['captured_at']), instant(policy['frozen_at']))
    result = []
    for event in candidate['events']:
        available = instant(event['available_at'])
        if available > as_of:
            continue
        when = instant(event['time'])
        assert available >= when and event['finality'] == 'finalized'
        if start <= when < end:
            result.append(event)
    return sorted(result, key=lambda e: (int(e['slot']), int(e['index'])))


def timing_view(candidate, policy, decision):
    """Only the alternating one-unit, zero-cost timing fixtures are supported."""
    events = visible(candidate, policy, decision)
    assert not candidate['opening']
    assert len({(e['slot'], e['index']) for e in events}) == len(events)
    assert len({e['mint'] for e in events}) == 1
    active = instant(policy['active_start'])
    lot = None
    basis = sales = wins = subtotal = activity = 0
    for e in events:
        assert (e['token_raw'], e['cost_state'], e['cost_lamports']) == ('1', 'known', '0')
        activity += instant(e['time']) >= active
        amount = int(e['gross_lamports'])
        if e['kind'] == 'buy':
            assert lot is None and e['native_delta_lamports'] == str(-amount)
            lot, basis = e['id'], amount
        else:
            assert e['kind'] == 'sell' and lot is not None and e['episode_ref'] == lot
            assert e['native_delta_lamports'] == str(amount)
            sales += 1
            subtotal += amount - basis
            wins += amount > basis
            lot, basis = None, 0
    fingerprint = hashlib.sha256(json.dumps(events, sort_keys=True, separators=(',', ':')).encode()).hexdigest()
    return dict(sales=sales, wins=wins, active=activity, units=int(lot is not None),
                basis=basis, subtotal=subtotal, visible_sha256=fingerprint)


def timing_results(files):
    policy = files['fixtures/edges-policy.json']
    cutoff = instant(policy['cutoff'])
    admissions = {a['wallet']: a for a in policy['admissions']}
    reports = {r['wallet']: r for r in files['edges.stdout']['reports']}
    for case in TIME_CASES:
        name = 'fixtures/' + case + '.json'
        candidate = files[name]
        admission = admissions[candidate['wallet']]
        report = reports[candidate['wallet']]
        assert admission['evidence_sha256'] == report['evidence_sha256']
        checked(STUDY / name, admission['evidence_sha256'])
        assert admission['capture_sha256'] == report['capture_sha256'] == candidate['capture_sha256']
        captured, reviewed, frozen = map(instant, (candidate['captured_at'], admission['reviewed_at'], policy['frozen_at']))
        assert cutoff < captured <= reviewed <= frozen
        assert all(report[k] is False for k in ('live_chain_authenticated', 'activation_eligible', 'paper_review_eligible'))
        at = timing_view(candidate, policy, cutoff)
        later = timing_view(candidate, policy, captured)
        assert int(report['resolved']) == later['sales'] and int(report['wins']) == later['wins']
        yield case, at, later, report['status']


def fee_result(events):
    """One closed lot and one duplicated failed attempt. An unsequenced conflict stays unknown."""
    unique = {}
    signatures = {}
    for event in events:
        if unique.setdefault(event['id'], event) != event:
            return None
        if signatures.setdefault(event['signature'], event['id']) != event['id']:
            return None
    assert sorted(e['kind'] for e in unique.values()) == ['buy', 'failed', 'sell']
    assert len({e['episode_ref'] for e in unique.values()}) == 1
    result = 0
    for event in unique.values():
        if event['cost_state'] != 'known' or not event['cost_lamports']:
            return None
        gross = int(event['gross_lamports'])
        delta = (gross if event['kind'] == 'sell' else -gross) - int(event['cost_lamports'])
        assert delta == int(event['native_delta_lamports'])
        result += delta
    return result


def fee_views(files):
    original, corrected = (files[f'fixtures/fee-{name}.json'] for name in ('unknown', 'corrected'))
    assert original['wallet'] == corrected['wallet'] and original['capture_sha256'] != corrected['capture_sha256']
    assert original['captured_at'] == corrected['captured_at']
    versions = []
    for label, file, candidate in [('edges', 'unknown', original), ('correction', 'corrected', corrected)]:
        policy = files[f'fixtures/{label}-policy.json']
        a, = (v for v in policy['admissions'] if v['wallet'] == candidate['wallet'])
        report, = (r for r in files[label + '.stdout']['reports'] if r['wallet'] == candidate['wallet'])
        assert policy['synthetic'] is candidate['synthetic'] is report['synthetic'] is True
        assert a['capture_sha256'] == candidate['capture_sha256'] == report['capture_sha256']
        assert a['evidence_sha256'] == report['evidence_sha256']
        checked(STUDY / f'fixtures/fee-{file}.json', a['evidence_sha256'])
        net = fee_result(candidate['events'])
        expected = {'numerator': '', 'denominator': ''} if net is None else {'numerator': str(net), 'denominator': '1'}
        assert report['period_net_realized_gross_basis_minus_current_expenses'] == expected
        assert report['duplicate_events'] == '1'
        assert all(report[k] is False for k in ('live_chain_authenticated', 'activation_eligible', 'paper_review_eligible'))
        versions.append((a['reviewed_at'], policy['frozen_at']))
    assert versions[0] == versions[1]
    old, new = original['events'], corrected['events']
    assert old[:2] == new[:2] and old[2] == old[3] and new[2] == new[3]
    assert new[2] == dict(old[2], cost_state='known', cost_lamports='3', native_delta_lamports='-3')
    return fee_result(old), fee_result(new), fee_result(old + new)


def arrival_case(depth, *, expires=300, required_at=180, fee=5, sell_tax=0):
    """One synthetic full-size route. Depth rows contain measurement time, availability, units, completeness."""
    cash = 1000
    snapshot = 180
    decision = snapshot + 20 + 30
    arrival = decision + 10 + 40
    state = dict(result='held', attempts=0, decision=decision, arrival=None, cash=cash,
                 units=0, basis=0, reserve=0, realized=None)
    if (type(required_at) is not int or not 150 <= required_at <= snapshot or
            type(fee) is not int or fee < 2 or type(sell_tax) is not int or sell_tax != 0):
        return state
    state.update(attempts=1, arrival=arrival)
    if type(expires) is not int:
        return state | {'result': 'unknown'}
    if arrival >= expires:
        return state | {'result': 'expired'}
    samples = [(units, complete) for time, known, units, complete in depth
               if time == arrival and known == arrival]
    if not samples or any(complete is not True or type(units) is not int or units < 0
                          for units, complete in samples):
        return state | {'result': 'unknown'}
    if len(set(samples)) != 1:
        return state | {'result': 'unknown'}
    if samples[0][0] < 10:
        return state | {'result': 'nonfill'}
    basis = 100 + fee + 2  # Gross plus network fee and separate tip.
    reserve = 11
    assert basis + reserve <= cash
    return state | dict(result='open_unpriced', units=10, basis=basis, reserve=reserve, cash=cash-basis-reserve)


if __name__ == '__main__':
    files = inputs()
    print('Synthetic occurrence views only. All seven dataset reviews postdate the cutoff.')
    print('fixture\tvisible sales\tactive swaps\topen units\tcapture sales\thistorical screen')
    for case, at, later, status in timing_results(files):
        print(case, at['sales'], at['active'], at['units'], later['sales'], status, sep='\t')
    print('Fee alternatives and unordered merge (None means unknown)', fee_views(files))
    print('Illustrative full-size acquisition with unavailable exit mark', arrival_case([(280, 280, 10, True)]))
