# Recovery and support in the local sandbox

`make demo` starts the API with one supervised `rgs worker` child per sandbox wallet and a separate `rgs admin` process serving the built Nuxt app on loopback. The worker receives a single operator binding, ephemeral signing profile and simulator TLS certificate through stdin. Both journals are disposable. Restarting the API preserves pending operations only while the databases remain available. Stopping either temporary database discards its data.

## Delivery

The API reserves the operation and its first eight-second lease before calling the wallet. Workers use a row lock with `SKIP LOCKED` and increment the attempt version. An expired sender cannot commit a receipt under an old version. Every retry sends the original operation with the same ID and external session, signed with a fresh nonce. The wallet commits at most one posting and returns the original receipt on duplicates, including business refusals.

Uncertain results retry after a randomized exponential delay, capped below 512 seconds. The eighth uncertain attempt or ten minutes of uncertainty opens a case. A malformed, unauthorized or conflicting request suspends delivery. Rejected credits stay visible for review. A timeout alone never permits a refund.

Each played event is stored by content hash with its release digest, position, mode, cost, payout multiplier and closure rule. Restoring an existing round never draws a fresh outcome. An authorized replacement session may recover an open paid round for the same operator, player, game and currency. New bets still check the active assignment. Relaunch on the current release after finishing an older game. The sample lobby creates fresh players. The console allows repeat launches with the same test player.

On a confirmed debit, failure to verify the recorded event holds the round before disclosure. Finance may restore the exact event from the matching bundled release or request a full refund. The second actor must be distinct. Both paths lock the same round. Decisions and reasons commit with the corresponding state change. A unique settlement index prevents a win and refund on the same debit. The admin service never sends wallet mutations.

## Read paths

- Signed `GET /v1/rounds/{round_id}` returns the operator's paid round and its operation references. Visible rounds include a private replay link. Keep links out of logs. Replay reads only the stored event and multipliers.
- Signed `GET /v1/transactions` accepts `from` and `to` over a half-open UTC window up to 31 days. Echo the bounds and `next_cursor` as `cursor`. A snapshot holds 100 operations per page for 15 minutes. A later receipt cannot change an earlier snapshot.
- The finance comparison reads the dedicated simulator database. It matches transactions by ID across window boundaries. Run it again after late delivery to resolve matching cases. A comparison changes only case records and the audit log.
- The sandbox console lists up to 50 recent rounds with holds first, 100 open cases and 30 audit entries. Exact round and transaction lookups remain available outside the recent list.

## Acceptance

Run `make e2e test-recovery admin-check` from the repository root. The recovery tests run the browser API handler in a subprocess and the CLI worker in a separate process. Both can be killed while the simulator and PostgreSQL remain online. Other fixtures cover a stalled response, lost debit, two workers, disabled bets, version change, damaged event, independent approval, migration from M1, snapshot pagination and late ledger entries. Browser tests use Playwright against the generated static app.

This is a development setup. The identity provider simulates MFA. Each sandbox operator has a dedicated ledger schema. The original finance comparison uses the local operator. See [sandbox onboarding](operator.md) for additional wallets, uploads and reports. There is no production identity configuration, external operator provisioning or certified release store in this stage.
