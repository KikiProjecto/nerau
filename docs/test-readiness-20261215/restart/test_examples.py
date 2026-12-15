"""Exercise the observer's expectations on synthetic event lists only."""

import hashlib
import json
import unittest
from pathlib import Path

FIXTURE = 'c8ad5501e8bcb5cfc46dc1ff3c0b9e1b07eef446b14a4abeab83a3efde3dbc2f'


def image(facts, state):
    """Derive the economic image without using the example's expected balances."""
    buy, sell = facts['entry'], facts['exit']
    basis = buy['principal'] + buy['fee'] + buy['tip']
    cash = facts['opening_cash'] - basis - buy['rent']
    credit = sell['proceeds'] - sell['fee'] - sell['tip']
    closed = state == 'closed'
    return dict(cash=cash + (credit if closed else 0), basis=0 if closed else basis,
                reserve=buy['rent'], realized=credit - basis if closed else 0,
                quantity=0 if closed else facts['quantity'], lot=None if closed else facts['lot'],
                pending=facts['orders']['exit'] if state == 'held' else None)


def observe(facts, schedule, events, images):
    """Check one ordered branch. Inputs are invented checkpoints, never an authority source."""
    if schedule not in ('R00', 'R05', 'R06', 'R09'):
        raise ValueError('unknown schedule')
    sale_owner = 'B' if schedule == 'R00' else 'A'
    steps = ['fence', 'call', 'verified', 'apply']
    completed = {'R00': 4, 'R05': 1, 'R06': 2, 'R09': 4}[schedule]
    entry, sale = facts['orders']['entry'], facts['orders']['exit']
    expected = [('A', f'{entry}:{step}') for step in steps]
    if sale_owner == 'B':
        expected.append(('B', 'duplicate-held'))
    expected.extend([(sale_owner, 'monitor'), (sale_owner, 'trigger')])
    expected.extend((sale_owner, f'{sale}:{step}') for step in steps[:completed])
    if completed < 4:
        expected.extend([('B', 'duplicate-held'), ('B', 'keep-hold')])
    elif schedule == 'R09':
        expected.extend([('A', 'reply-lost'), ('B', 'read-committed')])
    if events != expected:
        raise ValueError('missing, misplaced or extra checkpoint')

    recovered = {'R00': 'open', 'R05': 'held', 'R06': 'held', 'R09': 'closed'}[schedule]
    after = 'closed' if completed == 4 else 'held'
    if set(images) != {'before', 'recovered', 'after'}:
        raise ValueError('incomplete observation')
    for point, state in [('before', recovered), ('recovered', recovered), ('after', after)]:
        value = images[point]
        reference = image(facts, state)
        if value != reference or any(type(value[k]) is not type(v) for k, v in reference.items()):
            raise ValueError('image mismatch at ' + point)
    return tuple(sum(actor == owner and action.endswith(':call') for actor, action in events)
                 for owner in ('A', 'B'))


class RestartExamples(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        data = Path(__file__).with_name('examples.json').read_bytes()
        if hashlib.sha256(data).hexdigest() != FIXTURE:
            raise ValueError('restart examples changed')
        cls.facts = json.loads(data)

    def example(self, code):
        row = self.facts['schedules'][code]
        events = [(actor, event) for actor in ('A', 'B') for event in row[actor]]
        images = {k: self.facts['images'][row[k]].copy() for k in ('before', 'recovered', 'after')}
        return events, images

    def test_calls_per_process(self):
        counts = {'R00': (1, 1), 'R05': (1, 0), 'R06': (2, 0), 'R09': (2, 0)}
        self.assertEqual(set(self.facts['schedules']), counts.keys())
        for code, pair in counts.items():
            self.assertEqual(observe(self.facts, code, *self.example(code)), pair)

    def test_same_recovered_hold_with_and_without_a_call(self):
        fenced, first = self.example('R05')
        called, second = self.example('R06')
        self.assertEqual(first, second)
        self.assertEqual(first['recovered']['pending'], 'sell-1')
        self.assertEqual(fenced, [row for row in called if row != ('A', 'sell-1:call')])
        with self.assertRaisesRegex(ValueError, 'checkpoint'):
            observe(self.facts, 'R05', called, first)

    def test_same_final_cash_cannot_prove_no_resend(self):
        events, images = self.example('R09')
        self.assertEqual(images['before'], images['after'])
        for step in ('fence', 'call', 'verified', 'apply'):
            with self.assertRaisesRegex(ValueError, 'checkpoint'):
                observe(self.facts, 'R09', events + [('B', 'sell-1:' + step)], images)

    def test_missing_duplicate_and_stale_checkpoint(self):
        for code in self.facts['schedules']:
            events, images = self.example(code)
            for i, (actor, action) in enumerate(events):
                for replacement in ([], [events[i]] * 2, [('B' if actor == 'A' else 'A', action)]):
                    with self.subTest(code=code, index=i), self.assertRaisesRegex(ValueError, 'checkpoint'):
                        observe(self.facts, code, events[:i] + replacement + events[i + 1:], images)

    def test_image_loss_and_type_confusion(self):
        for code in self.facts['schedules']:
            events, images = self.example(code)
            for point, record in images.items():
                with self.assertRaisesRegex(ValueError, 'incomplete'):
                    observe(self.facts, code, events, {k: x for k, x in images.items() if k != point})
                for field, value in record.items():
                    altered = record.copy()
                    altered[field] = float(value) if type(value) is int else 'different'
                    with self.assertRaisesRegex(ValueError, point):
                        observe(self.facts, code, events, images | {point: altered})

    def test_wrong_lot_or_principal_despite_conservation(self):
        events, images = self.example('R00')
        for point, change in [('recovered', {'lot': 'lot-8'}), ('recovered', {'basis': 118, 'reserve': 0}),
                              ('after', {'cash': 1026, 'reserve': 0}), ('after', {'realized': 37})]:
            with self.assertRaisesRegex(ValueError, point):
                observe(self.facts, 'R00', events, images | {point: images[point] | change})


if __name__ == '__main__':
    unittest.main()
