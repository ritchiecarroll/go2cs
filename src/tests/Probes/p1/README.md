# P1's probe programs

Programs that P1 wrote by hand to find faults or to compare a cure with Go, and the scripts that drive two servers beside
Go's. There is no generator of random programs here, so there are no seeds. All of it ran on linux/amd64 only.

These are the programs written after 16:14Z on 2026-12-24. The earlier ones were lost with their machine; the faults they
found have their rows in the behavioral suite.

## programs: 16 programs, one module each

`run.sh NAME...` converts one, builds it, runs it and compares its output with `go run .`:

    GO2CS=/path/to/go2cs GO2CS_SRC=/path/to/checkout/src ./run.sh rgx tee

Without `GO2CS_SRC` it takes the packages: set `GO2CS_VERSION` and `NUGET_CONFIG`. The table is the reading at
1e78772c53 on 2026-12-25 (`w2`: an earlier commit of the day before).

| Program | Shape | Beside Go |
|---|---|---|
| `mini` | bbolt, zerolog, hclog, backoff, and `testing.Testing()` in a program | equal |
| `arg` | Azure's armresourcegraph client over a transport of its own | equal; did not build before the struct conversion's cure |
| `wz` | wazergo's fixed memory over wazero | equal |
| `dt` | a conversion between a type parameter over struct types and a named struct | equal |
| `al` | the same with an array in the struct: both must not share it | was wrong ("9 9" for Go's "1 9") until rows 519 and 528 |
| `k1`, `k2`, `k3` | types and func types named like C# keywords (`do`, `lock`, `as`, `is`) | equal |
| `errd` | a package in a directory named `error` | equal; 1.26.11.1 does not build it (CS0118) |
| `rgx`, `rgv` | `[T error]` given a pointer, the body returns it or calls `Error` | does not build (CS0311), a Known issue; 1.26.11.1 the same |
| `tes` | the same, and through a library | does not build (CS0311) |
| `ast` | `errors.AsType`, and the constraint under a name, `interface{ error }` | equal |
| `tee` | the lookup helpers `As`, `Find` and `Is` with `[T error]`, here and in a library | equal |
| `tew` | the two workarounds of the Known issue | equal |
| `w2` | a package's own test: `testing.Testing()`, `testing.Init()` and flags before TestMain | run it with `go2cs -tests -test-action all`, not with `run.sh` |

## servers: a converted server beside Go's

- `etcd`: main.go starts etcd's server v3.7.5. `python3 req.py OUT -- COMMAND` starts it, sends 33 requests over its JSON
  gateway and writes the answers and the 185 metric names to OUT. Use the same port for both runs (another port, `EP=`, changes the
  cluster's ids). Known to differ: the spaces that protobuf puts into JSON follow a hash of the binary; remove them from both files
  with `sed -E 's/([,:]) (["{])/\1\2/g'`.
- `traefik`: `python3 cmp.py OUT -- COMMAND` starts traefik v3.7.16 with dyn.yml between two small backends, sends its requests
  (routers, middlewares, load balancing, the API, the metric names) and writes the answers to OUT. Convert `cmd/traefik` of
  traefik's own repository at that tag. Read on 2026-12-25 with the converter of 4adb592cc8: 36 requests, 1,613 lines, equal to Go.
  wazero's `cpuid` is in assembly, so the program needs `wazero-cpuid_impl.cs.txt` as `cpuid_impl.cs` in the output's folder of
  wazero/internal/platform; lego's DNS provider rage4 is the shape of `rgx` and needs a hand too. Known to differ: the start date,
  which the script replaces, and the order of the log's last lines.

## large: building a program of 2,000 packages on 16 GB

traefik has 2,384 packages, and `dotnet build` of all of them at once is killed for memory there. Convert it with nothing beside it
(it holds 9.4 GB near its end), restore the generated solution, then:

    python3 large/order.py ROOT && python3 large/build.py ROOT
    cd ROOT; DOTNET_gcServer=0 DOTNET_GCConserveMemory=6 MSBUILDDISABLENODEREUSE=1 dotnet msbuild build.proj -m:2 -p:Configuration=Debug

A stopped build goes on from there: run order.py again. The last 164 projects of traefik took ten minutes and 9 GB this way. The
whole of it was not built from nothing with this script. Build aws-sdk-go-v2's `service/ec2` (20 MB of C#) first and alone, with
`-p:UseSharedCompilation=false`; it takes about 20 minutes. `nocopy.targets`, imported at the end of ROOT's Directory.Build.targets
for every project that is not an Exe, keeps each library from copying all its references; without it the disk fills.

## census: which sites a change reaches

`structcast_census_test.go.txt` is a test for `src/go2cs` that loads packages through go/types and prints each site of a shape
(here the conversions between a type parameter and a named struct). Copy it there under a name ending in `_test.go`, set `ZZ_OS`,
`ZZ_P`, `ZZ_DIR` and, for tests too, `ZZ_TESTS`, and run it. It reads the whole standard library in seconds. Do not commit the copy.
