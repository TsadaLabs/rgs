# Storm of Aether 2.0

An animated demo slot for Tsada RGS, the open-source remote game server for slots and instant games. Use synthetic funds only. This example uses finite weighted outcome tables. It has no real-money certification.

## Run locally

Run `make test-storm` with Python 3.10+ and the zstd CLI from the repository root. This builds the ZIP, JPEG cover and JSON math report in `bin/games/`, then checks every archived outcome independently of the generator. To use the same frame restrictions as the hosted player, run

```sh
docker compose -p tsada-aether -f deploy/demo.yaml -f deploy/framed-test.yaml up --build --wait -d api admin
```

Sign in as **Super Admin** at [the console](http://127.0.0.1:18091/). Select **Games → New version** for an existing installation. For a fresh install use **New game**, name **Storm of Aether**, ID `storm-of-aether` and category **Slots**. Select the generated JPEG and upload `storm-of-aether.zip`. Review all four modes, approve and preview. Publish to **local**, USD, CA with minimum debit 1 and maximum debit **500** to allow the largest super purchase. Select **Replace existing operator limits** only for a sandbox where these changes are intended. The original maximum of 100 covers all standard bonuses and super purchases at base stakes 1 and 2.

Play from [the lobby](http://127.0.0.1:18089/). The local databases are in memory. Stopping them discards assignments and history. Reupload the game after a fresh start.

## Controls

Each session starts with 100 test units. Use − and + to choose a base stake of 1, 2, 5 or 10. **Bet** displays the actual debit for the next spin. Both purchases require confirmation and use the base stake regardless of Double Chance. Autoplay runs 5, 10 or 25 spins, limited by available funds. Stop cancels future spins. A feature, hidden tab, loss of focus or error ends the series.

Press Space to spin and hold to accelerate. **Skip** ends the presentation. **Replay** animates the previous result without sending another wager. Sound is opt-in. The player respects reduced motion and skips pending effects when hidden.

## Math

| Mode | Cost in base stakes | Records | Total weight | Theoretical RTP | Frequency of any payout |
| --- | ---: | ---: | ---: | ---: | ---: |
| BASE | 1 | 13,200 | 10,000,000,000 | 96.50% | 53.8603% |
| DOUBLE | 1.5 | 13,200 | 10,000,000,000 | 96.50% | 60.4842% |
| BONUS | 10 | 1,200 | 100,000,000 | 96.50% | 97.7665% |
| SUPER | 50 | 1,200 | 100,000,000 | 96.50% | 98.4298% |

All modes settle as a single round before playback. The maximum gross payout is 10,000 base stakes. Gross payout includes any returned stake. A positive payout can still be a net loss. Both purchases can pay zero.

BASE and DOUBLE share the same 12,000 ordinary sequences and the same 1,200 bonus sequences. The bonus has a 1% chance in BASE and a 2% chance in DOUBLE. Its conditional distribution matches BONUS exactly. DOUBLE also changes the relative weights of ordinary outcomes. The generator constructs attainable boards, then assigns positive integer ticket weights to meet the target return. Symbols are dependent. The 28,800 records across modes include shared sequences.

- All types with at least eight matching relics pay together and refill under gravity. The awards for 8–9 in hundredths of the base stake are 20, 30, 40, 50, 80, 100, 150, 200 and 500. The 10–11 tier pays twice that, the 12+ tier four times.
- Lightning orbs add together up to ×500. The total multiplies every cascade in that spin and carries through free spins. Zero collected power means a ×1 factor.
- Four portals start 15 free spins. One gold portal starts power at ×2. SUPER uses four gold portals and starts at ×5. Three portals on a free spin grant five extra spins up to 25 total.

## Reuse and review

- [Builder](build.py) defines prices and weights. [Shared engine](../cascades/engine.py) constructs cascades and writes CSV weights and JSONL events. The builder compresses the events with Zstandard. The RGS validates and samples these tables.
- Each `aether.v2` event contains a row-major board, removed symbols and incoming symbols per step, orb values, accumulated power and gross payout in hundredths. S means portal, X gold portal and A–C refer to entries in the orb array. [Gravity](../cascades/cascade.js) consumes replacements column by column, top to bottom. [Game](game.js) checks the award against the server result and displays the wallet balance. The console supports both v1 and v2 recorded events.
- [Canvas renderer](art.js) animates the guardian, falling relics, lightning and particles. [Artwork](ART.md) documents the generated atlas, crest, guardian and backgrounds. The Sound plugin generated the two original music tracks and four effects, encoded as MP3.
- `make test-onboarding` includes browser checks for uploading, approval, preview, publication, all four modes, autoplay, replay, history, audio range requests and private math files. See [operator storage](../../docs/operator.md#release-media) before hosting.
