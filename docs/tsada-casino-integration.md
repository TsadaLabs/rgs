# Connect Tsada Casino to Tsada RGS

[Casino setup](https://github.com/TsadaLabs/casino/blob/main/docs/igsp.md) · [iGSP profile](igsp.md) · [OpenAPI](../api/igsp.yaml) · [Walk through a round](https://tsadalabs.com/igsp)

Use this guide to connect an open-source casino platform, **Tsada Casino**, to **Tsada RGS**, an open-source remote game server for slots and instant games. The example uses one sandbox operator, one permitted region, test USD with two decimal places and a `funds` wallet. Use synthetic accounts and test funds only. Keep real payments, bonus wallets and currency conversion outside this exercise.

## What the operator controls

One connection covers every game assigned to the operator. Give each casino a separate operator ID. On Tsada RGS, assign approved releases, allowed countries, currency and debit limits. On Tsada Casino, import the catalog as drafts. Review the covers, local categories and currencies before publishing selected games in the lobby.

You can add a game or change its release on the same connection. Repeat the assignment and catalog sync, then review publication in the casino. No game-specific adapter is required.

## How a round works

```mermaid
sequenceDiagram
    participant P as Player
    participant C as Tsada Casino
    participant R as Tsada RGS
    participant G as RGS player
    C->>R: GET /igsp/v1/providers and /igsp/v1/games
    P->>C: Open a game in the lobby
    C->>R: POST /igsp/v1/sessions with is_demo
    R-->>C: session_ref and one-time URL
    C-->>P: Verified launch URL
    P->>G: Open the game through /launch/
    G->>R: Authenticate and play
    alt Demo
        R->>R: Use the isolated demo balance
    else Casino wallet
        R->>C: POST /igsp/v1/wallet (bet)
        C-->>R: Applied or rejected receipt
        opt Accepted bet with a payout
            R->>C: Submit win referencing the bet
            C-->>R: Receipt and balance
        end
    end
    R-->>G: Return the result when available
    P->>C: Return to the lobby and refresh balance
```

Tsada Casino owns the player account, location checks, access, limits, ledger and player history. Tsada RGS owns release assignments, outcome selection and storage, round state, delivery and replay. Each service writes to its own database. Server credentials stay out of the browser. Only the server determines the payout.

## 1. Prepare the hosted sandbox

Run the hosted demo with HTTPS for the RGS API and player. Verify that the database includes migration 008, which runs at startup. Keep the existing API and player addresses and a separate private console entry point. The local HTTP demo cannot accept external casino connections.

Select a dedicated operator ID and approved games already published for the `local` operator. Check the country list before proceeding. The [assignment script](../scripts/igsp-sandbox.sql) copies the selected versions, currencies, countries and limits from `local`.

**The game list replaces all assignments for this operator.** Omitted games become unavailable. An empty list withdraws every assignment. Never select `local` or an operator that uses the simulator wallet as the target.

Run this example from the repository root with `psql` connected to a dedicated test database. Substitute the complete game list and the actual sandbox addresses.

```sh
psql -X -v operator=test-casino -v parent=https://casino.example.invalid \
  -v lobby=https://casino.example.invalid/ -v games=dice,flip \
  -f scripts/igsp-sandbox.sql
```

For embedded play, set `parent` to the exact casino origin without a path. Leave `parent` empty for a separate player window. The full lobby URL must match the value sent by the casino. Repeat the command with the complete list when releases change.

## 2. Configure the private connection

Create a private directory outside the repository. Add the [Compose overlay](../deploy/igsp.yaml) to the hosted demo configuration. Set `RGS_IGSP_DIR` to the directory's absolute path. The API process running as UID 65532 needs read access to `operator.json`, the certificate chain and the TLS private key. On installations without this overlay, set `RGS_IGSP_FILE` to the configuration file path.

| Field in `operator.json` | Value |
| --- | --- |
| `operator`, `key_id` | Operator and key identifiers, for example `test-casino` and `sandbox-v1` |
| `launch_key`, `wallet_key` | Two independent random keys of at least 64 bytes each before standard Base64 encoding. Match the corresponding key on both peers. |
| `wallet_url` | Full private HTTPS URL of the casino callback ending in `/igsp/v1/wallet` |
| `certificate`, `private_key` | Paths inside the container, for example `/run/igsp/tls.crt` and `/run/igsp/tls.key` |

Restart the API. The overlay maps the container's private TLS listener on port 8082 to `127.0.0.1:18092` on the host. Without the configuration file the additional listener stays disabled.

Allow access only from the casino over a private network or tunnel. Validate certificates and preserve the signed Host header, path, query and request body. For callbacks, allow only signed wallet POSTs from the RGS. Keep the listener and wallet route off the public API.

## 3. Import and verify the games

1. Complete the [Tsada Casino configuration](https://github.com/TsadaLabs/casino/blob/main/docs/igsp.md). Open **Providers → Tsada RGS catalog**, test the connection and sync the catalog.
2. Review the drafts and publish the intended games. From an allowed country, launch one in demo mode. Verify that the RGS uses its own demo balance and sends no casino wallet requests.
3. Launch with the test wallet. Confirm the displayed balance, play a round and return to the casino lobby. No balance transfer between systems is necessary.
4. In casino history, check the round state, stake, any win or refund and both transaction references. Compare them with the [RGS round journal](igsp.md#reconcile-a-round).

## Reconcile and disconnect

For a round without a payout, the casino queries the RGS until it can confirm the result. A loss requires `CLOSED` and exactly one applied bet with the original transaction ID, amount and currency. If history is unavailable, leave the bet open and retry. The RGS independently retries pending wallet writes using the original IDs.

Before disconnecting, pause new launches in the casino. Keep both services and their credentials available until every open round settles. Back up both databases and the transaction journal. Then remove the Compose overlay from the startup configuration and disable the casino connection. Retain the existing tables.
