"""Independent arithmetic for the proposed G05 fixtures. No application or storage calls."""

import unittest


def cash_effect(*, principal, proceeds, fee, priority, tip, locked, returned, delta, ceiling):
    """Check a measured payer delta and gross ceiling independently of net proceeds."""
    components = (principal, proceeds, fee, priority, tip, locked, returned, ceiling)
    if any(type(x) is not int or x < 0 for x in components) or type(delta) is not int:
        raise ValueError('incomplete or malformed measurement')
    if priority > fee:
        raise ValueError('priority exceeds total network fee')
    gross = principal + fee + tip + locked
    if gross > ceiling:
        raise ValueError('gross ceiling exceeded')
    if proceeds + returned - gross != delta:
        raise ValueError('payer delta mismatch')
    return delta, locked - returned


def risk_views(events, now):
    """Compare a rolling day and a fixed 1440-minute day in a synthetic clock."""
    rolling = calendar = unknown_debit = unknown_credit = 0
    for minute, pnl in events:
        if type(pnl) is not int:
            raise ValueError('unknown amount')
        if minute is None:
            unknown_debit += min(pnl, 0)
            unknown_credit += max(pnl, 0)
            continue
        if type(minute) is not int or minute > now:
            raise ValueError('invalid execution time')
        if minute >= now - 1440:
            rolling += pnl
        if minute // 1440 == now // 1440:
            calendar += pnl
    return rolling + unknown_debit, calendar + unknown_debit, unknown_debit, unknown_credit


class AccountingExamples(unittest.TestCase):
    buy = dict(principal=100, proceeds=0, fee=5, priority=0, tip=2, locked=11,
               returned=0, delta=-118, ceiling=118)

    def test_round_trip_and_separate_reserve_return(self):
        debit, reserve = cash_effect(**self.buy)
        cash = 1000 + debit
        basis = self.buy['principal'] + self.buy['fee'] + self.buy['tip']
        self.assertEqual((cash, basis, reserve), (882, 107, 11))
        credit, change = cash_effect(principal=0, proceeds=140, fee=5, priority=0, tip=2,
                                     locked=0, returned=0, delta=133, ceiling=7)
        cash += credit
        reserve += change
        realized = 140 - 5 - 2 - basis
        self.assertEqual((cash, reserve, realized), (1015, 11, 26))
        self.assertEqual(cash + reserve, 1000 + realized)
        # A separate hypothetical release of the same principal, outside the sale.
        refund, change = cash_effect(principal=0, proceeds=0, fee=0, priority=0, tip=0,
                                     locked=0, returned=11, delta=11, ceiling=0)
        self.assertEqual((cash + refund, reserve + change, refund + change), (1026, 0, 0))

    def test_ambiguous_historical_debit(self):
        histories = []
        for principal, rent in ((100, 5), (105, 0)):
            delta, reserve = cash_effect(**dict(self.buy, principal=principal, locked=rent, delta=-112))
            histories.append((delta, principal + 5 + 2, reserve))
        self.assertEqual(histories, [(-112, 107, 5), (-112, 112, 0)])

    def test_gross_cap_precedes_transient_rent_refund(self):
        transient = dict(self.buy, locked=14, returned=3)
        for fixture in (dict(self.buy, ceiling=117), transient, dict(transient, ceiling=120)):
            with self.assertRaisesRegex(ValueError, 'gross ceiling'):
                cash_effect(**fixture)
        self.assertEqual(cash_effect(**dict(transient, ceiling=121)), (-118, 11))

    def test_fee_included_once_and_unknowns(self):
        # Illustrative decomposition only. No nonzero priority profile is selected.
        self.assertEqual(cash_effect(**dict(self.buy, priority=2)), (-118, 11))
        for change in (dict(priority=2, delta=-120), dict(priority=6), dict(delta=-117)):
            with self.assertRaises(ValueError):
                cash_effect(**(self.buy | change))
        for component in self.buy:
            for value in (None, False, '0', 0.0):
                with self.subTest(component=component, value=value), self.assertRaises(ValueError):
                    cash_effect(**(self.buy | {component: value}))

    def test_dust_sale_and_fee_only_failure(self):
        base = dict(principal=0, fee=5, priority=0, locked=0, returned=0, ceiling=7)
        net, rent = cash_effect(**base, proceeds=3, tip=2, delta=-4)
        self.assertEqual((net, rent, net - 7), (-4, 0, -11))
        self.assertEqual(cash_effect(**base, proceeds=0, tip=0, delta=-5), (-5, 0))
        with self.assertRaisesRegex(ValueError, 'payer delta'):
            cash_effect(**base, proceeds=0, tip=2, delta=-5)

    def test_exact_price_and_raw_units(self):
        # Compare to 1/2 SOL per token by cross multiplication without float projections.
        for decimals, raw in ((0, 4), (6, 4_000_000), (9, 4_000_000_000), (9, 2**53 + 2)):
            gross = 2_000_000_000 if raw < 2**53 else 2**52 + 1
            self.assertEqual(2 * gross * 10**decimals, raw * 10**9)
            self.assertNotEqual(2 * gross * 10**decimals, (raw + 1) * 10**9)

    def test_midnight_and_attribution(self):
        # 23:59 to 00:01 across an illustrative fixed-length day.
        self.assertEqual(risk_views([(1439, -10)], 1441), (-10, 0, 0, 0))
        observations = [(1439, -6), (None, -4), (None, 9)]
        self.assertEqual(risk_views(observations, 1441), (-10, -4, -4, 9))
        attributed = [(1439, -6), (1438, -4), (None, 9)]
        self.assertEqual(risk_views(attributed, 1441), (-10, 0, 0, 9))
        self.assertEqual(risk_views(attributed, 2879), (-6, 0, 0, 9))
        self.assertEqual(risk_views(attributed, 2880), (0, 0, 0, 9))
        for event in ((1442, -1), (True, -1), (1440, None)):
            with self.assertRaises(ValueError):
                risk_views([event], 1441)


if __name__ == '__main__':
    unittest.main()
