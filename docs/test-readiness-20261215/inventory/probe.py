"""C16 reference calculation for a single invented classic-token lot. No I/O or actions."""

MAX = 2**64 - 1
STAGES = ('intent', 'builder', 'verified', 'accounting')


class Stop(Exception):
    """The first boundary that prevents the illustrative full-sale projection."""


def amount(value, field):
    if value is None:
        raise Stop('unknown:' + field)
    if (type(value) is not str or not 1 <= len(value) <= 20 or not value.isascii()
            or not value.isdecimal() or value != str(int(value)) or int(value) > MAX):
        raise Stop('reject:' + field)
    return int(value)


def inventory(facts, when):
    rows = facts.get(when)
    if facts.get('complete_' + when) is not True or not rows:
        raise Stop('unknown:' + when)
    if type(rows) is not list:
        raise Stop('reject:' + when)
    seen = set()
    total = 0
    for row in rows:
        if type(row) is not list or len(row) != 6 or None in row:
            raise Stop('unknown:' + when)
        address, authority, mint, program, decimals, raw = row
        if (type(address) is not str or not address or type(decimals) is not int
                or (authority, mint, program, decimals) != ('W', 'M', 'classic', 0)):
            raise Stop('reject:identity')
        if address in seen:
            raise Stop('reject:duplicate')
        seen.add(address)
        total += amount(raw, when)
        if total > MAX:
            raise Stop('reject:overflow')
    # This example knows how to attribute only A. A matching sum cannot add a second account.
    if seen != {'A'}:
        raise Stop('hold:membership')
    return total


def full_sale(facts):
    if facts.get('version') != 'v2':
        raise Stop('hold:legacy')
    if facts.get('state') != 'verified':
        raise Stop('hold:unsettled')
    if facts.get('attributed') is not True:
        raise Stop('unknown:origin')
    if facts.get('reserve') != ['A', 'asset-3', '11']:
        raise Stop('hold:reserve')
    basis = amount(facts.get('basis'), 'basis')
    locked = amount(facts.get('raw'), 'raw')
    if not locked or not basis:
        raise Stop('reject:lot')
    before = inventory(facts, 'before')
    if before != locked:
        raise Stop('hold:excess' if before > locked else 'hold:shortfall')

    claim, generation = facts.get('claim'), facts.get('generation')
    if not all(type(key) is str and key for key in (claim, generation)):
        raise Stop('unknown:identity')
    expected = [claim, generation, 'A', facts['raw']]
    for stage in STAGES:
        if stage == 'verified' and (facts.get('finalized') is not True or facts.get('error_free') is not True):
            raise Stop('hold:outcome')
        if facts.get(stage) is None:
            raise Stop('unknown:' + stage)
        if facts[stage] != expected:
            raise Stop('reject:' + stage)
    if before - inventory(facts, 'after') != locked:
        raise Stop('reject:movement')
    floor = amount(facts.get('minimum'), 'minimum')
    gross = amount(facts.get('gross'), 'gross')
    if not floor or gross < floor:
        raise Stop('reject:floor')
    net = gross - amount(facts.get('fee'), 'fee') - amount(facts.get('tip'), 'tip')
    if facts.get('payer_delta') != str(net):
        raise Stop('reject:delta')
    return net, net - basis


def project(facts):
    """Return a proposed image. Keep the input claim and reserve even on a match."""
    retained = {field: facts.get(field) for field in ('generation', 'raw', 'basis', 'reserve', 'claim')}
    try:
        net, realized = full_sale(facts)
    except Stop as reason:
        # Conflicting evidence must remain visible alongside the original locked lot.
        retained['disputed_evidence'] = {key: facts.get(key) for key in ('state', 'verified', 'after', 'gross')}
        return str(reason), retained, None
    return 'matched', retained | {'generation': None, 'raw': '0', 'basis': '0'}, (net, realized)
