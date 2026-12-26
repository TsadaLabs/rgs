"""Audit the packaged boards, payouts and probability mass without the generator."""
from collections import Counter
import json
from pathlib import Path
import subprocess
from zipfile import ZipFile

here = Path(__file__).resolve().parent
archive = here.parents[1] / 'bin' / 'games' / (here.name+'.zip')
routes = [(0,1,2,3,4), (5,6,7,8,9), (10,11,12,13,14), (0,6,12,8,4),
          (10,6,2,8,14), (5,1,2,3,9), (5,11,12,13,9)]


def check(events, pays):
    assert len(events) in (1, 4)
    inherited = []
    total = 0
    for i, event in enumerate(events):
        assert event['type']=='tuna.v1'
        board = event['board']
        assert len(board)==15 and set(board)<=set('012345678')
        wilds = [k for k,s in enumerate(board) if s=='8']
        if i:
            assert sorted(inherited[i-1][1:4])==wilds
        else:
            assert not wilds
        wins = []
        gross = 0
        for route in routes:
            symbols = ''.join(board[k] for k in route)
            n = len(symbols)-len(symbols.lstrip(symbols[0]+'8'))
            if n>=3:
                gross += pays[int(symbols[0])][n-3]
                wins.append(route)
        if i:
            assert inherited[i-1] in wins
        else:
            assert len(wins)<=3 and (len(events)==4)==(len(wins)==3)
            inherited = wins
        assert gross==event['win100']
        total += gross
    return total


with ZipFile(archive) as z:
    config = json.loads(z.read('pays.js').removeprefix(b'export default '))
    modes = json.loads(z.read('index.json'))['modes']
    assert [(m['name'], m['cost'], m['endRound']) for m in modes] == [
        ('BASE', 1, 'always'), ('EXPEDITION', 15, 'always')]
    assert config['costs'] == {'BASE': 1, 'EXPEDITION': 15}
    assert [[5*int(y)+x for x,y in enumerate(path)] for path in config['lines']]==list(map(list,routes))
    features = []
    for mode in modes:
        data = subprocess.run(['zstd','-dc'], input=z.read(mode['events']),
                              capture_output=True, check=True).stdout.splitlines()
        weights = z.read(mode['weights']).splitlines()
        standard = mode['name']=='BASE'
        assert len(data)==len(weights)==(24000 if standard else 6000)
        total = gross = maximum = 0
        bonus = Counter()
        for i, (row, raw) in enumerate(zip(weights, data), 1):
            ident, weight, m = map(int, row.split(b','))
            state = json.loads(raw)
            assert weight>0 and state['id']==ident==i
            events = state['events']
            assert check(events,config['pays'])==state['payoutMultiplier']==m
            if len(events)==4:
                bonus[json.dumps(events,sort_keys=True)] += weight
            else:
                assert standard
            total += weight
            gross += m*weight
            maximum = max(m, maximum)
        assert gross==total*mode['cost']*100 and maximum==10150
        assert sum(bonus.values())*100==total*(3 if standard else 100)
        features.append(bonus)
        print(mode['name'],len(data),'rows verified, exact RTP 100%, maximum',maximum/100)
    assert features[0]==features[1]
