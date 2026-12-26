"""Generate deterministic, fully settled Wild West rounds for Tsada RGS."""
import json
from pathlib import Path
from random import Random
import subprocess
import sys
import zipfile

HERE = Path(__file__).resolve().parent
OUT = HERE.parents[1] / 'bin' / 'games' / HERE.name
sys.path.insert(0, str(HERE.parent / 'cascades'))
from engine import compile_mode

COSTS = {'BASE': 1, 'DUEL': 10}
PAYS = [[200, 800, 4000], [150, 600, 2500], [125, 500, 2000], [100, 400, 1500],
        [75, 300, 1200], [50, 200, 1000], [50, 200, 800], [25, 100, 600]]
LINES = ['00000', '11111', '22222', '01210', '21012']


def score(board):
    wins = []
    for line in LINES:
        symbols = [board[5*int(y)+x] for x, y in enumerate(line)]
        count = next((i for i, s in enumerate(symbols) if s != symbols[0]), 5)
        if count >= 3:
            wins.append(PAYS[int(symbols[0])][count-3])
    return wins


def tables():
    rng = Random(231209)
    symbols = '01234567'

    def draw(matches=()):
        for _ in range(500):
            cells = rng.choices(symbols, k=15)
            for line, (symbol, n) in zip(rng.sample(LINES[:3] if len(matches)>1 else LINES,
                                                   len(matches)), matches):
                for i in range(n):
                    cells[5*int(line[i])+i] = str(symbol)
            if sorted(score(cells)) == sorted(PAYS[s][n-3] for s, n in matches):
                return ''.join(cells)
        raise ValueError('Could not construct a board')

    def trail(end):
        middle = rng.randint(max(0, end-1), min(2, end+1))
        return [rng.randint(max(0, middle-1), min(2, middle+1)), middle, end]

    def outcome(board, duel=None):
        tracks = []
        if duel or rng.randrange(8) == 0:
            a, b = rng.sample(range(3), 2)
            tracks = [trail(a), trail(a if duel else b)]
        win = sum(score(board))
        if duel:
            win += 100*duel[0]*max(duel[1:])
        event = dict(type='saloon.v1', board=board, tracks=tracks, duel=duel, win100=win)
        return win, [event]

    # Sample the two independent prize factors as an exact Cartesian product.
    # The opponent is always lower and the winner alternates sides symmetrically.
    duels = []
    for pot in [1]*6+[2]*3+[4]:
        for high, count in zip([2, 3, 5, 8, 10, 20, 50, 100], [280, 250, 170, 180, 60, 40, 15, 5]):
            for i in range(count):
                low = rng.choice([n for n in (1, 2, 3, 5, 8, 10, 20, 50) if n < high])
                pair = [high, low] if len(duels)%2 else [low, high]
                duels.append((1, *outcome(draw(), [pot, *pair])))
    rng.shuffle(duels)
    assert len(duels) == 10000 and sum(m for _, m, _ in duels) == 10000000

    # Regular rows have ten tickets each. Reserve the unused payout budget
    # for single-line combinations and fill the remaining slots with misses.
    regular = []

    def add(*matches):
        regular.append((10, *outcome(draw(matches))))

    for symbol, counts in enumerate(zip([190,270,380,500,700,780,840,920],
                                        [40,50,80,120,160,200,230,270],
                                        [3,4,5,6,8,11,13,16])):
        for length, number in enumerate(counts, 3):
            for _ in range(number):
                add((symbol, length))
    for _ in range(400):
        add((rng.randrange(8), 3), (rng.randrange(8), rng.choice([3,3,4])))
    left = 1000000-sum(m for _, m, _ in regular)
    while left > 0:
        choices = [(s, n) for s in range(8) for n in (3, 4) if PAYS[s][n-3] <= min(300,left)]
        s, n = rng.choice(choices)
        add((s,n))
        left -= PAYS[s][n-3]
    assert left == 0 and len(regular) < 19000
    while len(regular) < 19000:
        add()
    rng.shuffle(regular)
    return regular, duels


def build():
    OUT.parent.mkdir(exist_ok=True, parents=True)
    files = {f: (HERE/f).read_bytes() for f in ('game.js','scene.js','style.css','index.html',
             'assets/saloon.webp','assets/logo.webp','assets/icons.webp','assets/cast.webp')}
    config = dict(pays=PAYS, lines=LINES, costs=COSTS)
    files['pays.js'] = ('export default '+json.dumps(config)).encode()
    regular, duels = tables()
    modes, reports = [], {}
    for key, rows in [('BASE', regular+duels), ('DUEL', duels)]:
        mode, report = compile_mode(key, COSTS[key], rows, files)
        assert report['gross100'] == report['tickets']*COSTS[key]*100
        report['duelChance'] = len(duels)/report['tickets']
        name = mode['events']
        mode['events'] += '.zst'
        files[mode['events']] = subprocess.run(['zstd','-q','-6','-T1','-c'],
            input=files.pop(name), capture_output=True, check=True).stdout
        modes.append(mode)
        reports[key] = report
    files['index.json'] = json.dumps(dict(modes=modes)).encode()
    with zipfile.ZipFile(OUT.with_suffix('.zip'), 'w') as archive:
        for name, data in sorted(files.items()):
            assert len(data) < 3 << 20
            archive.writestr(zipfile.ZipInfo(name), data, compress_type=zipfile.ZIP_DEFLATED)
    OUT.with_name(OUT.name+'-report.json').write_text(json.dumps(reports, indent=2)+'\n')
    print(reports)
    first = next(s for _, m, s in regular if m == 400 and not s[0]['tracks'])
    highlight = next(s for _, m, s in duels if m == 2000 and s[0]['duel'][0]==4)
    samples = dict(regular=[first]+[s for _, _, s in regular[:49]],
                   duels=[highlight]+[s for _, _, s in duels[:24]])
    subprocess.run(['node','preview.mjs'], cwd=HERE, check=True, text=True,
                   input=json.dumps(dict(samples=samples, config=config)))


if __name__ == '__main__':
    build()
