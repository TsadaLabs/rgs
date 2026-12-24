"""Reproducible Storm of Aether tables and deployable ZIP."""
import json
from pathlib import Path
import random
import sys
import zipfile

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))
from cascades.engine import Cascade, compile_mode

OUT = HERE.parents[1] / 'bin' / 'games'
PAYS = dict(zip('012345678', [20, 30, 40, 50, 80, 100, 150, 200, 500]))
# Weights in the main game exclude the 1,000,000 tickets for the portal.
BASE = {0: 49354400, 20: 7500000, 30: 6500000, 40: 5000000, 50: 4000000,
        80: 3000000, 100: 17600000, 150: 2000000, 200: 1700000, 500: 1100000,
        1000: 700000, 2000: 300000, 5000: 140000, 10000: 60000,
        25000: 28000, 50000: 17000, 1000000: 600}
BONUS = {200: 32608, 400: 170001, 600: 220000, 800: 180000, 1200: 327065,
         2000: 55000, 5000: 12000, 10000: 3000, 50000: 320, 1000000: 6}
ORB = [2, 3, 5, 10, 25, 50, 100, 250, 500]


def build():
    rng = random.Random(20261224)
    engine = Cascade(rng, 6, 5, PAYS)

    def spin(kind, index, chain, factor=1, orb=0, special=''):
        board, steps = engine.board(chain, special+('M' if orb else ''))
        return dict(type='aether.v1', kind=kind, index=index, board=board, steps=steps,
                    factor=factor, orb=orb, win100=sum(PAYS[s] for s in chain)*factor)

    def split(amount):
        # Positive integer hundredths. Avoid remainders that cannot be paid.
        chain = []
        while amount:
            choices = [s for s,p in PAYS.items() if p<=amount and amount-p!=10]
            if amount>=500 and (amount>1000 or rng.random()<.58):
                symbol = '8'
            else:
                symbol = rng.choice(choices)
            chain.append(symbol)
            amount -= PAYS[symbol]
        return chain

    def base(m):
        factors = [n for n in [1]+ORB if m%(10*n)==0 and 20<=m//n<=2000]
        factor = rng.choice(factors) if m else 1
        if m in PAYS.values() and rng.random()<.5:
            factor = 1
            chain = [next(s for s,p in PAYS.items() if p==m)]
        else:
            chain = split(m//factor)
        special = 'S'*rng.choices([0,1,2,3],[55,30,12,3])[0]
        return [spin('spin',0,chain,factor,factor if factor>1 else 0,special)]

    def bonus(m):
        # A super portal starts with 2x. The strongest orb persists to the end.
        start = 2 if rng.random()<.22 else 1
        events = [spin('gate',0,[],start,0,'SSSX' if start==2 else 'SSSS')]
        factors = [n for n in [start]+ORB if n>=start and m%(10*n)==0 and 100<=m//n<=3000]
        high = rng.choice(factors)
        remainder = m
        groups = [[] for _ in range(15)]
        # Some wins precede the orb, while preserving the weighted gross exactly.
        before = 0
        if high>start and m//high>=200 and high<100:
            before = rng.choice([0, 50*high])
            if before%(10*start): before=0
        pivot = rng.randrange(3,10) if before else rng.randrange(0,5)
        for symbol in split(before//start):
            groups[rng.randrange(pivot)].append(symbol)
        remainder -= before
        for symbol in split(remainder//high):
            groups[rng.randrange(pivot,15)].append(symbol)
        for i,chain in enumerate(groups):
            factor = start if i<pivot else high
            orb = high if i==pivot and high!=start else 0
            events.append(spin('free',i+1,chain,factor,orb))
        return events

    def expand(weights, make, variants):
        rows = []
        for m,total in weights.items():
            n = min(total, variants if m else 1300)
            for i in range(n):
                rows.append((total//n+int(i<total%n), m, make(m)))
        return rows

    features = expand(BONUS,bonus,24)
    regular = expand(BASE,base,72)
    files = {f.name:f.read_bytes() for f in HERE.iterdir() if f.suffix in ('.js','.css','.html')}
    files['rules.js'] = ('export const pays = '+json.dumps(PAYS)+'\n').encode()
    files['cascade.js'] = (HERE.parent/'cascades'/'cascade.js').read_bytes()
    modes, report = [], {}
    for name,cost,rows in [('BASE',1,regular+features),('BONUS',10,features)]:
        manifest, stats = compile_mode(name,cost,rows,files)
        if stats['gross100']*2 != 193*stats['tickets']*cost or stats['maxBase']!=10000:
            raise ValueError(stats)
        modes.append(manifest)
        report[name]=stats
    files['index.json'] = json.dumps(dict(modes=modes)).encode()
    assert max(map(len,files.values()))<=3<<20 and sum(map(len,files.values()))<5900000
    for f in (HERE/'assets').iterdir():
        if f.suffix in ('.mp3','.png'):
            files['assets/'+f.name]=f.read_bytes()
    OUT.mkdir(parents=True,exist_ok=True)
    (OUT/'storm-of-aether.jpg').write_bytes((HERE/'cover.jpg').read_bytes())
    with zipfile.ZipFile(OUT/'storm-of-aether.zip','w') as archive:
        for name,data in sorted(files.items()):
            archive.writestr(zipfile.ZipInfo(name),data,compress_type=zipfile.ZIP_DEFLATED)
    (OUT/'storm-of-aether-report.json').write_text(json.dumps(report,indent=2)+'\n')
    print(report)

if __name__=='__main__':
    build()
