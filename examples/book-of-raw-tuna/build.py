"""Compile server-settled Book of Raw Tuna rounds for Tsada RGS."""
import json
from pathlib import Path
from random import Random
import subprocess
import sys
import zipfile

HERE = Path(__file__).resolve().parent
OUT = HERE.parents[1] / 'bin' / 'games' / HERE.name
sys.path.insert(0, str(HERE.parent / 'cascades'))
from engine import calibrate, compile_mode

COSTS = {'BASE': 1, 'EXPEDITION': 15}
PAYS = [[200, 800, 4000], [150, 600, 2500], [125, 500, 2000], [100, 400, 1500],
        [75, 300, 1200], [50, 200, 1000], [50, 200, 800], [25, 100, 600]]
LINES = ['00000', '11111', '22222', '01210', '21012', '10001', '12221']
PATHS = [[5*int(y)+x for x,y in enumerate(line)] for line in LINES]


def evaluate(board):
    awards = {}
    for i, path in enumerate(PATHS):
        first = board[path[0]]
        n = next((x for x,k in enumerate(path) if board[k] not in (first,'8')), 5)
        if n >= 3:
            awards[i] = PAYS[int(first)][n-3]
    return awards


def pools():
    rng = Random(260304)
    def symbol():
        return rng.choice('01122233344445555666677777')

    def base(count):
        for _ in range(500):
            board = [symbol() for _ in range(15)]
            for route in rng.sample(PATHS, count):
                s = symbol()
                length = rng.choices([3,4,5], [86,12,2])[0]
                for k in route[:length]:
                    board[k] = s
            wins = evaluate(board)
            if len(wins)==count:
                return dict(type='tuna.v1', board=''.join(board), win100=sum(wins.values())), wins
        raise ValueError('Could not construct a board')

    def expedition():
        initial, wins = base(3)
        events = [initial]
        for line in wins:
            board = [symbol() for _ in range(15)]
            for k in PATHS[line][1:4]:
                board[k] = '8'
            events.append(dict(type='tuna.v1', board=''.join(board),
                               win100=sum(evaluate(board).values())))
        return events

    regular = [[base(rng.choices([0,1,2], [59,34,7])[0])[0]] for _ in range(18000)]
    features = [expedition() for _ in range(6000)]
    # Of 100 million BASE tickets, 3 million cover the four-board feature.
    standard = calibrate(regular, 97000000, 5500000000)
    bonus = calibrate(features, 3000000, 4500000000)
    return standard, bonus


def build():
    OUT.parent.mkdir(exist_ok=True, parents=True)
    files = {f: (HERE/f).read_bytes() for f in ('game.js','scene.js','style.css','index.html',
             'assets/temple.webp','assets/logo.webp','assets/icons.webp','assets/cast.webp',
             'assets/book.webp')}
    config = dict(pays=PAYS, lines=LINES, costs=COSTS)
    files['pays.js'] = ('export default '+json.dumps(config)).encode()
    regular, features = pools()
    modes, reports = [], {}
    for key, rows in [('BASE', regular+features), ('EXPEDITION', features)]:
        mode, report = compile_mode(key, COSTS[key], rows, files)
        assert report['gross100'] == report['tickets']*COSTS[key]*100
        report['expeditionChance'] = 3000000/report['tickets']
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
    first = next(s for _, m, s in regular if m == 200 and len(evaluate(s[0]['board']))==2)
    highlight = next(s for _, m, s in features if m >= 2400 and 3 in evaluate(s[0]['board']))
    rng = Random(8718)
    samples = dict(regular=[first]+[s for _, _, s in rng.sample(regular,49)],
                   features=[highlight]+[s for _, _, s in rng.sample(features,24)])
    subprocess.run(['node','preview.mjs'], cwd=HERE, check=True, text=True,
                   input=json.dumps(dict(samples=samples, config=config)))


if __name__ == '__main__':
    build()
