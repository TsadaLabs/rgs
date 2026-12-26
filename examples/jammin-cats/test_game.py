"""Independently replay connected components and gravity from the released ZIP."""
from collections import Counter
import json
from pathlib import Path
import subprocess
from zipfile import ZipFile


def step(grid):
    # Merge matching edges, scanning only to the right and down.
    labels = list(range(30))
    for k in range(30):
        for j in (k+6, k+1):
            if j>=30 or (j==k+1 and j%6==0) or grid[j]!=grid[k]:
                continue
            a, b = labels[k], labels[j]
            labels = [a if v==b else v for v in labels]
    sizes = Counter(labels)
    return [k for k in range(30) if sizes[labels[k]]>=4], [n for n in sizes.values() if n>=4]


def refill(grid, removed, drop):
    assert set(drop)<=set('012345') and len(drop)==len(removed)>0
    cells = iter(drop)
    columns = []
    for x in range(6):
        kept = [grid[k] for k in range(x,30,6) if k not in removed]
        columns.append([next(cells) for _ in range(5-len(kept))]+kept)
    return ''.join(''.join(row) for row in zip(*columns))


def check(events, pays):
    assert len(events) in (1,4)
    assert (len(events[0]['drops'])>=3)==(len(events)==4)
    total = 0
    for i, e in enumerate(events):
        assert e['type']=='jam.v1' and len(e['drops'])<=9
        grid = e['board']
        assert len(grid)==30 and set(grid)<=set('012345')
        win = 0
        for multiplier, drop in enumerate(e['drops'], 3 if i else 1):
            removed, groups = step(grid)
            win += min(multiplier,6)*sum(pays[min(10,n)-4] for n in groups)
            grid = refill(grid, removed, drop)
        assert not step(grid)[0] and win==e['win100']
        total += win
    return total


assert not step('012345123450234501345012450123')[0]
assert not step('012344450123405123345012012345')[0]
assert step('000012345234552111340513540123')[0][:4]==[0,1,2,3]
assert refill('012345'*5,[0,6,7,8],'1234')=='134345'+'212345'+'012345'*3
here = Path(__file__).resolve().parent
archive = here.parents[1] / 'bin' / 'games' / (here.name+'.zip')
with ZipFile(archive) as z:
    config = json.loads(z.read('pays.js').removeprefix(b'export default '))
    modes = json.loads(z.read('index.json'))['modes']
    assert [(m['name'], m['cost'], m['endRound']) for m in modes] == [
        ('BASE', 1, 'always'), ('ENCORE', 12, 'always')]
    assert config == {'costs': {'BASE': 1, 'ENCORE': 12}, 'pays':[25,50,100,175,300,500,1000]}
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
            if len(events)==4:
                bonus[json.dumps(events,sort_keys=True)] += weight
            else:
                assert standard
            total += weight
            gross += m*weight
            maximum = max(m, maximum)
        assert gross==total*mode['cost']*100 and maximum==6950
        assert sum(bonus.values())*100==total*(4 if standard else 100)
        features.append(bonus)
        print(mode['name'],len(data),'rows verified, exact RTP 100%, maximum',maximum/100)
    assert features[0]==features[1]
