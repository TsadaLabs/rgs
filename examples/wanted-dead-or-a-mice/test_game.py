"""Recompute every line, trail, multiplier and ticket in the actual release ZIP."""
from collections import Counter
import json
from pathlib import Path
import subprocess
from zipfile import ZipFile

here = Path(__file__).resolve().parent
archive = here.parents[1] / 'bin' / 'games' / (here.name+'.zip')
with ZipFile(archive) as z:
    config = json.loads(z.read('pays.js').removeprefix(b'export default '))
    modes = json.loads(z.read('index.json'))['modes']
    assert [(m['name'], m['cost'], m['endRound']) for m in modes] == [
        ('BASE', 1, 'always'), ('DUEL', 10, 'always')]
    assert config['costs'] == {'BASE': 1, 'DUEL': 10}
    assert config['lines'] == ['00000', '11111', '22222', '01210', '21012']
    features = []
    for mode in modes:
        data = subprocess.run(['zstd','-dc'], input=z.read(mode['events']),
                              capture_output=True, check=True).stdout.splitlines()
        weights = z.read(mode['weights']).splitlines()
        assert len(data) == len(weights) == (29000 if mode['name']=='BASE' else 10000)
        total = gross = hits = maximum = 0
        bonus = Counter()
        for i, (row, raw) in enumerate(zip(weights, data), 1):
            ident, weight, m = map(int, row.split(b','))
            state = json.loads(raw)
            assert weight > 0 and state['id'] == ident == i
            e, = state['events']
            board = e['board']
            assert e['type']=='saloon.v1' and len(board)==15 and set(board)<=set('01234567')
            award = 0
            for line in ((0,1,2,3,4),(5,6,7,8,9),(10,11,12,13,14),(0,6,12,8,4),(10,6,2,8,14)):
                symbols = ''.join(board[k] for k in line)
                n = 5-len(symbols.lstrip(symbols[0]))
                if n>=3:
                    award += config['pays'][int(symbols[0])][n-3]
            paths = e['tracks']
            assert len(paths) in (0, 2)
            for path in paths:
                assert len(path)==3 and set(path)<={0,1,2}
                assert all(abs(a-b)<=1 for a,b in zip(path, path[1:]))
            if paths and paths[0][-1]==paths[1][-1]:
                pot, sheriff, outlaw = e['duel']
                assert not award and pot in (1,2,4) and sheriff != outlaw
                assert {sheriff,outlaw}<={1,2,3,5,8,10,20,50,100}
                award = max(sheriff,outlaw)*pot*100
                bonus[json.dumps(e,sort_keys=True)] += weight
            else:
                assert e['duel'] is None and mode['name']=='BASE'
            assert state['payoutMultiplier'] == e['win100'] == m == award
            total += weight
            gross += weight*m
            hits += weight*(m>0)
            maximum = max(m, maximum)
        assert gross == total*mode['cost']*100 and maximum == 40000
        assert sum(bonus.values())*(20 if mode['name']=='BASE' else 1)==total
        features.append(bonus)
        print(mode['name'], len(data), 'entries verified, exact RTP 100%, hit rate', hits/total)
    assert features[0]==features[1]
