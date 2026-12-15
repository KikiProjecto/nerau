"""Mutation tests for the saved source inventory. All changes stay in memory."""

import unittest

import check


class PortfolioTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.files, cls.code = check.source_files()
        cls.guide = (check.HERE / 'README.md').read_text()

    def setUp(self):
        self.data = check.inventory()

    def test_bound_source_and_guide(self):
        check.check_limits(self.data)
        self.assertEqual((len(self.files), len(self.code)), (168, 73))
        self.assertEqual(check.check_map(self.data, self.code), 65)
        self.assertEqual(check.check_guide(self.data, self.guide), 31)

    def test_missing_extra_or_changed_input(self):
        names = set(self.files)
        for paths in (names - {'internal/exec/balance.go'}, names | {'cmd/new/writer.go'}):
            with self.assertRaisesRegex(AssertionError, 'source set changed'):
                check.load_sources(self.files, paths)
        with self.assertRaises(AssertionError):
            check.load_sources(dict(self.files, **{'go.mod': '0' * 64}), names)

    def test_omitted_and_swapped_callers(self):
        for method, other in [('SaveTrade', 'ClosePosition'), ('Sell', 'SaveTrade')]:
            calls = check.inventory()['calls']
            exit_calls = calls['internal/pipeline/positions.go']['attemptExit']
            exit_calls[method], exit_calls[other] = exit_calls[other], exit_calls[method]
            with self.assertRaisesRegex(AssertionError, 'caller'):
                check.check_map(dict(self.data, calls=calls), self.code)
        del self.data['calls']['internal/telegram/bot.go']['onPnL']
        with self.assertRaisesRegex(AssertionError, 'caller'):
            check.check_map(self.data, self.code)

    def test_missing_exit_and_invented_dispatch(self):
        for index, via in [(0, ['CreateIntent']), (1, ['mutate']), (2, ['run']),
                           (6, ['executeBuy', 'flattenUnrecorded/attemptFlatten']),
                           (6, ['executeBuy', 'executeBuy/attemptFlatten', 'exitPosition/attemptExit']),
                           (7, ['attemptExit'])]:
            data = check.inventory()
            data['writers'][index]['via'] = via
            with self.subTest(writer=index+1, via=via), self.assertRaises(AssertionError):
                check.check_map(data, self.code)

    def test_wrong_relation_ordinal_argument_or_line(self):
        for index, change in [(0, dict(columns=['nerau_order_journal.snapshot'] * 2,
                                        arguments=['$2=blob'] * 2)),
                              (1, dict(columns=['nerau_order_journal.revision'])),
                              (2, dict(arguments=['$1=blob'])), (3, dict(arguments=['$5=b'])),
                              (4, dict(bind_line=724)), (5, dict(bind_line=725)),
                              (6, dict(bind_line=287)), (7, dict(arguments=['$15=pos.EntryUSD']))]:
            data = check.inventory()
            data['writers'][index].update(change)
            with self.subTest(writer=index+1, change=change), self.assertRaises(AssertionError):
                check.check_map(data, self.code)

    def test_changed_sql_or_go_call(self):
        for index, line, before, after in [
                (0, 343, '$2,$3', '$3,$2'), (1, 261, 'snapshot=$1', 'snapshot=$2'),
                (4, 725, 'r.Projection.USDQuote', 'r.Projection.USDQuoteOther'),
                (6, 291, 'res.USDQuote, res.At', 'res.USDQuote'),
                (7, 338, 'Exec(ctx, q,', 'Exec(ctx, other,')]:
            row = self.data['writers'][index]
            lines = list(self.code[row['file']])
            self.assertIn(before, lines[line-1])
            lines[line-1] = lines[line-1].replace(before, after)
            with self.subTest(line=line), self.assertRaises(AssertionError):
                check.check_bindings(row, lines)

    def test_writer_identity_and_payload(self):
        for change in [dict(group='P0'), dict(payload='driver'), dict(approved=True)]:
            data = check.inventory()
            data['writers'][0].update(change)
            with self.subTest(change=change), self.assertRaises(AssertionError):
                check.check_map(data, self.code)
        rows = self.data['writers']
        rows[4], rows[5] = dict(rows[5], id='W5'), dict(rows[4], id='W6')
        with self.assertRaises(AssertionError):
            check.check_map(self.data, self.code)

    def test_claims_cannot_expand(self):
        for key, old in self.data['claim'].items():
            claim = dict(self.data['claim'])
            claim[key] = not old if type(old) is bool else 'assumed'
            with self.subTest(key=key), self.assertRaises(AssertionError):
                check.check_limits(dict(self.data, claim=claim))
        for key in ('parents', 'domains', 'parameter_cases', 'principal_groups', 'observed_principals'):
            with self.subTest(key=key), self.assertRaises(AssertionError):
                check.check_limits(dict(self.data, **{key: {}}))

    def test_invalid_inventory(self):
        for raw in ('{', '{} {}', '{"claim":{"history":null,"history":true}}',
                    '{"line":1.0}', '{"line":NaN}', '{"line":Infinity}'):
            with self.subTest(raw=raw), self.assertRaises((AssertionError, ValueError)):
                check.inventory(raw)
        with self.assertRaises(AssertionError):
            check.check_limits(check.inventory('{}'))

    def test_guide_disagreement(self):
        for old, new in [('`exitPosition/attemptExit`', '`attemptExit`'), ('`$1=a`', '`$2=a`'),
                         ('| D01 | U |', '| D01 | A |'), ('| A01 |', '| A02 |'), ('| C14 |', '')]:
            self.assertIn(old, self.guide)
            with self.subTest(old=old), self.assertRaises((AssertionError, ValueError)):
                check.check_guide(self.data, self.guide.replace(old, new, 1))


if __name__ == '__main__':
    unittest.main()
