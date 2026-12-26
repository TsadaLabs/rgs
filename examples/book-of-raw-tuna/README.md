# Book of Raw Tuna

A BrokeCatBet temple expedition for Tsada RGS, the open-source remote game server for slots and instant games. Test funds only.

## Build and play

Run `make test-tuna` from the repository root with Python 3.10+, Node.js 20.19+ with npm and the zstd CLI. The target uses the locked dependencies in `examples/slot-engine`. It builds these files in `bin/games/`.

- `book-of-raw-tuna.html` runs offline with simulated MEOW. The first regular spin shows two fragments. The second demonstrates all three routes. This scripted walkthrough does not reflect the server probabilities.
- `book-of-raw-tuna.zip` is the sandbox release with private math. Upload the ZIP and the matching JPEG cover under **Games → New game**. Use game ID `book-of-raw-tuna` and category Slots. For test stakes 1, 2, 5 and 10 the corresponding debit limits are 1–150.
- `book-of-raw-tuna-report.json` contains per-mode statistics. The hit rate includes any positive payout, including returns smaller than the debit.

Install the locked dependencies in `apps/admin` and run `node examples/book-of-raw-tuna/browser.mjs` with Playwright Chromium, or specify the executable with `CHROMIUM_PATH`. The test serves the ZIP in an opaque iframe with the actual player bridge and an in-memory wallet.

## The lost recipe

Match three or more identical symbols from the left on any of seven lines. Each pays its longest match. See **i** for the paths, their order and the full paytable.

Each winning line on the opening board reveals one section of the fish on the papyrus. All three pieces in a single spin open the expedition. Each of the next three free spins uses one of those winning paths in paytable order. Fishbone coins on reels 2, 3 and 4 of that path substitute for any symbol. All seven lines pay on every board. There are no retriggers or additional debits. The papyrus resets at the next round.

| Mode | Cost in base stakes | Expedition chance | Theoretical RTP |
| --- | ---: | ---: | ---: |
| BASE | 1 | 3% | 100% |
| EXPEDITION | 15 | 100% | 100% |

Buy Bonus requires confirmation and includes the opening board and all three free spins. The expedition returns between 7 and 101.5 base stakes in these tables. The gross return can be lower than the price. Individual sessions can lose test funds.

Tap the book or drag its ring between rounds to open the first can of tuna. The temple cats and even the sphinx hear it. This preview preserves the preceding result and balance and sends no play request. Audio is opt-in. Hold Space for turbo. Auto offers 5, 10 or 25 regular spins and stops on an expedition, loss of focus, an error, insufficient funds or manual stop. Skip and Replay affect presentation only.

## Settlement

One settled round contains one or four `tuna.v1` events. Each stores the row-major board and the gross award in hundredths of the base stake. Symbol 8 is the fishbone wild. The client derives the routes from the first board and validates the wild positions and every payout before animating.

The compiler assigns integer weights to 18,000 ordinary and 6,000 expedition sequences. BASE has 100 million tickets. Ordinary boards contribute 55 percentage points to the total return. The remaining 45 come from the 3 million expedition tickets at a mean of 15 stakes. EXPEDITION reuses that complete subtable. The independent ZIP test checks both mode totals, every line, the ordered wild positions and the equality of the two expedition distributions.
