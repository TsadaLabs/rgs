"""Recompute the four lines and both lap totals independently from the ZIP."""
from collections import Counter
import json
from pathlib import Path
import subprocess
from zipfile import ZipFile


def check(events, pays):
    assert len(events) in (1, 2)
    total = 0
    for i, event in enumerate(events):
        assert event['type']=='watch.v1'
        board = event['board']
        assert len(board)==12 and set(board)<=set('012345')
        wilds = [k for k, v in enumerate(board) if v=='5']
        assert (len(wilds)==4)==(len(events)==2)
        if i:
            assert wilds==locks
        locks = wilds
        win = 0
        for k in range(0,12,3):
            room = board[k:k+3]
            assert room.count('5')<=1
            for symbol, pay in enumerate(pays):
                if room.count(str(symbol))+room.count('5')==3:
                    win += pay*(3 if i else 1)
        assert win==event['win100']
        total += win
    return total


here = Path(__file__).resolve().parent
archive = here.parents[1] / 'bin' / 'games' / (here.name+'.zip')
with ZipFile(archive) as z:
    config = json.loads(z.read('pays.js').removeprefix(b'export default '))
    modes = json.loads(z.read('index.json'))['modes']
    assert [(m['name'], m['cost'], m['endRound']) for m in modes] == [
        ('BASE', 1, 'always'), ('LOOP', 10, 'always')]
    assert config == {'costs': {'BASE': 1, 'LOOP': 10}, 'pays':[75,100,200,300,800]}
    features = []
    for mode in modes:
        data = subprocess.run(['zstd','-dc'], input=z.read(mode['events']),
                              capture_output=True, check=True).stdout.splitlines()
        weights = z.read(mode['weights']).splitlines()
        standard = mode['name']=='BASE'
        assert len(data)==len(weights)==(22000 if standard else 4000)
        total = gross = maximum = 0
        bonus = Counter()
        for i, (row, raw) in enumerate(zip(weights, data), 1):
            ident, weight, m = map(int, row.split(b','))
            state = json.loads(raw)
            assert weight>0 and state['id']==ident==i
            events = state['events']
            assert check(events,config['pays'])==state['payoutMultiplier']==m
            if len(events)==2:
                bonus[json.dumps(events,sort_keys=True)] += weight
            else:
                assert standard
            total += weight
            gross += m*weight
            maximum = max(m, maximum)
        assert gross==total*mode['cost']*100 and maximum==6500
        assert sum(bonus.values())*100==total*(5 if standard else 100)
        features.append(bonus)
        print(mode['name'],len(data),'rows verified, exact RTP 100%, maximum',maximum/100)
    assert features[0]==features[1]
