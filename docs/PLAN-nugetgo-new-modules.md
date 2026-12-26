# PLAN — new nugetgo packages: the first round on go.* 1.26.12.1

> **STATUS: RULED by COORD, 2026-12-26 (20261226T203522Z), written by C2.** The owner said yes to the round that day. Document type: an
> instance plan. The procedure is the runbook [`NugetgoPublish.md`](NugetgoPublish.md), and it leads where the two differ.
> `R` is 1.26.12.1, and `T` is its record commit `a2444c05ce` with the pack changes of section 4 on top.

**The round is 16 packages, not 17.** The list COORD gave has 18 names, and two fall out: testify v1.12.1 carries
its own copies of go-difflib and go-spew (`internal/difflib`, `internal/spew`), and no other package of the round
needs them at run time. zap and multierr use testify in their tests only.

A module whose reading by P2 is red falls out of the round and does not hold the others, except along the *Needs* column.

## 1. The packages, in pack order

Each ID is `nugetgo.` and the module path with dots, as `Get-NugetgoPackageId` derives it, and each version is the module's,
revision 0. On 2026-12-26 nuget.org knew none of the 16 IDs.

| # | Module | Needs | License | Holder its license names | Conversion repository |
|--:|:--|:--|:--|:--|:--|
| 1 | go.yaml.in/yaml/v3 v3.0.5 | | MIT AND Apache-2.0 | Kirill Simonov; Canonical Ltd. (NOTICE) | go-yaml-v3-cs |
| 2 | github.com/stretchr/objx v0.5.3 | | MIT | Stretchr, Inc.; objx contributors | objx-cs |
| 3 | go.uber.org/multierr v1.11.0 | | MIT | Uber Technologies, Inc. | multierr-cs |
| 4 | filippo.io/edwards25519 v1.2.0 | | BSD-3-Clause | The Go Authors | edwards25519-cs |
| 5 | github.com/stretchr/testify v1.12.1 | 1, 2 | MIT | Mat Ryer, Tyler Bunnell and contributors | testify-cs |
| 6 | github.com/pkg/errors v0.9.1 | | BSD-2-Clause | Dave Cheney | pkg-errors-cs |
| 7 | go.uber.org/zap v1.28.0 | 3 | MIT | Uber Technologies, Inc. | zap-cs |
| 8 | gopkg.in/yaml.v3 v3.0.1 | | MIT AND Apache-2.0 | Kirill Simonov; Canonical Ltd. (NOTICE) | gopkg-yaml-v3-cs |
| 9 | github.com/joho/godotenv v1.5.1 | | MIT | John Barton | godotenv-cs |
| 10 | github.com/gorilla/mux v1.8.1 | | BSD-3-Clause | The Gorilla Authors | gorilla-mux-cs |
| 11 | github.com/lib/pq v1.12.3 | | MIT | 'pq' Contributors; Blake Mizerany | pq-cs |
| 12 | github.com/gorilla/websocket v1.5.3 | | BSD-2-Clause | The Gorilla WebSocket Authors | gorilla-websocket-cs |
| 13 | github.com/go-sql-driver/mysql v1.10.0 | 4 | MPL-2.0 | The Go-MySQL-Driver Authors (source headers) | mysql-cs |
| 14 | golang.org/x/time v0.15.0 | | BSD-3-Clause | The Go Authors | time-cs |
| 15 | github.com/BurntSushi/toml v1.6.0 | | MIT | TOML authors | toml-cs |
| 16 | github.com/rs/cors v1.11.1 | | MIT | Olivier Poitrey | cors-cs |

The repositories are under `ritchiecarroll/`. The two yaml modules are told apart by the first part of the name, which is
where each lives: `go-yaml-v3-cs` for go.yaml.in, `gopkg-yaml-v3-cs` for gopkg.in. They are two packages with two IDs, and a
program can use both. `time-cs` follows `sync-cs`, the name of golang.org/x/sync's.

**One assembly set or one for each platform.** The pack decides it by comparing the builds, so this is what the Go sources let one
expect: 11 and 13 have files of their own for Windows, so they are per-platform. 4 has assembly for amd64, with a pure Go form
beside it. The others have the same files everywhere, and are neutral unless their C# differs all the same: 1 does, and its
package is per-platform (packed on 2026-12-26).

