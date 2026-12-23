# Tsada RGS sandbox console

Tsada RGS is an open-source remote game server for slots and instant games.
The console works with simulated accounts and funds. Local users can run
`make demo`, open [the console](http://127.0.0.1:18091/) and choose
**Super Admin**. The other test identities remain available for independent
approval and access tests.

## Explore the dashboard

Choose a source (Wallet or Demo), currency and UTC date range. Each bet in the
summary is one closed round. Turnover includes the full debit including any
mode multiplier. GGR is turnover minus payouts. Actual RTP is payouts divided
by turnover. A dash means no settled turnover. Players are counted by operator
and player ID across the entire period. The daily chart uses the settlement
date, falling back to creation time for legacy rounds. Hover over a day or
focus it with the keyboard to read its totals.

Platform status includes all sandbox wallets. The recent list includes open
rounds. Select a round number to inspect its transactions and replay. Use the
operator selector for operational views. Journal comparisons, exports and
held-round decisions are bound to the local wallet. The owner audit view spans
operators. Settings are browser-local dashboard preferences.

## Preview a role

Click **Super Admin** in the header, select a role and choose a studio or
operator when prompted. Use **Back to Super Admin** to return without another
sign-in. Preview changes the effective server permissions for this browser
session, including other tabs. Actions persist in the sandbox. The owner
identity remains attached to uploads, approvals, refunds and audit entries.
Changing roles cannot supply a second actor. A sandbox owner can explicitly
approve their own upload in **Games**. This exception is recorded separately
and never applies to refund approval or the standard publisher workflow.
See [publish a sandbox game](operator.md#publish-as-super-admin).

| Role | Scope |
| --- | --- |
| Admin | Studios, memberships, operator wallets, policies, launch and reports |
| Studio | Submissions and package uploads for one studio |
| Publisher | Review packages, approve other authors' releases, activate, pause and roll back |
| Operator | Launch assigned games and review reports for one operator |
| Support | Read rounds, replays, wallet operations, discrepancies and audit for one operator |
| Finance | Support access plus journal checks, export and held-round actions on the local wallet |

## Single-owner hosted sandbox

Keep `RGS_SANDBOX_OWNER` unset for local development. Setting it to `1`
on the **admin service only** replaces mock OIDC with automatic sandbox owner
sessions. Every client reaching that private listener can obtain an owner
session. Only enable it behind a gateway that authenticates the sole approved
owner on every route, including static assets, API paths and POST requests.
Keep the listener on loopback. This is a demo configuration. Production
requires real user identities, role grants and separate approvers.

The hosted gateway checks the public Origin before forwarding same-origin
POSTs. It serves `/sandbox/ticket` privately, sets Secure cookies and handles
`/cdn-cgi/access/logout`. Set `RGS_CONSOLE_VERSION` and `RGS_CONSOLE_SOURCE`
to the deployed revision and the HTTPS download for its matching source.
Follow [source delivery](licensing.md) for every deployment.
