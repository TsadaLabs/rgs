# Storm of Aether

An animated demo slot for Tsada RGS, the open-source remote game server for slots and instant games. Use synthetic funds only. This example has a finite weighted outcome table. It has no real-money certification.

## Run locally

Run `make test-storm` with Python 3.10+ from the repository root. This builds the ZIP, JPEG cover and JSON math report in `bin/games/`, then checks every archived outcome independently of the generator. To use the same frame restrictions as the hosted player, run

```sh
docker compose -p tsada-aether -f deploy/demo.yaml -f deploy/framed-test.yaml up --build --wait -d api admin
```

Sign in as **Super Admin** at [the console](http://127.0.0.1:18091/). Under **Games → New game**, enter **Storm of Aether**, ID `storm-of-aether`, category **Slots** and the JPEG. Upload `storm-of-aether.zip`, review both modes and approve in the sandbox. Open a preview. Publish to **local**, USD, CA, minimum debit 1 and maximum debit **100** to allow all four stakes including bonus cost. Play from [the lobby](http://127.0.0.1:18089/). The local databases are in memory. Stopping the databases discards assignments and history. Reupload the game after a fresh start.

Each session starts with 100 test units. **Spin** charges one stake. **Buy bonus** asks for confirmation before charging ten stakes. **Skip** ends the presentation. **Replay** animates the previous result without sending another wager. Sound is opt-in. The player respects reduced motion and skips pending effects when hidden.

## Math

| Mode | Cost in base stakes | Outcomes | Total weight | Theoretical RTP | Frequency of any payout |
| --- | ---: | ---: | ---: | ---: | ---: |
| BASE | 1 | 2,674 | 100,000,000 | 96.50% | 50.6456% |
| BONUS | 10 | 222 | 1,000,000 | 96.50% | 100% |

Gross payout includes any returned stake. A positive payout can still be a net loss. The maximum in each table is 10,000 base stakes, or 1,000 times the purchase price in BONUS. The portal appears on 1% of BASE tickets. These tickets have exactly the BONUS distribution. Both modes settle on the server in a single round before the animation starts.

The generator assigns weights to payout amounts and constructs matching sequences of 6 × 5 boards. Symbols are dependent. Eight matching relics pay once, disappear and refill. The nine awards in hundredths of the base stake are 20, 30, 40, 50, 80, 100, 150, 200 and 500. A lightning orb multiplies the whole spin by 2 to 500. Four portals start 15 free spins. A super portal starts them at ×2. The highest multiplier persists for the feature.

## Reuse and review

- [Builder](build.py) defines weights, symbols and feature events. [Shared engine](../cascades/engine.py) constructs reachable cascades and writes CSV weights and JSONL events. The server samples the resulting table.
- Each `aether.v1` event contains a row-major board, the removed symbol and incoming symbols per step, orb, effective factor and gross payout in hundredths. `S` means portal, `X` super portal and `M` lightning orb. [Gravity](../cascades/cascade.js) consumes replacements column by column, top to bottom. [Game](game.js) presents the recorded state and shows the wallet's settled balance.
- [Canvas renderer](art.js) animates the jointed owl, falling relics, lightning and particles. [Artwork](ART.md) documents the generated atlas and background. The lobby cover uses the same scene. The Sound plugin generated the original score and two effects, encoded as MP3.
- `make test-onboarding` includes browser checks for uploading, approval, preview, publication, bonus settlement, replay, history, audio range requests and private math files. See [operator storage](../../docs/operator.md#release-media) before hosting.
