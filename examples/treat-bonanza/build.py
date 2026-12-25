"""Compile a finite set of complete, settled servings for Tsada RGS."""
from collections import Counter
from math import gcd
from pathlib import Path
from random import Random
import json
import subprocess
import sys
import zipfile

HERE = Path(__file__).resolve().parent
OUT = HERE.parents[1] / 'bin' / 'games'
SHARED = HERE.parent / 'cascades'
sys.path.insert(0, str(SHARED))
from engine import compile_mode

# Gross hundredths for 6, 7, 8 and 9+ matching treats.
PAYS = [[5, 10, 20, 50], [10, 15, 30, 75], [15, 25, 50, 100],
        [20, 35, 70, 150], [30, 50, 100, 250], [50, 90, 180, 500]]


def serving(rng, factor):
    def draw(n):
        return ''.join(rng.choices('012345', k=n))

    board = draw(20)
    event = dict(type='treat.v1', board=board, steps=[], win100=0)
    count = 0
    while True:
        counts = Counter(board)
        winners = ''.join(sorted(s for s, n in counts.items() if n >= 6))
        if not winners:
            return event, count
        event['win100'] += factor * sum(PAYS[int(s)][min(3, counts[s]-6)] for s in winners)
        refill = ''
        columns = []
        for i in range(5):
            kept = ''.join(s for s in board[i::5] if s not in winners)
            new = draw(4-len(kept))
            columns.append(new + kept)
            refill += new
        board = ''.join(''.join(row) for row in zip(*columns))
        event['steps'].append(dict(symbols=winners, add=refill))
        count += len(refill)


def outcomes():
    rng = Random(30512)
    rows = []
    while len(rows) < 24000:
        base, count = serving(rng, 1)
        state = [base]
        if count >= 12:
            state.append(serving(rng, 2)[0])
        if any(len(event['steps']) > 10 for event in state):
            continue
        rows.append((sum(e['win100'] for e in state), state))
    # Preserve relative frequencies within each pool while making the
    # positive pool's total surplus equal the zero pool's total cost.
    zeros = sum(m == 0 for m, _ in rows)
    surplus = sum(m for m, _ in rows) - 100 * (len(rows)-zeros)
    assert surplus > 0 and zeros > 0
    scale = gcd(surplus, 100*zeros)
    return [((100*zeros if m else surplus)//scale, m, state) for m, state in rows]


def build():
    OUT.mkdir(parents=True, exist_ok=True)
    files = {name: (HERE / name).read_bytes() for name in
             ('index.html', 'game.js', 'style.css', 'scene.js', 'assets/sweets.webp', 'assets/chef.webp',
              'assets/candy.webp', 'assets/logo.webp')}
    files['cascade.js'] = (SHARED / 'cascade.js').read_bytes()
    files['pays.js'] = ('export const pays = '+json.dumps(PAYS)+'\n').encode()
    rows = outcomes()
    mode, report = compile_mode('BASE', 1, rows, files)
    assert report['gross100'] == 100*report['tickets']
    report['secondsChance'] = sum(w for w, m, s in rows if len(s) == 2)/report['tickets']
    report['secondsRTP'] = sum(w*s[1]['win100'] for w, m, s in rows if len(s) == 2)/report['gross100']
    mode['events'] += '.zst'
    files[mode['events']] = subprocess.run(['zstd', '-q', '-6', '-T1', '-c'],
        input=files.pop('base.jsonl'), stdout=subprocess.PIPE, check=True).stdout
    files['index.json'] = json.dumps(dict(modes=[mode])).encode()
    with zipfile.ZipFile(OUT / 'treat-bonanza.zip', 'w') as archive:
        for name, data in sorted(files.items()):
            assert len(data) < 3 << 20
            archive.writestr(zipfile.ZipInfo(name), data, compress_type=zipfile.ZIP_DEFLATED)
    (OUT / 'treat-bonanza-report.json').write_text(json.dumps(report, indent=2)+'\n')
    print(report)
    # A separate offline walkthrough, never included in the RGS package.
    samples = [next(s for _, m, s in rows if len(s) == 2 and len(s[0]['steps']) == 2
                    and len(s[1]['steps']) == 1 and m > 200)]
    samples.extend(s for _, _, s in rows[:50])
    subprocess.run(['node', 'preview.mjs'], cwd=HERE, check=True, text=True,
                   input=json.dumps(dict(samples=samples, pays=PAYS)))


if __name__ == '__main__':
    build()
