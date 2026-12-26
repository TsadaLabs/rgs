"""Enumerate the complete Crazy Cat Time studio draw for Tsada RGS."""
import itertools
import json
from pathlib import Path
import subprocess
import sys
import zipfile

HERE = Path(__file__).resolve().parent
OUT = HERE.parents[1] / 'bin' / 'games' / HERE.name
sys.path.insert(0, str(HERE.parent / 'cascades'))
from engine import compile_mode

# Clockwise, starting at twelve. The only special wedge is sector zero.
WHEEL = ['BOX',0,1,0,2,0,1,0,4,0,1,0,2,0,1,0,2,0,1,0]
PRIZES = [0,1,2,4,8,15]
COSTS = {kind+'_'+key: cost for kind,cost in [('SPIN',1),('BOX',5)] for key in 'ABC'}


def rows_for(mode):
    pick = 'ABC'.index(mode[-1])
    feature = []
    for guest in range(6):
        for boxes in itertools.permutations(PRIZES, 3):
            event = dict(type='show.v1', sector=0, pick=pick, guest=guest,
                         boxes=boxes, win100=100*boxes[pick])
            feature.append((1, event['win100'], [event]))
    if mode.startswith('BOX'):
        return feature
    regular = []
    for sector, prize in enumerate(WHEEL[1:], 1):
        event = dict(type='show.v1', sector=sector, pick=pick, win100=100*prize)
        regular.append((len(feature), event['win100'], [event]))
    return regular + feature


def build():
    OUT.parent.mkdir(exist_ok=True, parents=True)
    assets = ['studio','logo','host','gag','dive','boxes','guests']
    files = {f:(HERE/f).read_bytes() for f in ['game.js','scene.js','style.css','index.html']+
             ['assets/'+a+'.webp' for a in assets]}
    config = dict(wheel=WHEEL, prizes=PRIZES, costs=COSTS)
    files['pays.js'] = ('export default '+json.dumps(config)).encode()
    modes, reports = [], {}
    for key, price in COSTS.items():
        rows = rows_for(key)
        mode, report = compile_mode(key, price, rows, files)
        assert report['gross100']==report['tickets']*price*100
        report['boxChance'] = 720/report['tickets']
        modes.append(mode)
        reports[key] = report
    files['index.json'] = json.dumps(dict(modes=modes)).encode()
    with zipfile.ZipFile(OUT.with_suffix('.zip'), 'w') as archive:
        for name, data in sorted(files.items()):
            assert len(data) < 3 << 20
            archive.writestr(zipfile.ZipInfo(name), data, compress_type=zipfile.ZIP_DEFLATED)
    OUT.with_name(OUT.name+'-report.json').write_text(json.dumps(reports, indent=2)+'\n')
    subprocess.run(['node','preview.mjs'], cwd=HERE, check=True, text=True,
                   input=json.dumps(dict(config=config, assets=assets)))


if __name__ == '__main__':
    build()
