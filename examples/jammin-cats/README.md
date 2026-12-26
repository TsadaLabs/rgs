# Jammin’ Cats

A 3 AM courtyard concert for BrokeCatBet. This example runs on Tsada RGS, the open-source remote game server for slots and instant games. Test funds only.

## Build and play

Run `make test-jammin` from the repository root with Python 3.10+, Node.js 20.19+ with npm and the zstd CLI. The target uses the locked dependencies in `examples/slot-engine` and creates the following files in `bin/games/`.

- `jammin-cats.html` runs offline with simulated MEOW. The first regular spin demonstrates two cascades. The second runs an encore. These scripted results do not simulate actual probabilities.
- `jammin-cats.zip` contains the sandbox release with private math. Upload the ZIP and matching JPEG through **Games → New game**. Use game ID `jammin-cats` and category Slots. For test stakes 1, 2, 5 and 10 the corresponding debit limits are 1–120.
- `jammin-cats-report.json` contains per-mode statistics. Hit rate counts all positive gross awards, including those smaller than the stake.

Install the locked dependencies in `apps/admin` and run `node examples/jammin-cats/browser.mjs` with Playwright Chromium, or specify the executable with `CHROMIUM_PATH`. The test serves the ZIP in an opaque iframe with the actual player bridge and an in-memory wallet.

## House rules

There are six singers and 30 apartment windows. A connected group of four or more matching cats pays once. Shared edges count. Diagonals and crossings across row boundaries do not. If multiple groups win at once, they pay separately with the same multiplier, fall silent together and light one note. Survivors fall down their columns, new cats enter from the roof and the game checks again. See **i** for awards by group size.

Three winning cascades on the opening board light the three-note marquee. When all opening cascades finish, three free spins follow. The first cascade pays at ×1 on the opening board or ×3 on each free spin. Every subsequent cascade on that board increases the multiplier by one up to ×6. No retriggers. Notes reset next round.

| Mode | Cost in base stakes | Encore chance | Theoretical RTP |
| --- | ---: | ---: | ---: |
| BASE | 1 | 4% | 100% |
| ENCORE | 12 | 100% | 100% |

Buy Encore requires confirmation. The price includes the qualifying opening board and three free spins. The complete feature can pay less than its price. Maximum payout across both tables is 69.5 base stakes. Individual sessions can lose test funds.

Tap the sleeping neighbor’s window between rounds. Three knocks on the radiator land him the drummer’s job. This preview preserves the board and balance and sends no play request. Sound is opt-in. The current build uses mechanical clicks and radiator hits. Window lights and the conductor carry the beat with sound off. Reduced motion shows the final joke. Hold Space for turbo. Auto offers 5, 10 or 25 regular spins and stops on a bonus, loss of focus, an error, insufficient funds or manual stop. Replay and Skip affect presentation only.

## Settlement

One settled round contains one or four `jam.v1` events. Each stores the row-major starting board, a list of refill strings and the gross award in hundredths of the base stake. Each refill lists the newly arriving cats in column order from left to right, top to bottom within a column. The client recomputes groups, gravity, multipliers and totals before presentation.

The compiler assigns integer ticket weights to 18,000 ordinary and 4,000 encore sequences. Of the 100 million BASE tickets, 4 million cover encores with a mean award of 12 base stakes, contributing 48 percentage points of total return. Ordinary sequences contribute the remaining 52 points. ENCORE reuses the full feature distribution. An independent test rebuilds every connected component from shared edges, replays all refills and checks that every board stops only after all winning groups clear.
