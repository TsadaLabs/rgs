"""Audit the archived outcomes independently of the compiler and renderer."""
from collections import Counter
import json
from pathlib import Path
import subprocess
from zipfile import ZipFile

OUT = Path(__file__).resolve().parents[2] / 'bin' / 'games'


def check(event, life, feature, pays):
    board, yarn = event['board'], event['yarn']
    assert event['type'] == 'treat.v3' and len(board) == 30
    assert set(board) <= set('012345678PABC')
    if life:
        assert 'P' not in board and len(yarn) <= 3
        assert all(n in [2, 3, 5, 9, 15, 25, 50, 100] for n in yarn)
        assert life != 9 or yarn == [9]
    else:
        assert not yarn
        if feature:
            assert board.count('P') == 3 and not event['steps']
        else:
            assert board.count('P') < 3
    assert sorted(s for s in board if s in 'ABC') == list('ABC'[:len(yarn)])
    total = 0
    for step in event['steps']:
        counts = Counter(board)
        matched = sorted(s for s in counts if counts[s] >= 8)
        assert matched and ''.join(matched) == step['symbols']
        total += sum(pays[int(s)][0 if counts[s] < 10 else 1 if counts[s] < 12 else 2]
                     for s in matched)
        refill = step['add']
        assert set(refill) <= set('012345678')
        assert len(refill) == sum(counts[s] for s in matched)
        cells = list(board)
        for x in range(6):
            kept = [s for s in cells[x::6] if s not in matched]
            n = 5-len(kept)
            cells[x::6] = list(refill[:n])+kept
            refill = refill[n:]
        board = ''.join(cells)
    assert max(Counter(board).values()) < 8
    assert event['win100'] == total*(sum(yarn) or 1)
    return event['win100']


reports = json.loads((OUT / 'treat-bonanza-report.json').read_bytes())
with ZipFile(OUT / 'treat-bonanza.zip') as archive:
    assert 'sdk.js' not in archive.namelist()
    modes = json.loads(archive.read('index.json'))['modes']
    assert [mode['name'] for mode in modes] == ['BASE', 'CATNIP', 'NINE']
    pays = json.loads(archive.read('pays.js').splitlines()[0].split(b'=')[1])
    reference = None
    for mode, cost, chance in zip(modes, [100, 125, 2500], [1, 2, 100], strict=True):
        assert mode['endRound'] == 'always' and mode['cost']*100 == cost
        weights = archive.read(mode['weights']).splitlines()
        events = subprocess.run(['zstd', '-dc'], input=archive.read(mode['events']),
                                stdout=subprocess.PIPE, check=True).stdout.splitlines()
        stake = gross = bonus = maximum = 0
        features = []
        for i, (line, row) in enumerate(zip(weights, events, strict=True), 1):
            rid, w, m = map(int, line.split(b','))
            record = json.loads(row)
            assert w > 0 and rid == i == record['id'] and m == record['payoutMultiplier']
            state = record['events']
            assert len(state) in (1, 10)
            if len(state) == 10:
                bonus += w
                assert w % chance == 0
                features.append((w//chance, row))
            assert m == sum(check(e, life, len(state) == 10, pays) for life,e in enumerate(state))
            gross += w*m
            stake += cost*w
            maximum = max(maximum, m)
        if reference is None:
            reference = features
        assert features == reference
        report = reports[mode['name']]
        assert stake == gross == report['gross100'] and len(events) == report['outcomes']
        assert maximum == round(report['maxBase']*100) == 38380
        assert bonus*cost*100 == stake*chance
        print(mode['name'], len(events), f'rounds verified, exact RTP 100%, bonus {chance}%')
