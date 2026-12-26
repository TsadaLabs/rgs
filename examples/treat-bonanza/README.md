# Treat Bonanza

A BrokeCatBet cascade game for Tsada RGS, the open-source remote game server for slots and instant games. Clear cat-shaped sweets to earn a free spin with double payouts. Use synthetic funds only.

## Local build

Run `make test-treat` from the repository root with Python 3.10+, zstd, Node.js 20.19+ and npm. The build uses the locked tools in `examples/slot-engine`. It creates four files in `bin/games/`.

- `treat-bonanza.zip` is the game package for the sandbox. The host supplies the SDK and settles BASE before playback. The weighted CSV and compressed event table are private.
- `treat-bonanza.jpg` is the lobby cover.
- `treat-bonanza-report.json` gives the distribution statistics.
- `treat-bonanza.html` is a standalone walkthrough. Open it locally. It loops through 51 scripted examples with a simulated MEOW balance, starting with an free spin. The walkthrough does not measure the odds of the packaged game.

For the browser regression, install the locked dependencies under `apps/admin` and run `node examples/treat-bonanza/browser.mjs` with Playwright Chromium or set `CHROMIUM_PATH` to the browser executable. This runs the packaged client with the player bridge and an in-memory test host. It checks touch, replay, skip, the sound switch, reduced motion, rules, a free spin and a zero award. The free paw print scene preserves the displayed board and balance and sends no play command.

## Play

Choose a stake with − and +. Six or more identical symbols anywhere on the five-by-four board pay. All winning groups disappear together. Symbols above fall into the gaps and new sweets enter at the top. This repeats until there are no more wins.

Clear at least 12 symbols across the cascades of one spin to unlock one free spin after the last cascade. Six stars followed by six fish count as 12. Only the free spin has double payouts. It can pay zero and cannot retrigger. The counter resets at the start of each paid spin. The rules dialog shows the paytable.

Tap the logo between rounds to run the paw print test. Six paw prints cross the board and leave a “QA PASSED · 9 LIVES TESTED” stamp. Skip ends the animation and replay shows the last settled spin for free. Sound effects are opt-in. Reduced motion bypasses animations and shows the test result in text.

## Math and verification

There is one mode, BASE, at one stake. The generator samples boards and refills with a fixed seed, discards sequences longer than ten cascades per board, then weights zero and positive rows separately. The resulting 24,000 complete outcomes have exact theoretical RTP 100%, including about 41.12 percentage points from the free spin. The chance of triggering a free spin is about 34.65%. The maximum gross payout in this table is 20.25 stakes. A session can lose its full balance.

Each treat.v1 event records the starting board in row order and the ordered removals and refills. Refills run from left to right, top to bottom within each column. The second event, when present, includes its double factor in win100. The package test reconstructs every event independently and verifies the weighted sum. The client checks the recorded outcome against the server payout before presentation.
