"""Build the six instant game packages with the Python standard library."""
import base64
import io
import json
from pathlib import Path
import zipfile

HERE = Path(__file__).resolve().parent
OUT = HERE.parents[1] / 'bin' / 'games'

# Each mode supplies UI settings and an ordered stream of (weight, gross hundredths, event).
def flip():
    sides = ['HEADS', 'TAILS']
    for choice in sides:
        yield choice, {}, [(1, 190 if side == choice else 0,
                            dict(choice=choice, landed=side)) for side in sides]


def rps():
    beats = {'ROCK': 'SCISSORS', 'PAPER': 'ROCK', 'SCISSORS': 'PAPER'}
    for player in beats:
        rows = []
        for opponent in beats:
            result = 'tie' if player == opponent else 'win' if beats[player] == opponent else 'loss'
            rows.append((1, {'tie': 100, 'win': 185, 'loss': 0}[result],
                         dict(player=player, opponent=opponent, result=result)))
        yield player, {}, rows


def dice():
    for direction in ('UNDER', 'OVER'):
        for k in (5, 10, 20, 25, 50, 76):
            threshold = k + 1 if direction == 'UNDER' else 100 - k
            settings = dict(direction=direction, threshold=threshold, chance=k)
            rows = []
            for roll in range(1, 101):
                won = roll < threshold if direction == 'UNDER' else roll > threshold
                rows.append((1, 9500 // k if won else 0,
                             dict(direction=direction, threshold=threshold, roll=roll)))
            yield f'{direction}_{k}', settings, rows


def wheel():
    for profile, sectors in {
        'LOW': [200, 100, 50, 100, 100, 50, 100, 100, 50, 100] * 2,
        'MEDIUM': [700, 0, 100, 0, 200, 0, 100, 0, 100, 0, 200, 0, 100, 0, 100, 0, 200, 0, 100, 0],
        'HIGH': [1300, 0, 0, 0, 0] + [200, 0, 0, 0, 0] * 3,
    }.items():
        yield profile, dict(sectors=sectors), [
            (1, payout, dict(profile=profile, sector=i)) for i, payout in enumerate(sectors)]


def limbo():
    grid = list(range(100, 1001)) + list(range(1010, 10001, 10))
    tickets = 6_000_000
    survival = [tickets] + [95 * tickets // x for x in grid[1:]] + [0]
    for target in (125, 150, 200, 300, 500, 1000, 2500, 5000, 10000):
        yield f'TARGET_{target}', dict(target100=target), [
            (survival[i] - survival[i+1], target if x >= target else 0,
             dict(target100=target, result100=x)) for i, x in enumerate(grid)]


def plinko():
    for name, left in {
        'R8_LOW': [307, 170, 105, 88, 75],
        'R8_MEDIUM': [640, 250, 140, 75, 40],
        'R8_HIGH': [3080, 400, 130, 40, 0],
        'R12_LOW': [557, 260, 180, 119, 101, 89, 70],
        'R12_MEDIUM': [5035, 600, 350, 180, 105, 65, 35],
        'R12_HIGH': [29130, 1200, 600, 250, 90, 15, 0],
    }.items():
        pockets = left + left[-2::-1]
        n = len(pockets) - 1
        rows = []
        for mask in range(2**n):
            bits = format(mask, f'0{n}b')
            pocket = bits.count('1')
            rows.append((1, pockets[pocket], dict(rows=n, mask=bits, pocket=pocket)))
        yield name, dict(rows=n, risk=name.split('_')[1], pockets=pockets), rows


GAMES = {
    'flip': ('Flip', 'Toss coin', '#ffcc66', flip),
    'rock-paper-scissors': ('Rock Paper Scissors', 'Play hand', '#fe9986', rps),
    'dice': ('Dice', 'Roll', '#5be3be', dice),
    'wheel': ('Wheel', 'Spin', '#bd9bff', wheel),
    'limbo': ('Limbo', 'Launch', '#71d5ff', limbo),
    'plinko': ('Plinko', 'Drop ball', '#ff8ac2', plinko),
}


def encode(obj):
    return json.dumps(obj, separators=(',', ':')).encode()


def package(game):
    title, action, color, modes = GAMES[game]
    files = {f: (HERE / f).read_bytes() for f in ('index.html', 'style.css', 'game.js', 'art.js')}
    files['scene.js'] = (HERE.parent / game / 'scene.js').read_bytes()
    config = dict(id=game, title=title, action=action, color=color, modes=[])
    manifest, report = [], []
    kind = 'rps' if game == 'rock-paper-scissors' else game
    for name, settings, rows in modes():
        csv, events = name.lower()+'.csv', name.lower()+'.jsonl'
        manifest.append(dict(name=name, cost=1, weights=csv, events=events, endRound='always'))
        weights, outcomes = [], []
        for i, (w, m, event) in enumerate(rows, 1):
            weights.append(f'{i},{w},{m}\n')
            outcomes.append(encode(dict(id=i, payoutMultiplier=m, events=[dict(type=kind+'.v1', **event)])))
        files[csv] = ''.join(weights).encode()
        files[events] = b'\n'.join(outcomes) + b'\n'
        total = sum(w for w, _, _ in rows)
        gross = sum(w * m for w, m, _ in rows)
        if gross != total * 95 or any(w <= 0 or m < 0 for w, m, _ in rows):
            raise ValueError(f'Bad distribution for {game}/{name}')
        profit = sum(w for w, m, _ in rows if m > 100)
        paid = sum(w for w, m, _ in rows if m > 0)
        maximum = max(m for _, m, _ in rows)
        config['modes'].append(dict(name=name, maximum=maximum, profit=profit/total, **settings))
        report.append(dict(name=name, rows=len(rows), tickets=total, paid=paid, profit=profit,
                           rtp=gross/(total*100), max100=maximum, maxAt10=maximum/10))
    files['index.json'] = encode(dict(modes=manifest))
    files['config.js'] = b'export default ' + encode(config) + b'\n'
    archive = io.BytesIO()
    with zipfile.ZipFile(archive, 'w') as z:
        for name, raw in sorted(files.items()):
            z.writestr(zipfile.ZipInfo(name), raw, compress_type=zipfile.ZIP_DEFLATED)
    data = archive.getvalue()
    encoded = len(encode({k: base64.b64encode(v).decode() for k, v in files.items()}))
    if (len(files) > 40 or max(map(len, files.values())) > 3 << 20 or
            sum(map(len, files.values())) > 6 << 20 or encoded + 1024 > 8 << 20 or
            4 * ((len(data)+2)//3 + (524288+2)//3) + 1024 > 8 << 20):
        raise ValueError('Package exceeds sandbox limits')
    return data, dict(game=game, title=title, zipBytes=len(data), encodedBytes=encoded, modes=report)


if __name__ == '__main__':
    OUT.mkdir(parents=True, exist_ok=True)
    reports = []
    for game in GAMES:
        archive, report = package(game)
        (OUT / (game+'.zip')).write_bytes(archive)
        with zipfile.ZipFile(io.BytesIO(archive)) as z:
            z.extractall(OUT / game)
        reports.append(report)
        print(game, len(report['modes']), 'modes,', len(archive), 'bytes')
    (OUT / 'report.json').write_text(json.dumps(reports, indent=2)+'\n')
