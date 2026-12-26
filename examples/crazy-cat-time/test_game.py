"""Validate all serialized tickets independently of the builder."""
from collections import Counter
import itertools
import json
from pathlib import Path
from zipfile import ZipFile

here = Path(__file__).resolve().parent
archive = here.parents[1] / 'bin' / 'games' / (here.name+'.zip')
with ZipFile(archive) as z:
    config = json.loads(z.read('pays.js').removeprefix(b'export default '))
    wheel = config['wheel']
    assert wheel[0]=='BOX' and Counter(wheel)==Counter({0:10,1:5,2:3,4:1,'BOX':1})
    assert config['prizes']==[0,1,2,4,8,15]
    cases = set(itertools.product(range(6),itertools.permutations(config['prizes'],3)))
    modes = json.loads(z.read('index.json'))['modes']
    assert len(modes)==6 and set(config['costs'])=={m['name'] for m in modes}=={
        kind+'_'+letter for kind in ('SPIN','BOX') for letter in 'ABC'}
    for mode in modes:
        name = mode['name']
        spin = name.startswith('SPIN')
        cost = 1 if spin else 5
        assert mode['endRound']=='always' and mode['cost']==config['costs'][name]==cost
        data = z.read(mode['events']).splitlines()
        weights = z.read(mode['weights']).splitlines()
        assert len(data)==len(weights)==(739 if spin else 720)
        sectors, features, awards = Counter(), Counter(), Counter()
        pick = 'ABC'.index(name[-1])
        gross = 0
        for i, (row, raw) in enumerate(zip(weights, data), 1):
            ident, weight, m = map(int, row.split(b','))
            state = json.loads(raw)
            assert weight>0 and state['id']==ident==i
            e, = state['events']
            assert e['type']=='show.v1' and e['pick']==pick
            sector = e['sector']
            sectors[sector] += weight
            if sector==0:
                features[e['guest'],tuple(e['boxes'])] += weight
                award = e['boxes'][pick]
                awards[award] += weight
            else:
                assert spin and 'boxes' not in e
                award = wheel[sector]
            assert m==state['payoutMultiplier']==e['win100']==100*award
            gross += m*weight
        assert sectors==Counter({i:720 for i in range(20 if spin else 1)})
        assert features==Counter(cases)
        assert awards==Counter({k:120 for k in config['prizes']})
        assert gross==100*cost*sum(sectors.values())
        print(name,len(data),'rows, exact RTP 100%, maximum 15 base stakes')
