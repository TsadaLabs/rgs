# Tsada RGS — Open-source remote game server in Go

**Tsada RGS** is an open-source remote game server (RGS) for online slots and instant games with precomputed outcomes. Game studios publish a web client and weighted outcome tables. Casino operators keep player balances in their own wallets. The Go server selects an outcome, records the round in PostgreSQL and coordinates settlement through a signed JSON API.

[TsadaLabs documentation](https://tsadalabs.com/docs/rgs) · [Quick start](#quick-start-with-docker-compose) · [TypeScript SDK](sdk/ts) · [Wallet API](api/wallet.yaml) · [Publish Prism](docs/operator.md) · [Performance report](docs/benchmarks/m4.md) · [AGPL-3.0-only](LICENSE)

> **Local development sandbox.** Use synthetic balances only. The console uses simulated identities. Keep all ports on loopback. Dedicated load qualification and production integration work are still open.

## What you can build and test

| Role | Start here | Try it |
| --- | --- | --- |
| Game developer | [Game API](api/game.yaml) and [TypeScript client](sdk/ts/index.ts) | Launch [Orchard](examples/orchard), a slot with Base and Bonus modes, or publish [Prism](examples/prism), an instant game. |
| Studio publisher | [Game submission guide](docs/operator.md) | Inspect theoretical RTP, hit rate and payout limits. Approve a version and activate it for one operator. |
| Casino operator | [Operator API](api/operator.yaml) and [wallet simulator](examples/operator) | List available games, create a launch, check wallet callbacks and retry a lost response. |
| Support and finance | [Nuxt admin console](apps/admin) and [recovery guide](docs/recovery.md) | Replay a stored result, compare transaction journals and review a refund with a second account. |

## Quick start with Docker Compose

Install Git, Make and Docker with Compose v2. The build runs Go and Node.js in containers.

```sh
git clone https://github.com/TsadaLabs/rgs.git
cd rgs
make demo
```

1. Open the [operator lobby](http://127.0.0.1:18089/) using the exact loopback address. Choose **Play with simulator** for a new USD 100.00 test account. **Try demo** uses a session-local balance and skips wallet callbacks.
2. Play Orchard. Choose a base bet and press **Spin**. Bonus costs five times the base bet. Both modes have a theoretical RTP of 95%. Note the round number.
3. Open the [admin console](http://127.0.0.1:18091/) as **Super Admin**. Open a round from the dashboard or search **Rounds** by number and select **View replay**. Use **Super Admin** in the header to [preview another role](docs/console.md). The game client runs on a separate origin at port 18090.
4. Follow the [Prism walkthrough](docs/operator.md) to upload the six game files, review the package and enable the game for a sandbox operator.

Build [Gates of Meowlympus](examples/storm-of-aether/README.md), an animated 6 × 5 cascade slot with four modes and up to 25 free spins, using `make test-storm`, Python 3.10+, Node.js 20.19+ with npm and the zstd CLI.

Build [Wanted Dead or A-Mice](examples/wanted-dead-or-a-mice/README.md), a five-line western with a bounty duel, using the same prerequisites and `make test-wanted`. The build includes an offline HTML demo.

Build [Book of Raw Tuna](examples/book-of-raw-tuna/README.md) with `make test-tuna`. Follow three winning paths through a temple expedition. The offline demo shows the feature on the second regular spin.

Build [Jammin’ Cats](examples/jammin-cats/README.md) with `make test-jammin`. Match groups of singers in a courtyard and light three notes to unlock an encore.

Build [Meowntal](examples/meowntal/README.md) with `make test-meowntal`. Track the cat across four security feeds and lock four wild paws for an extra lap at ×3.

Build [Crazy Cat Time](examples/crazy-cat-time/README.md) with `make test-show`. Pick a box before spinning the studio wheel, then meet six returning guests.

Build six more [instant games](examples/instant/README.md) with `make test-games` and Python 3.10+. Upload any of the generated ZIPs in `bin/games/` through **Games → New game**.

Stop the sandbox with `make demo-down`. This discards both temporary PostgreSQL databases, including uploaded releases, accounts and round history. The demo generates ephemeral signing keys and test TLS credentials.

## How a game round works

This example follows a Prism wallet round, which waits for the client to finish even on a loss.

```mermaid
sequenceDiagram
    participant O as Operator
    participant G as Game client
    participant R as Open RGS
    participant W as Operator wallet
    O->>R: Initialize a wallet session
    R-->>O: Single-use launch URL
    O->>G: Redirect player
    G->>R: Authenticate and play
    R->>R: Pin release and outcome
    R->>W: Debit with transaction ID
    W-->>R: Confirm debit
    R-->>G: Reveal recorded outcome
    opt Active round
        G->>R: End round
    end
    opt Winning round
        R->>W: Credit against original debit
    end
```

A pending wallet operation blocks the next bet. If a response is lost, the worker resends the original command with the same transaction ID and a fresh signature. In the sandbox an open round settles automatically after five minutes, even if the player closes the tab. A replay uses the stored event and release.

The game interface follows the [Stake Engine RGS model](https://stake-engine.com/docs/rgs). The [compatibility matrix](docs/compatibility.md) covers the `stake-engine` 0.1.32 demo flow on Prism and the Open RGS SDK wallet flow. Operators use an independent [JSON protocol](docs/contracts.md) with separate credentials and idempotent writes.

## Investigate a round

1. If you only have an RGS operation ID or a simulator receipt, **Support** can also use either value to find the original round.
2. Sign in as **Finance** and select a UTC day under **Reconciliation**. **Check journals** rechecks both stores. **Export JSON** downloads every page in one snapshot. Demo funds are excluded.
3. For an undisclosed round in `HELD`, restore the original event or request a full refund with a reason. A different finance identity, **Reviewer**, must approve a refund. Inspect **Audit log** for decisions.

The OIDC issuer, MFA claims and role selector are local fixtures. Anyone with access to the console can assume a test identity. Keep it local. See [recovery notes](docs/recovery.md) for failure handling and limits.

| Start here | What you can review |
| --- | --- |
| [План реализации](docs/implementation.ru.md) | Ordered implementation tasks, dependencies, acceptance tests and progress log. See M4 for validation status |
| [План проекта](docs/plan.ru.md) | Architecture, game publishing, back office, release stages and load tests in Russian |
| [iGSP Tsada profile](api/igsp.yaml) | Draft Tsada Casino integration for the whole catalog. [Protocol](docs/igsp.ru.md) and [implementation plan](docs/tsada-casino-integration.ru.md) in Russian. The internal operator server supports signed game catalog, session launch and round detail requests. Other iGSP routes are pending. |
| [Game and operator contracts](docs/contracts.md) | Launch, game calls, JSON callbacks, worked example and recovery rules |

## Run the checks

Use Docker with Compose v2 and Make from the repository root. Go 1.27.5 runs in containers. The onboarding tests also use Python 3.10+, Node.js 20.19+, npm and zstd on the host. The initial run downloads images and modules.

```sh
make check contracts test-wallet test-db e2e bench-smoke test-recovery admin-check test-onboarding
make load-smoke test-restore
make build
make up
make smoke
make down
```

The separate health-check stack started by `make up` runs `rgs serve` and binds to loopback on port 8080. Use `RGS_PORT=18088 make up` to choose another port. `GET /livez` checks the process and `GET /readyz` checks database connectivity. The local PostgreSQL service uses trust authentication on an internal network for synthetic development only. It has no published port. `make down` retains its data.

The [wallet test](examples/operator/integration_test.go) runs separate HTTPS server processes with ephemeral test keys. It drops a response after a USD 5.00 debit, restarts the server and retries ten times against two replicas. A passing run records one debit and a USD 95.00 balance. It also tests rollback before commit, insufficient funds, a refund, conflicting settlements and a late win. The simulator is a Go HTTP handler started by the integration harness. The same simulator backs the local Orchard sandbox.

Each integration target provisions its own Compose network and temporary PostgreSQL database. The test scripts reject external database settings. Only Go build and module caches persist between runs.

The [M1 baseline](docs/benchmarks/m1.md) reports handler time, wallet HTTP duration, database activity and selection cost. The [end-to-end suite](internal/server/e2e_test.go) checks the six outcome and closure-policy combinations, concurrent access, duplicate commands and missing confirmations.

## Database and API scope

`rgs migrate` applies embedded SQL in a transaction under an advisory lock. The demo command migrates and assigns the bundled release on startup. Migration 002 adds delivery leases, archive references, deadlines, snapshots, reconciliation and audit. The demo backfills M1 rounds from the matching bundled release before starting its worker.

The signed catalog, launch, history and journal routes run on the private operator listener in the sandbox. The signed self-check is restricted to isolated test fixtures. Migration 003 adds studio packages, operator policies and a daily settlement view. Each sandbox wallet has a separate schema and recovery worker.

Review the [game API](api/game.yaml), [operator API](api/operator.yaml) and [wallet callbacks](api/wallet.yaml). Run `make contracts` to check schemas, examples and the two launch profiles.

## License and participation

Copyright © 2026 Ilya Vyalkov and contributors, within their respective rights.
Original Open RGS material uses the [GNU Affero General Public License, version 3 only](LICENSE)
(`AGPL-3.0-only`). This includes the Go server, admin UI, contracts, TypeScript SDK,
generated browser client, operator simulator, Orchard, Prism and documentation.
The project is distributed without warranty. See [ownership](COPYRIGHT.md)
and [third-party notices](THIRD_PARTY_NOTICES.md) for scope and exceptions.

Commercial use is permitted under the public license. If you modify the program
and users interact with it remotely over a network, prominently offer them
free access to the Corresponding Source of that version under section 13.
Read the [source delivery checklist](docs/licensing.md), [commercial terms](COMMERCIAL.md)
and [regulatory disclaimer](DISCLAIMER.md) before deployment.

See [contributing](CONTRIBUTING.md), [governance](GOVERNANCE.md), [conduct](CODE_OF_CONDUCT.md),
[support](SUPPORT.md) and [security](SECURITY.md). The [CLA](CLA.md) is a draft.
No signatures are being collected.
