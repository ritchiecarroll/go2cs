# Validated Modules

Go modules whose own `_test.go` suites go2cs converted with `go2cs -tests -recurse`,
built against the converted standard library, ran under the Go-semantics test host, and compared
verdict for verdict against a clean `go test -json` baseline of the same sources — the same bar the
[standard-library roster](ValidatedTestPackages.md) holds every package to. A module appears here
only when, in every package the run reached, each test either matched `go test` or is disclosed, by its exact
failure, as something the converted code does not do.

Each module's pages are written by the converter beside its conversion and copied here unedited:
the module summary sums the per-package proof pages, and each proof page lists every verdict. For a module that has a NuGet
package, the summary is the `VALIDATION.md` that package carries, below the package's notices.

[The most used Go modules](PopularModules.md) says how the modules without a package do, ordered by use.

## Modules with a NuGet package

34 of these 35 rows were read on 2026-12-31 and 2027-01-01 with Go 1.26.12 and go2cs 1.26.12.3, on `linux/amd64`, at `Release`
with the tiered JIT off, the test host's default. `go.uber.org/zap` was read on 2026-12-28 with go2cs 1.26.12.2, which its
package was built with. **Tests** counts the tests that matched `go test`; a number after a plus sign counts the disclosed
ones. **Package** is the version on nuget.org, **Conversion** the repository with its C# source.

