"""Read-only controls for the December index, November references and example receipts."""

import csv
import json
import unittest
from pathlib import Path
from unittest.mock import patch

import check_readiness as checks
from history import overlap


class EvidenceChecks(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        spec, cls.expected = checks.check_inputs()
        cls.job = spec['runs']['race']
        cls.receipt = checks.original.load(checks.PACKET / cls.job['result'])
        cls.events = [json.loads(line) for line in (checks.PACKET / cls.job['stdout']).read_bytes().splitlines()]
        cls.refs = checks.read_pair()
        with (checks.contracts.HERE / 'declarations.tsv').open() as stream:
            cls.rows = list(csv.DictReader(stream, delimiter='\t'))

    def verify(self, events, **changes):
        data = b''.join(json.dumps(e).encode() + b'\n' for e in events)
        receipt = self.receipt | {'stdout_sha256': checks.original.sha(data)} | changes
        checks.read_mode('race', self.job, receipt, data, b'', self.expected)

    def test_missing_extra_or_skipped_child_with_new_digest(self):
        pos = next(i for i, e in enumerate(self.events) if e['Action'] == 'pass' and '/' in e.get('Test', ''))
        child = self.events[pos]
        for altered in ([], [child, child], [child | {'Action': 'skip'}]):
            with self.assertRaises(AssertionError):
                self.verify(self.events[:pos] + altered + self.events[pos + 1:])

    def test_mode_scope_and_exit_are_bound(self):
        for changes in ({'run': 'ordinary'}, {'scope_sha256': '0' * 64}, {'exit': 1}, {'exit': False}):
            with self.assertRaises(AssertionError):
                self.verify(self.events, **changes)

    def test_missing_race_or_duplicate_credit(self):
        key = next(iter(self.refs['race']))
        incomplete = self.refs['race'].copy()
        del incomplete[key]
        with self.assertRaises(AssertionError):
            checks.merge(self.rows, self.refs | {'race': incomplete})
        for old in ('paired', 'ordinary'):
            rows = [r | {'december': old} if r['test'] == key[1].split('/')[0] else r for r in self.rows]
            with self.assertRaises(AssertionError):
                checks.merge(rows, self.refs)

    def test_gap_report_and_raw_line_numbers(self):
        new, gaps = checks.merge(self.rows, self.refs)
        self.assertEqual(len(gaps), 209)
        self.assertEqual(len(new[1:]), 18)
        for path, _, name, _, _, start, end in new[1:]:
            for action, line in [('run', start), ('pass', end)]:
                event = self.events[int(line) - 1]
                self.assertEqual(event['Action'], action)
                self.assertEqual(event['Test'], name)
                self.assertEqual(event['Package'], 'nerau/' + path.rsplit('/', 1)[0])

    def test_clock_order_requires_utc(self):
        first = self.receipt['start_utc']
        for a, b in ((first, first), (self.receipt['end_utc'], first),
                     (first.replace('+00:00', '+01:00'), self.receipt['end_utc'])):
            with self.assertRaises(AssertionError):
                checks.timeline(a, b)

    def test_ledger_sources_and_gap_flag(self):
        for flag in ([], ['--gaps']):
            enabled = bool(flag)
            self.assertEqual(checks.options(flag), (enabled, [], None))
            pair = ['original.json', 'joined.json']
            self.assertEqual(checks.options(flag + pair), (enabled, pair, None))
            self.assertEqual(checks.options(flag + ['--history', 'archive']), (enabled, [], Path('archive')))

    def test_ambiguous_or_missing_paths_fail_before_reading_evidence(self):
        for args in (['file'], ['file', './file'], ['--gaps', '--gaps'], ['--unknown', 'here'],
                     ['--history'], ['--history', ''], ['--history', '--gaps'], ['file', '--history'],
                     ['--history', 'archive', 'original', 'joined'], ['--history', 'a', '--history', 'b']):
            with self.subTest(args=args), self.assertRaisesRegex(SystemExit, 'Usage'):
                checks.main(args)

    def test_history_uses_original_pair_and_keeps_all_december_gaps(self):
        root = Path('archive')
        _, gaps = checks.merge(self.rows, self.refs)
        with (patch.object(checks.original, 'main') as ledger,
              patch.object(overlap, 'verify') as comparison, patch('builtins.print') as output):
            checks.main(['--gaps', '--history', str(root)])
        ledger.assert_called_once_with(overlap.ledger_paths(root))
        comparison.assert_called_once_with(self.rows, gaps, root)
        emitted = [call.args for call in output.call_args_list if call.kwargs.get('sep') == '\t']
        self.assertEqual(emitted, gaps)

    def test_portable_comparison_rejects_missing_historical_gap(self):
        _, gaps = checks.merge(self.rows, self.refs)
        with patch.object(overlap, 'extract') as archive:
            overlap.verify(self.rows, gaps)
            with self.assertRaises(AssertionError):
                overlap.verify(self.rows, [row for row in gaps if row[3] != 'TestPaperCLIBoundarySyntax'])
            archive.assert_not_called()

    def test_inventory_requires_exact_rows_and_successful_receipt(self):
        folder = checks.HERE / 'inventory'
        load = checks.original.load
        scope, receipt = load(folder / 'scope.json'), load(folder / 'receipt.json')
        row = scope['rows'][0]
        for filename, record in [
            ('scope.json', scope | {'rows': [row | {'status': 'accepted'}, *scope['rows'][1:]]}),
            ('scope.json', scope | {'rows': [{'ordinal': row['ordinal']}, *scope['rows'][1:]]}),
            ('receipt.json', receipt | {'exit': False}),
            ('receipt.json', receipt | {'names': receipt['names'][:-1]}),
            ('receipt.json', receipt | {'inputs_after_sha256': {}}),
        ]:
            def altered(path):
                return record if path == folder / filename else load(path)

            with self.subTest(filename=filename), patch.object(checks.original, 'load', altered), self.assertRaises(AssertionError):
                checks.check_studies()


if __name__ == '__main__':
    unittest.main()
