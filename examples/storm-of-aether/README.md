# Gates of Meowlympus

A thunder cat rules this animated demo slot for Tsada RGS, the open-source remote game server for slots and instant games. Use synthetic funds only. This example uses finite weighted outcome tables. It has no real-money certification.

## Run locally

Run `make test-storm` with Python 3.10+, Node.js 20.19+, npm and the zstd CLI from the repository root. Make installs locked dependencies in `examples/slot-engine` on first use. This builds the ZIP, JPEG cover and JSON math report in `bin/games/`, then checks every primary sequence and constellation independently of the generator. Deploy a server with [paired table support](../../docs/contracts.md#paired-outcomes) before uploading this version. Old clients and history entries use their original release. To use the same frame restrictions as the hosted player, run

```sh
docker compose -p tsada-aether -f deploy/demo.yaml -f deploy/framed-test.yaml up --build --wait -d api admin
```

Sign in as **Super Admin** at [the console](http://127.0.0.1:18091/). Select **Games → New version** for an existing installation. Keep the existing ID and set the title to **Gates of Meowlympus**. For a fresh install use **New game**, name **Gates of Meowlympus**, ID `storm-of-aether` and category **Slots**. Select the generated JPEG and upload `storm-of-aether.zip`. Review all four modes, approve and preview. Publish to **local**, USD, CA with minimum debit 1 and maximum debit **500** to allow the largest super purchase. Select **Replace existing operator limits** only for a sandbox where these changes are intended. The original maximum of 100 covers all standard bonuses and super purchases at base stakes 1 and 2.

Play from [the lobby](http://127.0.0.1:18089/). The local databases are in memory. Stopping them discards assignments and history. Reupload the game after a fresh start.

## Controls

Each session starts with 100 test units. Use − and + to choose a base stake of 1, 2, 5 or 10. **Bet** displays the actual debit for the next spin. Both purchases require confirmation and use the base stake regardless of Double Chance. Autoplay runs 5, 10 or 25 spins, limited by available funds. Stop cancels future spins. A feature, hidden tab, loss of focus or error ends the series.

Tap the thunder cat between rounds for a reply. Every fourth tap previews the vase scene for free, without calling the wallet. With reduced motion enabled, only the replies appear.

The first spin of a round that adds 10 or more to the stored multiplier (after the ×500 cap) triggers the scene before the orbs are collected. The vase breaks and lightning hits the symbols of the first winning cascade. This works on replays too. It never changes the awards or the next outcome.

Press Space to spin and hold to accelerate. **Skip** ends the presentation. **Replay** animates the previous result without sending another wager. Sound is opt-in. The player respects reduced motion and skips pending effects when hidden.

## Math

| Mode | Cost in base stakes | Main rows | Row pairs | Theoretical RTP | Frequency of any payout |
|---|---:|---:|---:|---:|---:|
| BASE | 1 | 13,200 | 41,250,000 | 100.00% | 53.4288% |
| DOUBLE | 1.5 | 13,200 | 41,250,000 | 100.00% | 60.4650% |
| BONUS | 10 | 1,200 | 3,750,000 | 100.00% | 97.8035% |
| SUPER | 50 | 1,200 | 3,750,000 | 100.00% | 99.1410% |

All modes settle as a single round before playback. The maximum gross payout is 10,010 base stakes, consisting of up to 10,000 from the board sequence plus up to 10 from the constellation. Each mode returns exactly its cost in expectation, including the independent rune award. This does not guarantee a break-even session. A positive payout can still be a net loss. Both purchases can pay zero.

BASE and DOUBLE share 12,000 ordinary sequences and the same 1,200 bonus sequences as BONUS. The bonus chance is 1% in BASE and 2% in DOUBLE. DOUBLE also changes the ordinary outcome weights. The generator constructs attainable boards, then assigns positive integer ticket weights to meet the target return. Symbols on the grid are dependent.

- Every type with at least eight matching treats pays together. Columns refill under gravity. The 8–9 awards in hundredths of the base stake are 20, 30, 40, 50, 80, 100, 150, 200 and 500. The 10–11 tier pays twice that, the 12+ tier four times. The generator continues each chain with probability 0.27 before weighting. Each published chain is finite.
- Lightning orbs add together up to ×500. The total multiplies every cascade in that spin and carries through free spins. Zero collected power means a ×1 factor.
- Four cat flaps start 15 free spins. One through four gold cat flaps pay ×2, ×10, ×50 or ×250 once at entry. Any gold starts ordinary free spins at ×2. SUPER starts at ×5 regardless of flap colour. Three cat flaps on a free spin grant five extra spins up to 25 total.
- Each paid round includes one independent constellation of five equiprobable runes in five slots. Exactly four identical runes anywhere pay ×0.75. Five pay ×10. The expected award is (100 × 0.75 + 5 × 10) / 3,125 = 0.04 base stakes. The main table reserves that amount in each mode. Purr power never multiplies cat flap or rune awards.

The server selects a main row and a constellation. The client also uses the recorded runes as a base-five number to permute the six columns together with their refills. Different pairs can share a grid, a cascade sequence or the same payout. The generated report's `repeatPairs100` is the expected count of equal row pairs among 100 independent draws. This upper-bounds the probability of at least one exact pair repetition. It does not measure recurring board patterns.

## Reuse and review

- [Builder](build.py) compiles both tables with the [cascade generator](../cascades/engine.py). The archived state contains one or more `aether.v3` board events followed by one `aether.runes` event. Each records its gross award in hundredths. S means cat flap, X gold cat flap and A–C refer to entries in the orb array. The [client](game.js) checks the award against the server result and displays the confirmed wallet balance. The console retains the v1 and v2 history views.
- [Tsada Slot Engine](../slot-engine/README.md) renders the animated board, with [game-specific art](ART.md). The base and eclipse tracks crossfade, while major effects briefly reduce the music level.
- `make test-onboarding` includes browser checks for uploading, approval, preview, publication, all four modes, autoplay, replay, history, audio range requests and private math files. See [operator storage](../../docs/operator.md#release-media) before hosting.
