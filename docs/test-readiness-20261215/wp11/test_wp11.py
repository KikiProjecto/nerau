"""Regression cases for review evidence and decision-time examples. No application commands."""

import hashlib
import json
import unittest

import check
import replay


class MappingTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.index = json.loads(check.checked(check.ROOT / 'docs/next-phases-20261215/acceptance.json', check.INDEX))

    def test_exact_tables(self):
        routes, cases = check.local_controls(self.index)
        self.assertEqual(len(routes), 54)
        self.assertEqual(len(cases), 54)

    def test_changed_dispositions_and_order(self):
        for file, rows in [('controls.md', self.index['rows'][130:184]),
                           ('observation.md', self.index['rows'][184:])]:
            text = (check.HERE / file).read_text()
            first, second = [line for line in text.splitlines() if line.startswith('| 1')][:2]
            for fault in (text.replace(first, ''), text + '\n' + first,
                          text.replace(first, second), text.replace(rows[-1]['status'], 'PASSED'),
                          text.replace(rows[0]['row_key'], rows[1]['row_key'])):
                with self.subTest(file=file), self.assertRaises(AssertionError):
                    check.read_table(fault, rows)

    def stream(self, records):
        return '\n'.join(json.dumps(dict(Package='p', Action=a, **({'Test': t} if t else {})))
                         for a, t in records)

    def test_parent_pass_does_not_hide_skip(self):
        stream = self.stream([('start', None), ('run', 'TestParent'), ('run', 'TestParent/foreign'),
                              ('skip', 'TestParent/foreign'), ('pass', 'TestParent'), ('pass', None)])
        self.assertEqual(check.named_passes([stream], 1, ['TestParent/foreign'], {'p'}), {'TestParent'})
        with self.assertRaises(AssertionError):
            check.named_passes([stream], 1, packages={'p'})

    def test_order_and_completion(self):
        start, run, done, end = [('start', None), ('run', 'TestOne'), ('pass', 'TestOne'), ('pass', None)]
        for records in ([start, done, run, end], [start, run, end, done], [start, run, done],
                        [run, done, end], [start, run, done, run, done, end]):
            with self.subTest(records=records), self.assertRaises(AssertionError):
                check.named_passes([self.stream(records)], 1, packages={'p'})

    def test_prefixes_require_exact_bytes_and_effects(self):
        journal = (b'x' * 339 + b'\n') * 4
        rows = []
        for size in range(1360):
            complete = size in (340, 680, 1020)
            reason = 'INITIALIZATION_UNKNOWN' if size == 0 else 'RUN_INCOMPLETE' if complete else 'TORN_TAIL'
            report = dict(reason_codes=[reason], state_available=complete, durable_ack=False, action_allowed=False)
            rows.append(dict(retained_bytes=size, retained_sha256=hashlib.sha256(journal[:size]).hexdigest(),
                             exit=20, report=report))
        transcript = '\n'.join(map(json.dumps, rows))
        check.verify_prefixes(journal, transcript)
        for fault in (transcript.replace(rows[2]['retained_sha256'], rows[1]['retained_sha256']),
                      transcript.replace('"durable_ack": false', '"durable_ack": true', 1),
                      transcript.replace('RUN_INCOMPLETE', 'TORN_TAIL', 1), transcript.rsplit('\n', 1)[0]):
            with self.assertRaises((AssertionError, ValueError)):
                check.verify_prefixes(journal, fault)


class ReplayTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.files = replay.inputs()
        cls.policy = cls.files['fixtures/edges-policy.json']
        cls.cutoff = replay.instant(cls.policy['cutoff'])
        cls.late = cls.files['fixtures/backfilled.json']

    def test_known_at_cutoff(self):
        results = [(label, at['sales'], at['active'], at['units'], later['sales'], status)
                   for label, at, later, status in replay.timing_results(self.files)]
        self.assertEqual(results, [
            ('before', 30, 0, 0, 30, 'unqualified'), ('at', 30, 1, 0, 30, 'qualified'),
            ('after', 30, 1, 0, 30, 'qualified'), ('backfilled', 29, 0, 1, 30, 'qualified'),
            ('after-capture', 29, 0, 1, 29, 'unknown'), ('inside', 30, 1, 0, 30, 'qualified'),
            ('at-cutoff', 29, 0, 1, 29, 'unknown')])

    def test_knowledge_moves_one_microsecond(self):
        for time, expected in [('2026-11-27T00:33:55.773903Z', (29, 20, 1, 10, 31)),
                               ('2026-11-27T00:33:55.773904Z', (30, 21, 0, 0, 33))]:
            view = replay.timing_view(self.late, self.policy, replay.instant(time))
            self.assertEqual(tuple(view[k] for k in ('sales', 'wins', 'units', 'basis', 'subtotal')), expected)

    def test_future_information_cannot_change_visible_digest(self):
        earlier = replay.timing_view(self.late, self.policy, self.cutoff)
        events = self.late['events']
        updated = dict(events[-1], gross_lamports='99', native_delta_lamports='99')
        for changed in (events[:-1], [updated] + events[:-1], events[::-1]):
            other = dict(self.late, events=changed, closing=[])
            self.assertEqual(replay.timing_view(other, self.policy, self.cutoff), earlier)
        after = replay.instant(self.late['captured_at'])
        other = dict(self.late, events=events[:-1] + [updated])
        self.assertNotEqual(replay.timing_view(other, self.policy, after), replay.timing_view(self.late, self.policy, after))

    def test_unknown_timing_and_conflicts(self):
        first, *rest = self.late['events']
        for events in ([first, first, *rest], [dict(first, finality='unknown'), *rest],
                       [dict(first, available_at=''), *rest],
                       [dict(first, available_at='2026-11-18T00:00:00Z'), *rest]):
            with self.assertRaises(AssertionError):
                replay.timing_view(dict(self.late, events=events), self.policy, self.cutoff)

    def test_fee_versions(self):
        self.assertEqual(replay.fee_views(self.files), (None, -1, None))
        old = self.files['fixtures/fee-unknown.json']['events']
        new = self.files['fixtures/fee-corrected.json']['events']
        self.assertEqual(replay.fee_result(new * 2), -1)
        self.assertIsNone(replay.fee_result(new + old))
        self.assertIsNone(replay.fee_result(new + [dict(new[-1], id='alias')]))


class ArrivalTests(unittest.TestCase):
    enough = [(280, 280, 10, True)]

    def test_refusals_before_quote(self):
        for missing in (dict(required_at=None), dict(required_at=181), dict(fee=None),
                        dict(fee=1), dict(sell_tax=None), dict(sell_tax=False)):
            with self.subTest(missing=missing):
                state = replay.arrival_case(self.enough, **missing)
                self.assertEqual((state['result'], state['attempts'], state['arrival']), ('held', 0, None))
                self.assertEqual((state['cash'], state['units']), (1000, 0))

    def test_expiry_and_depth(self):
        for depth, expiry, expected in [
                (self.enough, 270, 'expired'), (self.enough, 280, 'expired'), (self.enough, None, 'unknown'),
                ([(240, 240, 10, True)], 300, 'unknown'), ([(280, 320, 10, True)], 300, 'unknown'),
                ([(280, 280, 6, True)], 300, 'nonfill'), ([(280, 280, 6, False)], 300, 'unknown'),
                (self.enough + [(280, 280, 6, True)], 300, 'unknown')]:
            with self.subTest(depth=depth, expiry=expiry):
                state = replay.arrival_case(depth, expires=expiry)
                self.assertEqual((state['result'], state['attempts'], state['arrival']), (expected, 1, 280))
                self.assertEqual((state['cash'], state['basis'], state['units'], state['reserve']), (1000, 0, 0, 0))
                self.assertIsNone(state['realized'])

    def test_unpriced_exit_and_correction(self):
        before = replay.arrival_case(self.enough)
        self.assertEqual(before, dict(result='open_unpriced', attempts=1, decision=230, arrival=280,
                                      cash=882, basis=107, reserve=11, units=10, realized=None))
        self.assertEqual(replay.arrival_case(self.enough * 2), before)
        self.assertEqual(replay.arrival_case(self.enough + [(280, 320, 6, True)]), before)


if __name__ == '__main__':
    unittest.main()
