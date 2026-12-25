"""Recompute awards from the packed boards without relying on the builder."""
import csv
import io
import json
from pathlib import Path
import subprocess
from zipfile import ZipFile

PAYS = dict(zip("012345678", (20, 30, 40, 50, 80, 100, 150, 200, 500)))
ROOT = Path(__file__).resolve().parents[2]
seen = set()


def check(events,mode):
    feature = len(events)>1
    assert feature or mode in ('BASE','DOUBLE')
    total, power, count = 0, 0, 15 if feature else 0
    for i, event in enumerate(events):
        board = list(event["board"])
        assert len(board)==30 and set(board)<=set(PAYS)|set("ABCSX")
        assert event["type"]=="aether.v2" and event["index"]==i
        assert event["kind"]==("free" if i else "gate" if feature else "spin")
        portals = board.count("S")+board.count("X")
        if feature and not i:
            assert portals==4 and not event["steps"] and not event["orbs"]
            power = {0:0,1:2,4:5}[board.count("X")]
            assert (power==5)==(mode=='SUPER')
        elif i:
            assert i<=count and "X" not in board and portals in (0,3)
            if portals==3:
                count += 5
                seen.add("retrigger")
        else:
            assert "X" not in board and portals<4
        orbs = event["orbs"]
        assert all(x in [2,3,5,10,25,50,100,250,500] for x in orbs)
        assert sorted(s for s in board if s in 'ABC')==list('ABC'[:len(orbs)])
        assert len(orbs)<=3
        if len(orbs)>1:
            seen.add('orbs')
        if power and orbs:
            seen.add('stack')
        power = min(500,power+sum(orbs))
        assert event["power"]==power
        paid = 0
        for step in event["steps"]:
            symbols = ''.join(s for s in PAYS if board.count(s)>=8)
            assert symbols and symbols==step["symbols"]
            if len(symbols)>1:
                seen.add('multi')
            assert sum(board.count(s) for s in symbols)==len(step["add"])
            assert set(step["add"])<=set(PAYS)
            for s in symbols:
                n = board.count(s)
                tier = 4 if n>=12 else 2 if n>=10 else 1
                seen.add(tier)
                paid += PAYS[s]*tier*max(1,power)
            additions = iter(step["add"])
            for x in range(6):
                bottom = x+24
                for pos in range(bottom,x-1,-6):
                    if board[pos] not in symbols:
                        board[bottom] = board[pos]
                        bottom -= 6
                for pos in range(x,bottom+1,6):
                    board[pos] = next(additions)
        assert max(board.count(s) for s in PAYS)<8
        assert paid==event["win100"]
        total += paid
    assert len(events)==count+1 and count<=25
    return total


with ZipFile(ROOT/'bin/games/storm-of-aether.zip') as package:
    assert package.testzip() is None
    modes = json.loads(package.read('index.json'))['modes']
    assert [(m['name'],m['cost']) for m in modes]==[('BASE',1),('DOUBLE',1.5),('BONUS',10),('SUPER',50)]
    for mode in modes:
        name = mode['name']
        rows = list(csv.reader(io.StringIO(package.read(mode['weights']).decode())))
        records = subprocess.check_output(['zstd','-qd','-c'],input=package.read(mode['events'])).splitlines()
        assert len(records)==len(rows)>0
        total = gross = maximum = gates = 0
        bonus = []
        for i,(row,raw) in enumerate(zip(rows,records),1):
            ident,weight,multiplier = map(int,row)
            record = json.loads(raw)
            assert i==ident==record["id"] and weight>0
            assert check(record["events"],name)==record["payoutMultiplier"]==multiplier
            if len(record["events"])>1:
                gates += weight
                bonus.append((weight,record["events"]))
            total += weight
            gross += weight*multiplier
            maximum = max(maximum,multiplier)
        assert maximum==1000000 and 4*gross==193*total*int(2*mode["cost"])
        assert gates*100==total*{'BASE':1,'DOUBLE':2,'BONUS':100,'SUPER':100}[name]
        if name=='BASE':
            features = bonus
        elif name=='DOUBLE':
            assert bonus==[(2*w,e) for w,e in features]
        elif name=='BONUS':
            assert features==bonus
        print(name,len(rows),"records verified, RTP 96.50%")
    assert seen=={1,2,4,'multi','orbs','stack','retrigger'}