**Left out of the packages** with `-ExcludePackage`, as the runbook says for commands and fixtures: toml's `ossfuzz` and
`internal/toml-test`, with the `cmd` folders of toml and godotenv and websocket's `examples`. Helpers that only tests import
(pq's `internal/pqtest`, testify's `assert/internal/unsafetests`) are left out by the pack itself.

## 2. What each is good for, in a .NET program

| Package | One sentence for its page |
|:--|:--|
| go.yaml.in yaml/v3 | Reads and writes YAML, and keeps comments and order when you work on the document's nodes. |
| objx | Reads values out of nested maps and JSON by a path such as `a.b[0]`; testify's mocks use it. |
| multierr | Joins several errors into one, for converted Go code that returns them so. |
| edwards25519 | The arithmetic under Ed25519 signatures, for a protocol that needs more than sign and verify. |
| testify | Go's most used assertions, mocks and suites, so that converted Go tests keep their form. |
| pkg/errors | Errors with a cause and a stack trace, which many older Go modules still return. |
| zap | A fast structured logger that writes JSON lines; converted Go services log through it. |
| gopkg.in yaml.v3 | The same YAML library under its old address, which most Go modules still import. |
| godotenv | Loads a `.env` file into the environment. |
| mux | A router for `net/http` handlers with path variables, for a converted Go web service. |
| lib/pq | A PostgreSQL driver for Go's `database/sql`, for converted code that uses it. For new C# take Npgsql. |
| websocket | A WebSocket client and server on `net/http`, for converted Go code. |
| mysql | A MySQL and MariaDB driver for Go's `database/sql`, for converted code that uses it. |
| x/time | `rate`, a token-bucket limiter: how many events a second, and how many at once. |
| toml | Reads and writes TOML, with the position of an error in the file. |
| cors | Answers cross-origin requests for a `net/http` service. |

## 3. Where the tests prove less than their number

Read with `go test` of Go 1.26.12 on linux/amd64, with no database server. P2's readings give the numbers for the C# side.

| Package | Go's own reading | The line for its page |
|:--|:--|:--|
| lib/pq | 40 of 148 tests pass, 108 fail | *Most of this module's tests need a PostgreSQL server.* |
| mysql | 95 of 165 pass, 69 are skipped | *69 of this module's tests need a MySQL server and were skipped.* |
| gopkg.in yaml.v3 | 2 tests, one of them around a suite of 46 | *The test count is 2: one of them runs the whole suite.* |
| pkg/errors | 38 of 39 pass; Go 1.26 names an inlined closure differently | *TestStackTrace fails with Go 1.26 itself.* |

**RULED for 11 and 13: (b)**, in a hosted stage, since GitHub's ubuntu runners bring PostgreSQL and MySQL with them, and with nothing
installed on a lane's box. If a test behaves on MySQL unlike on MariaDB, the page names it. The choice was: (a) Prove them without a server, with the lines above. (b) Run the validation beside a PostgreSQL
and a MariaDB server on the lane's box, so that every test runs on both sides. A driver proven only up to its
first connection says little, and a run without a server cannot validate pq at all, since its tests fail and do not skip.

## 4. Settled before the first kit

1. **The NOTICE file.** Both yaml modules are in part under Apache-2.0 and carry a NOTICE. Section 4(d) of that license asks that
   a copy of it goes with the package. RULED and done (claude/c2-nugetgo-notice): the pack carries a module's `NOTICE` beside its
   license and refuses a package without it, and `Assert-NugetgoConversionRepository.ps1` refuses such a conversion repository.
   `-provenance` is on for both.
2. **mysql is under MPL-2.0**, the first such license here. Its files stay under it in C#, headers included, and the reader must be told
   where the source is; the conversion repository and the link on the page do that. The license file has no copyright line, so the
   row states the one from the source headers (`Copyright`), as cobra's does. The owner is asked for a yes to this license by name; until then there is no kit of 13.
3. **zap asks for multierr v1.10.0**, and the round publishes v1.11.0. RULED: zap's requirement is raised to v1.11.0 in the
   conversion's input, its tests run with that, and its page says so in one line. The pack compares the two versions now and refuses
   a difference (claude/c2-nugetgo-notice).
