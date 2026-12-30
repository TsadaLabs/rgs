# Tsada iGSP profile 1.0.0-draft.1

[OpenAPI](../api/igsp.yaml) · [Sandbox setup](tsada-casino-integration.md) · [Contract tests](../api/igsp_test.go) · [iGSP standard](https://tsadalabs.github.io/igsp/) · [Interactive example](https://tsadalabs.com/igsp?utm_source=github&utm_medium=referral&utm_campaign=igsp&utm_content=rgs_profile)

[Tsada Casino](https://tsadalabs.com/docs/casino) is an open-source casino platform. [Tsada RGS](https://tsadalabs.com/docs/rgs) is an open-source remote game server for slots and instant games. One private connection serves all the games assigned to a test operator. New games that follow the same round model require only a catalog sync and publication decision.

The [private HTTPS listener](../cmd/rgs/igsp.go) serves the catalog, launches and round history. The [RGS wallet client](../internal/wallet/igsp.go) calls the [casino adapter](https://github.com/TsadaLabs/casino/tree/main/apps/api-go/internal/igsp). The public sandbox continues to use its simulator.

## Requests and responses

| Caller | Method and path | Success |
| --- | --- | --- |
| Casino → RGS | `GET /igsp/v1/providers` | 200 with assigned studios |
| Casino → RGS | `GET /igsp/v1/games` | 200 with lobby cards |
| Casino → RGS | `POST /igsp/v1/sessions` | 201 with a single-use launch URL |
| RGS → Casino | `POST /igsp/v1/wallet` | 200 with a balance or receipt |
| Casino → RGS | `GET /igsp/v1/rounds/{round_id}` | 200 with the round, its transactions and an optional replay link |

## Compatibility

The [iGSP 2.0 draft](https://tsadalabs.github.io/igsp/integration-guide.html) documents the deployed `igsp-tsada-v1` exchange. The RGS OpenAPI 3.0.3 document has its own version, `1.0.0-draft.1`. Both peers must explicitly select the profile and keep the `/igsp/v1` path prefix. Never switch profiles automatically, resend writes to an alternate endpoint or forward a signature after rewriting the request.

The original iGSP 1.0.0 [provider contract](https://github.com/TsadaLabs/igsp/blob/83493d13650773ead9235cd6cf08b69b73bd16c1/spec/igsp-providers.yaml), [platform contract](https://github.com/TsadaLabs/igsp/blob/83493d13650773ead9235cd6cf08b69b73bd16c1/spec/igsp-platforms.yaml) and [guide](https://github.com/TsadaLabs/igsp/blob/83493d13650773ead9235cd6cf08b69b73bd16c1/integration-guide.md) established the call directions, catalog pages, session endpoint and four wallet actions. See the [MIT notice](../THIRD_PARTY_NOTICES.md).

The original HTTP format is incompatible with this profile. The profile adds signed HTTP components, operator-specific catalog metadata, separate demo and wallet session shapes, fixed-point amounts, two transaction references, durable receipts and authenticated round history. Use the [migration guide](https://tsadalabs.github.io/igsp/changelog.html) before changing peers.

## Sign and verify requests

- Register the HTTPS origins, launch and return addresses, full wallet URL, key ID and two signing directions per environment and operator. Disable redirect following. The sandbox adapters require two distinct random keys of at least 64 bytes each.
- Send exactly one `X-Operator-ID`, `Signature-Input` and `Signature`. The [signing implementation](../internal/signing/signing.go) uses label `rgs`, algorithm `hmac-sha256` and a fixed tag per environment, operator and direction. For the sandbox use `sandbox.<operator>.launch` or `sandbox.<operator>.wallet`.
- Cover `@method`, `@authority`, `@path`, `@query`, then `content-type` and `content-digest` for POST, then `x-operator-id`. For session creation append `idempotency-key`. Verify the original request before adapting it internally.
- Send GET without a body. For POST use UTF-8 `application/json` and SHA-256 over the transmitted body. The command handlers accept at most 8192 bytes. Reject repeated fields, headers or query parameters and unknown command fields.
- Validate `keyid`, `alg`, `tag`, `created`, `expires` and a fresh random `nonce` of 16–128 characters. Allow a positive lifetime of up to 30 seconds. Claim the authenticated nonce once across all replicas until expiry. Sign retries again with the original command ID and a new nonce.
- Compare identifiers exactly. Opaque IDs allow up to 256 UTF-8 bytes. Use short codes for studios, games and categories. Keep keys, signatures, session bodies and token-bearing URLs out of logs and analytics.

## Sync the catalog

1. Load all studio pages, then game pages. Identify each record by connection and `id`. Use the game ID as `game_id` for sessions and wallet operations.
2. Start with `GET /igsp/v1/games?limit=50`. The default is 50 and the range is 1–200. Keep the original limit and `updated_after` while following `cursor.next`. The cursor binds the operator, resource, filter and snapshot. Game cursors last 15 minutes. Records are ordered by `updated_at` and `id`. The last page has `next=null` and `has_more=false`.
3. Check that `meta.as_of` stays constant within the snapshot. Save separate UTC boundaries for studios and games. A full snapshot contains active records. Subsequent incremental reads cover `(updated_after, as_of]`. The RGS sets `updated_at` when it observes a change and returns the last card with status `inactive` for a withdrawn game.
4. On HTTP 410 restart at the last committed boundary or request a full snapshot. Refresh studios on an unknown reference. Commit only after checking all pages and relationships. Keep the previous catalog on failure. Only a complete full snapshot can establish removal by absence. Preserve local overrides, pauses and publication choices.
5. Before launching, recheck the assignment, active studio and game, device, currency, country and wallet availability. Demo requires `has_demo=true`. Casino checks country for both modes. RGS verifies the casino-provided country for wallet sessions. Pin the release digest for the session and retain older versions for unsettled rounds and history.

## Game card

| Fields | How the casino uses them |
| --- | --- |
| `id`, `provider_id`, `name`, `categories` | Identify the game and organize the lobby by studio and category. |
| `thumbnail`, `images` | Use the appropriate square, portrait or landscape image. Fall back to the thumbnail. |
| `currencies`, `devices`, `restricted_countries` | Check assignment availability and local restrictions. RGS derives restricted countries from the allowlist. |
| `has_demo`, `status`, `updated_at` | Decide whether to offer demo play, publish or refresh the card. |
| `languages`, `release_date`, `tags` | Select a language and support release and tag filters. |
| `rtp`, `volatility`, `max_win_multiplier` | Display theoretical return and game characteristics. `1.00000000` means 100%. Omit RTP when playable modes differ. |
| `has_bonus_buy`, `has_freespins`, `has_jackpot` | Filter by game features. A missing value means unknown. |

Validate wallet precision separately for each advertised currency. The card omits internal modes, stake limits and the math package version.

Studios can supply the following fields next to `modes` in the root of `index.json`. The studio determines the release date independently of package upload time.

```json
{
  "languages": ["en", "pt-BR"],
  "release_date": "2026-12-25",
  "has_bonus_buy": true,
  "has_freespins": true,
  "has_jackpot": false,
  "volatility": "high",
  "max_win_multiplier": 25000,
  "tags": ["cats", "candy", "tumble"],
  "images": {
    "square": "assets/cover-square.webp",
    "portrait": "assets/cover-portrait.webp",
    "landscape": "assets/cover-landscape.webp"
  }
}
```

Use relative paths to public package images. Import checks the path type and file existence. RGS builds the URL from the player origin and assigned release. The local lobby prefers a published cover, then a package image, then the default placeholder.

## Launch a session

Use one `Idempotency-Key` per intended launch. RGS compares the command path and parameters for the operator. Repeating the request returns the original launch without extending its lifetime. Different input with the same key returns HTTP 409. Once the code expires or is redeemed, a deliberate new launch needs a fresh key.

A demo uses an isolated RGS balance and makes no casino wallet calls.

```json
{"is_demo":true,"game_id":"studio-game","device":"desktop","language":"en","currency":"USD"}
```

For wallet play, first bind the local session to its operator, player, game, country, currency and wallet in Tsada Casino.

```json
{"is_demo":false,"game_id":"studio-game","device":"mobile","language":"en","currency":"USD","country":"CA","player_id":"p-1","session_id":"s-1","lobby_url":"https://platform.example.invalid/games"}
```

Store the returned `session_ref` separately from the casino `session_id` and browser `sessionID`. Check `url`, `expires_in` and `presentation` before opening. Pass only the verified single-use URL to the browser. It lasts up to 60 seconds. Send `Cache-Control: no-store` and `Referrer-Policy: no-referrer` on responses containing launch URLs.

### Return to the lobby

The signed `lobby_url` must exactly match an entry in `operators.lobby_urls`. An unknown URL returns HTTP 403. Changing it requires a new launch key. Ignore return destinations supplied in browser query parameters.

- For `redirect`, the Lobby button navigates to the configured address or the RGS lobby if omitted.
- For `iframe`, configure `operators.embed_origin` and the embedding policy first. The casino manages navigation and fullscreen mode. The player sends `{"type":"igsp:close"}` to its registered parent. Check both `event.source` against the current frame and `event.origin` against the player origin before closing it and refreshing the balance.
- Closing the game stops autoplay. Accepted stakes must still settle, including retries and recovery.

## Wallet operations

Send `action` with the original `player_id`, `session_id`, `game_id` and `currency`. Each write also needs a unique `transaction_id`, positive decimal-string `round_id` within the signed 64-bit range, and positive `amount`. A round allows one bet and at most one win or full refund. RGS handles cascades and bonus steps inside the round.

| Action | Type | Rule | HTTP 200 |
| --- | --- | --- | --- |
| `balance` | Omit | Check the binding | `balance`, `currency` |
| `bet` | `bet` | Check session, access, balance, limits and uniqueness | Applied or rejected |
| `win` | `win` | Reference the applied bet via `bet_transaction_id` | Applied or rejected |
| `refund` | `bet` | Reference the same bet and return the exact original debit | Applied or rejected |

For a base stake of 1.00 and a mode cost of 1.25×, RGS sends the full debit.

```json
{"action":"bet","type":"bet","transaction_id":"d-1","round_id":"42","player_id":"p-1","session_id":"s-1","game_id":"studio-game","currency":"USD","amount":"1.25"}
```

With a starting balance of 100.00, the casino debits 1.25 once.

```json
{"status":"applied","transaction_id":"d-1","operator_transaction_id":"entry-1","balance":"98.75","currency":"USD"}
```

- Apply assignment limits to the full debit. Never apply the mode multiplier twice. Enforce [money limits](../internal/money/money.go) before posting. Send decimal strings with two fractional digits up to `9007199254.74`. Reject numeric JSON values, exponents and implicit rounding.
- Scope each transaction ID to the environment and operator connection. Compare all original fields. Under a wallet lock, persist posting, receipt and audit atomically. An identical retry returns the original receipt and historical balance even after logout. Changed input returns HTTP 409. Never recycle an ID after archiving. Query `balance` for a current value.
- Persist a business refusal such as `{"status":"rejected","transaction_id":"d-1","reason":"INSUFFICIENT_FUNDS"}` without a posting. A rejected bet ends the attempt. A rejected win or refund still needs investigation and settlement.
- Enforce mutual exclusion between wins and refunds even when different IDs arrive concurrently. Check the bet, owner, currency, game, session and round. Pausing new bets or ending a session must preserve settlement of accepted bets. Initiate refunds only under the [recovery rules](recovery.md).

## Reconcile a round

| Result | Sender action |
| --- | --- |
| HTTP 400, 401, 403, 409 or 422 | Stop automatic writes and investigate validation, signatures, permissions or ID conflicts. |
| HTTP 404 on a read | Check the resource and operator scope. Keep uncertain rounds open. |
| HTTP 410 for a cursor | Restart from the last committed boundary or take a full snapshot. |
| Lost response, HTTP 429 or 5xx, invalid receipt or uncertain write | Back off and retry with identical parameters, the same transaction ID and a new signature. |

Inspect the HTTP status first. Error bodies may be empty. If supplied, `error` and `message` describe the failure and `status` matches the HTTP code.

A retry may be the first successful attempt if the original request failed before commit. After commit it returns the stored result. A timeout alone never authorizes a refund. Resolve conflicts manually and never expose another player's receipt on a binding mismatch.

Read `GET /igsp/v1/rounds/{round_id}` to check an unsettled round. `REJECTED` identifies a refused stake and `REFUNDED` a completed refund. Keep nonterminal states pending. A loss closes without a zero-value win. Confirm it only if history reports the same round as `CLOSED` with exactly one matching applied stake. Match the transaction ID, amount and currency. History reads must never post money. Match the casino receipts against `transaction_id` and `operator_transaction_id`. An unknown or inaccessible round returns 404. A temporary `replay_url` may be available after disclosure and access checks. The profile has no bulk export endpoint.

## Verify the implementation

Run `go test -count=1 -v ./api` in the Go test environment. The checks cover schemas, examples, invalid commands, signed client requests and a built-in game. To test trusted packages, pass absolute paths separated by the system path separator. From the repository root on macOS or Linux, run the following.

```sh
IGSP_PACKAGES="$(find "/absolute/path/to/packages" -name '*.zip' | sort | paste -sd: -)" go test -count=1 -v -run IGSP ./api
```

The tests use real math manifests, synthetic operator settings and a test wallet transport. Use the [sandbox guide](tsada-casino-integration.md) to check both databases, imports, launch and recovery together.
