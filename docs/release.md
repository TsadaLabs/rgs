# Local build verification

Run `make license-check` to verify the unchanged GNU text, SDK copy, licensing
metadata, policy links and draft CLA status. CI also checks the three OpenAPI
license declarations. Review [source delivery](licensing.md) before distribution.

Run `make release-check` in a reviewed checkout with Git, Python 3.10+,
Docker Compose v2, BuildKit and Make. It uses the working tree including
non-ignored untracked files. It stages an isolated source copy, rejects
symlinks, unexpected file types and common private material patterns, runs
unit, integration, recovery, browser, restore and short load checks, then
verifies the container health endpoints on a random loopback port.
The pattern check is a preflight. Review files, history and ownership manually.

Each successful run prints a new directory under `coverage-release/`.
It contains the Linux binary for the Docker engine architecture, generated
admin assets, Go build metadata, a CycloneDX 1.5 inventory, the `legal/`
directory, a matching `open-rgs-source.tar.gz` snapshot and SHA-256 checksums.
Only a completed run with verified checksums is a candidate for further review.
The snapshot is taken before running tests and contains the reviewed source
tree, build scripts and manifests. It excludes repository history and local
build directories. Inspect it before sharing. It does not bundle every
dependency source. A checkout of the project is needed to run the Git staging
step again. Use the Make test and build targets directly in an extracted copy.
The inventory covers linked Go dependencies and the admin npm lockfile,
including build tools. It does not cover host packages, container OS packages
or the separate test-browser image. Review [Go modules](../go.mod),
[checksums](../go.sum), the [UI lockfile](../apps/admin/package-lock.json)
and [browser test dependencies](../apps/admin/Dockerfile) before distribution.
No images or bundles are pushed. This check does not sign artifacts.

For a sandbox upgrade, preserve an independent backup and the previous image.
Run the candidate migration against an isolated copy, verify that existing
commands and replays still work, and run the previous binary on that migrated
copy before approving a binary rollback. Never reverse a migration by deleting
history. If a previous executable cannot read the new schema, freeze writes and
follow the [restore procedure](restore.md). The M1 schema fixture exercises a
forward migration. There is no prior tagged binary for a rollback rehearsal yet.

The [source repository](https://github.com/TsadaLabs/rgs) contains development code.
Dedicated performance qualification, a previous-version binary rollback and
ownership and dependency review remain open before a tagged release. The public license for original materials is
[AGPL-3.0-only](../LICENSE). Inspect `legal/review.json` for installed npm
packages requiring manual investigation before shipping them. Examine OS and
test images separately. A successful local check does not publish source or
authorize any commercial alternative.
