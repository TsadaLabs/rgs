"""Generate weighted, server-settled Gates of Meowlympus tables."""
import json
from itertools import product
from math import hypot
from pathlib import Path
import random
import subprocess
import sys
import zipfile

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))
from cascades.engine import Cascade, compile_mode

OUT = HERE.parents[1] / 'bin' / 'games'
PAYS = {str(i): [v, v*2, v*4] for i,v in enumerate([20,30,40,50,80,100,150,200,500])}
PRICES = {'BASE': 1, 'DOUBLE': 1.5, 'BONUS': 10, 'SUPER': 50}
CAP = 1000000
TICKETS = 100_000_000
GOLD = [0, 200, 1000, 5000, 25000]
RUNE_MEAN = 4  # hundredths per round, independent of mode
ENGINE = HERE.parent/'slot-engine'


def calibrate(pool, total, gross):
    """Mix two uniform groups around the target mean using only integer weights."""
    rows = sorted([(sum(e['win100'] for e in events), events) for events in pool],
                  key=lambda row: row[0])
    # Reserve one rare maximum outcome per million tickets.
    top = total//1_000_000
    assert rows[-1][0] == CAP
    total -= top
    gross -= top*CAP
    n = sum(p*total < gross for p,_ in rows[:-1])
    left, right = rows[:n], rows[n:-1]
    a, b = sum(p for p,_ in left), sum(p for p,_ in right)
    k = len(right)
    high = (gross*n - total*a)*k // (b*n - a*k)

    def distribute(count, size):
        return [(i+1)*count//size - i*count//size for i in range(size)]

    weights = distribute(total-high,n) + distribute(high,k)
    delta = gross - sum(w*p for w,(p,_) in zip(weights,rows))
    # Transfer whole tickets between nearby records to absorb rounding.
    positions = {p:i for i,(p,_) in enumerate(rows[:-1])}
    for gap in (10000,1000,100,10):
        for p,i in positions.items():
            if abs(delta) < gap:
                break
            j = positions.get(p + (gap if delta>0 else -gap))
            if j is None:
                continue
            shift = min(abs(delta)//gap, weights[i]-1)
            weights[i] -= shift
            weights[j] += shift
            delta -= shift*(rows[j][0]-p)
    assert delta == 0 and min(weights)>0
    return [(w,p,e) for w,(p,e) in zip(weights+[top],rows)]


def build():
    rng = random.Random(20261224)
    engine = Cascade(rng, 6, 5, PAYS)

    def spin(kind, index, power=0, special='', maximum=False, blank=False):
        groups, orbs = [], []
        if maximum:
            groups, orbs = [{'8':12}], [500]
        elif not blank and kind!='gate' and rng.random() < (.24 if index else .52):
            symbol = rng.choices(list(PAYS),[26,21,17,14,9,7,4,2,1])[0]
            first = {symbol:rng.choices(range(8,15),[44,27,12,8,5,3,1])[0]}
            if rng.random()<.12:
                second = rng.choice([s for s in '012345' if s!=symbol])
                first[second] = rng.randint(8,11)
            groups.append(first)
            while rng.random()<.27:
                groups.append({rng.choice('00112233456'):8})
            if rng.random()<(.32 if index else .12):
                count = rng.choices([1,2,3],[74,22,4])[0]
                orbs = rng.choices([2,3,5,10,25,50,100,250,500],
                                    [510,300,120,42,15,7,3,2,1], k=count)
        board, steps = engine.board(groups,special+'ABC'[:len(orbs)])
        power = min(500,power+sum(orbs))
        value = sum(PAYS[s][int(n>=10)+int(n>=12)] for g in groups for s,n in g.items())
        if kind=='gate':
            value = GOLD[special.count('X')]
        return dict(type='aether.v3', kind=kind, index=index, board=board, steps=steps,
                    power=power, orbs=orbs, win100=value if kind=='gate' else value*max(1,power))

    def feature(super_mode=False, maximum=False):
        gold = 0 if maximum else rng.choices(range(5), [700,210,65,21,4] if super_mode else [885,90,18,6,1])[0]
        start = 5 if super_mode else (2 if gold else 0)
        events = [spin('gate',0,start,'S'*(4-gold)+'X'*gold)]
        count = 15
        while len(events)<=count:
            extra = not maximum and count<25 and rng.random()<.013
            event = spin('free',len(events),events[-1]['power'],'SSS' if extra else '',
                         maximum and len(events)==1,maximum)
            events.append(event)
            if extra:
                count += 5
        return events

    def pool(make, count):
        rows = [make(True)]
        while len(rows)<count:
            events = make(False)
            if sum(e['win100'] for e in events)<CAP:
                rows.append(events)
        return rows

    features = {}
    for mode,cost in [('BONUS',10),('SUPER',50)]:
        rows = pool(lambda cap:feature(mode=='SUPER',cap),1200)
        features[mode] = calibrate(rows,TICKETS,TICKETS*(100*cost-RUNE_MEAN))
    regular = pool(lambda cap:[spin('spin',0,0,'S'*rng.choices(range(4),[55,30,12,3])[0],cap)],12000)
    files = {f.name:f.read_bytes() for f in HERE.iterdir() if f.suffix in ('.js','.css','.html')}
    files['rules.js'] = ('export const pays = '+json.dumps(PAYS)+'\nexport const prices = '+json.dumps(PRICES)+'\n').encode()
    files['cascade.js'] = (HERE.parent/'cascades'/'cascade.js').read_bytes()
    # One independent constellation per paid round. All 5**5 sequences
    # are equally likely, with 5 full and 100 four-of-a-kind awards.
    stars = []
    for rune in product('01234', repeat=5):
        count = max(rune.count(r) for r in set(rune))
        pay = {4:75,5:1000}.get(count,0)
        stars.append((1,pay,[dict(type='aether.runes',runes=''.join(rune),win100=pay)]))
    extra,sky = compile_mode('RUNES',1,stars,files)
    assert sky['gross100']==len(stars)*RUNE_MEAN
    files['runes.jsonl.zst'] = subprocess.run(
        ['zstd','-q','-6','-T1','-c'],input=files.pop('runes.jsonl'),stdout=subprocess.PIPE,check=True).stdout
    modes, report = [], {}
    for name,cost in PRICES.items():
        if name in features:
            rows = features[name]
        else:
            gates = 2 if name=='DOUBLE' else 1
            # Reserve exactly four hundredths per draw for the independent table.
            # Natural features use the BONUS weights, at the BASE or DOUBLE price.
            gross = 100*TICKETS*(int(100*cost)-RUNE_MEAN)
            feature_gross = gates*sum(w*p for w,p,_ in features['BONUS'])
            rows = calibrate(regular,(100-gates)*TICKETS,gross-feature_gross)
            rows += [(w*gates,m,e) for w,m,e in features['BONUS']]
        manifest, stats = compile_mode(name,cost,rows,files)
        manifest.update(endRound='always+extra',extra=dict(weights=extra['weights'],events='runes.jsonl.zst'))
        stats['primaryRows'] = len(rows)
        stats['outcomes'] *= len(stars)
        stats['gross100'] = (stats['gross100'] + RUNE_MEAN*stats['tickets'])*len(stars)
        stats['tickets'] *= len(stars)
        stats['maxBase'] += sky['maxBase']
        stats['stdDevBase'] = hypot(stats['stdDevBase'], sky['stdDevBase'])
        stats['hit'] = 1-(1-stats['hit'])*(1-sky['hit'])
        stats['rtp'] = stats['gross100']/(stats['tickets']*100*cost)
        stats['repeatPairs100'] = 4950*sum(w*w for w,_,_ in rows)/(sum(w for w,_,_ in rows)**2*len(stars))
        if stats['gross100'] != stats['tickets']*int(100*cost) or stats['maxBase']!=10010:
            raise ValueError(stats)
        filename = manifest['events']
        manifest['events'] += '.zst'
        files[manifest['events']] = subprocess.run(
            ['zstd','-q','-6','-T1','-c'],input=files.pop(filename),stdout=subprocess.PIPE,check=True).stdout
        modes.append(manifest)
        report[name]=stats
    files['index.json'] = json.dumps(dict(modes=modes)).encode()
    client = OUT.parent/'storm'/'client'
    subprocess.run(['node','build.mjs',HERE/'assets',client],cwd=ENGINE,check=True)
    for name in ['sky','eclipse','cat','crest','relics','vase','paw']:
        files['assets/'+name+'.webp'] = (client/(name+'.webp')).read_bytes()
    files['webgl.js'] = (client/'webgl.js').read_bytes()
    for module in ['motion.js','audio.js']:
        files[module] = (ENGINE/module).read_bytes()
    inline = [v for k,v in files.items() if not k.startswith('assets/')]
    assert max(map(len,inline))<=3<<20 and sum(map(len,inline))<5900000
    # assets/ is streamed into content-addressed storage.
    for f in (HERE/'assets').iterdir():
        if f.suffix=='.mp3':
            files['assets/'+f.name]=f.read_bytes()
    OUT.mkdir(parents=True,exist_ok=True)
    (OUT/'storm-of-aether.jpg').write_bytes((client/'cover.jpg').read_bytes())
    with zipfile.ZipFile(OUT/'storm-of-aether.zip','w') as archive:
        for name,data in sorted(files.items()):
            archive.writestr(zipfile.ZipInfo(name),data,compress_type=zipfile.ZIP_DEFLATED)
    (OUT/'storm-of-aether-report.json').write_text(json.dumps(report,indent=2)+'\n')
    print(report)

if __name__=='__main__':
    build()
