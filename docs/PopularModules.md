# The most used Go modules, and how they do

Which Go modules do people need, and how do they do in C#? This page orders them by use and says for each what its own tests
answer, what stops it, and which other modules it needs as packages first.

**Named by** counts the well-known projects that name the module directly in their `go.mod`: of the 1,000 Go projects on GitHub with the
most stars, 881 have one. **Tests** counts the module's own tests that answer in C# as they do with `go test`, of all that have a verdict in Go.
**Equal** says that every difference that is left is one of the test's own means: a count of allocations, a window of some milliseconds, a
path, a service that was not reachable. It does not say that every program that uses the module was tried.

A module without a package works too: go2cs converts it from its source with your program. A package saves that time.
**(next release)** marks a reading with the state that goes into the release after 1.26.12.2; all others are 1.26.12.2's. Linux on amd64 throughout.

| Named by | Module | Tests | How it does | Needs first |
|--:|:--|--:|:--|:--|
| 471 | `github.com/stretchr/testify` | 908 | **has a [package](ValidatedModules.md)** | |
| 345 | `golang.org/x/net` v0.65.0 | 10,523 of 10,599 | **equal** but for one thing: a BPF filter on a socket stops with a message. With 1.26.12.2 the control messages of `ipv4` and `ipv6` stop too; the next release has them | `x/sys`, `x/term`, `x/text`; without its `quic`, which needs `x/crypto` |
| 331 | `golang.org/x/sys` v0.51.0 | 178 of 206 | `execabs` and most of `cpu` and `unix` **equal**; raw socket addresses, a timer descriptor and two ethtool calls stop with a message |  |
| 312 | `golang.org/x/sync` | 27 | **has a [package](ValidatedModules.md)** | |
| 300 | `golang.org/x/crypto` v0.62.0 | 1,031 of 1,032 | **equal**; one test invents a slice of 4 GB | `x/sys`, `x/term`, `x/text`, `x/net` |
| 293 | `github.com/google/uuid` | 54 | **has a [package](ValidatedModules.md)** | |
| 270 | `github.com/spf13/cobra` | 405 | **has a [package](ValidatedModules.md)** | |
| 259 | `golang.org/x/text` v0.45.0 | 46,162 of 46,187 | **equal**; the differences count allocations. The tests of three packages build after 1.26.12.2 only | none, without `message/pipeline` and the commands |
| 253 | `google.golang.org/protobuf` v1.36.12 | 5,382 of 5,386 | **equal**; one test counts allocations | `github.com/google/go-cmp` |
| 223 | `github.com/prometheus/client_golang` v1.25.0 | 578 (next release) | **equal**. With 1.26.12.2 the memory metrics, `go_memstats_*`, [read 0](KnownIssues.md#prometheus-memory-metrics-and-runtime-metrics-read-0); the next release has them | `prometheus/common`, `client_model`, `protobuf`, `perks`, `xxhash`, `compress` and some small ones |
| 220 | `google.golang.org/grpc` | | not read yet | |
| 196 | `github.com/google/go-cmp` v0.7.0 | 698 of 700 | **equal** but for the order of two map keys that are pointers |  |
| 187 | `github.com/spf13/pflag` | 177 | **has a [package](ValidatedModules.md)** | |
| 186 | `golang.org/x/term` v0.49.0 | 13 | **equal** | `golang.org/x/sys` |
| 184 | `gopkg.in/yaml.v3` | 1, around its suite | **has a [package](ValidatedModules.md)** | |
| 184 | `golang.org/x/oauth2` v0.38.0 | 264 | **equal**; the tests of one package build after 1.26.12.2 only | `cloud.google.com/go/compute/metadata`, for `google` alone |
| 152 | `github.com/gorilla/websocket` | 60 | **has a [package](ValidatedModules.md)** | |
| 144 | `golang.org/x/time` | 32 | **has a [package](ValidatedModules.md)** | |
| 143 | `github.com/pkg/errors` | 44 | **has a [package](ValidatedModules.md)** | |
| 140 | `go.opentelemetry.io/otel` | | not read yet | |
| 139 | `github.com/sirupsen/logrus` v1.10.2 | 276 of 277 | **equal**; one test compares the source's path with its folder | `x/sys` |
| 136 | `k8s.io/apimachinery` | | not read yet | |
| 134 | `github.com/klauspost/compress` v1.21.0 | 501,461, none wrong | no wrong value. `flate`, `s2`, `snappy`, `huff0`, `fse`, `gzhttp` **equal**. `zstd` gave 488,806 right answers, then its longest test met its own time limit |  |
| 131 | `go.opentelemetry.io/otel/trace` | | not read yet | |
| 127 | `github.com/fsnotify/fsnotify` v1.10.1 | 147 | **equal**, on Linux | `golang.org/x/sys` |
| 127 | `k8s.io/client-go`  | 1,895 of 1,910 (next release) | runs against a cluster, in [client-go-cs](https://github.com/ritchiecarroll/client-go-cs) with `api` and `apimachinery` |  |
| 126 | `github.com/aws/aws-sdk-go-v2` | | not read yet | |
| 126 | `golang.org/x/mod` v0.44.0 | 10,395 of 10,397 | **equal**; the rest needs go.googlesource.com, which was not reachable |  |
| 125 | `go.opentelemetry.io/otel/sdk` | | not read yet | |
| 124 | `k8s.io/api` | | not read yet | |
| 121 | `github.com/fatih/color` v1.19.0 | 27 | **equal** | `github.com/mattn/go-colorable`, `github.com/mattn/go-isatty`, `golang.org/x/sys` |
| 119 | `google.golang.org/api` | | not read yet | |
| 118 | `github.com/aws/aws-sdk-go-v2/config` | | not read yet | |
| 106 | `github.com/prometheus/client_model` | | not read yet | |
| 104 | `github.com/spf13/viper` v1.21.0 | 136 (next release) | **equal** | `fsnotify`, `mapstructure`, `go-toml`, `afero`, `cast`, `locafero` and two more |
| 101 | `golang.org/x/exp` of 2026-12-21 | 641 of 698 (next release) | **equal** but for `trace`, whose flight recorder needs Go's own execution trace, which go2cs does not have, and some counts of allocations | `golang.org/x/mod`, `golang.org/x/sync`, `golang.org/x/tools` |
| 100 | `github.com/mattn/go-isatty` v0.0.24 | 2 | **equal** | `golang.org/x/sys` |
| 98 | `github.com/go-sql-driver/mysql` | 397 | **has a [package](ValidatedModules.md)** | |
| 98 | `sigs.k8s.io/yaml` v1.6.0 | 3,720 | **equal** | `go.yaml.in/yaml/v2`, `go.yaml.in/yaml/v3` |
| 97 | `go.uber.org/zap` | 786 | **has a [package](ValidatedModules.md)** | |
| 97 | `golang.org/x/tools` | | not read yet | |
| 95 | `github.com/prometheus/common` v0.75.0 | 956 of 957 (next release) | **equal**; one test counts allocations | `client_model`, `protobuf`, `x/net` and some small ones |
| 94 | `github.com/aws/aws-sdk-go-v2/credentials` | | not read yet | |
| 92 | `github.com/golang-jwt/jwt/v5` | 189 | **has a [package](ValidatedModules.md)** | |
| 88 | `github.com/jackc/pgx/v5` v5.14.1 | 1,551 of 1,559 (next release) | what runs without a database is **equal** but for eight tests, not sorted yet; most of its tests ask for a PostgreSQL server | `github.com/jackc/pgpassfile`, `github.com/jackc/pgservicefile`, `github.com/jackc/puddle/v2`, `golang.org/x/sync`, `golang.org/x/text` |
| 84 | `github.com/gorilla/mux` | 320 | **has a [package](ValidatedModules.md)** | |
| 82 | `github.com/aws/aws-sdk-go-v2/service/s3` | | not read yet | |
| 81 | `gopkg.in/yaml.v2` v2.4.0 | 1, around its suite | **equal** |  |
| 80 | `github.com/lib/pq` | 935 | **has a [package](ValidatedModules.md)** | |
| 80 | `k8s.io/utils` | | not read yet | |
| 78 | `modernc.org/sqlite` v1.64.0 |  | runs, in [sqlite-cs](https://github.com/ritchiecarroll/sqlite-cs), which has its tests | `github.com/dustin/go-humanize`, `github.com/google/uuid`, `github.com/remyoudompheng/bigfft`, `golang.org/x/sys`, `modernc.org/libc`, `modernc.org/mathutil`, `modernc.org/memory` |
| 76 | `github.com/dustin/go-humanize` v1.1.0 | 44 | **equal** |  |
| 76 | `github.com/tidwall/gjson` v1.22.2 | 111 of 112 | `GetBytes` stops at a string with an escape; cured after 1.26.12.2, then 112 of 112 | `github.com/tidwall/match`, `github.com/tidwall/pretty` |
| 76 | `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc` | | not read yet | |
| 73 | `github.com/aws/smithy-go` | | not read yet | |
| 72 | `github.com/miekg/dns` v1.1.74 | 416 (next release) | **equal** | `x/net`, `x/sys` |
| 70 | `github.com/onsi/gomega` | | not read yet | |
| 69 | `github.com/hashicorp/golang-lru/v2` v2.0.7 | 37 | **equal** |  |
| 69 | `go.yaml.in/yaml/v3` | 704 | **has a [package](ValidatedModules.md)** | |
| 68 | `github.com/robfig/cron/v3` v3.0.1 | 73 of 75 | **equal**; one test gives a job 2 ms |  |
| 67 | `golang.org/x/image` | | not read yet | |
| 67 | `github.com/golang/protobuf` v1.5.4 | 398 (next release) | **equal** | `google.golang.org/protobuf` |
| 66 | `github.com/Azure/azure-sdk-for-go/sdk/azcore` | | not read yet | |
| 66 | `github.com/gin-gonic/gin` v1.13.0 | 765 (next release) | **equal** | 18 modules, among them `validator`, `quic-go`, `go-yaml`, `go-toml`, `mongo-driver` and `protobuf` |
| 66 | `github.com/mattn/go-sqlite3`  | 110 (next release) | **equal**, with SQLite's own C code beside it; its package is being prepared |  |
| 64 | `github.com/Azure/azure-sdk-for-go/sdk/azidentity` | | not read yet | |
| 64 | `github.com/BurntSushi/toml` | 1,174 | **has a [package](ValidatedModules.md)** | |
| 64 | `cloud.google.com/go/storage` | | not read yet | |
| 64 | `go.opentelemetry.io/otel/sdk/metric` | | not read yet | |
| 63 | `github.com/Masterminds/semver/v3` v3.5.0 | 49 | **equal** |  |
| 62 | `k8s.io/klog/v2` | | not read yet | |
| 61 | `github.com/modelcontextprotocol/go-sdk`  | 1,476 of 1,477 (next release) | **equal** but for one test, about the order in which tests start |  |
| 58 | `github.com/cespare/xxhash/v2` v2.3.0 | 153 of 223 | every hash **equal**; four tests count allocations, one package loads a Go plugin |  |
| 57 | `github.com/redis/go-redis/v9` v9.24.1 | 839 of 843 (next release) | what was read is **equal**; the differences are time limits. Its main package, and all that asks for a Redis server, is not read yet | `github.com/cespare/xxhash/v2`, `github.com/klauspost/cpuid/v2`, `github.com/zeebo/xxh3`, `go.uber.org/atomic`, `golang.org/x/sys` |
| 57 | `github.com/go-viper/mapstructure/v2` v2.6.0 | 1,263 | **equal** |  |
| 57 | `github.com/joho/godotenv` | 43 | **has a [package](ValidatedModules.md)** | |
| 57 | `github.com/olekukonko/tablewriter` v1.1.5 | 419 (next release) | **equal** | `go-runewidth`, `color` and ten small ones |
| 55 | `github.com/creack/pty` v1.1.24 | 10 (next release) | **equal**, on Linux |  |
| 55 | `github.com/hashicorp/go-version` v1.9.0 | 34 | **equal** |  |
| 53 | `github.com/rs/zerolog` v1.35.1 | 780 (next release) | **equal**. With 1.26.12.2 `Caller()` can name [the wrong line](KnownIssues.md#a-log-line-names-the-wrong-place-once-the-program-has-run-for-a-while) after a while | `go-colorable`, `go-isatty`, `x/sys` |
| 51 | `github.com/mattn/go-runewidth` v0.0.34 | 50 | **equal** | `github.com/clipperhouse/uax29/v2` |
| 43 | `github.com/go-chi/chi/v5` v5.5.0 | 382 | **equal** |  |

## What comes first

1. `golang.org/x/sys`, `x/term`, `x/text`, `x/net`, `x/crypto`, in this order. Nearly every larger program reaches them. `x/net` and `x/crypto` need each other,
   and packages may not: `x/net` goes without its `quic`, which few use, and `x/text` without its commands and `message/pipeline`.
2. `google.golang.org/protobuf` after `github.com/google/go-cmp`, then `github.com/golang/protobuf` and `github.com/prometheus/client_model`.
3. The small ones that need nothing or `x/sys` alone: `go-isatty` and `go-colorable`, then `color`; `fsnotify`, `logrus`, `gjson` with `match` and `pretty`,
   `go-humanize`, `golang-lru`, `cron`, `semver`, `mapstructure`, `xxhash`, `go-version`, `chi`, `yaml.v2`.
4. `github.com/mattn/go-sqlite3`, the first with C code in it: its package brings SQLite built for each system. <!-- [How](PLAN-nugetgo-sqlite.md) -->

They follow the release after 1.26.12.2, since that has the cures some of them need.

A package holds what each system needs: Windows on x64, Linux on x64 and Arm64, macOS on Intel and Apple silicon. On Windows Arm64 a program takes the
same files as on x64, as it does for the standard library; the modules' tests have not been run there.
<!-- 2026-12-28 (C2). Use: the GitHub search language:go stars:>500 archived:false, sorted by stars, its first 1,000 projects on this day; the go.mod at the
     root of the default branch; a require line without "// indirect", modules of the project's own repository left out; major versions count as modules of
     their own. Readings: go2cs -recurse -tests -test-action all, linux/amd64, go1.26.12, Release, each module's newest version of the day. A row says "next
     release" where the reading was made with the state for the release after 1.26.12.2 (C1's union ef7fafba03 with J522, J523, J528, J532 and, for zerolog, J540); the others with the
     published 1.26.12.2. "Needs first" is go list -deps over the module's packages without their tests, the parts named as left out taken away. -->
