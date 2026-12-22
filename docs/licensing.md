# Open RGS licensing and source delivery

The [license](../LICENSE) and [ownership statement](../COPYRIGHT.md) identify
the terms for the original project. The SPDX identifier is
[AGPL-3.0-only](https://spdx.org/licenses/AGPL-3.0-only.html). The sample
notice at the end of the GNU text does not opt this project into later versions.
The [commercial policy](../COMMERCIAL.md) describes separate agreements.

## What ships

| Recipient | Review before delivery |
| --- | --- |
| Operator receiving an executable or image | Preserve the project license, ownership statement, notices, applicable modification dates and warranty information. Choose and document a compliant method of supplying Corresponding Source under section 6. Review container OS and base-image obligations separately. |
| Remote user of a modified server | Under section 13, prominently offer every such user free network access to the Corresponding Source of the deployed version. Cover players, operators, API users and console users as applicable. |
| Studio using the SDK, Orchard or Prism | The TypeScript sources and generated JavaScript have the same license. Review browser distribution and any code combined with the SDK. No general linking exception is granted. |
| Independent integration | Document which parts were written independently, communicate over HTTP, or incorporate covered code. Determine the scope of the resulting work for the actual integration. |
| Contributor or sponsor | Follow [contribution rights](../CONTRIBUTING.md). Only a separately agreed grant can authorize alternative terms for rights you do not otherwise control. |

## Release and deployment checklist

1. Record the reviewed revision, build flags, dependency versions and local
   modifications. Keep notices identifying changes and their dates. Verify
   redistribution rights for game data, fonts, artwork, sample content and
   generated code. Keep operator secrets, real account data and private
   integration documents outside the project.
2. Run `make license-check` and `make release-check`. The latter prepares an
   **unpublished local** source archive from the same staged tree as the
   binary, alongside the generated admin UI, notices, inventory and checksums.
   Read [the build guide](release.md). The checks do not adjudicate ownership,
   determine derivative-work status or certify compliance.
3. Inspect the archive and rebuild it in isolation. Include the preferred
   forms for editing, scripts, configuration templates, interface definitions
   and any other required source, including covered modifications and required
   dependency sources. Review installation information where applicable. The
   generated snapshot contains this project's sources and manifests. It
   does not vendor all dependency sources. Supplement it as necessary.
4. Supply source with the release or provide the access required for your
   distribution method. For a modified network service, host the reviewed
   source on a stable server. Put a visible **Source code** link in the game,
   lobby and console, and give API clients an equivalent visible route in
   their integration materials. Label the deployed version and link directly
   to its source. A moving branch or the unmodified upstream repository can
   omit deployment changes.
5. Confirm access from a user account without maintainer permissions. Check
   the archive against the deployed version, keep the offer working during
   rollbacks, and retain evidence for the applicable period. The build does
   not upload source, publish a URL or add an offer to a running deployment.

Suggested link text for a deployment, with the actual revision and URL
supplied by its operator:

> Open RGS · GNU AGPL version 3 only · No warranty
>
> Download the source for this deployed version free of charge.

Review the full [GNU AGPL text](../LICENSE), especially sections 1, 4–6, 13
and 15–17. Have qualified counsel review the actual release, third-party
rights, commercial terms and regulatory scope. See [the disclaimer](../DISCLAIMER.md).
