# Wanted Dead or A-Mice

An original BrokeCatBet western for Tsada RGS, the open-source remote game server for slots and instant games. Test funds only.

## Build and play

Run `make test-wanted` from the repository root with Python 3.10+, Node.js 20.19+ with npm and the zstd CLI. The target uses the locked dependencies in `examples/slot-engine`. It builds these files in `bin/games/`.

- `wanted-dead-or-a-mice.html` runs offline with simulated MEOW. The walkthrough starts with a line win and a duel on the second regular spin. Scripted outcomes do not represent the live distribution.
- `wanted-dead-or-a-mice.zip` contains the sandbox release, including private math. Upload it with the matching JPEG cover under **Games → New game**. Use game ID `wanted-dead-or-a-mice` and category Slots. For test stakes 1, 2, 5 and 10 the corresponding debit limits are 1–100.
- `wanted-dead-or-a-mice-report.json` contains per-mode statistics, including gross payouts in hundredths and the probability of a positive payout.

Install the locked dependencies in `apps/admin` and run `node examples/wanted-dead-or-a-mice/browser.mjs` with Playwright Chromium or specify its executable with `CHROMIUM_PATH`. The test serves the ZIP in an opaque iframe using the actual host bridge and a test wallet in memory. It checks stake changes, a line win, both duel paths, cancellation, auto stop, free replay, sound toggle and the free laser chase, including skip, screen state, reduced motion and wallet request counts.

## Rules

Five reels, three rows and eight symbols. Three straight lines, a V and an inverted V pay for the longest matching sequence starting on the left. Add the wins from all lines. Select **i** for the line diagrams and paytable.

Gold sheriff prints and blue outlaw prints can appear on opposite ends. If they meet on the middle reel, that cell reveals a bounty of 1, 2 or 4 stakes. The higher of the two draw multipliers wins. The payout is the bounty times that multiplier. Duel boards have no line payouts.

| Mode | Cost in base stakes | Duel chance | Theoretical RTP |
| --- | ---: | ---: | ---: |
| BASE | 1 | 5% | 100% |
| DUEL | 10 | 100% | 100% |

Buy Duel requires confirmation. A duel pays 2 to 400 base stakes, so the return can be smaller than its cost. Individual sessions can lose test funds. Audio is opt-in. Hold Space for turbo. Auto offers 5, 10 or 25 regular spins and stops on a duel, loss of focus, an error, insufficient funds or manual stop. Stop only cancels future requests. Skip and Replay change presentation only.

Tap the bullet hole on the WANTED poster between rounds. The sheriff abandons his holster to chase a laser dot. The outlaw flips the notice to report the missing sheriff. This preview runs locally without a play request and preserves the previous result.

## Settlement

One `saloon.v1` event contains fifteen row-major symbol IDs, optional paths in travel order, an optional [bounty, sheriff, outlaw] triple and the gross win in hundredths of the base stake. The server settles before playback. The client checks the line awards, collision and totals before animating.

The 200,000 BASE tickets split into 19,000 ordinary boards weighted ten tickets each and 10,000 single-ticket duels. Each pool supplies half the theoretical BASE return. DUEL uses exactly the same 10,000 duels. The independent bounty and winning multiplier have means of 1.6 and 6.25, giving a mean duel payout of 10 stakes. The build test replays both complete tables, compares the bonus distributions and verifies integer totals.
