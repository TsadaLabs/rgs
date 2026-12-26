# Meowntal

Four apartment security feeds catch the same cat at 03:33:03. An original BrokeCatBet example for Tsada RGS, the open-source remote game server for slots and instant games. Test funds only.

## Run locally

From the repository root, run `make test-meowntal` with Python 3.10+, Node.js 20.19+, npm and the zstd CLI. The target uses the locked dependencies in `examples/slot-engine` and writes to `bin/games/`.

- Open `meowntal.html` offline to try the scripted MEOW walkthrough. The second ordinary spin shows Night Loop. The scripted results do not simulate the server probabilities.
- For the sandbox, upload `meowntal.zip` and `meowntal.jpg` under **Games → New game**. Use game ID `meowntal`, title Meowntal and category Slots. Debit limits 1–100 cover test stakes 1, 2, 5 and 10. Keep math files private.
- Inspect `meowntal-report.json` for the actual ticket distribution. Hit rate counts all positive gross awards, including awards below cost.

Install the locked dependencies in `apps/admin` and run `node examples/meowntal/browser.mjs` with Playwright Chromium or specify its executable with `CHROMIUM_PATH`. The test serves the package inside an opaque iframe with the actual player bridge and an in-memory wallet.

## Night shift

Three matching symbols in a room pay once. A green paw replaces any one symbol. Each camera can have at most one paw. Wins in the four rooms add together.

| Match | Base stakes |
| --- | ---: |
| Yarn | 0.75 |
| Clock | 1 |
| Fish | 2 |
| Duck | 3 |
| Cat | 8 |

A paw in every room locks all four positions for exactly one extra lap. The eight remaining symbols spin again. Only the extra lap awards are tripled. Maximum gross payout across both tables is 65 base stakes. Either mode can pay zero.

| Mode | Cost in base stakes | Night Loop | Theoretical RTP |
| --- | ---: | ---: | ---: |
| BASE | 1 | 5% | 100% |
| LOOP | 10 | 100% | 100% |

Tap the recording timestamp between rounds to review the footage for free. The guard erases the evidence. Sound is opt-in. Reduced motion shows the punchline. Skip and Replay change presentation only. Hold Space for turbo. Auto offers 5, 10 or 25 regular spins and stops on a loop, insufficient funds, loss of focus, an error or manual stop.

## Settlement

The server settles both laps in one transaction. Each `watch.v1` event contains a 12-character board, three symbols per camera in clockwise order from the kitchen, and a gross `win100` in hundredths of the base stake. Symbols 0–4 follow the paytable and 5 is wild. The client recomputes all four lines, checks paw positions across laps and verifies the total before playback.

The BASE table has 18,000 single laps and 4,000 two-lap sequences. The latter account for 5 million of 100 million tickets and half the expected gross return. LOOP uses those same 5 million tickets. The independent ZIP test verifies every event, weight, gross award and the identity of the two feature distributions.
