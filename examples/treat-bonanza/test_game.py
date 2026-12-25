"""Reconstruct every archived board without the generator or client."""
from collections import Counter
import json
from pathlib import Path
import subprocess
from zipfile import ZipFile

OUT = Path(__file__).resolve().parents[2] / 'bin' / 'games'


def check(event, factor, pays):
    board = event['board']
    assert event['type'] == 'treat.v1' and len(board) == 20
    assert set(board) <= set('012345')
    total = count = 0
    for step in event['steps']:
        counts = Counter(board)
        matched = sorted(s for s in counts if counts[s] >= 6)
        assert matched and ''.join(matched) == step['symbols']
        total += sum(pays[int(s)][min(counts[s]-6, 3)] for s in matched) * factor
        refill = step['add']
        assert set(refill) <= set('012345')
        assert len(refill) == sum(counts[s] for s in matched)
        count += len(refill)
        cells = list(board)
        for x in range(5):
            kept = [s for s in cells[x::5] if s not in matched]
            n = 4-len(kept)
            cells[x::5] = list(refill[:n])+kept
            refill = refill[n:]
        board = ''.join(cells)
    assert max(Counter(board).values()) < 6
    assert event['win100'] == total
    return count, total


with ZipFile(OUT / 'treat-bonanza.zip') as archive:
    assert 'sdk.js' not in archive.namelist()
    mode, = json.loads(archive.read('index.json'))['modes']
    assert (mode['name'], mode['endRound'], mode['cost']) == ('BASE', 'always', 1)
    pays = json.loads(archive.read('pays.js').removeprefix(b'export const pays = '))
    weights = archive.read(mode['weights']).splitlines()
    events = subprocess.run(['zstd', '-dc'], input=archive.read(mode['events']),
                            stdout=subprocess.PIPE, check=True).stdout.splitlines()
    stake = gross = bonus = extra = maximum = 0
    for i, (line, row) in enumerate(zip(weights, events, strict=True), 1):
        rid, w, m = map(int, line.split(b','))
        record = json.loads(row)
        assert w > 0 and rid == i == record['id'] and m == record['payoutMultiplier']
        state = record['events']
        count, paid = check(state[0], 1, pays)
        assert len(state) == (2 if count >= 12 else 1)
        if len(state) == 2:
            _, second = check(state[1], 2, pays)
            paid += second
            extra += w * second
            bonus += w
        assert paid == m
        gross += w * m
        stake += 100 * w
        maximum = max(maximum, m)
    report = json.loads((OUT / 'treat-bonanza-report.json').read_bytes())
    assert stake == gross == report['gross100'] and len(events) == report['outcomes']
    assert maximum == round(report['maxBase']*100)
    assert 0 < report['secondsChance'] == bonus*100/stake < 1
    assert 0 < report['secondsRTP'] == extra/stake < 1
    print(f'{len(events)} complete rounds verified, return {gross}/{stake}')
