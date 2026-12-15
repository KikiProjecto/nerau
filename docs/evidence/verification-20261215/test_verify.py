"""Exercise the verifier against altered in-memory copies of saved records."""

import json
import unittest
from unittest.mock import patch

import verify


class EvidenceTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.before, cls.snapshots = verify.verify_sources()
        cls.scopes, cls.runs = verify.read_runs(cls.before, cls.snapshots)
        _, cls.job, cls.result, stream, _ = cls.runs['paper-recovery', 'paper-ordinary']
        cls.events = list(map(verify.decode, stream.splitlines()))
        _, cls.output = verify.test_events(stream, cls.job, cls.result)
        verify.paper_children(cls.output)

    def test_json(self):
        for raw in ('{"n":0,"\\u006e":1}', 'NaN', '-Infinity', 'Infinity', '1e9999'):
            with self.subTest(raw=raw), self.assertRaises(AssertionError):
                verify.decode(raw)

    def test_events(self):
        start, run, output, frame, passed, *rest = self.events
        self.assertEqual(passed['Action'], 'pass')
        # Keep the time ordered so a premature package exit tests ownership.
        terminal = dict(rest[-1], Time=run['Time'])
        for name, events in {
            'missing': [start, run, output, frame, *rest],
            'duplicate': [start, run, output, frame, passed, passed, *rest],
            'skip': [start, run, output, frame, dict(passed, Action='skip'), *rest],
            'early exit': [start, run, terminal, output, frame, passed, *rest[:-1]],
            'unknown name': [start, run, dict(output, Test='TestOther'), frame, passed, *rest],
            'early output': [start, dict(output, Time=run['Time']), run, frame, passed, *rest],
            'reversed clock': [start, run, frame, output, passed, *rest],
        }.items():
            with self.subTest(name=name), self.assertRaises(AssertionError):
                verify.test_events('\n'.join(map(json.dumps, events)), self.job, self.result)

    def test_child_attribution(self):
        valid, refusal = [(pkg, name) for pkg, name in self.output if name and
                          name.startswith('TestPaperCLIV2LostOutputRecoversWithoutCollecting/')]
        swapped = dict(self.output)
        swapped[valid], swapped[refusal] = swapped[refusal], swapped[valid]
        with self.assertRaises(AssertionError):
            verify.paper_children(swapped)

    def test_child_counters(self):
        for field in ('"HTTP":0,', '"loader":0,', '"collector":0,'):
            changed = {k: s.replace(field, '', 1) for k, s in self.output.items()}
            self.assertNotEqual(changed, self.output)
            with self.subTest(field=field), self.assertRaises(KeyError):
                verify.paper_children(changed)

    def test_build_link(self):
        key = ('application', 'scenario')
        tag, job, result, out, err = self.runs[key]
        argv = job['argv'].copy()
        argv[argv.index('/nerau') - 1] = '/wrong/nerau'
        for change in ({'manifest': '0' * 64}, {'sha256': '0' * 64}, {'argv': argv}):
            runs = dict(self.runs)
            runs[key] = tag, job | change, result, out, err
            with self.subTest(field=next(iter(change))), self.assertRaises(AssertionError):
                verify.verify_builds(self.scopes, runs)

    def test_record_hash(self):
        load = verify.load
        for target, field in [('app-build-result.json', 'stdout_sha256'),
                              ('application-scope.json', 'source_sha256')]:
            def altered(path):
                obj = load(path)
                if path.name == target:
                    obj[field] = '0' * 64
                return obj

            with self.subTest(field=field), patch.object(verify, 'load', altered), self.assertRaises(AssertionError):
                verify.read_runs(self.before, self.snapshots)

    def test_report_content_even_with_matching_stream_hash(self):
        for packet, name, field, value, check in [
            ('paper-cli', 'closed-new', 'cash_lamports', '9401', verify.verify_paper),
            ('paper-cli', 'open-resume', 'journal_bytes_sha256', '0' * 64, verify.verify_paper),
            ('wallet-study', 'screen', 'activation_eligible', True, verify.verify_study),
            ('study-edges', 'edges', 'paper_review_eligible', True, verify.verify_study_edges),
        ]:
            runs = dict(self.runs)
            tag, job, result, out, err = runs[packet, name]
            altered = json.dumps(verify.decode(out) | {field: value}).encode()
            runs[packet, name] = tag, job, result | {'stdout_sha256': verify.sha(altered)}, altered, err
            with self.subTest(field=field), self.assertRaises(AssertionError):
                check(self.scopes[packet, packet], runs)

    def test_cost_correction(self):
        spec = self.scopes['study-edges', 'study-edges']
        out = self.runs['study-edges', 'correction'][3]
        verify.check_edge_report(spec, 'correction', out)
        for field, value in [('failed_costs_lamports', '6'), ('duplicate_events', '0'), ('wins', '1')]:
            study = verify.decode(out)
            study['reports'][0][field] = value
            with self.subTest(field=field), self.assertRaises(AssertionError):
                verify.check_edge_report(spec, 'correction', json.dumps(study))


if __name__ == '__main__':
    unittest.main()
