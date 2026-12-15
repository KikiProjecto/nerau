"""Check the December join using saved bytes and altered copies in memory."""

import csv
import json
import unittest
from collections import Counter
from unittest.mock import patch

import report


class ReportChecks(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.scope, cls.expected, cls.source = report.inputs()
        cls.refs = report.read_modes(cls.scope, cls.expected)
        cls.earlier = report.archived_pairs()
        with (report.prior.PACKET / 'gaps.tsv').open() as stream:
            cls.gaps = list(csv.reader(stream, delimiter='\t'))
        cls.result = report.original.load(report.PACKET / 'race-result.json')
        cls.events = [json.loads(line) for line in (report.PACKET / 'race.stdout').read_bytes().splitlines()]

    def verify_race(self, events, stderr=b'', **changes):
        raw = b''.join(json.dumps(e).encode() + b'\n' for e in events)
        # Recompute the hashes to exercise event checks independently of the manifest.
        receipt = dict(self.result, stdout_sha256=report.original.sha(raw),
                       stderr_sha256=report.original.sha(stderr)) | changes
        report.read_mode('race', self.scope, self.expected['race'], receipt, raw, stderr)

    def test_exact_dates_streams_and_declarations(self):
        added, remaining = report.join(self.gaps, self.refs, self.earlier, self.source)
        self.assertEqual(Counter(r[4] for r in added[1:]), report.ARCHIVED | {'ordinary.stdout': 16})
        parents = [r for r in added[1:] if '/' not in r[2]]
        self.assertEqual(Counter(r[3] for r in parents), {'2026-12-14': 14, '2026-12-15': 2})
        removed = {tuple(r[:3]) for r in parents}
        self.assertEqual(remaining, [r for r in self.gaps if tuple(r[1:]) not in removed])
        self.assertEqual(report.check_tables(self.gaps, self.refs, self.earlier, self.source), remaining)

    def test_receipt_identity_date_and_limits(self):
        self.verify_race(self.events)
        for changes in ({'exit': 1}, {'exit': False}, {'run': 'ordinary'}, {'stderr': b'warning'},
                        {'start_utc': self.result['start_utc'].replace('12-15', '12-14')},
                        {'scope_sha256': '0' * 64}, {'source_sha256': '0' * 64},
                        {'preflight': dict(self.result['preflight'], available_bytes=0)},
                        {'preflight': dict(self.result['preflight'], scratch_bytes=0)}):
            with self.subTest(changes=changes), self.assertRaises(AssertionError):
                self.verify_race(self.events, **changes)

    def test_dropped_duplicated_skipped_or_misattributed_events(self):
        for name in (None, 'TestToRaw', 'TestToRawRejectsUnrepresentableAmounts/NaN'):
            index = next(i for i, e in enumerate(self.events) if e.get('Test') == name and e['Action'] == 'pass')
            event = self.events[index]
            for replacement in ([], [event, event], [event | {'Action': 'skip'}],
                                [event | {'Package': 'nerau/internal/store'}]):
                with self.subTest(name=name, replacement=replacement), self.assertRaises(AssertionError):
                    self.verify_race(self.events[:index] + replacement + self.events[index + 1:])

    def test_missing_entire_child_does_not_pass_with_its_parent(self):
        for group in (self.earlier, self.refs['ordinary']):
            key = next(k for k in group if '/' in k[1])
            with self.subTest(child=key), self.assertRaises(AssertionError):
                self.verify_race([e for e in self.events if (e['Package'], e.get('Test')) != key])

    def test_wrong_archived_source_or_date(self):
        load = report.original.load
        path = report.original.OLD / 'runs.json'
        archive = load(path)
        for field, value in [('source_manifest_sha256', self.scope['source_sha256']),
                             ('end_utc', self.result['end_utc'])]:
            runs = [r | {field: value} if r['id'] == 'final-pricing' else r for r in archive['runs']]
            with self.subTest(field=field), patch.object(report.original, 'load', return_value={'runs': runs}), \
                    self.assertRaises(AssertionError):
                report.archived_pairs()

    def test_no_duplicate_or_swapped_ordinary_credit(self):
        new = self.refs['ordinary']
        a = next(k for k in self.earlier if '/' in k[1])
        b = next(k for k in new if '/' in k[1])
        with self.assertRaises(AssertionError):
            report.join(self.gaps, self.refs, self.earlier | {b: new[b]}, self.source)
        # Preserve both counts and the union while moving children to the wrong date.
        old, today = self.earlier.copy(), new.copy()
        old[b], today[a] = today.pop(b), old.pop(a)
        with self.assertRaises(AssertionError):
            report.join(self.gaps, self.refs | {'ordinary': today}, old, self.source)

    def test_declaration_status_file_and_line(self):
        i = next(i for i, r in enumerate(self.gaps) if r[0] == 'ordinary')
        status, file, line, name = self.gaps[i]
        for row in (['unmatched', file, line, name], [status, file, '1', name], self.gaps[-1]):
            with self.subTest(row=row), self.assertRaises(AssertionError):
                report.join(self.gaps[:i] + [row] + self.gaps[i + 1:], self.refs, self.earlier, self.source)
        with self.assertRaises(AssertionError):
            report.join(self.gaps, self.refs, self.earlier, self.source | {file: '0' * 64})

    def test_changed_line_reference_in_each_stream(self):
        for mode, pairs in [('archive', self.earlier), *self.refs.items()]:
            key = next(k for k in pairs if '/' in k[1])
            stream, start, end = pairs[key]
            altered = pairs | {key: (stream, end, start)}
            refs = self.refs if mode == 'archive' else self.refs | {mode: altered}
            earlier = altered if mode == 'archive' else self.earlier
            with self.subTest(mode=mode), self.assertRaisesRegex(AssertionError, 'added.tsv'):
                report.check_tables(self.gaps, refs, earlier, self.source)

    def test_prior_output_and_argument_selection(self):
        with patch.object(report.prior, 'main', side_effect=lambda _: print('changed')):
            with self.assertRaisesRegex(AssertionError, 'prior comparison differs'):
                report.prior_gaps([])
        for args in (['--history'], ['--gaps', '--history', 'root', 'extra'], ['one', 'one']):
            with self.subTest(args=args), self.assertRaisesRegex(SystemExit, 'report.py'):
                report.prior_gaps(args)

    def test_historical_pass_and_process_helper_remain_gaps(self):
        _, remaining = report.join(self.gaps, self.refs, self.earlier, self.source)
        self.assertEqual(report.check_history(remaining), 54)
        for name in ('TestPaperCLIBoundarySyntax', 'TestPaperCLIV2Child'):
            with self.subTest(name=name), self.assertRaises(AssertionError):
                report.check_history([row for row in remaining if row[3] != name])

    def test_distinct_coverage_for_each_mode_and_ordered_remainder(self):
        _, remaining = report.join(self.gaps, self.refs, self.earlier, self.source)
        self.assertEqual(report.coverage(self.gaps, remaining, self.refs), (296, 293, 14, 411, 1766, 1801))
        with self.assertRaises(AssertionError):
            report.coverage(self.gaps, [*remaining[:-2], *reversed(remaining[-2:])], self.refs)


if __name__ == '__main__':
    unittest.main()
