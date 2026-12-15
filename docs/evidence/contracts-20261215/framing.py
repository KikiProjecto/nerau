"""Read the one oversized test directive recorded as output by Go 1.27.5."""

import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / 'verification-20261215'))
import verify as previous

MODEL = 'nerau/internal/model'
PARENT = 'TestProviderTrustRootV2OriginProfile'
LONG = PARENT + '/invalid_https://' + 'a' * 4097


def check_stream(raw, job, result, expected):
    """Require both exact text frames in addition to all structured pairs."""
    assert type(result['exit']) is int and result['exit'] == 0
    assert previous.sha(raw) == result['stdout_sha256']
    assert expected[MODEL].count(LONG) == 1
    structured = {pkg: [n for n in names if (pkg, n) != (MODEL, LONG)]
                  for pkg, names in expected.items()}
    pairs, output = previous.test_events(raw, dict(job, expected_names=structured), result)
    assert len(pairs) == 1100
    duration = r' \([0-9]+\.[0-9]{2}s\)\n'
    pattern = (re.escape(f'=== RUN   {PARENT}\n\x16=== RUN   {LONG}\n\x16--- PASS: {LONG}')
               + duration + re.escape(f'--- PASS: {PARENT}') + duration)
    assert re.fullmatch(pattern, output[MODEL, PARENT]), 'incomplete oversized directive'
    assert all('\x16' not in text and LONG not in text for key, text in output.items()
               if key != (MODEL, PARENT)), 'unexpected extra directive'
    return pairs
