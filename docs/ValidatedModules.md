# Validated Modules

Go modules whose own `_test.go` suites go2cs converted with `go2cs -tests -recurse`,
built against the converted standard library, ran under the Go-semantics test host, and compared
verdict for verdict against a clean `go test -json` baseline of the same sources — the same bar the
[standard-library roster](ValidatedTestPackages.md) holds every package to. A module appears here
only when, in every package the run reached, each test either matched `go test` or is disclosed, by its exact
failure, as something the converted code does not do.

Each module's pages are written by the converter beside its conversion and copied here unedited:
the module summary sums the per-package proof pages, and each proof page lists every verdict. Every
module that go2cs publishes as a NuGet package has, as its summary, the `VALIDATION.md` that package carries, below
the package's notices.
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: the timefmt-go exception sentence ("One row of the
`timefmt-go` proof page differs from the converter's text: its test name holds a pipe, and the row writes it as an
HTML code element so that GitHub and this site show the same name.") is removed, because the 1.26.11.1 kit's proof
page (claude/c2-nugetgo-1261004-timefmt 17df3a68b1, conversion/index.md) already writes that row in the HTML form
and the page is now byte-equal to the kit's file. "Every module's summary is the VALIDATION.md its NuGet package
carries" now names only the modules with a NuGet package: go-difflib, objx and yaml v3 have none. -->

<!-- Provenance (2026-11-15, P4): pages copied from the go.* 1.26.10.3 wave kits (claude/c2-nugetgo-* and the
1261003 kits), each per-package page sha256-equal to its kit's file and each MODULE.md equal to its kit's
VALIDATION.md below the leading notice lines. The one exception is timefmt-go@v0.1.8/index.md line 26: the
converter's proof-page writer (validationProofPages.go, escapeProofCell) puts a backslash-pipe inside a code span,
which TestDocsTableCodeSpanHasNoEscapedPipe refuses; the row is rewritten in the guard's HTML form. Kit file
sha256 90f63ae649aa9c003c90d38d29f8a91d3907ef8e89edfa2c10492b90b6c7ea56, page as committed 4341668c19ea71646bfac76087b35876262b72f53b5cfb8e872ee7607b829a69. A converter fix makes the page byte-equal again
at the next regeneration. -->

<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: the nine NuGet-packaged modules' pages are replaced from
the go.* 1.26.11.1 wave kits, each per-package page sha256-equal to its kit's conversion/<page>.md and each MODULE.md
equal to its kit's conversion/VALIDATION.md below the leading notice lines (no exception now: the timefmt-go page is
byte-equal too). Kit branches and SHAs: claude/c2-nugetgo-1261004-hashset 826962acb3,
claude/c2-nugetgo-1261004-uuid 4bfd807acb, claude/c2-nugetgo-1261004-jwt afdc62b4f1,
claude/c2-nugetgo-1261004-xsync 80fe00e531, claude/c2-nugetgo-1261004-pflag d354622401,
claude/c2-nugetgo-1261004-mousetrap 46133ede3d (rows read from claude/c2-nugetgo-1261004-mousetrap-int1 553f43acec),
claude/c2-nugetgo-1261004-cobra 2b1362efd7, claude/c2-nugetgo-1261004-timefmt 17df3a68b1,
claude/c2-nugetgo-1261004-gojq 504d06ff00. Every version is unchanged and so is every count (sync 27 + 1, uuid 54,
jwt 189, hashset 37, pflag 177, cobra 405, timefmt-go 417, gojq 164); the pages now read Go 1.26.11, built with
-tags purego,math_big_pure_go,safe,noasm. mousetrap gains a linux-arm64 row (five hosted rows, os-matrix run
44643331991). The earlier sentence read: "The rows are readings with Go 1.26.10, built on the go.* 1.26.10.3
standard-library packages, on `linux/amd64`, ..." -->
The first nine rows, the modules go2cs publishes as NuGet packages, are readings with Go 1.26.11, built on the
go.* 1.26.11.1 standard-library packages, on `linux/amd64`, at `Release` with the tiered JIT off, the test host's
default. The last four rows (`go-difflib`, both `objx` versions and `yaml/v3`) are also Go 1.26.11 readings on
`linux/amd64`, built instead on the standard library as converted in this repository; their notes below say so.
Each summary gives the module's counts of matched and disclosed verdicts. `mousetrap` has no Go tests, so its row
is a behavioral proof instead: one hosted row per RID it ships.

