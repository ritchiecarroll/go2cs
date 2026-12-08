# SCOUT: nugetgo candidates for the post-.5 round

Status: record, 2026-12-08. Lane P4, dispatched by COORD 2026-12-07 on the owner's order of 2026-12-05 ("dedicate a
scout to determining if any of newly converted atlas target modules, being fixed, etc., are worthy of inclusion for
new nugetgo conversion registrations this round"). Read and measure only: nothing here registers a module, creates a
repository or pushes outside this branch. The owner rules on the list.

Showcase rule applied (owner, 2026-12-05): a module whose own tests pass, or come close, is a candidate.

## How each row was measured

- Converter: master 235de739d3 (train 31), built from source on a linux/amd64 box with Go 1.26.11.
- Instrument: the Target Atlas test leg (`src/tools/target-atlas/testrun.sh` and `testclass.py`, in master since
  train 31). Each module is converted with `go2cs -recurse -tests -test-action all`, its converted test hosts run, and
  every test row compared with `go test -json` on the same module-cache copy. RAW: no module disclosures, so a
  curated disclosure never turns a divergence into a match.
- Classes are the instrument's own: tests-pass (every Go verdict row has an identical C# verdict, a skip matched by a
  skip), tests-close (90% or more match), tests-fail, tests-not-built, unfinished.
- go-sqlite3 was run through a scratch copy of testrun.sh with `-cgo` added and cgo enabled; nothing else differs.
- One module at a time on the box; the module cache, not a clone, is the source.
- Importer counts are pkg.go.dev's "known importing modules", read the same day and rounded. Where the module root
  is not a package (go-cmp, go-spew, go-querystring, x/sync, x/time, protobuf) or is rarely imported itself
  (testify, x/text), the count is for the module's main package (cmp, spew, query, errgroup, rate, proto, assert,
  language).
