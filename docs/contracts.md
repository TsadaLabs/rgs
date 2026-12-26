# Integration contracts · draft v1

The game uses the [Engine launch model](https://stake-engine.com/docs/rgs). The operator uses a separate server-to-server JSON protocol. A studio can distribute one client across operators. No operator credentials reach the game.

## Launch

The machine-readable drafts are [operator](../api/operator.yaml), [game](../api/game.yaml) and [wallet](../api/wallet.yaml). The sandbox implements catalog, launch, browser requests, wallet, replay, history, transaction export and [self-validation](operator.md).

| Caller → receiver | Route | Result |
| --- | --- | --- |
| Operator → RGS | `GET /v1/games` | Lobby cards, supported currencies, device and country policy, demo availability and artwork |
| Operator → RGS | `POST /v1/games/init` | A short-lived launch URL and a non-secret RGS session reference |
| Operator → RGS | `POST /v1/games/init-demo` | An isolated play-money launch. No real player or wallet required |
| Operator → RGS | `GET /v1/rounds/{round_id}` | Scoped round status and operation references, with no private outcome before debit confirmation |
| Operator → RGS | `GET /v1/transactions?from=…&to=…&cursor=…` | Journal for reconciliation, stable snapshot and half-open UTC window |
| Operator → RGS | `POST /v1/self-validate` | Sandbox only. Run known synthetic scenarios against the registered test wallet |

The signed `GET /igsp/v1/games` endpoint serves [paginated lobby cards](../api/igsp.yaml) with operator-specific incremental sync. `GET /v1/games` returns the same active cards in `items`. Use the card's `id` as `game_id` for launch. Use `has_demo` for demo availability. Stake limits and mode data stay inside the RGS. Only a common theoretical return across playable modes is exposed.

The optional fields in the [manifest example](igsp.ru.md#карточка-игры) come from the studio. Missing feature flags mean unknown. Each image must reference an existing public image in the package. The server converts the relative path into a release-specific URL. The current assignment supports one currency per operator and game. The API accepts a list of supported currencies.

Migration 006 stores each operator's latest lobby cards and immutable cursor pages. Use the previous successful `meta.as_of` as `updated_after`. A withdrawn game appears as `inactive` on incremental reads. If a cursor expires after 15 minutes, restart the pass from the saved watermark. The migration is additive. Keep its tables when rolling back and perform a full catalog sync after restoring a database.

Example request to `POST /v1/games/init` with an `Idempotency-Key` header. The request signing identity selects the environment and operator.

```json
{
  "game_id": "demo-orchard",
  "player_id": "player-42",
  "session_id": "operator-session-9",
  "currency": "USD",
  "language": "en",
  "device": "mobile",
  "country": "CA"
}
```

```json
{
  "session_ref": "launch-17",
  "url": "https://play.example.invalid/launch/ONE_TIME_CODE",
  "expires_in": 60
}
```

The Orchard lobby allocates a fresh synthetic player per launch with CA and USD defaults. The console can relaunch a named test player. Each assignment selects one currency and a country allowlist. A demo launch uses game_id, device, language and currency only. The operator redirects the browser. The RGS redeems the code once and redirects to the pinned frontend version with `sessionID`, `rgs_url` (host only), `lang`, `device`, `currency`, `demo` and `social`. A retried init returns the same launch result. Use a fresh init key if the code expired or was consumed.

Keep the operator's `session_id` separate from the opaque browser credential `sessionID`. Bind the credential to operator, environment, player, game, release, currency and origin. Redact launch URLs, set `Referrer-Policy: no-referrer` and `Cache-Control: no-store` on launch responses, restrict origins and remove credentials from the browser address bar after client initialization. Use a separate origin for each untrusted game. Never use a caller-supplied wallet URL.

## Game API

Use JSON POST requests with the case-sensitive fields from [Engine wallet endpoints](https://stake-engine.com/docs/rgs/wallet).

| Route | Request body fields | Response and behavior |
| --- | --- | --- |
| `/wallet/authenticate` | `sessionID`, optional `language` | Fetch operator balance, return `balance` and `config` including bet levels, modes, pseudonymous user and jurisdiction flags. Include a resumable `round` and saved `round.event` when applicable |
| `/wallet/balance` | `sessionID` | Return a fresh `balance` from the operator or demo wallet |
| `/wallet/play` | `sessionID`, `amount`, `mode` | Validate level, cost, limits and release. On confirmed debit return `balance` and `round` with `betID`, `amount`, `payout`, `payoutMultiplier`, `active`, `mode` and `state` |
| `/bet/event` | `sessionID`, `event` | Save a 1–32 byte animation cursor against the open round. It cannot change the outcome or authorize money |
| `/wallet/end-round` | `sessionID` | Settle the specified active round once and return the confirmed balance |

Follow the [Engine math format](https://stake-engine.com/docs/math/math-file-format) for default `endRound=no_change`. Losses close at debit confirmation and wins wait for end-round. Support `always` by completing settlement during play, and `never` by requiring closure even on a loss. Closing a zero payout needs no credit. Reject unsupported modes during import.

Use `GET /bet/replay/{game}/{version}/{mode}/{event}` for [read-only replay](https://stake-engine.com/docs/approval-guidelines/game-replay-requirements). This `event` identifies a simulation in a math version, distinct from the animation cursor. Serve only the cost and payout multipliers and recorded state. Return 404 for missing entries. Public replay is opt-in per release. Otherwise require a scoped replay link. Signed round history issues a five-minute `replay_url` with a random `ticket` for visible rounds. The version is the release digest and the event is the zero-based table position. Do not expose player data, balances, wallet references or betting controls.

### Paired outcomes

Tsada RGS supports one optional independent award table in an immediately settled mode. For example, [Gates of Meowlympus](../examples/storm-of-aether/README.md) includes these fields in each mode definition.

```json
{
  "endRound": "always+extra",
  "extra": {"weights": "runes.csv", "events": "runes.jsonl.zst"}
}
```

The importer requires both fields and normalizes the closure policy to `always`. Older servers reject the new policy. The two tables share the existing import limits. They use the same base stake and there is only one debit. Each table must have positive expected gross payout. The combined maximum must be representable at every bet level.

For ticket totals A and B, draw one uniform integer in [0, A × B). The quotient and remainder on division by B select the two weighted rows independently. A row pair (i, j) has zero-based replay position i × number of extra rows + j. Ticket totals must fit uint64 and the row product must fit a positive PostgreSQL integer. Append the second event list to the first, add their payout multipliers and archive the combined result. RTP and maximum are additive. A loss requires zero gross payout from both rows.

### Retry protection and compatibility

The published play body cannot distinguish a duplicate of an already closed loss from an intentional identical next spin. End-round also lacks a round selector. The sandbox implements two [tested profiles](compatibility.md).

- **Demo** accepts the reference bodies unchanged. The pinned reference client is exercised on Prism.
- **Wallet-backed** requires `Idempotency-Key` on play and end-round, plus `X-Bet-ID` on end-round and event. Provide a small TypeScript wrapper that persists the command key before sending and reuses it on reconnect. Generate a new key only for a new player action. Bind a cursor update to its target bet. Support these headers in CORS preflight.
- Look up prior commands after verifying ownership and before checking current round state. Scope by environment, operator, player and command key. Match operation, game, currency, mode, amount and target bet where applicable. Exclude replacement browser credentials. A duplicate returns the saved result, a pending command returns `202 PENDING` with `Retry-After`, and a changed payload returns `409 IDEMPOTENCY_CONFLICT`. These are extensions. Refresh the balance separately after a delayed replay.
- Authentication is mandatory before play. On `400 ERR_SESSION`, reauthenticate with a fresh credential and retry the saved command only for the same owner. Preserve the reference error envelope for ordinary game errors, including `400 ERR_VAL` for an invalid bet. A session barred from new bets must still have a recovery path for prior obligations. A replacement launch must prove ownership through the operator. A stale end-round can never settle the next bet.

## Operator wallet

The RGS calls the registered operator endpoint `POST /v1/wallet`. All examples use synthetic data. Amounts are exact decimal strings in the wallet's agreed scale. The wallet verifies the original session, player, currency and access when accepting a bet. It must honor settlement of accepted bets even after that session expires.

| `action` | Purpose | Required references beyond player, currency, game and operator session |
| --- | --- | --- |
| `balance` | Read spendable balance | None |
| `bet` | Check funds and limits and debit atomically | `round_id`, `transaction_id`, `amount` |
| `win` | Credit a confirmed bet once | Same fields plus `bet_transaction_id` |
| `refund` | Reverse an eligible confirmed debit in full | Same fields plus `bet_transaction_id` |

```json
{
  "action": "bet",
  "transaction_id": "debit-81",
  "round_id": "round-27",
  "player_id": "player-42",
  "session_id": "operator-session-9",
  "game_id": "demo-orchard",
  "currency": "USD",
  "amount": "5.00"
}
```

```json
{
  "status": "applied",
  "transaction_id": "debit-81",
  "operator_transaction_id": "entry-314",
  "currency": "USD",
  "balance": "95.00"
}
```

**Money example.** At a starting balance of USD 100.00 the game sends `amount=1000000` (USD 1.00) in a mode costing 5×. The operator debits USD 5.00. A math row with `payoutMultiplier=750` pays 7.5× the **base** amount. Play returns `balance.amount=95000000`, `round.payout=7500000` and `round.payoutMultiplier=7.5`. End-round sends `win` for `"7.50"` with a fresh transaction ID referencing `debit-81`. Final balance is USD 102.50.

Use checked integer or rational arithmetic throughout. Parse cost exactly from the manifest. Validate safe JSON integer bounds, wallet precision, base × cost and base × payout / 100 before enabling a level. The first profile accepts wallet scales up to six decimal places. Reject unsupported precision explicitly, including higher-precision crypto balances. A later adapter may use a separately agreed denomination. Never round silently.

### Delivery contract

The simulator dedicates a PostgreSQL schema to each sandbox operator. It accepts synthetic USD and EUR at scale 2 and keeps every receipt, rejection and nonce for the lifetime of that database. In v1 scope wallet transaction IDs by environment and operator. Compare all nine write fields, including the original operator session and any reference to the bet. Scope operator command keys by environment and operator, comparing the route and all request fields. Never reuse IDs. Keep transaction identity and duplicate protection indefinitely in v1, even after archival. The 60-second launch code and signature expiry are independent of this retention policy.

The [signing implementation](../internal/signing/signing.go) uses the label `rgs`, algorithm `hmac-sha256`, at least 32 bytes of key material and a preconfigured tag for the environment, operator and direction. Include `created`, `expires` (30 seconds after creation), a fresh random `nonce`, `keyid`, `alg` and `tag`. Cover `@method`, `@authority`, `@path` and `@query` in order. POST adds `content-type` (application/json) and `content-digest` (SHA-256) with a 1 MiB body limit. Operator calls to the RGS must also include and sign `x-operator-id` immediately after those components. Append `idempotency-key` last when present. Browser calls use the game session instead of shared signing keys. The [catalog vector](../internal/signing/signing_test.go) independently reconstructs the signature base with ephemeral values.

Wallet writes use a persistent transaction ID, distinct from the browser command and HTTP signature nonce. Require the operator to commit the deduplication entry, ledger mutation and response together. Identical retries return the original result. Mismatched action, owner, currency, amount or references are conflicts. Also constrain refund by original bet, even if the request has a different ID. Keep the two parties' transaction IDs for reconciliation. See [retry-safe API design](https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/).

- `200 applied` confirms a mutation. `200 rejected` with a reason such as `INSUFFICIENT_FUNDS` confirms no effect. The same ID keeps its terminal outcome. Only a confirmed bet rejection releases a pending debit without a posting.
- Treat timeouts, invalid responses and transport failures as unresolved. Retry the original write unchanged with a fresh signature. A concurrent duplicate must wait for the first commit or return a retryable error. A balance snapshot cannot establish whether a transaction posted.
- `409` indicates a conflicting operation. Suspend automatic resubmission and open a reconciliation case. Malformed or unauthorized requests need intervention before retry. Keep outstanding obligations visible.
- Use TLS in both directions. Proposed signing profile follows [RFC 9421](https://datatracker.ietf.org/doc/html/rfc9421) with HMAC-SHA256, separate keys per direction and environment, key ID, creation and expiration times, nonce, method, authority, path, query and applicable content type, verified content digest and idempotency header. Reject stale or reused nonces across replicas. Renew signatures on retry. Pin allowed wallet destinations and disable redirects. Ship interoperability vectors before freezing v1.

## Recovery

1. **Reserve.** In one local commit claim the command and active-player slot, pin the private outcome and write a leased `BET_PENDING` operation. Never send outcome-dependent information to the wallet before acceptance. Never reveal the outcome to the browser on an unresolved or rejected debit.
2. **Confirm.** Call the wallet outside SQL. On confirmed rejection store `REJECTED` and release the slot. On success persist the receipt, transition to `OPEN`, `CLOSED` or `WIN_PENDING` per mode, and persist the appropriate command result. Release the slot on `CLOSED`. A successful play result counts as disclosed as soon as it is committed, even if the response is lost. For automatic wins, wait for the credit before committing a successful play result. An unresolved debit keeps its slot. A retry or restart must not draw again.
3. **Settle.** End-round and an expiry worker race through one conditional transition from `OPEN`. The winner creates a unique `WIN_PENDING` operation or closes a zero payout. Use a fixed settlement deadline agreed per operator, independent of animation events and browser activity. A disconnect cannot forfeit a win.
4. **Recover.** Workers lease due operations and resend the original request with the same transaction ID. Use bounded exponential backoff with jitter and an escalation deadline. A stale worker cannot overwrite a newer confirmation. Release the slot on confirmed settlement. Unresolved or rejected credits retain the obligation and escalate for review.
5. **Compensate.** If the pinned package fails integrity checks after a debit is confirmed but before committing the play result or scheduling settlement, record the receipt and enter `HELD` instead of normal confirmation. Block disclosure and settlement. Apply the same rule to every affected round regardless of outcome. Recover the exact package and resume, or move an invalidated round to `REFUND_PENDING` under independent, audited approval. A confirmed refund ends in `REFUNDED` and releases the slot. The original play command then returns `409 REFUNDED` without any event. Never refund solely because of a timeout, abandoned tab or lost win response. General multi-operation rollback is outside v1.

**Acceptance test.** Drop the wallet response after crediting `round-27`. Restart both API and worker, then race a repeated end-round with recovery. The wallet must show one debit and one credit, the RGS must reference both receipts and one unchanged outcome, and a fresh balance must equal `"102.50"`. Repeat with a lost response after a zero-payout round, a stale end-round sent during the next bet, and identical player IDs at two operators.
