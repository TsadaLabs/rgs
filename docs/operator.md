# Operator sandbox guide

Use test identities and simulated balances only. The local launcher is a reference operator running on private TLS listeners. It signs requests, registers test sessions and holds keys in memory. The sandbox exposes the game, launcher and console on loopback. It does not expose a general-purpose signing proxy.

## Publish as Super Admin

1. Open **Games → New game**. Enter a name, unique ID (for example `prism`), studio and category. Choose **Orchard Lab** or create a studio in **Studios**. An optional PNG or JPEG cover can be up to 512 KiB, 4096 pixels per side and 8 megapixels.
2. Upload a ZIP or select game files directly. The local sandbox also offers **Use Prism sample**. The ZIP can be flat or contain a single folder. Include `index.html` and `index.json`. Keep scripts, stylesheets and math at the root. Use a ZIP for [release media](#release-media) in nested directories.
3. Choose **Upload and validate**. Review the report and compare each mode to the prior version. Validation checks files and math. Review the client code separately before approval. **Approve in sandbox** is available only in the sandbox owner's own role. Self-approval writes a distinct audit entry and leaves independent approval empty. Existing finance approval rules are unchanged.
4. Choose **Create preview link → Open preview** for a demo with 100 USD. Links work once within 60 seconds. Preview sessions use an isolated operator without a wallet, separate from the lobby and normal reports. Approval enables serving the release assets by digest. Never include secrets in frontend files.
5. Choose **Choose operators**, select one or more ready operators and review the policy. **local** controls the public lobby. **Publish game** activates all selections in one transaction. Other operators are unchanged. Existing limits are preserved unless you request replacement.
6. Use **Games → New version** to upload an update. **Continue** resumes a pending submission. **Assignments** can pause or roll back individual operators. The lobby reflects changes on refresh.

### Release media

The ZIP upload uses multipart form data. The archive and its expanded contents each have a 250 MiB limit, with up to 2,000 files including the root files. Keep root files to 40 entries of up to 3 MiB each. They must fit an 8 MiB JSON manifest including base64 overhead, media references and metadata. Direct file selection and legacy JSON uploads retain the 8 MiB request limit.

Put public media in `assets/` or its subdirectories. Allowed extensions are png, jpg, jpeg, webp, mp3, ogg, wav, woff2, atlas, skel and json. Each file can be up to 32 MiB. Use relative URLs such as `./assets/sky.png`. Never place private math or credentials there. The player serves these files from approved releases with immutable caching and byte ranges.

The demo mounts the same `game-assets` volume at `RGS_ASSET_DIR` on both services. The console writes files by SHA-256 digest. The API reads them through a read-only mount and checks hashes at warmup. Keep this volume with database backups. Media may be shared across versions. Failed submissions may leave unreferenced files. Monitor disk usage, including temporary ZIP space. The local volume persists after a normal Compose shutdown, while the disposable databases do not.

For framed hosting, forward GET requests for `/r/<digest>/assets/<path>` to the game service with the existing origin checks. Keep the root file allowlist and restrict the upload endpoint to authenticated console users. Allow up to 252 MiB for multipart overhead on that endpoint if supported by all proxies. Lower upstream limits still apply. The [Gates of Meowlympus example](../examples/storm-of-aether/README.md) runs with a single shared volume.

### Hosted client integration

The hosted sandbox uses a fixed play origin with a sandboxed frame per release. Use relative asset URLs, external JavaScript modules and `import {connect} from './sdk.js'` as in [Prism](../examples/prism/game.js). The outer page holds the credential and runs the SDK. The frame can call `authenticate`, `balance`, `resume`, `play`, `event`, `end` and `exit`. It cannot directly access browser storage, arbitrary network endpoints or the parent document. A client that directly calls wallet endpoints needs adaptation. The host serves only frontend files. Math stays on the server.

The local demo now uses this player by default. Set `RGS_FRAMED_DEMO=0` only for testing direct SDK clients on loopback. `RGS_HOSTED_DEMO=1` selects the fixed HTTPS origins of the Tsada RGS hosted demo and enables the same player. Keep console access behind the [owner gateway](console.md#single-owner-hosted-sandbox). The alternative walkthrough below uses separate local identities in a fresh sandbox.

### Returning to the lobby

The player keeps Lobby available outside the game, including during autoplay. It returns to the sandbox home by default. The private operator handler accepts a signed `POST /igsp/v1/sessions` with an optional `lobby_url` for packaged games. Register exact HTTPS URLs in `operators.lobby_urls` before using them. The player ignores URL parameters that try to select a return destination.

Leave `operators.embed_origin` empty for redirect launches. To enable embedding, set it to the casino's exact HTTPS origin without a trailing slash. The casino must permit the launch and play origins in its frame policy. On exit, the player removes the game and sends `{"type":"igsp:close"}` only to the registered parent. Check both the play origin and the sending frame before closing it. The player never submits a new settlement or refund on exit.

Keep a way to leave the game in the casino UI. The embedded player hides its toolbar when the frame is at most 767 CSS pixels wide or fits within 1024 × 480 CSS pixels. Standalone launches and the player's own full-screen mode keep the toolbar.

## Publish the sample once

1. Run `make demo`. Open the [console](http://127.0.0.1:18091/). Use the exact host shown. Switch accounts by signing out.
2. As **Admin**, create studio `north` with display name **North Studio**. Add the separate **maker** identity to it.
3. As **Maker**, select North Studio and enter game ID `prism`. Upload all six files together from [examples/prism](../examples/prism). Select the files directly, without a containing directory or archive.
4. As **Publisher**, inspect the event sample, the scriptless layout preview and the mode report. Expect a cost of 1, hit rate of 45%, theoretical RTP of 95% and maximum multiplier of 3. Approve the version. Wait for **Ready**. A failed warmup leaves the current assignment untouched.
5. The first release creates a new catalog entry. To publish an update, submit the changed package under the same game ID. Compare the earlier and current RTP before approving. Activation is a separate operator-specific action.

A studio can read only its submissions. Membership is checked on every upload. The sandbox checks filenames, file types and lengths. The encoded release manifest including inline files is limited to 8 MiB. The validator reads data in a separate process with a 4-second soft CPU limit, 7-second elapsed timeout, one Go scheduler thread and a 192 MiB Go memory target. The Linux build also sets a 2 GiB virtual address ceiling. PostgreSQL stores the release under a digest of the game ID, metadata, inline files and media references. Only approved releases are warmed. The default local game host serves static assets on a separate release-specific origin. It never serves math files.

## Connect a second wallet

1. As **Admin**, select **Operators**. Create sandbox `partner`. The only approved wallet address is `https://simulator.invalid/v1/wallet`. It identifies an internal simulator with a tenant-specific PostgreSQL schema. The service never resolves that placeholder over the public internet.
2. Wait for the wallet to show **Ready**. **Rotate keys** replaces both directional signing keys. The UI shows the generation only. Processes use ephemeral key material and a private worker startup pipe. Restarting the stack generates fresh material. No production key or live environment is configured.
3. Under **Game policy**, select `partner` and the ready Prism release. Use USD, country CA, minimum debit 1 and maximum debit 10. Limits apply to the entire debit including mode cost. Save the policy. Repeat for `local`. Policies accept USD or EUR at scale 2, one currency per assignment. A new assignment starts paused.
4. As **Publisher**, activate the desired release separately for both operators. A pause blocks new launches and wagers. The server checks the policy again on each wager, including those from sessions that predate the change. Existing obligations keep their original wallet session and outcome. **Roll back** exchanges the active and previous assignments.
5. As **Partner**, select **Launch** and run **Self-check**. A dedicated account starts at 100.00. The check tests balance, a 101.00 decline, an applied debit, repeated approvals and refusals, a win and a separate refund. Both cycles return to 100.00. Failures name the scenario. Fixtures are excluded from game reports and reconciliation.
6. Use **Play with wallet**, then **Open game**. Play one round as `player-42`. As **Admin**, repeat on `local` with the same player and another amount. Relaunch each account to check its balance independently. A sandbox account is scoped by operator, currency and player. **Demo** has a separate balance and makes no wallet calls.
7. **Reports** groups wallet rounds by UTC day, operator, currency, game, mode and release. Closed rounds contribute valid debit and payout to turnover and actual RTP. GGR is turnover minus payout. Open exposure and refund counts are separate. A dash means no valid turnover. The background view refreshes every two seconds. Delivery metrics cover the last hour, with outstanding queue size and age shown separately.

## Implement the server-to-server protocol

See the [OpenAPI definitions](../api/operator.yaml), [wallet contract](../api/wallet.yaml), [signature profile](contracts.md) and [Go operator harness](../cmd/rgs/tenants.go). A production integration still needs a real credential provider, approved external routing and a production identity service.

- Use separate signing identities for each environment, operator and direction. Include `X-Operator-ID` and a fresh signature nonce on every request. On retry retain the original command key, method, path and payload, and create a fresh signature.
- Call `GET /v1/games` for the available catalog. Send `POST /v1/games/init` for a registered synthetic player session or `POST /v1/games/init-demo` for a free session. Redirect to the returned single-use URL within 60 seconds. Keep credentials and complete launch URLs out of logs.
- The private launcher provisions a dedicated validation session and signs `POST /v1/self-validate` with its `session_ref`. Only that fixture can be checked. A normal player reference or a disabled environment returns 403. Repeating the same key returns the stored report. A different key for the same fixture returns 409. Correct the integration and provision a fresh fixture to rerun.
- A wallet must atomically record the operation ID, intent, balance mutation and receipt. Preserve declined receipts too. Duplicate writes return the original result. Settle a valid debit even if login or new betting is disabled.
- Use signed round history and transaction pages for disputes. See [recovery](recovery.md) for private replay, snapshot expiry and exceptional refunds.

Run `make contracts admin-check test-onboarding` to exercise the sandbox from clean databases. The [browser scenario](../apps/admin/onboarding.mjs) uses the console and browser endpoints throughout onboarding.
