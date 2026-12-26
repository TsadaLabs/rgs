"""Build ordered scatter-pay cascades with gravity and fixed, auditable weights."""
from collections import Counter
import json
from math import sqrt


class Cascade:
    def __init__(self, rng, width, height, pays, minimum=8):
        self.rng = rng
        self.width = width
        self.size = width * height
        self.pays = pays
        self.minimum = minimum

    def fill(self, kept, count, winners):
        # Construct only attainable boards. Other symbols must stay below threshold.
        tally = Counter(kept)
        additions = []
        for symbol, target in winners.items():
            need = target - tally[symbol]
            if target < self.minimum or not 0 <= need <= count-len(additions):
                raise ValueError('unreachable cascade')
            additions.extend([symbol]*need)
        while len(additions) < count:
            choices = [s for s in self.pays if s not in winners and tally[s] < self.minimum-1]
            symbol = self.rng.choice(choices)
            additions.append(symbol)
            tally[symbol] += 1
        self.rng.shuffle(additions)
        return additions

    def board(self, chain, specials):
        first = chain[0] if chain else {}
        grid = self.fill([], self.size-len(specials), first) + list(specials)
        self.rng.shuffle(grid)
        start = ''.join(grid)
        steps = []
        for i, winners in enumerate(chain):
            following = chain[i+1] if i+1 < len(chain) else {}
            columns = [[s for s in grid[x::self.width] if s not in winners] for x in range(self.width)]
            add = self.fill([s for col in columns for s in col], sum(winners.values()), following)
            steps.append(dict(symbols="".join(sorted(winners)), add=''.join(add)))
            offset = 0
            for x, col in enumerate(columns):
                n = self.size//self.width-len(col)
                grid[x::self.width] = add[offset:offset+n] + col
                offset += n
        return start, steps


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


def compile_mode(name, cost, rows, files):
    csv, jsonl = name.lower()+'.csv', name.lower()+'.jsonl'
    weights, events = [], []
    total = gross = second = hits = maximum = 0
    for i, (w, m, state) in enumerate(rows, 1):
        if w <= 0 or m < 0 or sum(e['win100'] for e in state) != m:
            raise ValueError('bad weight or payout')
        total += w
        gross += m*w
        second += m*m*w
        hits += w*(m>0)
        maximum = max(m, maximum)
        weights.append(f'{i},{w},{m}\n')
        events.append(json.dumps(dict(id=i, payoutMultiplier=m, events=state), separators=(',', ':'))+'\n')
    files[csv] = ''.join(weights).encode()
    files[jsonl] = ''.join(events).encode()
    stats = dict(outcomes=len(rows), tickets=total, gross100=gross, rtp=gross/(total*100*cost),
                 maxBase=maximum/100, hit=hits/total, stdDevBase=sqrt(second/total-(gross/total)**2)/100)
    return dict(name=name, cost=cost, endRound='always', weights=csv, events=jsonl), stats
