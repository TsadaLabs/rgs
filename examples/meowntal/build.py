"""Generate complete, immediately settled Meowntal rounds for Tsada RGS."""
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

COSTS = {'BASE': 1, 'LOOP': 10}
PAYS = [75, 100, 200, 300, 800]


def camera(line):
    symbols = set(line) - {'5'}
    return PAYS[int(next(iter(symbols)))] if len(symbols)==1 else 0


def pools():
    rng = Random(26062026)

    def lap(locks, factor):
        rooms = []
        for paw in locks:
            line = rng.choices('01234', k=3)
            if paw is not None:
                line[paw] = '5'
            rooms.append(''.join(line))
        return dict(type='watch.v1', board=''.join(rooms),
                    win100=factor*sum(map(camera, rooms)))

    regular, bonus = [], []
    for _ in range(18000):
        locks = [rng.randrange(3) if rng.random()<.30 else None for _ in range(4)]
        if None not in locks:
            locks[rng.randrange(4)] = None
        regular.append([lap(locks, 1)])
    for _ in range(4000):
        locks = [rng.randrange(3) for _ in range(4)]
        bonus.append([lap(locks, 1), lap(locks, 3)])
    # Exactly 5% of BASE tickets have the same two laps as a direct LOOP.
    return calibrate(regular, 95000000, 5000000000), calibrate(bonus, 5000000, 5000000000)


def build():
    OUT.parent.mkdir(exist_ok=True, parents=True)
    files = {f: (HERE/f).read_bytes() for f in ('game.js','scene.js','style.css','index.html',
             'assets/rooms.webp','assets/logo.webp','assets/run.webp','assets/chief.webp','assets/loot.webp')}
    config = dict(pays=PAYS, costs=COSTS)
    files['pays.js'] = ('export default '+json.dumps(config)).encode()
    regular, bonus = pools()
    modes, reports = [], {}
    for key, rows in [('BASE', regular+bonus), ('LOOP', bonus)]:
        mode, report = compile_mode(key, COSTS[key], rows, files)
        assert report['gross100'] == report['tickets']*COSTS[key]*100
        report['loopChance'] = 5000000/report['tickets']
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
    first = next(s for _, m, s in regular if m == 200 and s[0]['board'].count('5')==2)
    highlight = next(s for _, m, s in bonus if m>=2000 and s[0]['win100']>0 and s[1]['win100']>=1800)
    rng = Random(723)
    samples = dict(regular=[first]+[s for _, _, s in rng.sample(regular,49)],
                   features=[highlight]+[s for _, _, s in rng.sample(bonus,24)])
    subprocess.run(['node','preview.mjs'], cwd=HERE, check=True, text=True,
                   input=json.dumps(dict(samples=samples, config=config)))


if __name__ == '__main__':
    build()