- Licences were read from each module's licence file.
- Every module here is a library root. Three ship a CLI beside the library (BurntSushi/toml's tomlv, protobuf's
  protoc-gen-go, x/text's generators); the library is what would be packed.

## Population (54 modules)

- The atlas top-100 rows classed "compiles" at train 27 that are not already on nugetgo.
- The atlas 101-200 tier-A rows with a library a .NET user could want (22 of them).
- The .5-unblocked set: toml, mysql, zap, protobuf, x/text.
- The M:N test modules: x/sync (a republish), sourcegraph/conc, patrickmn/go-cache, x/time, cskr/pubsub.
  panjf2000/ants is left out: it is blocked on P6's F4/F5.
- From H's cgo census: go-sqlite3. The other five (gopacket, go-gl, go-sdl2, libvirt, gousb) were not run: their C
  headers are not installed on this box, so neither Go nor go2cs can build them here. Their cgo shape is in
  `DESIGN-cgo-phase3-marshaling.md`; whether they convert and build today is NOT MEASURED.

Already on nugetgo (not re-proposed): jwt/v5, google/uuid, mousetrap, gojq, timefmt-go, hashset, cobra, pflag,
x/sync.

## Shortlist, ranked

Ranked by: the class (pass before close), then what a .NET user gains that the BCL does not already give, then reach
(importing modules). A repository column of "new" means the house pattern of one `<name>-cs` repository per
registration would be followed.

| # | Module | Class | Why a .NET user would want it | Repo | Open blocker |
|---|---|---|---|---|---|
| 1 | github.com/mattn/go-sqlite3 v1.14.53 | tests-pass 101/101 (cgo) | SQLite through Go's database/sql, the same driver Go programs use | exists (go-sqlite3-cs) | packs native code per RID: needs the cgo package path the cgo-nuget-e2e jobs prove |
| 2 | github.com/gorilla/mux v1.8.1 | tests-pass 320/320 | run a Go HTTP router and its handlers unchanged on .NET | new | none found |
| 3 | github.com/go-sql-driver/mysql v1.10.0 | tests-pass 246/246 | a MySQL driver for converted database/sql code | new | most rows need a live server and skip on both sides; the pass is narrower than its count |
| 4 | github.com/joho/godotenv v1.5.1 | tests-pass 43/43 | .env loading with Go's exact parsing rules | new | none found |
| 5 | github.com/BurntSushi/toml v1.6.0 | tests-close 1174/1175 | TOML decode/encode, the reference Go implementation | new | `TestDecodeTypes/*map[toml.myiface]bool` has no C# verdict |
| 6 | github.com/go-chi/chi/v5 v5.3.2 | tests-close 267/268 | a second, widely used Go router | new | `middleware TestRecoverer` reads a caller line (frame text, the standing stack-capture limit) |
| 7 | golang.org/x/time v0.15.0 | tests-pass 32/32 | Go's token-bucket limiter (`rate`), the x/ sibling of the registered x/sync | new | none found |
| 8 | github.com/rs/cors v1.11.1 | tests-pass 174/174 | CORS middleware for converted net/http servers | new | none found |
| 9 | github.com/dustin/go-humanize v1.0.1 | tests-pass 32/32 | human-readable sizes, times and numbers | new | none found |
| 10 | gopkg.in/natefinch/lumberjack.v2 v2.2.1 | tests-pass 21/21 | rolling log files for Go loggers; pairs with logrus/zap once they land | new | none found |

Versions in the table are the ones measured; the full table below gives each one.

Also worth the owner's eye:
- golang.org/x/sync (registered): tests-close 28/29 at master. The one row is `semaphore TestWeightedAcquire`
  (`tries[N]: got false, want true`), a timing assertion. A republish at the next release carries the converter
  fixes since its registration.
- gopkg.in/yaml.v3 and yaml.v2 read tests-pass, but each suite is one gocheck `Test` that wraps every case, so the
  pass is one coarse row. A finer reading needs gocheck's own cases counted.
- mitchellh/mapstructure (128/128) and mitchellh/go-homedir (2/2) pass, but their upstream repositories are
  archived; mapstructure's maintained fork is go-viper/mapstructure.
- go.uber.org/atomic (203/203), gofrs/uuid (133/133), jwt/v4 (123/123), envconfig (40/40), httprouter (30/30) and the
  hashicorp trio (go-version, golang-lru, go-multierror; MPL-2.0) all pass and are next in line.

## Full measured table

| Module | Version | Class at master | Matched / rows | Importing modules (pkg.go.dev, rounded) | Licence |
|---|---|---|---|---|---|
| github.com/mattn/go-sqlite3 (with -cgo) | v1.14.53 | tests-pass | 101 / 101 | about 23k | MIT |
| github.com/gorilla/mux | v1.8.1 | tests-pass | 320 / 320 | about 65k | BSD-3-Clause |
| github.com/joho/godotenv | v1.5.1 | tests-pass | 43 / 43 | about 51k | MIT |
| github.com/go-sql-driver/mysql | v1.10.0 | tests-pass | 246 / 246 | about 44k | MPL-2.0 |
| gopkg.in/yaml.v2 | v2.4.0 | tests-pass | 1 / 1 | about 43k | Apache-2.0 |
| gopkg.in/yaml.v3 | v3.0.1 | tests-pass | 1 / 1 | about 43k | Apache-2.0 |
| github.com/mitchellh/go-homedir | v1.1.0 | tests-pass | 2 / 2 | about 14k | MIT |
| golang.org/x/time | v0.15.0 | tests-pass | 32 / 32 | about 13k | BSD-3-Clause |
| github.com/mitchellh/mapstructure | v1.5.0 | tests-pass | 128 / 128 | about 12k | MIT |
| github.com/julienschmidt/httprouter | v1.3.0 | tests-pass | 30 / 30 | about 10k | BSD-3-Clause |
| gopkg.in/natefinch/lumberjack.v2 | v2.2.1 | tests-pass | 21 / 21 | about 10k | MIT |
| github.com/davecgh/go-spew | v1.1.1 | tests-pass | 9 / 9 | about 10k | ISC |
| github.com/rs/cors | v1.11.1 | tests-pass | 174 / 174 | about 9k | MIT |
| github.com/dustin/go-humanize | v1.0.1 | tests-pass | 32 / 32 | about 9k | MIT |
| github.com/golang-jwt/jwt/v4 | v4.5.2 | tests-pass | 123 / 123 | about 8k | MIT |
| github.com/kelseyhightower/envconfig | v1.4.0 | tests-pass | 40 / 40 | about 8k | MIT |
| github.com/ghodss/yaml | v1.0.0 | tests-pass | 4 / 4 | about 7k | MIT |
| github.com/mattn/go-isatty | v0.0.24 | tests-pass | 2 / 2 | about 7k | MIT |
| github.com/hashicorp/go-multierror | v1.1.1 | tests-pass | 33 / 33 | about 6k | MPL-2.0 |
| github.com/golang/snappy | v1.0.0 | tests-pass | 31 / 31 | about 6k | BSD-3-Clause |
| github.com/google/go-querystring | v1.2.0 | tests-pass | 13 / 13 | about 5k | BSD-3-Clause |
| github.com/go-chi/cors | v1.2.2 | tests-pass | 55 / 55 | about 5k | MIT |
| github.com/gofrs/uuid | v4.4.0+incompatible | tests-pass | 133 / 133 | about 4k | MIT |
| github.com/hashicorp/golang-lru | v1.0.2 | tests-pass | 27 / 27 | about 4k | MPL-2.0 |
| github.com/hashicorp/go-version | v1.9.0 | tests-pass | 34 / 34 | about 4k | MPL-2.0 |
| github.com/blang/semver | v2.2.0+incompatible | tests-pass | 15 / 15 | about 4k | MIT |
| github.com/iancoleman/strcase | v0.3.0 | tests-pass | 19 / 19 | about 4k | MIT |
| github.com/rs/xid | v1.6.0 | tests-pass | 39 / 39 | about 4k | MIT |
| go.uber.org/atomic | v1.12.0 | tests-pass | 203 / 203 | about 3k | MIT |
| github.com/Masterminds/semver/v3 | v3.5.0 | tests-pass | 49 / 49 | about 3k | MIT |
| github.com/cskr/pubsub | v1.0.2 | tests-pass | 14 / 14 | about 130 | BSD-2-Clause |
| golang.org/x/sync | v0.22.0 | tests-close | 28 / 29 | about 23k | BSD-3-Clause |
| github.com/BurntSushi/toml | v1.6.0 | tests-close | 1174 / 1175 | about 19k | MIT |
| github.com/go-chi/chi/v5 | v5.3.2 | tests-close | 267 / 268 | about 17k | MIT |
| github.com/patrickmn/go-cache | v2.1.0+incompatible | tests-close | 72 / 73 | about 6k | MIT |
| google.golang.org/protobuf | v1.36.12 | tests-fail | 528 / 528 | about 23k | BSD-3-Clause |
| github.com/tidwall/gjson | v1.19.0 | tests-fail | 71 / 100 | about 8k | MIT |
| github.com/google/go-cmp | v0.7.0 | tests-fail | 409 / 409 | about 5k | BSD-3-Clause |
| go.uber.org/goleak | v1.3.0 | tests-fail | 3 / 20 | about 170 | MIT |
| github.com/gorilla/websocket | v1.5.3 | tests-not-built | - | about 36k | BSD-2-Clause |
| github.com/spf13/cast | v1.10.0 | tests-not-built | - | about 7k | MIT |
| github.com/shopspring/decimal | v1.6.0 | tests-not-built | - | about 7k | MIT |
| github.com/robfig/cron/v3 | v3.0.1 | tests-not-built | - | about 7k | MIT |
| sigs.k8s.io/yaml | v1.6.0 | tests-not-built | - | about 6k | MIT |
| github.com/samber/lo | v1.53.0 | tests-not-built | - | about 5k | MIT |
| go.uber.org/multierr | v1.11.0 | tests-not-built | - | about 3k | MIT |
| github.com/cenkalti/backoff/v4 | v4.3.0 | tests-not-built | - | about 3k | MIT |
| github.com/DATA-DOG/go-sqlmock | v1.5.2 | tests-not-built | - | about 880 | BSD-2-Clause |
| github.com/sirupsen/logrus | v1.10.2 | unfinished (disk) | - | about 69k | MIT |
| go.uber.org/zap | v1.28.0 | unfinished (disk) | - | about 47k | MIT |
| golang.org/x/text | v0.41.0 | unfinished (disk) | - | about 12k | BSD-3-Clause |
| github.com/stretchr/testify | v1.12.1 | unfinished (disk) | - | about 11k | MIT |
| github.com/spf13/afero | v1.16.1 | unfinished (disk) | - | about 4k | Apache-2.0 |
| github.com/sourcegraph/conc | v0.3.0 | unfinished (disk) | - | about 140 | MIT |


## Not built, failing and unmeasured rows

First C# error of each module whose test host did not build (each names a converter class, not a module defect):

| Module | First error |
|---|---|
| gorilla/websocket | CS0117: `testing.T` has no `Ꮡcommon` (a test reaching the embedded `common`) |
| google/go-cmp | CS0030: a conversion between two named struct types in `internal/teststructs` |
| sigs.k8s.io/yaml | CS0433: `yaml_package` defined by both yaml v2 and v3 assemblies |
| spf13/cast | CS0426: a type declared inside a test function, used across files |
| robfig/cron/v3 | CS0103: `ᏑΔslice` not declared |
| shopspring/decimal | CS0104: `Decimal` ambiguous with C#'s `decimal` in a generated test file |
| DATA-DOG/go-sqlmock | CS1503 (and in its examples CS0103, CS0122) |
| go.uber.org/multierr | CS0123: a method value passed as a delegate |
| cenkalti/backoff/v4 | CS0407: a func-typed result's delegate return type |
| samber/lo | refused, GO2CS2018 |

Failing:
- protobuf: every compared row matches, but 38 packages did not build: one unresolved dynamic type at the root, then
  every package whose tests import the refused `internal/filedesc`.
- tidwall/gjson: 71 of 100; 27 rows panic on a managed pointer with no address (one root), 2 differ.
- goleak: 3 of 20; it parses other goroutines' stacks, which go2cs does not capture (a standing limit).

Unmeasured at master, named (the test run stopped at its free-disk floor on this box each time; the module's own
build output outgrows the box):
- testify, logrus, zap, x/text, sourcegraph/conc, spf13/afero.
- For the first three, C2's atlas reading at train 29 is the latest: testify tests-fail (98.6%, `assert` not built
  on one unresolved dynamic type), logrus tests-fail (root not built, CS9144 on the literal interceptor; G's
  train 29 seat targets it), zap not-measurable (GO2CS2013; G's train 29 seat makes zap compile). None of the three is
  re-measured here, so none is ranked.
- The five cgo modules without headers here (gopacket, go-gl, go-sdl2, libvirt, gousb).

A box with more free disk (or the atlas box) can finish these six with the same commands; nothing else is needed.

## Registration needs, common to every row

- The module path and version above, packed from its library root.
- One repository per registration under the owner's account, as for the nine registered.
- No row on the list needs an open golib or converter fix to pass; rows 5 and 6 carry one divergence each, named.
