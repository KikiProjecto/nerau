"""Negative controls on copies of the receipts. Never launch a recorded command."""

import copy
import json
import unittest

import check
from framing import HERE, LONG, MODEL, PARENT, check_stream, previous


class ContractEvidence(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.expected = previous.load(HERE / 'expected.json')
        cls.scope = previous.load(HERE / 'scope.json')
        cls.job = cls.scope['runs']['ordinary']
        cls.receipt = previous.load(HERE / 'ordinary-result.json')
        cls.events = list(map(previous.decode, (HERE / 'ordinary.stdout').read_bytes().splitlines()))
        cls.frame = [i for i, ev in enumerate(cls.events)
                     if ev.get('Test') == PARENT and ev['Action'] == 'output'][1:-1]

    def verify_copy(self, events):
        raw = b''.join(json.dumps(e).encode() + b'\n' for e in events)
        receipt = dict(self.receipt, stdout_sha256=previous.sha(raw))
        return check_stream(raw, self.job, receipt, self.expected)

    def test_framing_is_distinct_from_a_structured_pair(self):
        pairs = self.verify_copy(self.events)
        self.assertIn((MODEL, PARENT), pairs)
        self.assertNotIn((MODEL, LONG), pairs)
        self.assertEqual(len(self.frame), 10)
        self.assertEqual(len([n for _, n in pairs if '/' not in n]), 138)

    def test_incomplete_or_repeated_frame(self):
        start, end = self.frame[0], self.frame[-1] + 1
        before, frames, after = self.events[:start], self.events[start:end], self.events[end:]
        for bad in ([], frames[1:], frames[:-1], frames + frames, frames[5:] + frames[:5]):
            with self.subTest(count=len(bad)), self.assertRaises(AssertionError):
                self.verify_copy(before + bad + after)

    def test_frame_contents_and_owner(self):
        for offset, edits in [(0, {'Test': 'TestOther'}), (1, {'Output': 'a' * 1023 + 'b'}),
                              (5, {'Output': self.events[self.frame[5]]['Output'].replace('PASS', 'FAIL')}),
                              (7, {'Package': 'nerau/internal/render'})]:
            events = self.events.copy()
            i = self.frame[offset]
            events[i] = events[i] | edits
            with self.subTest(offset=offset), self.assertRaises(AssertionError):
                self.verify_copy(events)

    def test_missing_package_pass_or_ordinary_skip(self):
        for i in (next(i for i, e in enumerate(self.events) if e['Action'] == 'pass' and 'Test' in e),
                  next(i for i, e in enumerate(self.events) if e['Action'] == 'pass' and 'Test' not in e)):
            for replacement in ([], [dict(self.events[i], Action='skip')]):
                with self.subTest(line=i+1), self.assertRaises(AssertionError):
                    self.verify_copy(self.events[:i] + replacement + self.events[i+1:])

    def test_excluded_tests_cannot_be_substituted(self):
        eligible = {(p, t) for p, names in self.expected.items() for t in names if '/' not in t}
        for extra in (MODEL, 'nerau/internal/store'):
            names = copy.deepcopy(self.expected)
            names.setdefault(extra, []).append('TestLegacyPriceBasisIsNotReinterpreted')
            names[extra].sort()
            with self.subTest(package=extra), self.assertRaises(AssertionError):
                check.selection(self.scope, names, eligible)


if __name__ == '__main__':
    unittest.main()
