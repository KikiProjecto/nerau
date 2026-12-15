"""Independent C06 and C07 examples for a fixed, synthetic, single-mint history."""

import hashlib
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
FIXTURE = 'ca2a7e4f66033209bbb83dfc641bd71b8eb381dcdeb6ef159ea3acf16c03d7aa'
WINDOW = 30_000


def fixture():
    raw = (HERE / 'timeline.json').read_bytes()
    if hashlib.sha256(raw).hexdigest() != FIXTURE:
        raise ValueError('changed timeline or expected outcomes')
    return json.loads(raw)


def tick(value):
    if type(value) is not int or value < 0:
        raise ValueError('invalid or missing integer')
    return value


def label(value):
    return isinstance(value, str) and bool(value) and value.strip() == value


def visible(records, cutoff):
    if not isinstance(records, (list, tuple)):
        raise ValueError('missing history')
    for row in records:
        if not isinstance(row, dict):
            raise ValueError('invalid history row')
        if tick(row.get('known')) <= cutoff:
            yield row


def selected_revision(records):
    """Check immutable fixture facts and the contiguous history known at the cutoff."""
    revisions = {}
    conflict = False
    for event in records:
        revision = tick(event.get('revision'))
        state = event.get('state')
        if revision == 0 or state not in ('pending', 'buy', 'invalidated'):
            raise ValueError('unsupported revision')
        when = tick(event.get('at'))
        if when > event['known'] or tick(event.get('amount')) == 0:
            raise ValueError('impossible time or amount')
        if not label(event.get('wallet')):
            raise ValueError('invalid wallet label')
        facts = (when, event['wallet'], event['amount'], state)
        previous = revisions.get(revision)
        if previous and previous[1] != facts:
            # Finish checking visible rows even when the first two already conflict.
            conflict = True
        if not previous or event['known'] < previous[0]:
            revisions[revision] = event['known'], facts
    if conflict:
        return None
    prior_at = -1
    prior_facts = None
    for expected, version in enumerate(sorted(revisions), 1):
        known, facts = revisions[version]
        if expected != version or known <= prior_at:
            return None
        if prior_facts and (facts[:3] != prior_facts[:3] or prior_facts[3] == 'invalidated'):
            return None
        prior_at, prior_facts = known, facts
    return prior_facts


def occurrences(events, cutoff):
    groups = {}
    for event in visible(events, tick(cutoff)):
        tx = event.get('tx')
        if not label(tx):
            raise ValueError('missing occurrence')
        groups.setdefault((tx, tick(event.get('path'))), []).append(event)
    return groups


def progress(order, events, cutoff):
    """Measure positions in a supplied, independently enumerated fixture partition."""
    if not isinstance(order, (list, tuple)) or not order:
        raise ValueError('missing partition')
    for key in order:
        if not isinstance(key, tuple) or len(key) != 2 or not label(key[0]):
            raise ValueError('invalid occurrence key')
        tick(key[1])
    groups = occurrences(events, cutoff)
    if len(set(order)) != len(order) or groups.keys() - set(order):
        raise ValueError('ambiguous partition')
    received = complete = 0
    unresolved = []
    for offset, key in enumerate(order, 1):
        if key not in groups:
            unresolved.append((offset, 'missing'))
            continue
        if received == offset - 1:
            received = offset
        facts = selected_revision(groups[key])
        if facts is None:
            unresolved.append((offset, 'conflict'))
        elif facts[-1] == 'pending':
            unresolved.append((offset, 'pending'))
        elif complete == offset - 1:
            complete = offset
    return received, complete, unresolved


def view(data, end, cutoff):
    """Report the known subset and withhold a full count if coverage is incomplete."""
    start = tick(end) - WINDOW
    if start < 0 or tick(cutoff) < end:
        raise ValueError('invalid query clocks')
    bounds = data.get('coverage_ms')
    if not isinstance(bounds, list) or len(bounds) != 2:
        raise ValueError('missing coverage bounds')
    earliest, latest = map(tick, bounds)
    if earliest > latest:
        raise ValueError('reversed coverage bounds')
    holds, identities = set(), set()
    cohort = data.get('cohort')
    if not isinstance(cohort, dict) or any(not label(k) or not label(v) for k, v in cohort.items()):
        holds.add('membership')
        cohort = {}
    if earliest > start or latest < end:
        holds.add('coverage')
    for gap in visible(data.get('gaps'), cutoff):
        left, right = tick(gap.get('from')), tick(gap.get('through'))
        repaired = gap.get('repaired')
        if left > right or (repaired is not None and tick(repaired) < gap['known']):
            raise ValueError('invalid gap')
        if left <= end and start <= right and (repaired is None or repaired > cutoff):
            holds.add('gap')

    for records in occurrences(data.get('events'), cutoff).values():
        current = selected_revision(records)
        if current is None:
            if any(start <= tick(e['at']) <= end for e in records):
                holds.add('conflict')
            continue
        at, wallet, _, state = current
        if not start <= at <= end or state == 'invalidated':
            continue
        if state == 'pending':
            holds.add('pending')
            continue
        identity = cohort.get(wallet)
        if not label(identity):
            holds.add('membership')
        else:
            identities.add(identity)
    return dict(end=end, cutoff=cutoff, identities=sorted(identities), holds=sorted(holds),
                count=None if holds else len(identities))


def projection_examples():
    """Contrast the two current score formulas with retained events under frozen inputs."""
    data = fixture()
    first, *_, later_b, later_a = data['events']
    events = [first, later_b, later_a]
    scores = {e['wallet']: e['at'] for e in events}
    retained = view(dict(data, events=events, gaps=[]), 120000, 201000)
    return (sum(90000 <= at for at in scores.values()),
            sum(90000 <= at <= 120000 for at in scores.values()), retained['count'])


def trace(data):
    for expected in data['expected']:
        observed = view(data, expected['end'], expected['cutoff'])
        if observed != expected:
            raise ValueError(f'expected {expected}, calculated {observed}')
        yield observed


if __name__ == '__main__':
    for result in trace(fixture()):
        print(json.dumps(result, sort_keys=True))
    print('Lower bound only, two bounds, retained history:', projection_examples())
