# Crazy Cat Time

A cat-hosted studio wheel with three cardboard boxes and six returning guests. This BrokeCatBet example runs on Tsada RGS, the open-source remote game server for slots and instant games. Test funds only.

## Build and play

Run `make test-show` from the repository root with Python 3.10+, Node.js 20.19+ and npm. The target uses the locked dependencies in `examples/slot-engine` and creates the following files in `bin/games/`.

- `crazy-cat-time.html` runs offline with simulated MEOW. The first regular spin pays ×2 and the second opens the selected box. Direct entries cycle through the six guests. These scripted outcomes do not represent the server probabilities.
- Upload `crazy-cat-time.zip` and the matching JPEG through **Games → New game**. Use game ID `crazy-cat-time`, title Crazy Cat Time and synthetic debit limits 1–50 for stakes 1, 2, 5 and 10. Keep the math files private.
- `crazy-cat-time-report.json` contains per-mode statistics. Hit rate counts all positive gross awards, including awards below cost.

Install the locked dependencies in `apps/admin` and run `node examples/crazy-cat-time/browser.mjs` with Playwright Chromium or specify an executable with `CHROMIUM_PATH`. The test serves the ZIP inside an opaque iframe with the actual player bridge and an in-memory wallet.

## Studio rules

Pick box A, B or C before spinning. Changing the selection is free. The wheel has 20 equal sectors. Ten pay zero, five return one stake, three pay two stakes, one pays four and one opens your box. Each spin costs one stake. Direct box entry costs five stakes and requires confirmation. Either route can pay zero.

The box draw shuffles six different values (0, 1, 2, 4, 8, 15) and deals three without replacement. Only your selected box pays. Awards are gross multiples of the base stake. The guest is independent of the prizes. The maximum payout is 15 base stakes.

Tap **APPLAUSE** between rounds for the free microphone gag. Sound is opt-in. Reduced motion shows the camera cut. Replay and Skip affect presentation only. Hold Space for turbo. Auto uses the selected box for 5, 10 or 25 regular spins and stops on BOX, loss of focus, an error, insufficient funds or manual stop.

## Settlement and verification

The selected position is part of the server mode, SPIN_A through SPIN_C or BOX_A through BOX_C. One settled round contains one `show.v1` event with the zero-based clockwise sector, box index and gross award in hundredths of the base stake. Sector zero also carries the three prizes and guest index. The client checks the selected box, prize set, sector and gross payout before animating. No second request is needed to reveal the contents.

Each box table contains all 120 ordered deals for each of six guests. The gross mean of the six possible values is 5, equal to the direct price. Each spin table adds 19 ordinary sectors weighted at 720 tickets each. The 20 sector means sum to 20, so the gross mean per spin is 1. Theoretical RTP is exactly 100% in all six modes. The independent ZIP test checks each ticket, including every guest and deal, for all three positions.
