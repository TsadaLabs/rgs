# Contributing

Use an isolated local environment with Docker Compose v2 and Make. Run
`make check contracts test-db test-wallet e2e test-recovery admin-check test-onboarding test-restore load-smoke`.
For a clean local build use `make release-check` with Python 3.10+ and Git.
The build reads tracked and non-ignored untracked files. Inspect the tree first.

Add a failing case and a success case for behavior changes. Keep money in exact
integer units. Preserve existing transaction IDs, command keys and pinned
outcomes on every retry. Test ambiguous responses after commit. For schema
changes, test fresh setup and upgrade from a prior schema. Update the API
contract, SDK tests, examples and documentation together.

Keep synthetic tests separate from operator environments. Include only assets
you can redistribute. Review dependency changes and provide their origins and
license terms. Do not commit private data or publish release archives from a
development checkout. See [security reporting](SECURITY.md).

## Contribution rights and AI assistance

Submit original material for inclusion under [AGPL-3.0-only](LICENSE), including SDK code, examples, math fixtures, tests and documentation. Confirm that you can grant these rights, including any required employer or client permission. You retain the rights you hold. The [individual and corporate CLA](CLA.md) is a discussion draft. Opening a pull request or checking a box does not accept it or grant separate commercial licensing rights.

For third-party changes, identify the exact source, version, license and required notices. Update [the inventory](THIRD_PARTY_NOTICES.md) and keep attribution with the material. Use original or properly licensed fixtures. Do not submit operator manuals, vendor artwork, proprietary math packages or production records without clearance. Review AI-assisted work for provenance, correctness and safety. Describe material assistance and how you checked the result.

Run `make license-check` for changes to licensing, manifests, assets or distribution. Follow [governance](GOVERNANCE.md) and the [code of conduct](CODE_OF_CONDUCT.md).
