# The most used Go modules, and how they do

Which Go modules do people need, and how do they do in C#? This page orders them by use and says for each what its own tests
answer, what stops it, and which other modules it needs as packages first.

**Named by** counts the well-known projects that name the module directly in their `go.mod`: of the 1,000 Go projects on GitHub with the
most stars, 881 have one. **Tests** counts the module's own tests that answer in C# as they do with `go test`, of all that have a verdict in Go.
**Equal** says that every difference that is left is one of the test's own means: a count of allocations, a window of some milliseconds, a
path, a service that was not reachable. It does not say that every program that uses the module was tried.

A module without a package works too: go2cs converts it from its source with your program. A package saves that time.
**(1.26.12.3)** marks a reading with the code of 1.26.12.3, made shortly before that release. **(before the release)** marks two
readings of an earlier state that were not made again. All others are 1.26.12.2's. Linux on amd64 throughout.

| Named by | Module | Tests | How it does | Needs first |
|--:|:--|--:|:--|:--|
| 471 | `github.com/stretchr/testify` | 908 | **has a [package](ValidatedModules.md)** | |
| 345 | `golang.org/x/net` v0.65.0 | 9,863 of 9,939 (1.26.12.3) | **equal** but for two things: a BPF filter on a socket and the control messages of `ipv4` stop with a message. Seven tests count allocated memory | `x/sys`, `x/term`, `x/text`; without its `quic`, which needs `x/crypto` |
| 331 | `golang.org/x/sys` v0.51.0 | 178 of 206 | `execabs` and most of `cpu` and `unix` **equal**; raw socket addresses, a timer descriptor and two ethtool calls stop with a message |  |
| 312 | `golang.org/x/sync` | 27 | **has a [package](ValidatedModules.md)** | |
| 300 | `golang.org/x/crypto` v0.62.0 | 1,031 of 1,032 | **equal**; one test invents a slice of 4 GB | `x/sys`, `x/term`, `x/text`, `x/net` |
| 293 | `github.com/google/uuid` | 54 | **has a [package](ValidatedModules.md)** | |
| 270 | `github.com/spf13/cobra` | 405 | **has a [package](ValidatedModules.md)** | |
| 259 | `golang.org/x/text` v0.45.0 | 46,216 of 46,240 (1.26.12.3) | **equal**; the differences count allocations | none, without `message/pipeline` and the commands |
| 253 | `google.golang.org/protobuf` v1.36.12 | 5,382 of 5,386 (1.26.12.3) | **equal**; one test counts allocations |  |
| 223 | `github.com/prometheus/client_golang` v1.25.0 | 584 (1.26.12.3) | **equal**. With 1.26.12.2 the memory metrics, `go_memstats_*`, [read 0](KnownIssues.md#prometheus-memory-metrics-and-runtime-metrics-read-0); with 1.26.12.3 ten of the 22 have real values | `prometheus/common`, `client_model`, `protobuf`, `perks`, `xxhash`, `compress` and some small ones |
| 220 | `google.golang.org/grpc` | | not read yet | |
| 196 | `github.com/google/go-cmp` | 698 | **has a [package](ValidatedModules.md)** | |
| 187 | `github.com/spf13/pflag` | 177 | **has a [package](ValidatedModules.md)** | |
| 186 | `golang.org/x/term` v0.49.0 | 13 | **equal** | `golang.org/x/sys` |
| 184 | `gopkg.in/yaml.v3` | 1, around its suite | **has a [package](ValidatedModules.md)** | |
| 184 | `golang.org/x/oauth2` v0.38.0 | 271 (1.26.12.3) | **equal** | `cloud.google.com/go/compute/metadata`, for `google` alone |
| 152 | `github.com/gorilla/websocket` | 60 | **has a [package](ValidatedModules.md)** | |
| 144 | `golang.org/x/time` | 32 | **has a [package](ValidatedModules.md)** | |
| 143 | `github.com/pkg/errors` | 44 | **has a [package](ValidatedModules.md)** | |
| 140 | `go.opentelemetry.io/otel` | | not read yet | |
| 139 | `github.com/sirupsen/logrus` v1.10.2 | 276 of 277 | **equal**; one test compares the source's path with its folder | `x/sys` |
| 136 | `k8s.io/apimachinery` v0.37.0 | 11,482 of 11,675 (1.26.12.3) | **equal**; the 193 others stand in `cbor`, where one long test uses up the time for all, and pass without it |  |
| 134 | `github.com/klauspost/compress` v1.21.0 | 501,461, none wrong | no wrong value. `flate`, `s2`, `snappy`, `huff0`, `fse`, `gzhttp` **equal**. `zstd` gave 488,806 right answers, then its longest test met its own time limit |  |
| 131 | `go.opentelemetry.io/otel/trace` | | not read yet | |
| 127 | `github.com/fsnotify/fsnotify` v1.10.1 | 147 | **equal**, on Linux | `golang.org/x/sys` |
| 127 | `k8s.io/client-go`  | 1,895 of 1,910 (before the release) | runs against a cluster, in [client-go-cs](https://github.com/ritchiecarroll/client-go-cs) with `api` and `apimachinery` |  |
| 126 | `github.com/aws/aws-sdk-go-v2` v1.51.3 | 732 (1.26.12.3) | **equal** | `github.com/aws/smithy-go` |
| 126 | `golang.org/x/mod` v0.44.0 | 10,395 of 10,397 | **equal**; the rest needs go.googlesource.com, which was not reachable |  |
| 125 | `go.opentelemetry.io/otel/sdk` | | not read yet | |
| 124 | `k8s.io/api` v0.37.0 | 2,477 (1.26.12.3) | **equal** | `k8s.io/apimachinery` |
| 121 | `github.com/fatih/color` v1.19.0 | 27 | **equal** | `github.com/mattn/go-colorable`, `github.com/mattn/go-isatty`, `golang.org/x/sys` |
| 119 | `google.golang.org/api` | | not read yet | |
| 118 | `github.com/aws/aws-sdk-go-v2/config` | | not read yet | |
| 106 | `github.com/prometheus/client_model` | | not read yet | |
| 104 | `github.com/spf13/viper` v1.21.0 | 136 (1.26.12.3) | **equal** | `fsnotify`, `mapstructure`, `go-toml`, `afero`, `cast`, `locafero` and two more |
| 101 | `golang.org/x/exp` of 2026-12-21 | 657 of 709 (1.26.12.3) | **equal** but for `trace`, whose flight recorder needs Go's own execution trace, which go2cs does not have, and some counts of allocations | `golang.org/x/mod`, `golang.org/x/sync`, `golang.org/x/tools` |
| 100 | `github.com/mattn/go-isatty` v0.0.24 | 2 | **equal** | `golang.org/x/sys` |
| 98 | `github.com/go-sql-driver/mysql` | 397 | **has a [package](ValidatedModules.md)** | |
| 98 | `sigs.k8s.io/yaml` v1.6.0 | 3,720 | **equal** | `go.yaml.in/yaml/v2`, `go.yaml.in/yaml/v3` |
| 97 | `go.uber.org/zap` | 786 | **has a [package](ValidatedModules.md)** | |
| 97 | `golang.org/x/tools` | | not read yet | |
| 95 | `github.com/prometheus/common` v0.75.0 | 958 of 959 (1.26.12.3) | **equal**; one test counts allocations | `client_model`, `protobuf`, `x/net` and some small ones |
| 94 | `github.com/aws/aws-sdk-go-v2/credentials` | | not read yet | |
| 92 | `github.com/golang-jwt/jwt/v5` | 189 | **has a [package](ValidatedModules.md)** | |
| 88 | `github.com/jackc/pgx/v5` v5.14.1 | 2,750 of 2,755 (1.26.12.3) | what runs without a database is **equal** but for a `[][16]byte`, the plain form of a list of UUIDs, which [stops with a message](KnownIssues.md#the-zero-value-of-a-type-parameter-whose-type-argument-is-an-array); three more tests differ in their name alone, which holds the path of a temporary folder. Many ask for a PostgreSQL server, which was not there: they fail in Go and in C# alike | `github.com/jackc/pgpassfile`, `github.com/jackc/pgservicefile`, `github.com/jackc/puddle/v2`, `golang.org/x/sync`, `golang.org/x/text` |
| 84 | `github.com/gorilla/mux` | 320 | **has a [package](ValidatedModules.md)** | |
| 82 | `github.com/aws/aws-sdk-go-v2/service/s3` | | not read yet | |
| 81 | `gopkg.in/yaml.v2` v2.4.0 | 1, around its suite | **equal** |  |
| 80 | `github.com/lib/pq` | 935 | **has a [package](ValidatedModules.md)** | |
| 80 | `k8s.io/utils` of 2026-12-28 | 443 (1.26.12.3) | **equal** |  |
| 78 | `modernc.org/sqlite` v1.64.0 |  | runs, in [sqlite-cs](https://github.com/ritchiecarroll/sqlite-cs), which has its tests | `github.com/dustin/go-humanize`, `github.com/google/uuid`, `github.com/remyoudompheng/bigfft`, `golang.org/x/sys`, `modernc.org/libc`, `modernc.org/mathutil`, `modernc.org/memory` |
| 76 | `github.com/dustin/go-humanize` | 44 | **has a [package](ValidatedModules.md)** | |
| 76 | `github.com/tidwall/gjson` v1.22.2 | 112 (1.26.12.3) | **equal**. With 1.26.12.2 `GetBytes` stops at a string with an escape | `github.com/tidwall/match`, `github.com/tidwall/pretty` |
| 76 | `go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc` | | not read yet | |
| 73 | `github.com/aws/smithy-go` v1.33.1 | 3,220 (1.26.12.3) | **equal** |  |
| 72 | `github.com/miekg/dns` v1.1.74 | 416 (1.26.12.3) | **equal** | `x/net`, `x/sys` |
| 70 | `github.com/onsi/gomega` | | not read yet | |
| 69 | `github.com/hashicorp/golang-lru/v2` | 37 | **has a [package](ValidatedModules.md)** | |
| 69 | `go.yaml.in/yaml/v3` | 704 | **has a [package](ValidatedModules.md)** | |
| 68 | `github.com/robfig/cron/v3` | 73 | **has a [package](ValidatedModules.md)** | |
| 67 | `golang.org/x/image` | | not read yet | |
| 67 | `github.com/golang/protobuf` v1.5.4 | 398 (1.26.12.3) | **equal** | `google.golang.org/protobuf` |
| 66 | `github.com/Azure/azure-sdk-for-go/sdk/azcore` | | not read yet | |
| 66 | `github.com/gin-gonic/gin` v1.13.0 | 765 (1.26.12.3) | **equal**; one test, which nests 10,000 requests, takes minutes where Go takes milliseconds | 18 modules, among them `validator`, `quic-go`, `go-yaml`, `go-toml`, `mongo-driver` and `protobuf` |
| 66 | `github.com/mattn/go-sqlite3`  | 110 (before the release) | **equal**, with SQLite's own C code beside it; its package is being prepared |  |
| 64 | `github.com/Azure/azure-sdk-for-go/sdk/azidentity` | | not read yet | |
| 64 | `github.com/BurntSushi/toml` | 1,174 | **has a [package](ValidatedModules.md)** | |
| 64 | `cloud.google.com/go/storage` | | not read yet | |
| 64 | `go.opentelemetry.io/otel/sdk/metric` | | not read yet | |
| 63 | `github.com/Masterminds/semver/v3` | 49 | **has a [package](ValidatedModules.md)** | |
| 62 | `k8s.io/klog/v2` v2.140.0 | 521 (1.26.12.3) | **equal** |  |
| 61 | `github.com/modelcontextprotocol/go-sdk` v1.9.1 | 2,025 of 2,026 (1.26.12.3) | **equal** but for one test, about the order in which tests start |  |
| 58 | `github.com/cespare/xxhash/v2` | 153 | **has a [package](ValidatedModules.md)** | |
| 57 | `github.com/redis/go-redis/v9` v9.24.1 | 1,139 of 1,143 (1.26.12.3) | **equal**; two of the four tests are a time limit, and two ask whether the garbage collector took an object, [which a converted test function keeps](KnownIssues.md#converted-tests-that-check-collection); built with `-test-optimize` they pass. Many ask for a Redis server, which was not there: they fail in Go and in C# alike | `github.com/cespare/xxhash/v2`, `github.com/klauspost/cpuid/v2`, `github.com/zeebo/xxh3`, `go.uber.org/atomic`, `golang.org/x/sys` |
| 57 | `github.com/go-viper/mapstructure/v2` | 1,263 | **has a [package](ValidatedModules.md)** | |
| 57 | `github.com/joho/godotenv` | 43 | **has a [package](ValidatedModules.md)** | |
| 57 | `github.com/olekukonko/tablewriter` v1.1.5 | 419 (1.26.12.3) | **equal** | `go-runewidth`, `color` and ten small ones |
| 55 | `github.com/creack/pty` v1.1.24 | 10 (1.26.12.3) | **equal**, on Linux |  |
| 55 | `github.com/hashicorp/go-version` | 34 | **has a [package](ValidatedModules.md)** | |
| 53 | `github.com/rs/zerolog` v1.35.1 | 780 (1.26.12.3) | **equal**. With 1.26.12.2 `Caller()` can name [the wrong line](KnownIssues.md#a-log-line-names-the-wrong-place-once-the-program-has-run-for-a-while) after a while | `go-colorable`, `go-isatty`, `x/sys` |
| 51 | `github.com/mattn/go-runewidth` v0.0.34 | 50 | **equal** | `github.com/clipperhouse/uax29/v2` |
| 43 | `github.com/go-chi/chi/v5` | 382 | **has a [package](ValidatedModules.md)** | |

## What comes next

Thirty-four modules have a package now. These follow with the next go2cs release:

1. `golang.org/x/sys`, `x/term`, `x/net`, `x/crypto`, `go-isatty`, `go-colorable`, `color`, `fsnotify` and `logrus`. They are tested, and wait for
   one thing: with 1.26.12.3 a program does not build against a package of `x/sys`, because the package does not say which of its structs
   hold their arrays in place. Converted from source with your program they work today. `x/net` goes without its `quic`, which few use.
2. `golang.org/x/text`, without its commands and `message/pipeline`, and `google.golang.org/protobuf`.
3. `github.com/mattn/go-sqlite3`, the first with C code in it: its package brings SQLite built for each system. <!-- [How](PLAN-nugetgo-sqlite.md) -->

After them `github.com/golang/protobuf`, `github.com/prometheus/client_model`, `gjson` with `match` and `pretty`, and `yaml.v2`.

A package holds what each system needs: Windows on x64, Linux on x64 and Arm64, macOS on Intel and Apple silicon. On Windows Arm64 a program takes the
same files as on x64, as it does for the standard library; the modules' tests have not been run there.
<!-- 2027-01-02 (C2). The nine packages of January 2, and nine rows read again or first with the published 1.26.12.3, linux/amd64, Release, as below.
     apimachinery: P5 ran cbor without TestFuzzCollectionsEncoding, 193 rows pass in 5.5 s. In strategicpatch one test's name lists the keys of a map, in
     another order in C#, and is counted by its cases; managedfields fails in Go's own run from the module cache, and is not counted. -->
<!-- 2026-12-28 (C2). Use: the GitHub search language:go stars:>500 archived:false, sorted by stars, its first 1,000 projects on this day; the go.mod at the
     root of the default branch; a require line without "// indirect", modules of the project's own repository left out; major versions count as modules of
     their own. Readings: go2cs -recurse -tests -test-action all, linux/amd64, go1.26.12, Release, each module's newest version of the day. A row says
     "(1.26.12.3)" where C1 read the module again on the candidate 8b59e721cb, 2026-12-30, Release, beside go test on the same machine, each test and
     subtest of every package counted; the others with the published 1.26.12.2. gin with two numbers changed in its tests, for Go and C# alike: TestRunQUIC
     waits 3 s and not 5 ms before its second server, and TestEngineHandleContextManyReEntries nests 1,000 requests and not 10,000 (J620). go-redis'
     internal/pool with -test-optimize: 300 of 300. client-go and go-sqlite3 were read some days before, on C1's rehearsals. "Needs first" is go list -deps over the module's packages without their tests, the parts named as left out taken away. -->
