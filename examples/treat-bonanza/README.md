# Treat Bonanza · Nine Lives

A BrokeCatBet cascade game for Tsada RGS, the open-source remote game server for slots and instant games. Synthetic funds only. Game ID `treat-bonanza` and category Slots stay the same as in the preceding release.

## Local build

Run `make test-treat` from the repository root with Python 3.10+, zstd, Node.js 20.19+ and npm. The build uses the locked tools in `examples/slot-engine` and produces four files in `bin/games/`.

- `treat-bonanza.zip` is the sandbox package. The host supplies the SDK and settles the complete round before playback. Keep the CSV and compressed event tables private.
- `treat-bonanza.jpg` is the lobby cover.
- `treat-bonanza-report.json` gives per-mode statistics.
- `treat-bonanza.html` runs offline. It deliberately shows the bonus on the second regular spin. The example sequence uses simulated MEOW and does not represent the actual distribution.

For the browser regression install the locked dependencies under `apps/admin` and run `node examples/treat-bonanza/browser.mjs` with Playwright Chromium or set `CHROMIUM_PATH` to the browser executable. It tests the real bridge in an opaque iframe with an in-memory test host. It covers all three modes, touch, sound toggle, the logo, turbo, replay, skip, reduced motion, purchase cancellation, confirmation, stopping autoplay, bonus interruption and the large award dialog.

## Play

Eight or more identical sweets anywhere on the 6×5 grid pay. Each type pays once per cascade using its 8–9, 10–11 or 12+ tier. All winning symbols disappear together, survivors fall in their columns and new sweets enter at the top. The info button opens the paytable.

Three candy paws start Nine Lives. An entry board has no award. In each of the next nine free spins, the yarn values add together and multiply only that spin’s cascade total. A spin with no yarn uses ×1. The ninth life always has a single ×9 ball. Yarn by itself pays nothing. There are no retriggers.

| Mode | Cost in base stakes | Nine Lives chance | Theoretical RTP |
| --- | ---: | ---: | ---: |
| BASE | 1 | 1% | 100% |
| CATNIP | 1.25 | 2% | 100% |
| NINE | 25 | 100% | 100% |

Use − and + to change the base stake. Bet displays the upcoming regular debit. Catnip also changes ordinary outcome weights. Buy Nine Lives requires confirmation and costs 25 base stakes even with Catnip on. A purchased bonus can pay zero. The maximum gross payout in these tables is 383.80 base stakes. The theoretical return does not guarantee a break-even session.

Auto runs 5, 10 or 25 regular spins until stopped, a bonus, insufficient funds, loss of focus or an error. Stop cancels future spins only. Hold Space or select Turbo to speed up playback. Skip finishes the presentation. Replay never calls play. Audio effects are opt-in. The logo triggers the free paw print test between rounds. Gross awards of at least 100 times the debit trigger the Risk Department joke after normal playback. Neither joke affects the balance or result.

## Release and math

The previous sandbox assignment caps debits at 10. Supporting all four base stakes (1, 2, 5 and 10) for direct purchase requires a test debit ceiling of 250. For Catnip alone the top stake costs 12.50. Review the synthetic limits when publishing a new version. Keep the old release for replay and rollback.

The compiler constructs 20,000 regular sequences and 4,000 complete bonus sequences with a fixed seed, then allocates integer weights across 100 million tickets per mode. The same normalized bonus distribution is used for every mode. Its gross mean is 25 base stakes. The base mode allocates 25 percentage points of RTP to Nine Lives and 75 to ordinary boards. Catnip returns 0.50 and 0.75 base stakes in expectation respectively against a 1.25 stake cost.

One treat.v3 event records each board in row order and each refill in column order, top to bottom. P denotes a paw. A, B and C index the yarn array. A regular round has one event. A bonus round has ten including entry. The independent test replays all 52,000 table rows, compares bonus weights and checks every payout and theoretical return. The client also checks the recorded awards against the settled payout.
