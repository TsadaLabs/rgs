"""Independently replay every board in the exact archive sent to the RGS."""
import csv
import io
import json
from pathlib import Path
from zipfile import ZipFile

PAYS = dict(zip("012345678", (20, 30, 40, 50, 80, 100, 150, 200, 500)))
ROOT = Path(__file__).resolve().parents[2]


def check(events):
    feature = len(events) == 16
    assert feature or len(events) == 1
    total, power = 0, 1
    for i, event in enumerate(events):
        board = list(event["board"])
        assert len(board) == 30 and set(board) <= set(PAYS) | set("MSX")
        assert event["type"] == "aether.v1" and event["index"] == i
        assert event["kind"] == ("free" if i else "gate" if feature else "spin")
        portals = board.count("S") + board.count("X")
        if feature and not i:
            assert portals == 4 and board.count("X") <= 1
            assert not event["steps"] and not event["orb"]
            power = 2 if "X" in board else 1
        else:
            assert "X" not in board and portals <= (0 if i else 3)
        orb = event["orb"]
        assert orb in (0, 2, 3, 5, 10, 25, 50, 100, 250, 500)
        assert board.count("M") == int(orb > 0)
        power = max(power, orb)
        assert power == event["factor"]
        paid = 0
        for step in event["steps"]:
            symbol = step["symbol"]
            assert [s for s in PAYS if board.count(s) >= 8] == [symbol]
            assert board.count(symbol) == len(step["add"]) == 8
            assert set(step["add"]) <= set(PAYS)
            paid += PAYS[symbol] * power
            additions = iter(step["add"])
            for x in range(6):
                bottom = x + 24
                for pos in range(bottom, x-1, -6):
                    if board[pos] != symbol:
                        board[bottom] = board[pos]
                        bottom -= 6
                for pos in range(x, bottom+1, 6):
                    board[pos] = next(additions)
        assert max(board.count(s) for s in PAYS) < 8
        assert paid == event["win100"]
        total += paid
    return total


with ZipFile(ROOT / "bin/games/storm-of-aether.zip") as package:
    assert package.testzip() is None
    modes = json.loads(package.read("index.json"))["modes"]
    assert [(m["name"], m["cost"]) for m in modes] == [("BASE", 1), ("BONUS", 10)]
    features = []
    for mode in modes:
        rows = list(csv.reader(io.StringIO(package.read(mode["weights"]).decode())))
        records = package.read(mode["events"]).splitlines()
        assert len(records) == len(rows) > 0
        total = gross = maximum = gates = 0
        bonus = []
        for i, (row, raw) in enumerate(zip(rows, records), 1):
            ident, weight, multiplier = map(int, row)
            record = json.loads(raw)
            assert i == ident == record["id"] and weight > 0
            assert check(record["events"]) == record["payoutMultiplier"] == multiplier
            if len(record["events"]) > 1:
                gates += weight
                bonus.append((weight, record["events"]))
            total += weight
            gross += weight * multiplier
            maximum = max(maximum, multiplier)
        assert maximum == 1000000 and 2 * gross == 193 * total * mode["cost"]
        if mode["name"] == "BASE":
            assert gates * 100 == total
            features = bonus
        else:
            assert gates == total and features == bonus
        print(mode["name"], len(rows), "records verified, RTP 96.50%")
