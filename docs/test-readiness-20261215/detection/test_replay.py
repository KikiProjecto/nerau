"""Checks for the independent detection timeline. No application or store operations."""

import unittest

import replay


class HistoryProgress(unittest.TestCase):
    # An independent fixture order, never inferred from contiguous Solana slots.
    order = [('first', 0), ('joint', 1), ('joint', 2)]

    def setUp(self):
        self.first, self.duplicate, self.pending, self.buy, self.other = replay.fixture()['events'][:5]

    def test_overlap_lost_reply_and_pending_resolution(self):
        newest = [self.other, self.pending]
        older = [self.pending, self.first]
        self.assertEqual(replay.progress(self.order, newest, 131000),
                         (0, 0, [(1, 'missing'), (2, 'pending')]))
        pages = newest + older + [self.duplicate]
        for sequence in (pages, pages * 2, pages[::-1]):
            self.assertEqual(replay.progress(self.order, sequence, 131000), (3, 1, [(2, 'pending')]))
            resolved = sequence + [dict(self.buy, known=132000)]
            self.assertEqual(replay.progress(self.order, resolved, 131999), (3, 1, [(2, 'pending')]))
            self.assertEqual(replay.progress(self.order, resolved, 132000), (3, 3, []))

    def test_late_conflict_reopens_completeness_only(self):
        rows = [self.first, self.pending, self.buy, self.other, dict(self.buy, known=132000, amount=4)]
        self.assertEqual(replay.progress(self.order, rows, 131999), (3, 3, []))
        self.assertEqual(replay.progress(self.order, rows, 132000), (3, 1, [(2, 'conflict')]))
        self.assertEqual(replay.progress(self.order, rows[::-1], 131999), (3, 3, []))

    def test_hole_and_known_later_record(self):
        self.assertEqual(replay.progress(self.order, [self.first, self.other], 131000),
                         (1, 1, [(2, 'missing')]))
        self.assertEqual(replay.progress(self.order, [self.first, self.buy, self.other], 131000),
                         (3, 1, [(2, 'conflict')]))

    def test_unknown_partition(self):
        for order in ([], [('first', False)], [('first', 0)] * 2, self.order[1:]):
            with self.subTest(order=order), self.assertRaises(ValueError):
                replay.progress(order, [self.first], 131000)


