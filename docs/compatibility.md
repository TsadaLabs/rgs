# Game client compatibility

The [Engine RGS documentation](https://stake-engine.com/docs/rgs) links to the [TypeScript client](https://github.com/engineio/ts-client). These tests cover the local sandbox and the versions listed here. They do not establish certification or compatibility with every Engine game.

| Client | Profile | Tested flows | Limits |
| --- | --- | --- | --- |
| [stake-engine 0.1.32](https://www.npmjs.com/package/stake-engine/v/0.1.32) | Demo on Prism | Authenticate with language, play PULSE, save event and end round in Chromium | Upstream modules loaded unchanged by the test entry point, using the HTTP option for loopback. No paid play with this client |
| [Orchard](../examples/orchard) bundled client | Demo and simulator | Launch, authenticate, BASE and BONUS, cursor, settlement | Uses its own browser integration and session storage |
| [Open RGS SDK 0.3.0](../sdk/ts/index.ts) | Wallet on [Prism](../examples/prism) | Owner-scoped resume, 202 retries, conflict handling, event, end, read-only replay, rollback with an open round | Requires an approved release origin, browser storage and an authenticated session |

## Client integration

The published host provides `/sdk.js`. Import `connect` from this path. Use a configured API origin and the launch credential. Clear the query immediately after reading it. The [Prism client](../examples/prism/game.js) shows the integration.

Call `authenticate` before wagering, then `resume` before accepting a new player action. Pass a replacement credential to `authenticate` to reconnect. The storage key binds API origin, game, pseudonymous owner and currency. Browser storage itself is separated by release origin. The SDK stores command intent and its idempotency key before sending. It never saves the session credential.

`play` and `end` send `Idempotency-Key`. `event` and `end` bind `X-Bet-ID`. A pending response retries with the original key, then leaves the command recoverable. A conflicting command stops further writes until resolved. A confirmed refund removes the old command. For replay, pass a scoped link to `replay`. It only accepts a replay path on the configured API origin.

Run `npm run build` in `sdk/ts` with TypeScript 5.9.3 after editing the source. Commit the generated browser module with the source so the Go embed is reproducible. `make test-onboarding` compares the generated module and runs both SDK tests and [the pinned client scenario](../apps/admin/onboarding.mjs).
