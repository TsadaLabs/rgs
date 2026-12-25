# BrokeCatBet Originals for Tsada RGS

These six games use the weighted outcome API of Tsada RGS, the open-source remote game server for slots and instant games. They use synthetic funds in the local sandbox.

| Game | Package ID | Modes | Outcomes | Highest gross payout |
| --- | --- | ---: | ---: | ---: |
| Paws or Tails | [flip](../flip/scene.js) | 2 | 4 | ×2.00 |
| Rock Paper Claws | [rock-paper-scissors](../rock-paper-scissors/scene.js) | 3 | 9 | ×2.00 |
| Mice Dice | [dice](../dice/scene.js) | 12 | 1,200 | ×20 |
| Wheel of Purrtune | [wheel](../wheel/scene.js) | 3 | 60 | ×14 |
| Meowltiplier | [limbo](../limbo/scene.js) | 9 | 16,209 | ×100 |
| Pawlinko | [plinko](../plinko/scene.js) | 6 | 13,056 | ×291.30 |

## Build and play

Run `make test-games` at the repository root with Python 3.10 or later. This generates each flat ZIP, an unpacked directory per game and a shared `report.json` in `bin/games/`. The builder uses the standard library. The source directories contain only the parts that differ between games. Rebuild whenever the shared client, scene or rules change.

For optional lobby covers, run the following after building the games. Set `CHROME` to your installed Chromium or Chrome executable.

```sh
cd apps/admin
npm ci --no-fund --no-audit
CHROME=/usr/bin/chromium node covers.mjs
```

The renderer combines the packaged mascot artwork with the game title locally into `bin/games/<id>.jpg`. Cover files are separate from the ZIPs.

1. From the repository root, run `make demo` and open the [console](http://127.0.0.1:18091/). Select **Super Admin → Games → New game**.
2. Enter the title and ID from the table. Use **Orchard Lab** and **Instant**. Optionally select the matching JPEG. Upload one ZIP.
3. Review the report, approve in the sandbox and create a preview link. Publishing is a separate step. Follow the [publishing guide](../../docs/operator.md) to enable the game for `local`.
4. Launch from the [lobby](http://127.0.0.1:18089/). **Try demo** uses a session balance. **Play with simulator** uses a separate test wallet. Both start at 100. Search **Rounds** by ID in the console to inspect the recorded result.

## Rules and settlement

[build.py](build.py) emits the display configuration, CSV weights and JSONL events from the same rules. The server chooses an outcome and closes the round in one play command with cost 1 and `endRound=always`. The client animates that receipt. Skip, reduced motion and Replay never initiate another wager. Reconnect asks the SDK to resume a pending command.

Each mode has a theoretical gross return of 100%. For every mode the sum of weight × payout in hundredths equals 100 × total weight. Individual outcomes can still lose the stake. In the report, divide `paid` or `profit` by `tickets` to get the probability of a positive payout or a net gain respectively. A tie in Rock Paper Claws pays exactly the stake. Wheel of Purrtune also has partial payouts. `max100` is the maximum gross multiplier in hundredths and `maxAt10` is the corresponding payout at stake 10.

Wheel of Purrtune sectors and Pawlinko pockets use zero-based event indices and one-based display numbers. Pawlinko paths are fixed-width bit strings, left to right, with 0 for left and 1 for right. Mice Dice uses a strict comparison on rolls 1–100. Meowltiplier pays the selected target on equality or higher. All thresholds are fixed presets. The highest chance in Mice Dice is now 80% (×1.25) instead of 76%, since 100/76 cannot be expressed exactly in hundredths. The two modes are now `UNDER_80` and `OVER_80`.

For an existing game use **Games → New version** with the same package ID, the new title and JPEG. Historical rounds retain their release. The Paws and Claws labels map to `HEADS` and `SCISSORS` in the event stream.

Run `make test-onboarding` for Chromium and database integration checks, including uploads, isolated previews, replay, loss of a response after settlement, invalid tables, pause and rollback. See the [Russian game specifications](../../docs/games/README.ru.md) for the distributions.
