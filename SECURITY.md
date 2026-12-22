# Security and reporting

Open RGS is an experimental local sandbox. Keep all ports on loopback and use
synthetic identities and funds. The sample OIDC provider, signing keys, database
trust settings and wallet listeners exist for testing. Do not expose the demo,
test databases, load generator or admin panel to external traffic.

Report suspected vulnerabilities privately to the repository owner. A public
disclosure address and supported release branches have not been designated.
Include the affected revision, a minimal synthetic reproduction, expected
behavior and impact. Remove launch URLs, credentials, session IDs, request
headers, receipts, payment information and player data. Do not test live wallets.

If reconciliation fails, block new bets, preserve both journals and the last
verified backup, and investigate the discrepancies before reopening. See
[the restore drill](docs/restore.md).
