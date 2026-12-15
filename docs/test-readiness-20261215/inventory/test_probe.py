"""Independent C16 expectations for synthetic inventory and economic images."""

import json
import unittest
from copy import deepcopy
from pathlib import Path

from probe import project


def lot(raw):
    row = deepcopy(BASE)
    row['raw'] = row['before'][0][-1] = raw
    for step in STEPS:
        row[step][-1] = raw
    return row


EXAMPLES = json.loads(Path(__file__).with_name('examples.json').read_bytes())
BASE = EXAMPLES['baseline']
STEPS = ('intent', 'builder', 'verified', 'accounting')


class InventoryChecks(unittest.TestCase):
    def check_case(self, facts, reason):
        original = deepcopy(facts)
        outcome, image, credit = project(facts)
        self.assertEqual(facts, original)
        self.assertEqual(outcome, reason)
        if reason != 'matched':
            self.assertIsNone(credit)
            disputed = image.pop('disputed_evidence')
            self.assertEqual(disputed, {k: original.get(k) for k in ('state', 'verified', 'after', 'gross')})
            self.assertEqual(image, {k: original.get(k) for k in ('generation', 'raw', 'basis', 'reserve', 'claim')})
        else:
            self.assertEqual(image, dict(generation=None, raw='0', basis='0', reserve=['A', 'asset-3', '11'],
                                         claim='order-7'))
            self.assertEqual(credit, (133, 26))

    def test_literal_outcomes_and_preserved_obligations(self):
        rows = EXAMPLES['cases']
        self.assertEqual(len({name for name, _, _ in rows}), len(rows))
        self.assertEqual(len(rows), 39)
        for name, change, expected in rows:
            with self.subTest(example=name):
                self.assertLessEqual(change.keys(), BASE.keys())
                self.check_case(BASE | change, expected)

    def test_every_field_is_required(self):
        for key in BASE:
            with self.subTest(omitted=key):
                row = BASE.copy()
                del row[key]
                self.assertIsNone(project(row)[2])
        for key in ('attributed', 'complete_before', 'complete_after', 'finalized', 'error_free'):
            for value in (None, 1, 'true', False):
                self.assertIsNone(project(BASE | {key: value})[2])

    def test_all_two_account_partitions_and_orders(self):
        for a in range(11):
            rows = [['A', 'W', 'M', 'classic', 0, str(a)], ['B', 'W', 'M', 'classic', 0, str(10 - a)]]
            for order in (rows, rows[::-1]):
                self.check_case(BASE | {'before': order}, 'hold:membership')
                self.check_case(BASE | {'before': [['A', *r[1:]] for r in order]}, 'reject:duplicate')

    def test_account_identity_and_absence_on_both_sides(self):
        for when in ('before', 'after'):
            for i, wrong in enumerate(('B', 'other-authority', 'other-mint', 'extensions', False, '01')):
                row = list(BASE[when][0])
                row[i] = None
                self.check_case(BASE | {when: [row]}, 'unknown:' + when)
                row[i] = wrong
                reason = {0: 'hold:membership', 5: 'reject:' + when}.get(i, 'reject:identity')
                self.check_case(BASE | {when: [row]}, reason)

    def test_independent_stage_bindings(self):
        for step in STEPS:
            for i, wrong in enumerate(('other', 'lot-8', 'B', '9')):
                changed = list(BASE[step])
                changed[i] = wrong
                self.check_case(BASE | {step: changed}, 'reject:' + step)
        # Agreement downstream does not correct a builder that consumes an extra unit.
        wrong = ['order-7', 'lot-7', 'A', '11']
        self.check_case(BASE | dict(builder=wrong, verified=wrong, accounting=wrong), 'reject:builder')

    def test_relative_tolerance_and_display_collision(self):
        for requested, observed in ((1_000_000, 999_999), (1_000_000, 1_000_001), (2**53 + 1, 2**53)):
            self.assertLessEqual(abs(float(requested) - float(observed)), float(requested) * 1e-6)
            for step in STEPS:
                row = lot(str(requested))
                row[step][-1] = str(observed)
                self.check_case(row, 'reject:' + step)
        self.assertEqual(float(2**53 + 1), float(2**53))
        for units in (1, 2**53 + 1, 2**64 - 1):
            self.check_case(lot(str(units)), 'matched')

    def test_raw_domain_even_if_every_stage_agrees(self):
        for raw in ('0', None, 10, True, 10.0, '', '010', '-1', '+1', '1e1', '10.0', '１０',
                    '10\n', str(2**64), '9' * 5000):
            self.assertIsNone(project(lot(raw))[2])

    def test_ambiguous_fence_survives_changed_balance(self):
        for state in ('fenced', 'pending', 'unknown'):
            for after in (None, [], BASE['before'], BASE['after']):
                self.check_case(BASE | dict(state=state, after=after), 'hold:unsettled')

    def test_reserve_identity_and_payer_delta(self):
        for reserve in (None, ['B', 'asset-3', '11'], ['A', 'asset-4', '11'], ['A', 'asset-3', '0']):
            self.check_case(BASE | dict(reserve=reserve), 'hold:reserve')
        for key, wrong in (('gross', '141'), ('fee', '6'), ('tip', '1'), ('payer_delta', 133)):
            self.check_case(BASE | {key: wrong}, 'reject:delta')


if __name__ == '__main__':
    unittest.main()
