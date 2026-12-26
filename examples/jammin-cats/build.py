"""Generate complete, immediately settled Jammin' Cats rounds for Tsada RGS."""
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

COSTS = {'BASE': 1, 'ENCORE': 12}
# Gross hundredths per connected component of size 4, 5, 6, 7, 8, 9, 10+.
PAYS = [25, 50, 100, 175, 300, 500, 1000]
COLS, ROWS = 6, 5
N = COLS * ROWS
ADJ = [[k for k in (i-1, i+1, i-COLS, i+COLS)
        if 0 <= k < N and (k//COLS == i//COLS or k%COLS == i%COLS)] for i in range(N)]


def clusters(board):
    seen = set()
    for i, symbol in enumerate(board):
        if i in seen:
            continue
        cells = [i]
        seen.add(i)
        for k in cells:
            for j in ADJ[k]:
                if j not in seen and board[j] == symbol:
                    cells.append(j)
                    seen.add(j)
        if len(cells) >= 4:
            yield cells


def pools():
    rng = Random(26052026)

    def spin(encore=False):
        # Keep each event finite and include every refill, even on the last hit.
        while True:
            start = ''.join(rng.choices('012345', k=N))
            grid = list(start)
            total, drops = 0, []
            for wave in range(10):
                groups = list(clusters(grid))
                if not groups:
                    return dict(type='jam.v1', board=start, drops=drops, win100=total)
                factor = min(6, wave+(3 if encore else 1))
                total += factor*sum(PAYS[min(len(g)-4,6)] for g in groups)
                removed = {k for g in groups for k in g}
                add = []
                for x in range(COLS):
                    kept = [grid[k] for k in range(x, N, COLS) if k not in removed]
                    new = rng.choices('012345', k=ROWS-len(kept))
                    add.extend(new)
                    grid[x::COLS] = new + kept
                drops.append(''.join(add))

    regular, bonus = [], []
    while len(regular)<18000 or len(bonus)<4000:
        lead = spin()
        if len(lead['drops']) < 3:
            if len(regular)<18000:
                regular.append([lead])
        elif len(bonus)<4000:
            bonus.append([lead]+[spin(True) for _ in range(3)])
    # One shared feature distribution. The BASE share is 4% of 100 M tickets.
    return calibrate(regular, 96000000, 5200000000), calibrate(bonus, 4000000, 4800000000)


def build():
    OUT.parent.mkdir(exist_ok=True, parents=True)
    files = {f: (HERE/f).read_bytes() for f in ('game.js','scene.js','style.css','index.html',
             'assets/city.webp','assets/logo.webp','assets/singers.webp','assets/cast.webp')}
    config = dict(pays=PAYS, costs=COSTS)
    files['pays.js'] = ('export default '+json.dumps(config)).encode()
    regular, bonus = pools()
    modes, reports = [], {}
    for key, rows in [('BASE', regular+bonus), ('ENCORE', bonus)]:
        mode, report = compile_mode(key, COSTS[key], rows, files)
        assert report['gross100'] == report['tickets']*COSTS[key]*100
        report['encoreChance'] = 4000000/report['tickets']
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
    first = next(s for _, m, s in regular if m == 200 and len(s[0]['drops'])==2)
    highlight = next(s for _, m, s in bonus if m >= 1800 and len(s[0]['drops'])==3
                     and all(0<len(e['drops'])<=2 for e in s[1:]))
    rng = Random(723)
    samples = dict(regular=[first]+[s for _, _, s in rng.sample(regular,49)],
                   features=[highlight]+[s for _, _, s in rng.sample(bonus,24)])
    subprocess.run(['node','preview.mjs'], cwd=HERE, check=True, text=True,
                   input=json.dumps(dict(samples=samples, config=config)))


if __name__ == '__main__':
    build()