| Module | Version | Packages | Platform | Proof |
|:--|:--|--:|:--|:--|
| `golang.org/x/sync` | v0.19.0 | 4 | `linux/amd64` | [summary](validation/modules/golang.org/x/sync@v0.19.0/MODULE.md) |
| `github.com/google/uuid` | v1.6.0 | 1 | `linux/amd64` | [summary](validation/modules/github.com/google/uuid@v1.6.0/MODULE.md) |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | 2 | `linux/amd64` | [summary](validation/modules/github.com/golang-jwt/jwt/v5@v5.3.1/MODULE.md) |
| `github.com/ritchiecarroll/hashset` | v1.0.0 | 1 | `linux/amd64` | [summary](validation/modules/github.com/ritchiecarroll/hashset@v1.0.0/MODULE.md) |
| `github.com/spf13/pflag` | v1.0.9 | 1 | `linux/amd64` | [summary](validation/modules/github.com/spf13/pflag@v1.0.9/MODULE.md) |
| `github.com/inconshreveable/mousetrap` | v1.1.0 | 1 | `win-x64`, `linux-x64`, `osx-x64`, `osx-arm64`, `linux-arm64` | [behavior rows](validation/modules/github.com/inconshreveable/mousetrap@v1.1.0/MODULE.md) |
| `github.com/spf13/cobra` | v1.10.2 | 1 | `linux/amd64` | [summary](validation/modules/github.com/spf13/cobra@v1.10.2/MODULE.md) |
| `github.com/itchyny/timefmt-go` | v0.1.8 | 1 | `linux/amd64` | [summary](validation/modules/github.com/itchyny/timefmt-go@v0.1.8/MODULE.md) |
| `github.com/itchyny/gojq` | v0.12.19 | 1 | `linux/amd64` | [summary](validation/modules/github.com/itchyny/gojq@v0.12.19/MODULE.md) |
| `github.com/pmezard/go-difflib` | v1.0.0 | 1 | `linux/amd64` | [summary](validation/modules/github.com/pmezard/go-difflib@v1.0.0/MODULE.md) |
| `github.com/stretchr/objx` | v0.5.2 | 1 | `linux/amd64` | [summary](validation/modules/github.com/stretchr/objx@v0.5.2/MODULE.md) |
| `github.com/stretchr/objx` | v0.5.3 | 1 | `linux/amd64` | [summary](validation/modules/github.com/stretchr/objx@v0.5.3/MODULE.md) |
| `go.yaml.in/yaml/v3` | v3.0.5 | 1 | `linux/amd64` | [summary](validation/modules/go.yaml.in/yaml/v3@v3.0.5/MODULE.md) |

**`golang.org/x/sync`:** `semaphore`'s `TestWeightedAcquire` gives each acquire attempt a 10 ms deadline. With
the tiered JIT off, the first attempt compiles the acquire path at full optimization before it can wait, which
on the `linux/amd64` machine that measured it takes longer than 10 ms, so the test fails there and is disclosed as
`runtime-capability`; the semaphore proof page pins the exact failure. The test depends on timing: on a machine
fast enough to pass it, the disclosure goes unused and the package still validates.

**`github.com/google/uuid`:** `TestClockSeqRace` skips on both sides. `TestVersion6` has an upstream race that can
fail it on either runtime, so it carries a timing-sensitive disclosure; in this reading both sides passed it, so the
disclosure went unused, which the validation allows for a timing-sensitive test.

**`github.com/golang-jwt/jwt/v5`:** the module also holds `cmd/jwt` and `test`, which have no tests of their own.

**`github.com/inconshreveable/mousetrap`:** each behavior row is a sample program run on that RID's own hosted
runner: the converted program and `go run` printed the same bytes, and the row names the assembly that loaded.
No row stands for another RID.

