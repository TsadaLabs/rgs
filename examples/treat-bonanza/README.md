# Treat Bonanza

A BrokeCatBet cascade game for Tsada RGS, the open-source remote game server for slots and instant games. A pastry chef tries to overload a candy dispenser. Use synthetic funds only.

## Local build

Run `make test-treat` from the repository root with Python 3.10+, zstd, Node.js 20.19+ and npm. The build uses the locked tools in `examples/slot-engine`. It creates four files in `bin/games/`.

- `treat-bonanza.zip` is the game package for the sandbox. The host supplies the SDK and settles BASE before playback. The weighted CSV and compressed event table are private.
- `treat-bonanza.jpg` is the lobby cover.
- `treat-bonanza-report.json` gives the distribution statistics.
- `treat-bonanza.html` is a standalone walkthrough. Open it locally. It loops through 51 scripted examples with a simulated MEOW balance, starting with an extra serving. The walkthrough does not measure the odds of the packaged game.

For the browser regression, install the locked dependencies under `apps/admin` and run `node examples/treat-bonanza/browser.mjs` with Playwright Chromium or set `CHROMIUM_PATH` to the browser executable. This runs the packaged client with the player bridge and an in-memory test host. It checks touch, replay, skip, the sound switch, reduced motion, rules, a double serving and a zero award. The free TEST scene preserves the displayed board and balance and sends no play command.

## Play

Choose a stake with − and +. Match six or more identical treats anywhere on a five-by-four board. All winning types pay together. After removal, survivors fall in their original columns. New treats enter at the top. Each cascade fills the bowl by the number of removed treats.

Collect 12 or more in the first serving to open one extra board after all cascades finish. Its entire chain pays double and cannot retrigger. The bowl resets at the start of the next spin. The rules dialog shows all four tiers for each treat.

Between rounds, press TEST to see the chef tape down the dispenser button. Skip ends the animation and replay shows the last settled spin for free. Sound effects are opt-in. Reduced motion bypasses animations and shows the test result in text.

## Math and verification

There is one mode, BASE, at one stake. The generator samples boards and refills with a fixed seed, discards sequences longer than ten clears per serving, then weights zero and positive rows separately. The resulting 24,000 complete outcomes have exact theoretical RTP 100%, including about 41.12 percentage points from the extra serving. The chance of reaching that serving is about 34.65%. The maximum gross payout in this table is 20.25 stakes. A session can lose its full balance.

Each treat.v1 event records the starting board in row order and the ordered removals and refills. Refills run from left to right, top to bottom within each column. The second event, when present, includes its double factor in win100. The package test reconstructs every event independently and verifies the weighted sum. The client checks the recorded outcome against the server payout before presentation.
