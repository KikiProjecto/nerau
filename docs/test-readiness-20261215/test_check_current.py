"""Exercise the supplemental checker against saved records and in-memory changes only."""

import csv
import json
import unittest
from unittest.mock import patch

import check_current as current


class CurrentChecks(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.scope = current.check_inputs()
        cls.result = current.original.load(current.PACKET / 'race-result.json')
        cls.events = [json.loads(line) for line in (current.PACKET / 'race.stdout').read_bytes().splitlines()]
        cls.refs = current.read_pair()
        with (current.CHECKS / 'gaps.tsv').open() as stream:
            cls.table = list(csv.reader(stream, delimiter='\t'))

    def verify(self, events, stderr=b'', **changes):
        raw = b''.join(json.dumps(event).encode() + b'\n' for event in events)
        result = dict(self.result, stdout_sha256=current.original.sha(raw),
                      stderr_sha256=current.original.sha(stderr)) | changes
        current.read_mode('race', self.scope, result, raw, stderr)

    def test_receipt_identity_exit_and_resources(self):
        self.verify(self.events)
        for changes in ({'exit': False}, {'exit': 1}, {'run': 'ordinary'}, {'scope_sha256': '0' * 64},
                        {'source_sha256': '0' * 64}, {'stderr': b'warning'},
                        {'preflight': dict(self.result['preflight'], available_bytes=0)},
                        {'preflight': dict(self.result['preflight'], scratch_bytes=0)}):
            with self.subTest(changes=changes), self.assertRaises(AssertionError):
                self.verify(self.events, **changes)

    def test_missing_skipped_duplicate_and_misattributed_events(self):
        for i, event in enumerate(self.events):
            if event['Action'] != 'pass':
                continue
            for altered in ([], [event, event], [event | {'Action': 'skip'}],
                            [event | {'Package': 'nerau/internal/store'}],
                            [event | {'Test': 'TestPaperCLIV2Child'}]):
                with self.subTest(line=i + 1, replacement=altered), self.assertRaises(AssertionError):
                    self.verify(self.events[:i] + altered + self.events[i + 1:])

    def test_later_results_do_not_change_the_historical_gap_list(self):
        with patch.object(current.baseline, 'main', side_effect=lambda _: print('altered output')):
            with self.assertRaisesRegex(AssertionError, 'baseline differs'):
                current.prior_report([])
        with self.assertRaisesRegex(SystemExit, 'check_current.py'):
            current.prior_report(['--gaps', '--history'])

    def test_missing_race_or_prior_credit_cannot_consume_a_gap(self):
        key = next(iter(self.refs['race']))
        partial = self.refs['race'].copy()
        del partial[key]
        with self.assertRaises(AssertionError):
            current.merge(self.table, self.refs | {'race': partial})
        pos = next(i for i, row in enumerate(self.table) if row[3] == key[1])
        row = self.table[pos]
        for other in (['ordinary', *row[1:]], [*row[:2], '1', row[3]],
                      [*row[:3], 'TestPaperCLIV2Child'], self.table[-1]):
            with self.subTest(row=other), self.assertRaises(AssertionError):
                current.merge(self.table[:pos] + [other] + self.table[pos + 1:], self.refs)

    def test_stream_line_references_and_unchanged_remaining_rows(self):
        remaining = current.check_tables(self.table, self.refs)
        selected = {name for (name,) in current.EXPECTED.values()}
        self.assertEqual(remaining, [row for row in self.table if row[3] not in selected])
        self.assertIn('TestPaperCLIV2Child', {row[3] for row in remaining})
        race = self.refs['race'].copy()
        race[next(iter(race))] = '0'
        with self.assertRaisesRegex(AssertionError, 'added.tsv'):
            current.check_tables(self.table, self.refs | {'race': race})
        reordered = [*self.table[:-2], *reversed(self.table[-2:])]
        with self.assertRaisesRegex(AssertionError, 'gaps.tsv'):
            current.check_tables(reordered, self.refs)

    def test_history_cannot_consume_a_paper_or_child_gap(self):
        _, remaining = current.merge(self.table, self.refs)
        current.check_history(remaining)
        for name in ('TestPaperCLIBoundarySyntax', 'TestPaperCLIV2Child'):
            with self.subTest(name=name), self.assertRaises(AssertionError):
                current.check_history([row for row in remaining if row[3] != name])

    def test_counts_and_order_match_the_declaration_index(self):
        _, remaining = current.merge(self.table, self.refs)
        self.assertEqual(current.coverage(remaining), (294, 291, {'paired': 395, 'ordinary': 14, 'unmatched': 192}))
        with self.assertRaises(AssertionError):
            current.coverage([remaining[0], *remaining[2:], remaining[1]])

    def test_sequence_stops_on_overlapping_mode_clocks(self):
        load = current.original.load
        earlier = load(current.PACKET / 'ordinary-result.json')

        def changed(path):
            if path == current.PACKET / 'race-result.json':
                return self.result | {'start_utc': earlier['end_utc']}
            return load(path)

        with patch.object(current.original, 'load', changed), self.assertRaises(AssertionError):
            current.read_pair()


if __name__ == '__main__':
    unittest.main()
