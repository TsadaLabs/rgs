"""Cross-check exported rows without using the generator's event logic."""
import io
import json
import math
import unittest
from collections import Counter
from zipfile import ZipFile

from build import GAMES, package


class InstantTests(unittest.TestCase):
    def test_packages(self):
        for game, count in zip(GAMES, (2, 3, 12, 3, 9, 6), strict=True):
            raw, report = package(game)
            self.assertEqual(raw, package(game)[0])
            z = ZipFile(io.BytesIO(raw))
            self.assertNotIn('sdk.js', z.namelist())
            self.assertEqual(z.read('mascot.webp')[8:12], b'WEBP')
            config = json.loads(z.read('config.js').removeprefix(b'export default '))
            self.assertEqual((config['id'], config['title']), (game, report['title']))
            self.assertEqual([m['rtp'] for m in report['modes']], [1] * count)
            modes = json.loads(z.read('index.json'))['modes']
            self.assertEqual(len({m['name'] for m in modes}), count)
            for mode, stats in zip(modes, report['modes'], strict=True):
                name = mode['name']
                with self.subTest(game=game, mode=name):
                    self.assertEqual((mode['cost'], mode['endRound']), (1, 'always'))
                    weights = z.read(mode['weights']).decode().splitlines()
                    outcomes = z.read(mode['events']).splitlines()
                    rows = []
                    for i, (line, event) in enumerate(zip(weights, outcomes, strict=True), 1):
                        rid, w, m = map(int, line.split(','))
                        row = json.loads(event)
                        self.assertEqual((rid, row['id'], row['payoutMultiplier']), (i, i, m))
                        self.assertGreater(w, 0)
                        e, = row['events']
                        kind = 'rps' if game == 'rock-paper-scissors' else game
                        self.assertEqual(e['type'], kind+'.v1')
                        for stake in (1, 2, 5, 10):
                            units = stake * 10000 * m
                            self.assertLessEqual(units, 2913000000)
                            self.assertEqual(units % 10000, 0)  # USD and EUR, scale 2
                        rows.append((w, m, e))
                    self.assertEqual(sum(w*(m-100) for w, m, _ in rows), 0)
                    self.assertEqual(stats['profit'], sum(w for w, m, _ in rows if m > 100))
                    self.assertEqual(stats['paid'], sum(w for w, m, _ in rows if m > 0))
                    if game != 'limbo':
                        self.assertTrue(all(w == 1 for w, _, _ in rows))
                    getattr(self, 'check_'+kind)(name, rows)

    def check_flip(self, name, rows):
        self.assertEqual({e['landed'] for _, _, e in rows}, {'HEADS', 'TAILS'})
        self.assertEqual(len(rows), 2)
        for _, m, e in rows:
            self.assertEqual(e['choice'], name)
            self.assertEqual(9800+2*m, 10200 if name == e['landed'] else 9800)

    def check_rps(self, name, rows):
        signs = ['ROCK', 'PAPER', 'SCISSORS']
        matrix = [[100, 0, 200], [200, 100, 0], [0, 200, 100]]
        self.assertEqual(sorted(e['opponent'] for _, _, e in rows), sorted(signs))
        for _, m, e in rows:
            self.assertEqual(e['player'], name)
            self.assertEqual(m, matrix[signs.index(name)][signs.index(e['opponent'])])
            self.assertEqual(m*5, {'win': 1000, 'tie': 500, 'loss': 0}[e['result']])

    def check_dice(self, name, rows):
        d, k = name.split('_')
        k = int(k)
        self.assertIn(k, [5, 10, 20, 25, 50, 80])
        self.assertEqual(len(rows), 100)
        for roll, (_, m, e) in enumerate(rows, 1):
            self.assertEqual((e['roll'], e['direction']), (roll, d))
            self.assertEqual(e['threshold'], k+1 if d=='UNDER' else 100-k)
            win = roll <= k if d=='UNDER' else roll >= 101-k
            self.assertEqual(m*k, 10000 if win else 0)

    def check_wheel(self, name, rows):
        counts = {'LOW': {50: 4, 100: 14, 200: 2}, 'MEDIUM': {0: 10, 100: 6, 200: 3, 800: 1},
                  'HIGH': {0: 16, 200: 3, 1400: 1}}
        self.assertEqual(Counter(m for _, m, _ in rows), counts[name])
        for i, (_, _, e) in enumerate(rows):
            self.assertEqual((e['profile'], e['sector']), (name, i))

    def check_limbo(self, name, rows):
        target = int(name.split('_')[1])
        self.assertEqual(len(rows), 1801)
        remaining = 6000000
        for i, (w, m, e) in enumerate(rows):
            result = 100+i if i<=900 else 1000+(i-900)*10
            self.assertEqual((e['result100'], e['target100']), (result, target))
            self.assertEqual(remaining, 600000000//result)
            self.assertEqual(m, target if result >= target else 0)
            remaining -= w
        self.assertEqual(remaining, 0)
        self.assertEqual(sum(w for w, m, _ in rows if m), 600000000//target)

    def check_plinko(self, name, rows):
        n = int(name[1:].split('_')[0])
        self.assertEqual(len(rows), 2**n)
        counts, pays = Counter(), {}
        for i, (_, m, e) in enumerate(rows):
            self.assertEqual(e['rows'], n)
            self.assertEqual(len(e['mask']), n)
            self.assertEqual(int(e['mask'], 2), i)
            k = i.bit_count()
            self.assertEqual(e['pocket'], k)
            counts[k] += 1
            self.assertEqual(m, pays.setdefault(min(k,n-k), m))
        self.assertEqual(counts, {k: math.comb(n,k) for k in range(n+1)})
        if name == 'R12_HIGH':
            self.assertEqual(pays[0], 29130)


if __name__ == '__main__':
    unittest.main()