class CutoffExamples(unittest.TestCase):
    def setUp(self):
        self.data = replay.fixture()
        self.first = self.data['events'][0]

    def observe(self, events, cutoff=120000, end=120000, gaps=()):
        return replay.view(dict(self.data, events=events, gaps=gaps), end, cutoff)

    def test_all_literal_views_and_rebuild(self):
        expected = self.data['expected']
        self.assertEqual(len(expected), 10)
        for sequence in (self.data['events'], self.data['events'][::-1], self.data['events'] * 3):
            self.assertEqual(list(replay.trace(dict(self.data, events=sequence))), expected)

    def test_closed_window_in_milliseconds(self):
        for moment, count in ((89999, 0), (90000, 1), (120000, 1), (120001, 0)):
            event = dict(self.first, at=moment, known=moment)
            with self.subTest(moment=moment):
                self.assertEqual(self.observe([event], cutoff=120001)['count'], count)

    def test_reconstruction_and_delayed_knowledge(self):
        self.assertEqual(replay.projection_examples(), (2, 0, 1))
        delayed = dict(self.first, known=130000)
        self.assertEqual(self.observe([delayed])['identities'], [])
        self.assertEqual(self.observe([delayed], cutoff=129999)['count'], 0)
        self.assertEqual(self.observe([delayed], cutoff=130000)['count'], 1)
        self.assertEqual(self.observe([delayed], gaps=self.data['gaps'])['count'], None)

    def test_duplicate_does_not_move_event_or_restore_old_state(self):
        duplicate = dict(self.first, known=129999)
        self.assertEqual(self.observe([duplicate, self.first], cutoff=140000, end=140000)['count'], 0)
        invalid = dict(self.first, revision=2, known=125000, state='invalidated')
        series = [self.first, invalid, duplicate]
        self.assertEqual(self.observe(series)['count'], 1)
        self.assertEqual(self.observe(series, cutoff=130000)['count'], 0)

    def test_future_corrections_do_not_change_previous_view(self):
        expected = self.observe([self.first])
        for newer in (dict(self.first, known=120001, amount=50),
                      dict(self.first, known=121000, revision=2, state='invalidated')):
            self.assertEqual(self.observe([self.first, newer]), expected)
        late_gap = dict(self.data['gaps'][0], known=125000)
        self.assertEqual(self.observe([self.first], gaps=[late_gap]), expected)

    def test_overlap_and_repair(self):
        for left, right, reason in ((0, 89999, []), (89999, 90000, ['gap']),
                                    (120000, 120001, ['gap']), (120001, 120002, [])):
            gap = {'from': left, 'through': right, 'known': 120003, 'repaired': 120005}
            self.assertEqual(self.observe([], 120004, gaps=[gap])['holds'], reason)
            self.assertEqual(self.observe([], 120005, gaps=[gap])['count'], 0)
        open_gap = dict(self.data['gaps'][0], repaired=None)
        self.assertIsNone(self.observe([], 900000, gaps=[open_gap])['count'])

    def test_conflicting_identity_or_revision(self):
        for change in (dict(amount=8), dict(wallet='B'), dict(at=99000), dict(revision=3),
                       dict(revision=2, known=101000), dict(revision=2, known=100001),
                       dict(revision=2, amount=8)):
            other = dict(self.first, known=102000) | change
            for records in [[self.first, other], [other, self.first]]:
                with self.subTest(change=change):
                    result = self.observe(records)
                    self.assertEqual((result['count'], result['holds']), (None, ['conflict']))

    def test_wallet_attribution(self):
        events = [dict(self.first, path=i, wallet=w) for i, w in enumerate(('A', 'A-linked', 'B'))]
        self.assertEqual(self.observe(events)['identities'], ['A', 'B'])
        self.assertEqual(self.observe(events + [dict(self.first, path=3, wallet='unresolved')])['holds'],
                         ['membership'])

    def test_cohort_must_be_known_even_for_an_empty_window(self):
        self.data['cohort'] = None
        self.assertIsNone(self.observe([])['count'])
        self.data['cohort'] = {}
        self.assertEqual(self.observe([])['count'], 0)
        self.assertEqual(self.observe([self.first])['holds'], ['membership'])
        for identity in (None, '', ' A', 'A ', 1):
            self.data['cohort'] = {'A': identity}
            self.assertIsNone(self.observe([self.first])['count'])
            self.assertIsNone(self.observe([])['count'])

    def test_late_gap_and_independent_obligations(self):
        gap = dict(self.data['gaps'][0], known=125000)
        pending = self.data['events'][2]
        confirmed = dict(self.data['events'][3], known=126000)
        rows = [pending, confirmed]
        self.assertEqual(self.observe(rows, 124999, gaps=[gap])['holds'], ['pending'])
        self.assertEqual(self.observe(rows, 125000, gaps=[gap])['holds'], ['gap', 'pending'])
        self.assertEqual(self.observe(rows, 126000, gaps=[gap])['holds'], ['gap'])
        self.assertEqual(self.observe(rows, 130000, gaps=[gap])['count'], 1)
        self.assertEqual(self.observe([pending], 130000, gaps=[gap])['holds'], ['pending'])

    def test_gap_repair_cannot_clear_another_gap(self):
        gap = self.data['gaps'][0]
        later = dict(gap, through=119999, repaired=130001)
        for gaps in ([gap, later], [later, gap]):
            self.assertIsNone(self.observe([], 130000, gaps=gaps)['count'])
            self.assertEqual(self.observe([], 130001, gaps=gaps)['count'], 0)

    def test_invalidated_occurrence_cannot_be_reopened(self):
        invalid = dict(self.first, revision=2, known=110000, state='invalidated')
        restored = dict(self.first, revision=3, known=120000)
        self.assertEqual(self.observe([self.first, invalid])['count'], 0)
        self.assertEqual(self.observe([restored, invalid, self.first])['holds'], ['conflict'])

    def test_conflict_cannot_mask_malformed_input(self):
        rows = [self.first, dict(self.first, amount=99), dict(self.first, amount=False)]
        for sequence in (rows, rows[::-1]):
            with self.assertRaises(ValueError):
                self.observe(sequence)

    def test_unknown_containers_and_malformed_clocks(self):
        for change in (dict(coverage_ms=[120000, 90000]), dict(coverage_ms=[0, True]),
                       dict(events={}), dict(gaps={}), dict(events=[{}]), dict(gaps=[{}])):
            with self.subTest(change=change), self.assertRaises(ValueError):
                replay.view(self.data | change, 120000, 120000)
        for change in (dict(tx=' first'), dict(wallet=True), dict(wallet=''), dict(wallet=[])):
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.observe([self.first | change])

    def test_loss_of_history_stays_unknown(self):
        for coverage in ([90001, 120000], [90000, 119999]):
            self.data['coverage_ms'] = coverage
            self.assertIsNone(self.observe([])['count'])
        self.data['coverage_ms'] = [90000, 120000]
        self.assertEqual(self.observe([])['count'], 0)

    def test_malformed_measurements(self):
        for change in (dict(known=None), dict(at=False), dict(known=99999), dict(amount=0),
                       dict(tx=''), dict(path=-1), dict(state='maybe'), dict(revision=0)):
            with self.subTest(change=change), self.assertRaises(ValueError):
                self.observe([self.first | change])
        with self.assertRaises(ValueError):
            self.observe([], cutoff=119999)
        with self.assertRaises(ValueError):
            self.observe([], gaps=[dict(self.data['gaps'][0], repaired=110000)])


if __name__ == '__main__':
    unittest.main()