**`github.com/spf13/cobra` and `github.com/itchyny/gojq`:** each summary names one more package that was validated
and is not packed, so it is not counted in the row and its proof page is not shipped: `cobra/doc`, whose imports
are not go2cs NuGet packages, and gojq's `cli`, whose closure is deferred. gojq's row is the library root;
`cmd/gojq` is a main package.

**`github.com/pmezard/go-difflib`:** the release ships no go.mod, so the run converts and tests a copy that carries
the go.mod the module cache made for it. Its own `go test` fails at the vet checks `go test` runs first: two `Example`
functions name identifiers that do not exist. Go's baseline therefore ran with `-vet=off` (`-test-oracle-vet-off`),
and both vet findings are stated in its summary. Unlike the nine NuGet-packaged modules' rows, this reading is
built on the standard library as converted in this repository at the reading's commit, not on published go.*
packages; like them, it is a Go 1.26.11 reading.
<!-- 2026-11-23 .5 docs pass (P1), at master 97cca467a2: was "Unlike the rows above, this reading is Go 1.26.11,
built on the standard library as converted in this repository at the reading's commit, not on published go.*
packages." The rows above now read Go 1.26.11 too (go.* 1.26.11.1 kits), so only the standard-library source
differs. -->
<!-- Provenance (2026-11-22, C2): go2cs -tests -recurse -test-action all -test-oracle-vet-off over the module cache's
github.com/pmezard/go-difflib@v1.0.0, converter built at claude/c2-tests-vetoff 3f94b4818a, -go2cspath at that tree,
linux/amd64, go1.26.11; both pages copied unedited (sha256-equal to the run's). -->

**`github.com/stretchr/objx`:** its tests use testify, so the run also converts, as dependencies, the packages
of testify v1.11.1 they import and testify's own dependencies (go-spew, go-difflib and gopkg.in/yaml.v3). Like
go-difflib's, this reading is Go 1.26.11, built on the standard library as converted in this repository at the
reading's commit.
<!-- Provenance (2026-11-22, C2): go2cs -tests -recurse -test-action all over the module cache's
github.com/stretchr/objx@v0.5.2, converter built at claude/c2-testify-closure 816dcd7067 (every module-cache release
from a copy), -go2cspath at that tree, linux/amd64, go1.26.11, on a module cache whose gopkg.in/yaml.v3 and
google/uuid entries were re-extracted and `go mod verify`-clean; both pages copied unedited (sha256-equal). -->

**`github.com/stretchr/objx` v0.5.3:** the version testify v1.12.1 requires. Its tests use testify, so its run
also converts, as dependencies, the testify packages they import. This reading is Go 1.26.11, built on the
standard library as converted in this repository at the reading's commit.
<!-- Provenance (2026-11-22, C2): go2cs -tests -recurse -test-action all over the module cache's
github.com/stretchr/objx@v0.5.3, converter built at claude/c2-objx-bank ea636be70d (every module-cache release from
a copy), -go2cspath at that tree, linux/amd64, go1.26.11; the cache entry byte-equal to its module zip after the
run; both pages copied unedited (sha256-equal). -->

**`go.yaml.in/yaml/v3` v3.0.5:** the version testify v1.12.1 requires. Its tests are plain `testing` tests (v3.0.1,
as `gopkg.in/yaml.v3`, ran its suite through `gopkg.in/check.v1`), so each test and subtest is its own row. Two of
its test names hold a Liquid delimiter, so its proof page carries the raw guard the converter adds to such a page.
This reading is Go 1.26.11, built on the standard library as converted in this repository at the reading's commit.
<!-- Provenance (2026-11-22, C2): go2cs -tests -recurse -test-action all over the module cache's
go.yaml.in/yaml/v3@v3.0.5, converter built at claude/c2-proofpage-plumbing 306a4e9044 (the raw guard), -go2cspath at
that tree, linux/amd64, go1.26.11; both pages copied unedited (sha256-equal). Against the earlier run at ea636be70d
the page differs only in the two guard lines and the input digest. The identifier census reads it in converted mode
(ee4ffe12d8): CLEAN, the dotted-quad YAML input in five test names reported; entry mode still refuses it. -->