| Module | Version | Tests | Package | Conversion | Proof |
|:--|:--|--:|:--|:--|:--|
| `filippo.io/edwards25519` | v1.2.0 | 79 + 2 | [1.2.0.2](https://www.nuget.org/packages/nugetgo.filippo.io.edwards25519/1.2.0.2) | [edwards25519-cs](https://github.com/ritchiecarroll/edwards25519-cs) | [proof](validation/modules/filippo.io/edwards25519@v1.2.0/MODULE.md) |
| `github.com/BurntSushi/toml` | v1.6.0 | 1,174 + 1 | [1.6.0.2](https://www.nuget.org/packages/nugetgo.github.com.BurntSushi.toml/1.6.0.2) | [toml-cs](https://github.com/ritchiecarroll/toml-cs) | [proof](validation/modules/github.com/BurntSushi/toml@v1.6.0/MODULE.md) |
| `github.com/cespare/xxhash/v2` | v2.3.0 | 153 + 6 | [2.3.0](https://www.nuget.org/packages/nugetgo.github.com.cespare.xxhash.v2/2.3.0) | [xxhash-cs](https://github.com/ritchiecarroll/xxhash-cs) | [proof](validation/modules/github.com/cespare/xxhash/v2@v2.3.0/MODULE.md) |
| `github.com/dustin/go-humanize` | v1.1.0 | 44 | [1.1.0](https://www.nuget.org/packages/nugetgo.github.com.dustin.go-humanize/1.1.0) | [go-humanize-cs](https://github.com/ritchiecarroll/go-humanize-cs) | [proof](validation/modules/github.com/dustin/go-humanize@v1.1.0/MODULE.md) |
| `github.com/go-chi/chi/v5` | v5.5.0 | 382 | [5.5.0](https://www.nuget.org/packages/nugetgo.github.com.go-chi.chi.v5/5.5.0) | [chi-cs](https://github.com/ritchiecarroll/chi-cs) | [proof](validation/modules/github.com/go-chi/chi/v5@v5.5.0/MODULE.md) |
| `github.com/go-sql-driver/mysql` | v1.10.0 | 397 | [1.10.0.1](https://www.nuget.org/packages/nugetgo.github.com.go-sql-driver.mysql/1.10.0.1) | [mysql-cs](https://github.com/ritchiecarroll/mysql-cs) | [proof](validation/modules/github.com/go-sql-driver/mysql@v1.10.0/MODULE.md) |
| `github.com/go-viper/mapstructure/v2` | v2.6.0 | 1,263 | [2.6.0](https://www.nuget.org/packages/nugetgo.github.com.go-viper.mapstructure.v2/2.6.0) | [mapstructure-cs](https://github.com/ritchiecarroll/mapstructure-cs) | [proof](validation/modules/github.com/go-viper/mapstructure/v2@v2.6.0/MODULE.md) |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | 189 | [5.3.1.7](https://www.nuget.org/packages/nugetgo.github.com.golang-jwt.jwt.v5/5.3.1.7) | [jwt-cs](https://github.com/ritchiecarroll/jwt-cs) | [proof](validation/modules/github.com/golang-jwt/jwt/v5@v5.3.1/MODULE.md) |
| `github.com/google/go-cmp` | v0.7.0 | 698 + 2 | [0.7.0](https://www.nuget.org/packages/nugetgo.github.com.google.go-cmp/0.7.0) | [go-cmp-cs](https://github.com/ritchiecarroll/go-cmp-cs) | [proof](validation/modules/github.com/google/go-cmp@v0.7.0/MODULE.md) |
| `github.com/google/uuid` | v1.6.0 | 54 | [1.6.0.7](https://www.nuget.org/packages/nugetgo.github.com.google.uuid/1.6.0.7) | [uuid-cs](https://github.com/ritchiecarroll/uuid-cs) | [proof](validation/modules/github.com/google/uuid@v1.6.0/MODULE.md) |
| `github.com/gorilla/mux` | v1.8.1 | 320 | [1.8.1.2](https://www.nuget.org/packages/nugetgo.github.com.gorilla.mux/1.8.1.2) | [gorilla-mux-cs](https://github.com/ritchiecarroll/gorilla-mux-cs) | [proof](validation/modules/github.com/gorilla/mux@v1.8.1/MODULE.md) |
| `github.com/gorilla/websocket` | v1.5.3 | 60 | [1.5.3.1](https://www.nuget.org/packages/nugetgo.github.com.gorilla.websocket/1.5.3.1) | [gorilla-websocket-cs](https://github.com/ritchiecarroll/gorilla-websocket-cs) | [proof](validation/modules/github.com/gorilla/websocket@v1.5.3/MODULE.md) |
| `github.com/hashicorp/go-version` | v1.9.0 | 34 | [1.9.0](https://www.nuget.org/packages/nugetgo.github.com.hashicorp.go-version/1.9.0) | [go-version-cs](https://github.com/ritchiecarroll/go-version-cs) | [proof](validation/modules/github.com/hashicorp/go-version@v1.9.0/MODULE.md) |
| `github.com/hashicorp/golang-lru/v2` | v2.0.7 | 37 | [2.0.7](https://www.nuget.org/packages/nugetgo.github.com.hashicorp.golang-lru.v2/2.0.7) | [golang-lru-cs](https://github.com/ritchiecarroll/golang-lru-cs) | [proof](validation/modules/github.com/hashicorp/golang-lru/v2@v2.0.7/MODULE.md) |
| `github.com/inconshreveable/mousetrap` | v1.1.0 | five systems | [1.1.0.6](https://www.nuget.org/packages/nugetgo.github.com.inconshreveable.mousetrap/1.1.0.6) | [mousetrap-cs](https://github.com/ritchiecarroll/mousetrap-cs) | [proof](validation/modules/github.com/inconshreveable/mousetrap@v1.1.0/MODULE.md) |
| `github.com/itchyny/gojq` | v0.12.19 | 164 | [0.12.19.4](https://www.nuget.org/packages/nugetgo.github.com.itchyny.gojq/0.12.19.4) | [gojq-cs](https://github.com/ritchiecarroll/gojq-cs) | [proof](validation/modules/github.com/itchyny/gojq@v0.12.19/MODULE.md) |
| `github.com/itchyny/timefmt-go` | v0.1.8 | 417 | [0.1.8.4](https://www.nuget.org/packages/nugetgo.github.com.itchyny.timefmt-go/0.1.8.4) | [timefmt-go-cs](https://github.com/ritchiecarroll/timefmt-go-cs) | [proof](validation/modules/github.com/itchyny/timefmt-go@v0.1.8/MODULE.md) |
| `github.com/joho/godotenv` | v1.5.1 | 43 | [1.5.1.2](https://www.nuget.org/packages/nugetgo.github.com.joho.godotenv/1.5.1.2) | [godotenv-cs](https://github.com/ritchiecarroll/godotenv-cs) | [proof](validation/modules/github.com/joho/godotenv@v1.5.1/MODULE.md) |
| `github.com/lib/pq` | v1.12.3 | 935 + 1 | [1.12.3.1](https://www.nuget.org/packages/nugetgo.github.com.lib.pq/1.12.3.1) | [pq-cs](https://github.com/ritchiecarroll/pq-cs) | [proof](validation/modules/github.com/lib/pq@v1.12.3/MODULE.md) |
| `github.com/Masterminds/semver/v3` | v3.5.0 | 49 | [3.5.0](https://www.nuget.org/packages/nugetgo.github.com.Masterminds.semver.v3/3.5.0) | [masterminds-semver-cs](https://github.com/ritchiecarroll/masterminds-semver-cs) | [proof](validation/modules/github.com/Masterminds/semver/v3@v3.5.0/MODULE.md) |
| `github.com/pkg/errors` | v0.9.1 | 44 | [0.9.1.2](https://www.nuget.org/packages/nugetgo.github.com.pkg.errors/0.9.1.2) | [pkg-errors-cs](https://github.com/ritchiecarroll/pkg-errors-cs) | [proof](validation/modules/github.com/pkg/errors@v0.9.1/MODULE.md) |
| `github.com/ritchiecarroll/hashset` | v1.0.0 | 37 | [1.0.0.9](https://www.nuget.org/packages/nugetgo.github.com.ritchiecarroll.hashset/1.0.0.9) | [hashset-cs](https://github.com/ritchiecarroll/hashset-cs) | [proof](validation/modules/github.com/ritchiecarroll/hashset@v1.0.0/MODULE.md) |
| `github.com/robfig/cron/v3` | v3.0.1 | 73 + 2 | [3.0.1](https://www.nuget.org/packages/nugetgo.github.com.robfig.cron.v3/3.0.1) | [robfig-cron-cs](https://github.com/ritchiecarroll/robfig-cron-cs) | [proof](validation/modules/github.com/robfig/cron/v3@v3.0.1/MODULE.md) |
| `github.com/rs/cors` | v1.11.1 | 174 | [1.11.1.2](https://www.nuget.org/packages/nugetgo.github.com.rs.cors/1.11.1.2) | [cors-cs](https://github.com/ritchiecarroll/cors-cs) | [proof](validation/modules/github.com/rs/cors@v1.11.1/MODULE.md) |
| `github.com/spf13/cobra` | v1.10.2 | 405 | [1.10.2.6](https://www.nuget.org/packages/nugetgo.github.com.spf13.cobra/1.10.2.6) | [cobra-cs](https://github.com/ritchiecarroll/cobra-cs) | [proof](validation/modules/github.com/spf13/cobra@v1.10.2/MODULE.md) |
| `github.com/spf13/pflag` | v1.0.9 | 177 | [1.0.9.7](https://www.nuget.org/packages/nugetgo.github.com.spf13.pflag/1.0.9.7) | [pflag-cs](https://github.com/ritchiecarroll/pflag-cs) | [proof](validation/modules/github.com/spf13/pflag@v1.0.9/MODULE.md) |
| `github.com/stretchr/objx` | v0.5.3 | 255 | [0.5.3.2](https://www.nuget.org/packages/nugetgo.github.com.stretchr.objx/0.5.3.2) | [objx-cs](https://github.com/ritchiecarroll/objx-cs) | [proof](validation/modules/github.com/stretchr/objx@v0.5.3/MODULE.md) |
| `github.com/stretchr/testify` | v1.12.1 | 908 + 1 | [1.12.1.2](https://www.nuget.org/packages/nugetgo.github.com.stretchr.testify/1.12.1.2) | [testify-cs](https://github.com/ritchiecarroll/testify-cs) | [proof](validation/modules/github.com/stretchr/testify@v1.12.1/MODULE.md) |
| `go.uber.org/multierr` | v1.10.0 | 112 | [1.10.0.2](https://www.nuget.org/packages/nugetgo.go.uber.org.multierr/1.10.0.2) | [multierr-cs](https://github.com/ritchiecarroll/multierr-cs) | [proof](validation/modules/go.uber.org/multierr@v1.10.0/MODULE.md) |
| `go.uber.org/multierr` | v1.11.0 | 123 | [1.11.0.2](https://www.nuget.org/packages/nugetgo.go.uber.org.multierr/1.11.0.2) | [multierr-cs](https://github.com/ritchiecarroll/multierr-cs) | [proof](validation/modules/go.uber.org/multierr@v1.11.0/MODULE.md) |
| `go.uber.org/zap` | v1.28.0 | 786 | [1.28.0.1](https://www.nuget.org/packages/nugetgo.go.uber.org.zap/1.28.0.1) | [zap-cs](https://github.com/ritchiecarroll/zap-cs) | [proof](validation/modules/go.uber.org/zap@v1.28.0/MODULE.md) |
| `go.yaml.in/yaml/v3` | v3.0.5 | 704 | [3.0.5.2](https://www.nuget.org/packages/nugetgo.go.yaml.in.yaml.v3/3.0.5.2) | [go-yaml-v3-cs](https://github.com/ritchiecarroll/go-yaml-v3-cs) | [proof](validation/modules/go.yaml.in/yaml/v3@v3.0.5/MODULE.md) |
| `golang.org/x/sync` | v0.19.0 | 27 + 1 | [0.19.0.7](https://www.nuget.org/packages/nugetgo.golang.org.x.sync/0.19.0.7) | [sync-cs](https://github.com/ritchiecarroll/sync-cs) | [proof](validation/modules/golang.org/x/sync@v0.19.0/MODULE.md) |
| `golang.org/x/time` | v0.15.0 | 32 | [0.15.0.2](https://www.nuget.org/packages/nugetgo.golang.org.x.time/0.15.0.2) | [time-cs](https://github.com/ritchiecarroll/time-cs) | [proof](validation/modules/golang.org/x/time@v0.15.0/MODULE.md) |
| `gopkg.in/yaml.v3` | v3.0.1 | 1 | [3.0.1.2](https://www.nuget.org/packages/nugetgo.gopkg.in.yaml.v3/3.0.1.2) | [gopkg-yaml-v3-cs](https://github.com/ritchiecarroll/gopkg-yaml-v3-cs) | [proof](validation/modules/gopkg.in/yaml.v3@v3.0.1/MODULE.md) |

**`filippo.io/edwards25519`:** `TestAllocations` and `TestMultiScalarMult2NoAllocs` ask for zero allocations, which the converted
code does not reach. Both are disclosed as `deferred`.

**`github.com/BurntSushi/toml`:** one case of `TestDecodeTypes` passes on both sides under two names, because reflection names
an interface where Go names the type defined over it
([Known issues](KnownIssues.md#defined-interface-reflect-name)).

**`github.com/go-sql-driver/mysql` and `github.com/lib/pq`:** their tests ran beside a real server, MySQL 8.4.13 and PostgreSQL 18.7. In
`pq`, `TestRowsColumnTypes` is disclosed: a struct that only this test declares holds an array through a type parameter, and its
zero value has no length in C#. The driver declares no such type.

**`github.com/cespare/xxhash/v2`:** `TestAllocs` and `TestStringAllocs` ask for no allocation in four cases, and the converted code makes one
to five. They are disclosed as `deferred`, and every hash is right. Its package `dynamic` loads a Go plugin, which go2cs does not have, and is not packed.

**`github.com/google/go-cmp`:** two cases of `TestDiff` print a map whose keys are pointers. go-cmp sorts such keys by their addresses, and .NET gives them
no lasting order, so the keys can come in another order. They are disclosed as `runtime-capability`. With this package a program that keeps its `Reporter` in a variable of an interface type without a name does not build
(`CS1503`): pass the value itself, or give the interface a name.

**`github.com/robfig/cron/v3`:** `TestChainSkipIfStillRunning/runs_immediately` asks 2 ms after the start of a job whether it has ended, and .NET
compiles the job in that time. It is disclosed as `performance-margin`, and goes unused on a machine that is fast enough. An unnamed interface for `PrintfLogger` is as with go-cmp.

**`github.com/hashicorp/golang-lru/v2` and `github.com/hashicorp/go-version`:** they are under the MPL-2.0, and so is their C#.

**`github.com/golang-jwt/jwt/v5`:** the module also holds `cmd/jwt` and `test`, which have no tests of their own.

**`github.com/google/uuid`:** `TestClockSeqRace` skips on both sides. `TestVersion6` has an upstream race that can
fail it on either runtime, so it carries a timing-sensitive disclosure; in this reading both sides passed it, so the
disclosure went unused, which the validation allows for a timing-sensitive test.

**`github.com/inconshreveable/mousetrap`:** it has no Go tests, so its proof is a sample program, run on each of `win-x64`,
`linux-x64`, `linux-arm64`, `osx-x64` and `osx-arm64` on a machine of that system: the converted program and `go run`
printed the same bytes, and the row names the assembly that loaded. No row stands for another system.

**`github.com/spf13/cobra` and `github.com/itchyny/gojq`:** each summary names one more package that was validated
and is not packed, so it is not counted in the row and its proof page is not shipped: `cobra/doc`, whose imports
are not go2cs NuGet packages, and gojq's `cli`, whose closure is deferred. gojq's row is the library root;
`cmd/gojq` is a main package.

**`github.com/stretchr/testify`:** one case of `TestObjectsAreEqualValues` has the time of the run in its name, so no two runs, of Go or of
go2cs, give it one name. It passes on both sides and is disclosed as `host-identity`.

**`go.uber.org/multierr`:** the package has both versions, because `zap` v1.28.0 requires v1.10.0.

**`go.uber.org/zap`:** its tests look for the folder name `zap` in a caller's path, so the module was tested from a copy in
a folder of that name. `TestSamplerConcurrent` depends on timing: it passed here, and it failed now and then in other runs.
Its package stays on the one built with go2cs 1.26.12.2, which works with the 1.26.12.3 packages. Converted with 1.26.12.3, all its tests match but
one, `TestNewStdLog`: a log line written through `zap.NewStdLog` names a line of Go's `log` package instead of the caller's
([Known issues](KnownIssues.md#a-stored-method-value-counts-as-a-frame-for-runtimecaller)). In a program with .NET's
default settings the package does the same. The cure is written for the release after 1.26.12.3.

**`golang.org/x/sync`:** `semaphore`'s `TestWeightedAcquire` gives each acquire attempt a 10 ms deadline. With
the tiered JIT off, the first attempt compiles the acquire path at full optimization before it can wait, which
takes longer than 10 ms here, so the test fails and is disclosed as `runtime-capability`; the semaphore proof page pins the
exact failure. On a machine fast enough to pass it, the disclosure goes unused and the package still validates.

**`gopkg.in/yaml.v3`:** its suite runs through `gopkg.in/check.v1`, which `go test` sees as one test.

## Modules without a package

Read on 2026-12-28 with Go 1.26.12 and go2cs 1.26.12.2, on `linux/amd64`, over the standard library as this repository holds it at that release.

| Module | Version | Tests | Proof |
|:--|:--|--:|:--|
| `github.com/pmezard/go-difflib` | v1.0.0 | 14 | [proof](validation/modules/github.com/pmezard/go-difflib@v1.0.0/MODULE.md) |
| `github.com/stretchr/objx` | v0.5.2 | 255 | [proof](validation/modules/github.com/stretchr/objx@v0.5.2/MODULE.md) |
| `gopkg.in/natefinch/lumberjack.v2` | v2.2.1 | 21 | [proof](validation/modules/gopkg.in/natefinch/lumberjack.v2@v2.2.1/MODULE.md) |

**`github.com/pmezard/go-difflib`:** the release ships no go.mod, so the run converts and tests a copy that carries
the go.mod the module cache made for it. Its own `go test` fails at the vet checks `go test` runs first: two `Example`
functions name identifiers that do not exist. Go's baseline therefore ran with `-vet=off` (`-test-oracle-vet-off`),
and both vet findings are stated in its summary.

**`github.com/stretchr/objx` v0.5.2:** the version that testify v1.11.1 requires. Its tests use testify, so the run also converts
the packages of testify that they import, with their dependencies.

**`gopkg.in/natefinch/lumberjack.v2`:** `TestCompressMaintainMode` gives another goroutine 10 ms to compress a file. It failed in
one of 82 runs of the converted suite and passed in this reading.

<!-- 2027-01-02 (C2): nine more modules, new as packages, from the kits claude/c2-nugetgo-new-<name> that the signing sheet of January 1 pins
     (claude/c2-nugetgo-new-sheet, 0e24e91c88). go-humanize v1.0.1, read on 2026-12-28 without a package, gave its row to v1.1.0. -->
<!-- 2027-01-01 (C2): the 25 versions of the nugetgo wave on go.* 1.26.12.3, from the kits claude/c2-nugetgo-1261203-<name>. Every proof page
     differs from the reading with 1.26.12.2 in its date and its digest alone, and testify's in one test's name, which holds the time. zap is not in that wave: its TestNewStdLog, cured after 1.26.12.3,
     is red with it (KnownIssues, a stored method value counts as a frame). pq beside PostgreSQL 18.7, os-matrix run 53049611231; mysql, run
     53046152246. The modules without a package were not read again. -->
<!-- Provenance (2026-12-28, C2). Written from the kits of the nugetgo wave on go.* 1.26.12.2, refs claude/c2-nugetgo-1261202-<name>, whose
     commits docs/phase4/nugetgo-1261202/S1-PIN-SHEET.md pins: each per-package page is its kit's conversion/<page>.md byte for byte, each
     MODULE.md its conversion/VALIDATION.md below the leading notices. pq: os-matrix run 52195039589; mysql: 52205827897; mousetrap's rows: 52195380574.
     The modules without a package: go2cs -recurse -tests -test-action all by the published go2cs 1.26.12.2 over the module cache, the tree at
     e21da6538a, whose src/core, src/gen and src/go2cs are the release's record 57fbb2a130; difflib with -test-oracle-vet-off. lumberjack: red once in
     the first run, then 0 of 81; with 1.26.12.1 0 of 81, 40 of them under load on each side. zap's sampler test: 2 of 11 whole runs red at the
     candidate fbcdb32b6e, and red with 1.26.12.1 too.
     The earlier readings (Go 1.26.11, go.* 1.26.11.1; objx, yaml v3 and difflib over the repository's library of 2026-11-22) and their notes are in
     this file's history up to d91665f1d2. -->
