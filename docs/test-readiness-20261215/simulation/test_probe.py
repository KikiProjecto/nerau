"""Independent finite checks of the C11 examples. No RPC calls, keys or Go commands."""

import unittest
from collections import Counter

from probe import MODES, compare, examples, request_check


class SimulationExamples(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        fixture = examples()
        cls.base = fixture['baseline']
        cls.observations = fixture['observations']
        cls.cases = fixture['cases']

    def both(self, case):
        return tuple(compare(case, self.observations, mode) for mode in MODES)

    def test_literal_examples(self):
        self.assertEqual(len(self.cases), 37)
        self.assertEqual(len({name for name, *_ in self.cases}), 37)
        results = {}
        for name, patch, first, second in self.cases:
            with self.subTest(name=name):
                self.assertFalse(patch.keys() - self.base.keys() - {'needsC'})
                results[name] = self.both(self.base | patch)
                self.assertEqual(results[name], (first, second))
        self.assertEqual({name for name, (a, b) in results.items() if a != b}, {
            'named-zero', 'collapsed', 'repeated-proved', 'repeated-unproved',
            'repeated-reuse', 'reversed-proved',
        })
        for i, counts in enumerate([(4, 18, 14, 1), (7, 13, 16, 1)]):
            actual = Counter(pair[i].split(':')[0] for pair in results.values())
            self.assertEqual(actual, dict(zip(('match', 'reject', 'unknown', 'hold'), counts)))

    def test_every_baseline_evidence_field_is_needed(self):
        for field in self.base:
            with self.subTest(missing=field):
                reduced = self.base.copy()
                del reduced[field]
                self.assertNotIn('match', self.both(reduced))
        self.assertEqual(self.both(self.base | {'err': False}), ('reject:simulation',) * 2)
        for name in ('fee', 'units', 'slot'):
            for value in (False, True, -1, '1', 1.5, 2**64):
                with self.subTest(name=name, value=value):
                    self.assertEqual(self.both(self.base | {name: value}), ('reject:' + name,) * 2)

    def test_two_key_requests(self):
        # X can have a bank value. B, C and A are the entire message.
        requests = [[first, second] for first in 'ABCX' for second in 'ABCX']
        members = [r for r in requests if 'X' not in r]
        unique = [r for r in members if r[0] != r[1]]
        roles = [r for r in unique if set(r) == {'A', 'B'}]
        self.assertEqual([len(x) for x in (requests, members, unique, roles)], [16, 9, 6, 2])
        for mode in MODES:
            results = [request_check('pair', r, None, mode) for r in requests]
            self.assertEqual(Counter(results), {'reject:membership': 7, 'reject:plan': 8, None: 1})
            self.assertEqual(requests[results.index(None)], ['A', 'B'])

    def test_message_and_request_indexes_differ(self):
        message, balances = ['B', 'C', 'A'], [8, 2, 11]
        selected = [balances[message.index(key)] for key in self.base['request']]
        self.assertEqual(selected, [11, 8])
        self.assertNotEqual(selected, balances[:2])
        # An instruction referencing A twice does not require two requests.
        self.assertEqual([message[i] for i in (2, 0, 2)], ['A', 'B', 'A'])
        self.assertEqual(self.both(self.base), ('match', 'match'))

    def test_unbound_values_cannot_supply_identity(self):
        # Swap two indistinguishable bodies. Either assignment has the same wire view.
        bodies = {'A': (7, 'owner'), 'B': (7, 'owner')}
        self.assertEqual([bodies[k] for k in 'AB'], [bodies[k] for k in 'BA'])
        for labels in (['a', 'b'], ['b', 'a']):
            self.assertEqual(self.both(self.base | {'binding': 'none', 'accounts': labels}),
                             ('unknown:binding',) * 2)

    def test_occurrence_bijection(self):
        example = self.base | {'profile': 'repeated', 'request': ['A', 'A', 'B'], 'binding': 'occurrence'}
        labels = ('a', 'a1', 'b2', 'a1-reused', None)
        matches = []
        for x in labels:
            for y in labels:
                for z in labels:
                    order = [x, y, z]
                    strict, mapped = self.both(example | {'accounts': order})
                    self.assertEqual(strict, 'reject:repeat')
                    if mapped == 'match':
                        matches.append(order)
        self.assertEqual(matches, [['a', 'a1', 'b2'], ['a', 'b2', 'a1'], ['a1', 'a', 'b2'],
                                   ['a1', 'b2', 'a'], ['b2', 'a', 'a1'], ['b2', 'a1', 'a']])

    def test_malformed_examples(self):
        for patch in ({'profile': []}, {'binding': True}, {'inner': False}, {'independent': 1},
                      {'accounts': 'ab'}, {'request': 'AB'}, {'accounts': ['a', []]},
                      {'request': ['A', None]}, {'profile': 'conditional', 'needsC': 0}):
            with self.subTest(patch=patch):
                for result in self.both(self.base | patch):
                    self.assertTrue(result.startswith('reject:'))

    def test_no_implicit_zero_profile(self):
        for profile in ('pair', 'zero', None):
            for missing in ('accounts', 'request'):
                case = self.base | {'profile': profile, 'request': [], 'accounts': []}
                del case[missing]
                self.assertNotIn('match', self.both(case))

    def test_missing_state_cannot_hide_another_contradiction(self):
        for second in ('a1', 'b-closed'):
            for outcome in self.both(self.base | {'accounts': [None, second]}):
                self.assertTrue(outcome.startswith('reject:'))

    def test_symbolic_examples_unchanged(self):
        data = examples()
        for _, patch, _, _ in data['cases']:
            case = data['baseline'] | patch
            for mode in MODES:
                compare(case, data['observations'], mode)
        self.assertEqual(data, examples())


if __name__ == '__main__':
    unittest.main()
