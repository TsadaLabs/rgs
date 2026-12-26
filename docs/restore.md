# Recovery drill and history

Run `make test-restore` with Docker Compose v2. The harness has no database
URL parameter. Its new internal network, temporary files and PostgreSQL 17
cluster disappear at the end. It never writes to the local demo.

1. Seed a Prism package and a settled Orchard round. Backdate its two diagnostic
   attempts in the fixture. Move them a row at a time, repeat the old command,
   and verify the same balance.
2. Take a physical base backup with streamed WAL. Check it with
   `pg_verifybackup`. Commit another debit and credit after the backup,
   lose the credit response and disable new wagers. Record a named restore
   point and wait for the WAL archive.
3. Copy the base into an empty data directory and replay WAL to that point.
   Start the restored instance on a different internal port. Use the **original**
   simulator for ledger checks. The simulator copy in the backup is never used.
4. Check that the package digest and math load, the archive is visible and
   new wagers are denied. Compare both journals, retry unresolved operations with their original IDs
   and rerun both play and close commands. Require two closed rounds, two debits,
   two credits, original outcome replays and zero unresolved differences.

On the local ARM64 Docker smoke fixture, recovery from a verified base to
promotion measured 725 ms. End-to-end recovery including a new Go test
process and reconciliation took 2,505 ms. Zero acknowledged operations
were missing at the archived restore point. These times exclude backup,
archive shipping and detection and apply only to this small tmpfs fixture.

In an incident, fence writers and new sessions externally before recovery.
Preserve the original store and wallet evidence. Use verified backups and
continuous WAL from independent storage. Verify package digests and the last
recoverable timestamp. Compare an interval starting before the backup against
the independent operator ledger. Resolve unknown postings by transaction ID.
If WAL is missing, keep unmatched transactions quarantined. Never synthesize
a replacement outcome or retry with a new ID. Resume admission only after
the journals and pending obligations reconcile. The drill covers a complete
WAL chain on one host. It provides no recovery guarantee for missing segments
or loss of that host.

## Retention

Migration 004 adds UTC monthly partitions for finished delivery attempts.
After applying migrations, `rgs archive 2020-01` moves at most 1,000 eligible
rows for that example month in one transaction. Repeat until zero, then
recheck after resolving cases. The month must have ended at least an hour
ago. Terminal rounds, finished attempts and resolved discrepancies are
required. The support timeline reads both stores through `attempt_history`.

Keep command deduplication keys, receipts, original outcome hashes, release
content and session references online. A missing old command would allow
a duplicate debit. No partition is automatically dropped. Size each retention
window using measured storage and WAL plus indexes, backups and free space.
For longer retention, export closed partitions with their dependencies,
verify a separate restore and agree on retention before any removal. Large
round and command tables still need independent capacity planning.
