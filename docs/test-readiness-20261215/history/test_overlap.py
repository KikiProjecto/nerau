"""In-memory controls for the November comparison. No historical directory required."""

import csv
import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import check_readiness as december
from history import overlap


def stream(package, name, child=False):
    events = [('start', None), ('run', name)]
    if child:
        events.extend([('run', name + '/child'), ('skip', name + '/child')])
    events.extend([('pass', name), ('pass', None)])
    return b''.join((json.dumps(dict(Package=package, Action=action, **({'Test': test} if test else {})))
                     + '\n').encode() for action, test in events)


class OverlapChecks(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with (december.contracts.HERE / 'declarations.tsv').open() as f:
            cls.rows = list(csv.DictReader(f, delimiter='\t'))
        _, cls.gaps = december.merge(cls.rows, december.read_pair())
        index = json.loads((overlap.HERE.parents[1] / 'next-phases-20261215/acceptance.json').read_bytes())
        cls.selectors, _ = overlap.wp11.local_controls(index)
        cls.sources = json.loads((overlap.HERE / 'sources.json').read_bytes())
        with (overlap.HERE / 'overlap.tsv').open() as f:
            cls.table = list(csv.reader(f, delimiter='\t'))

    def test_package_collision_cannot_supply_another_pass(self):
        streams = [stream(p, 'TestOne') for p in ['first', 'second']]
        with self.assertRaises(AssertionError):
            overlap.stream_lines(streams, 2, packages={'first', 'second'})
        traces = overlap.projected(self.table)
        for mode in overlap.MODES:
            refs = traces['v1'][mode]
            refs['nerau/internal/source', overlap.OLD[1]] = refs.pop(overlap.OLD)
        with self.assertRaises(AssertionError):
            overlap.comparison(self.rows, self.gaps, self.selectors, self.sources, traces)

    def test_skip_is_visible_despite_parent_pass(self):
        data = [stream('paper', 'TestOne', True)]
        with self.assertRaises(AssertionError):
            overlap.stream_lines(data, 1, packages={'paper'})
        passed, skipped = overlap.stream_lines(data, 1, ['TestOne/child'], {'paper'})
        self.assertEqual(passed, {('paper', 'TestOne'): '0:2-5'})
        self.assertEqual(skipped, {('paper', 'TestOne/child'): 4})

    def test_missing_terminal_event_or_race(self):
        data = stream('paper', 'TestOne').splitlines()
        with self.assertRaises(AssertionError):
            overlap.stream_lines([b'\n'.join(data[:2] + data[-1:])], 1, packages={'paper'})
        traces = overlap.projected(self.table)
        traces['v2']['race'].popitem()
        with self.assertRaises(AssertionError):
            overlap.comparison(self.rows, self.gaps, self.selectors, self.sources, traces)

    def test_changed_behavior_cannot_inherit_the_earlier_name(self):
        traces = overlap.projected(self.table)
        for mode in overlap.MODES:
            refs = traces['v1'][mode]
            refs[overlap.OLD[0], 'TestPaperCLIPartialCaptureErrorWithholdsState'] = refs.pop(overlap.OLD)
        with self.assertRaises(AssertionError):
            overlap.comparison(self.rows, self.gaps, self.selectors, self.sources, traces)

    def test_changed_cli_file_cannot_be_credited_as_current(self):
        cli = overlap.wp11.TESTS['C']
        sources = self.sources | {'v2': self.sources['v2'] | {cli: december.contracts.digest(overlap.wp11.ROOT / cli)}}
        with self.assertRaises(AssertionError):
            overlap.comparison(self.rows, self.gaps, self.selectors, sources, overlap.projected(self.table))

    def test_matched_names_leave_the_december_gaps_intact(self):
        gaps = list(self.gaps)
        table = overlap.comparison(self.rows, gaps, self.selectors, self.sources, overlap.projected(self.table))
        self.assertEqual(table, self.table)
        self.assertEqual(gaps, self.gaps)
        self.assertEqual(len(gaps), 209)


if __name__ == '__main__':
    unittest.main()