4. **pkg/errors has no `go.mod`.** The converter takes it as it is (P2: 31 of 31 tests equal to Go's).

## 5. What is different for a new package ID

| Step | A rebuild, as today | A new ID |
|:--|:--|:--|
| Module table | the row is there | one row in `nugetgo-modules.psd1`: holder, license, exclusions, `Expect` from the read proof |
| Pack | revision N, compared with N-1 | `-Revision 0`; no earlier package, so binary compatibility is reported as having no baseline |
| Precondition | the ID is ours | the ID reads 404 on nuget.org the same day (runbook, section 0, step 5) |
| Rehearsal | by run or by local feed | the route is stated: P2's readings and the lane's own fresh consumer, from a local folder feed |
| Conversion repository | a commit and a tag | COORD creates it when the kit is ready, then the commit and the tag `nuget-<version>` |
| Repository README | is there | written new, and it ends with the maintainers section, because all 16 are third-party |
| PIN sheet | block 7 deprecates the older revisions | no block 7, and no floor control: there is no earlier revision |
| API key | *Push only new package versions* is enough | ***Push new packages and package versions*** is needed, with the pattern `nugetgo.*` |
| After the push | restore test | the same, without the floor row, and then the registry rows |
| Registry | nothing | one line for each in `v1/mappings.txt` of the nugetgo repository, status `community` |

**The key.** The sheet names the scope and has the owner read it on nuget.org's *API Keys* page, before the PIN. I know no call that
answers for a key's scope without pushing. So the sheet asks the owner to confirm the scope by typing it, and
pushes one package, objx, before the other 15: if the key is refused, nothing else has been sent, and the signatures stay good.

**The registry rows come last, after every kit of the round.** Once nugetgo.net lists a module at this release, the converter refers to its
package and does not convert it, and the pack refuses that ("the converter mapped it to its published package"). With a row for
objx, testify could no longer be packed.

## 6. Kits and sheets

- One kit for each package on `claude/c2-nugetgo-new-<name>`, in the form of the wave's kits.
- In one PIN session: the sheet takes as many packages as are ready, and signing them is one process. RULED, two sheets, so that one
  slow module does not hold the others: 1 to 10 and 14 to 16 first, then the three with a network server behind them (11, 12, 13).
- Time, from the wave of today: 3 to 11 minutes for a module's two packs on a cloud box, so about two hours for the 16 with their
  kits. P2's readings and the change in 4.1 come before it.

## 7. The second round, for later

Versions are the newest on 2026-12-26. Nothing here is read by P2 yet.

| Module | License | What it adds |
|:--|:--|:--|
| google.golang.org/protobuf v1.36.12 | BSD-3-Clause | go-cmp in its tests |
| github.com/golang/protobuf v1.5.4 | BSD-3-Clause | needs google.golang.org/protobuf, so after it |
| golang.org/x/sys v0.51.0 | BSD-3-Clause | per-platform; the base for logrus and modernc.org/sqlite |
| github.com/sirupsen/logrus v1.10.2 | MIT | asks for x/sys v0.13.0: the question of 4.3 again |
| github.com/go-chi/chi/v5 v5.5.0 | MIT | nothing |
| github.com/dustin/go-humanize v1.1.0 | MIT | nothing |
| gopkg.in/natefinch/lumberjack.v2 v2.2.1 | MIT | nothing |
| gopkg.in/yaml.v2 v2.4.0 | Apache-2.0, with a NOTICE | the change of 4.1 |
| github.com/spf13/viper v1.21.0 | MIT | at least six more modules (fsnotify, mapstructure, go-toml, locafero, afero, cast), and pflag v1.0.10 |
| modernc.org/sqlite v1.64.0 | several files, to be read | libc, mathutil and fileutil as packages of their own; per-platform |
| github.com/mattn/go-sqlite3 v1.14.55 | MIT | cgo: native code for each platform, which the runbook calls not yet publishable |

<!-- Facts, 2026-12-26 (C2), linux/amd64, go1.26.12. Imports, files for each platform, assembly and licenses: go/build over each module's
     sources for windows, linux and darwin on amd64 and arm64, tests excluded. testify's imports outside the standard library: objx and
     go.yaml.in/yaml/v3. go vet refuses pkg/errors' own test file under Go 1.26 (non-constant format strings), so its reading is with
     -vet=off, as go2cs -tests runs it. In my container also four tests of testify, two of zap, two of websocket and one of mysql fail with Go;
     I take that for root and the proxy, and did not look further. IDs: the flat container answered 404 for all. The pack's behavior: read in
     NugetgoSelfDescription.psm1 (Get-NugetgoThirdPartyRequires), NugetgoLicense.psm1 and nugetgo-pack.ps1 at master. -->
