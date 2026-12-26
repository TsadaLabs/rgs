"""Generate full, server-settled Treat Bonanza rounds for Tsada RGS."""
import json
from pathlib import Path
from random import Random
import subprocess
import sys
import zipfile

HERE = Path(__file__).resolve().parent
OUT = HERE.parents[1] / 'bin' / 'games'
SHARED = HERE.parent / 'cascades'
sys.path.insert(0, str(SHARED))
from engine import Cascade, compile_mode

# Gross hundredths for 8–9, 10–11 and 12+ symbols.
PAYS = [[v, v*2, v*4] for v in (20, 30, 40, 60, 80, 100, 125, 175, 250)]
COSTS = {'BASE': 1, 'CATNIP': 1.25, 'NINE': 25}
TOTAL = 100_000_000


def calibrate(states, tickets, gross):
    """Round a two-pool mixture to exact integer ticket counts."""
    rows = sorted(((sum(e['win100'] for e in state), state) for state in states),
                  key=lambda row: row[0])
    split = sum(m*tickets < gross for m, _ in rows)
    low, high = rows[:split], rows[split:]
    a, b = sum(m for m, _ in low), sum(m for m, _ in high)
    n, k = len(low), len(high)
    upper = (gross*n-tickets*a)*k//(b*n-a*k)

    def spread(t, count):
        return [(i+1)*t//count-i*t//count for i in range(count)]

    weights = spread(tickets-upper, n) + spread(upper, k)
    # Transfer single tickets between existing neighbours to settle rounding.
    delta = gross-sum(w*m for w, (m, _) in zip(weights, rows))
    positions = {m: i for i, (m, _) in enumerate(rows)}
    for gap in (10000, 1000, 100, 25, 5):
        for m, i in positions.items():
            if abs(delta) < gap:
                break
            j = positions.get(m + (gap if delta > 0 else -gap))
            if j is not None:
                shift = min(weights[i]-1, abs(delta)//gap)
                weights[i] -= shift
                weights[j] += shift
                delta -= shift*(rows[j][0]-m)
    assert delta == 0 and min(weights) > 0 and sum(weights) == tickets
    return [(w, m, state) for w, (m, state) in zip(weights, rows)]


def pools():
    rng = Random(9012026)
    engine = Cascade(rng, 6, 5, {str(i): p for i, p in enumerate(PAYS)})

    def board(life=0, gate=False):
        chain, yarn = [], []
        paws = 0 if life else 3 if gate else rng.choices([0, 1, 2], [81, 16, 3])[0]
        if not gate and rng.random() < (.39 if life else .52):
            symbol = rng.choices(list(engine.pays), [22, 19, 15, 13, 10, 8, 6, 4, 3])[0]
            first = {symbol: rng.choices([8, 9, 10, 11, 12, 13], [49, 24, 13, 7, 5, 2])[0]}
            if rng.random() < .09:
                first[rng.choice([s for s in engine.pays if s != symbol])] = 8
            chain.append(first)
            while len(chain) < 7 and rng.random() < .31:
                chain.append({rng.choice('0011223345678'): 8})
        if life == 9:
            yarn = [9]
        elif life and rng.random() < .48:
            yarn = rng.choices([2, 3, 5, 9, 15, 25, 50, 100],
                               [43, 22, 17, 9, 5, 2, 1, 1],
                               k=rng.choices([1, 2, 3], [76, 20, 4])[0])
        start, steps = engine.board(chain, 'P'*paws+'ABC'[:len(yarn)])
        subtotal = sum(PAYS[int(s)][int(n >= 10)+int(n >= 12)]
                       for group in chain for s, n in group.items())
        return dict(type='treat.v3', board=start, steps=steps, yarn=yarn,
                    win100=subtotal*max(1, sum(yarn)))

    regular = [[board()] for _ in range(20000)]
    features = [[board(gate=True)]+[board(i) for i in range(1, 10)] for _ in range(4000)]
    return regular, features


def build():
    OUT.mkdir(parents=True, exist_ok=True)
    files = {name: (HERE / name).read_bytes() for name in
             ('index.html', 'game.js', 'style.css', 'scene.js', 'assets/sweets.webp',
              'assets/candy.webp', 'assets/logo.webp', 'assets/bonus.webp')}
    files['cascade.js'] = (SHARED / 'cascade.js').read_bytes()
    files['pays.js'] = ('export const pays='+json.dumps(PAYS)+'\nexport const costs='+
                        json.dumps(COSTS)+'\n').encode()
    regular, features = pools()
    bonus = calibrate(features, TOTAL//100, TOTAL//100*2500)
    modes, reports = [], {}
    for name, cost in COSTS.items():
        # A bought feature uses the exact same distribution as a triggered one.
        multiple = {'BASE': 1, 'CATNIP': 2, 'NINE': 100}[name]
        rows = [(multiple*w, m, s) for w, m, s in bonus]
        if multiple < 100:
            rows += calibrate(regular, TOTAL-multiple*TOTAL//100, TOTAL*75)
        mode, report = compile_mode(name, cost, rows, files)
        assert report['gross100'] == TOTAL*int(100*cost)
        report['featureChance'] = multiple/100
        mode['events'] += '.zst'
        files[mode['events']] = subprocess.run(['zstd', '-q', '-6', '-T1', '-c'],
            input=files.pop(name.lower()+'.jsonl'), stdout=subprocess.PIPE, check=True).stdout
        modes.append(mode)
        reports[name] = report
    files['index.json'] = json.dumps(dict(modes=modes)).encode()
    assert sum(len(v) for k,v in files.items() if not k.startswith('assets/')) < 5900000
    with zipfile.ZipFile(OUT / 'treat-bonanza.zip', 'w') as archive:
        for name, data in sorted(files.items()):
            assert len(data) < 3 << 20
            archive.writestr(zipfile.ZipInfo(name), data, compress_type=zipfile.ZIP_DEFLATED)
    (OUT / 'treat-bonanza-report.json').write_text(json.dumps(reports, indent=2)+'\n')
    print(reports)
    # The walkthrough is deliberately isolated from the release.
    highlight = next(s for _, m, s in bonus if 3000 < m < 5000 and
                     any(len(e['yarn']) > 1 and e['win100'] for e in s) and s[-1]['win100'])
    samples = dict(regular=[next(s for s in regular if len(s[0]['steps']) == 2)]+regular[:49],
                   features=[highlight]+features[:12])
    subprocess.run(['node', 'preview.mjs'], cwd=HERE, check=True, text=True,
                   input=json.dumps(dict(samples=samples, pays=PAYS, costs=COSTS)))


if __name__ == '__main__':
    build()
