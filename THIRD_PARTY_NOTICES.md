# Open RGS third-party notices

[AGPL-3.0-only](LICENSE) applies to original project material within the
[ownership statement](COPYRIGHT.md). Upstream code, notices, data and marks
retain their own terms. Keep required copyright, license, attribution, patent
and NOTICE files with redistributions. This inventory accompanies the actual
notices collected during a build.

## Go runtime and server

The [module manifest](go.mod) and [checksums](go.sum) include test dependencies.
For the Linux server, compare the linked module versions in `buildinfo.txt`
with `legal/go-notices.txt`. This file collects the Go distribution license,
patent terms where present, and notices in the module and package directories
of the actual dependency graph. Review nested code separately when changing
build tags or targets.

| Module family in the current Linux build | Upstream notices |
| --- | --- |
| Go toolchain runtime, golang.org/x/net, oauth2, sync and text | Go BSD-style terms and applicable patent files |
| github.com/coreos/go-oidc/v3 | Apache-2.0 and CoreOS NOTICE |
| github.com/go-jose/go-jose/v4, github.com/nationallibraryofnorway/whatwg-url, github.com/yaronf/httpsign | Apache-2.0 |
| github.com/dunglas/httpsfv | BSD-3-Clause |
| github.com/golang-jwt/jwt/v5, github.com/jackc/pgpassfile, pgservicefile, pgx/v5 and puddle/v2 | MIT |
| github.com/lestrrat-go/dsig, jwx/v4 and option/v3 | MIT |
| github.com/klauspost/compress | See the composite BSD and Apache texts and the separate MIT notice for zstd/internal/xxhash |

## Browser code and build inputs

Vue, Vue Router and Nuxt report MIT in the [admin lockfile](apps/admin/package-lock.json).
The admin build collects license files and package metadata from the installed
tree, including development tools. The client build records package modules
reported by the bundler. See `legal/client-notices.txt` and the `inClient`
flag in the inventory. The client list does not account for every possible
inlined asset, generated helper or CSS input. Review `legal/npm-notices.txt` and
`legal/npm-inventory.json` against the delivered JavaScript. Entries with no
standalone license file require a manual check if their code ships. The SBOM
also lists optional lock entries for other platforms. Inclusion in a lockfile
does not establish that a component ships.

- Review Lightning CSS and its platform packages (MPL-2.0) if distributing
  covered files. Check the license choice for node-forge (BSD-3-Clause OR
  GPL-2.0), type-fest and other packages offering alternatives.
- [Can I use](https://caniuse.com/) browser support data by Alexis Deveria
  and contributors is processed by [caniuse-lite](https://github.com/browserslist/caniuse-lite)
  under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Preserve
  attribution and identify changes if redistributing the data.
- The [test browser](apps/admin/Dockerfile) installs Chromium, Playwright Core,
  TypeScript and stake-engine 0.1.32 for compatibility tests. The project SDK
  does not depend on stake-engine at runtime. The separate test image and
  development tooling need their own review before redistribution.
- The container stages use Go, Node, Alpine and PostgreSQL images. Inspect
  OS packages, base image digests and required source availability separately
  for each distributed image. The application inventory does not cover them.

## Packaged files

The Docker application images include the project notices and Go texts under
`/usr/share/doc/open-rgs/`. The console image adds the npm inventory and
notices. Preserve `admin/legal/` when distributing the built browser UI.
The local verification bundle includes the same notices under `legal/` and a
list of unresolved installed packages in `legal/review.json`.

## Other materials

The [code of conduct](CODE_OF_CONDUCT.md) adapts the TsadaLabs Casino version
of Contributor Covenant 2.1 under CC BY 4.0. The project policies and draft CLA
were adapted from TsadaLabs Casino for Open RGS. The GNU license document is
reproduced unchanged.

Orchard and Prism are the bundled Open RGS examples. References to Stake
Engine and Slotegrator describe compatibility or integration context, without
affiliation or endorsement. No right to redistribute another studio's packages,
vendor manuals, trademarks or proprietary game data is granted. Review
[the distribution checklist](docs/licensing.md) for each release.

## Gates of Meowlympus game package

The game build uses [locked dependencies](examples/slot-engine/package-lock.json). The generated WebGL module includes license notices for bundled dependencies, including PixiJS. The published @pixi/colord 2.9.6 package declares MIT and omgovich/colord as its upstream. Its [upstream MIT notice](https://github.com/omgovich/colord/blob/master/LICENSE.md) is [included locally](examples/slot-engine/colord-license.md). Sharp and esbuild are build tools.

## iGSP Tsada profile

[The integration contract](api/igsp.yaml) adapts [iGSP 1.0.0](https://github.com/ivial98/igsp/tree/83493d13650773ead9235cd6cf08b69b73bd16c1) with changes to authentication, identifiers, money, sessions, catalog metadata, receipts and round history.

```text
MIT License

Copyright (c) 2025 Ilya Vyalkov

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
