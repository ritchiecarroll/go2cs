# Contributing to go2cs

Thank you for considering a contribution. This file states the two things every
contribution to this repository carries, and why. The licensing background is in
[LICENSING.md](LICENSING.md).

## 1. Developer Certificate of Origin

Every commit in a pull request carries a `Signed-off-by:` trailer with your real
name and an address you can be reached at:

```text
Signed-off-by: Your Name <you@example.com>
```

`git commit -s` adds it. By signing off you certify the
[Developer Certificate of Origin 1.1](https://developercertificate.org/): that you
wrote the change or have the right to submit it under the file's license, and that
you understand the contribution is public and will be redistributed. The `DCO`
workflow refuses a pull request whose commits lack the trailer.

Which license a file is under follows its header and the component matrix in
LICENSING.md: MIT for the runtime, shared symbols, generators, tests, tour and
documentation; BSD-3-Clause for everything under `src/core` except `golib/` and
`go2cs/`; AGPL-3.0-only with the output exception for the converter under
`src/go2cs`. A new file takes the header its component uses; upstream-derived
files keep their upstream header.

## 2. Relicensing grant for converter contributions

The converter (`src/go2cs`) is offered to the public under AGPL-3.0-only and to
companies that cannot accept the AGPL under a separate commercial license from the
project's maintainer and copyright holder of record, named first in
[AUTHORS](AUTHORS). That second channel is what funds a one-maintainer project,
and it only works if the maintainer can relicense the whole converter.

So a contribution to any file under `src/go2cs` is accepted only with this grant:

> I grant the go2cs maintainer and copyright holder of record, named first in
> AUTHORS, and that holder's successors and assigns, a perpetual, irrevocable, worldwide,
> non-exclusive, royalty-free and transferable right to sublicense my contribution
> to the go2cs converter, in whole or in part, under any license terms they choose,
> including proprietary commercial terms. I keep the copyright in my contribution and every right to use
> it elsewhere. The public AGPL grant on the converter is not affected.

You make the grant once, explicitly. On your first pull request that touches
`src/go2cs` the `CLA Assistant` workflow asks for it; you accept by posting this
sentence, exactly, as a comment on the pull request:

```text
I agree to the relicensing grant in CONTRIBUTING.md, section 2.
```

The workflow records the acceptance in `.github/cla-signatures.json` on `master`
and reports a status check, so a converter pull request from a contributor who has
not accepted cannot merge. The acceptance covers every later contribution you make
to the converter, the workflow recognizes you without asking again, and the
sign-off on each converter commit reaffirms it. Commenting `recheck` re-runs the
check.

If you cannot make that grant, say so in the pull request: the change can still
land in an MIT or BSD component when it belongs there, or stay out of the
converter. Contributions to the MIT and BSD components need only the sign-off.

Contributions made with AI assistance are welcome and are treated as yours: you
direct the tool, you review the result, you sign off. Name the tool in the commit
body if you like; do not list it as an author.

## 3. What a change owes before it is proposed

[docs/Architecture.md](docs/Architecture.md) maps the code, and [docs/coding-style.md](docs/coding-style.md)
gives the C# style. A converter change comes with a
behavioral test that fails without it, a clean `src/tests/Behavioral/check-no-regression.ps1` run or an
explained set of golden updates, and a passing converter test suite. A change to `src/gen` or
`src/core/golib` also owes a full behavioral compile. Corpus regenerations are separate from converter
fixes so a fix is reviewable on its own.

The converter's test suite runs from `src/go2cs`. Some of its tests run .NET tools from the repository's tool
manifest, so restore them first, and give the suite more than `go test`'s default ten minutes:

```shell
dotnet tool restore
cd src/go2cs
go test -timeout 60m ./...
```

The behavioral scripts need PowerShell 7 (`pwsh`). From `src/tests/Behavioral`, `run-behavioral.ps1` transpiles,
compiles and compares every behavioral test (`--filter <Name>` runs only the tests whose name matches), and
`check-no-regression.ps1` re-transpiles every test and reports any generated file that changed:

```shell
cd src/tests/Behavioral
pwsh -NoProfile -File ./run-behavioral.ps1 --filter <Name>
pwsh -NoProfile -File ./check-no-regression.ps1
```

`global.json` takes the highest .NET SDK installed from 10.0.400 up, newer majors included. 10.0.4xx and 11.0.100
are measured to build the repository and pass its tests. On a machine whose only runtime is newer than .NET 10, run
the tests with `DOTNET_ROLL_FORWARD=Major`. The project's own gates are measured on a 10.0.4xx SDK.

A change that alters what a C# consumer can bind to (emitted code, go2cs-gen output, golib's public API, package or
assembly identity, diagnostic codes, MSBuild properties) states which tier of
[docs/PublicSurface.md](docs/PublicSurface.md) it touches. A tier-1 or tier-2 break follows that page's single
deprecation path: a break-floor move, a compatibility suppression, an "Upgrading" section in the release notes, and
the `nugetgo.*` rebuild wave.
