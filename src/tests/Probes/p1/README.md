# P1's probe programs

Programs that P1 wrote by hand to find faults or to compare a cure with Go, and the scripts that drive two servers beside
Go's. There is no generator of random programs here, so there are no seeds. All of it ran on linux/amd64 only.

These are the programs written after 16:14Z on 2026-12-24. The earlier ones were lost with their machine; the faults they
found have their rows in the behavioral suite.

## programs: 22 programs, one module each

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
| `pan` | panics out of deep calls, panics again in a deferred call, one struct embedded by two names, run-time errors | equal at 90b6bccf64, from its packages |
| `dep` | `reflect.DeepEqual` of pointers: into an array or slice whose element holds a function or NaN, and beside it | equal at 90b6bccf64; 1.26.11.1 and 1e78772c53 answer false for a pointer compared with itself |
| `rsn` | raft's Snapshot, `proto.Clone` and DeepEqual | equal at 90b6bccf64 |
| `ptyp` | creack/pty: a command on a pseudo-terminal, with and without `Setctty` | `Setctty` is refused, as in 1.26.11.1; the rest equal at 90b6bccf64 |
| `spa` | the fields of `syscall.SysProcAttr`, one at a time (run it as root) | `Setpgid` and `Setsid` equal, the other six refused by name |
| `sock` | a module whose test leaves a unix socket in its folder | run it with `own-tests.sh`: both packages stop with "staging module ... failed"; without `a/a_test.go` both are right |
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

## own-tests.sh: a module's own tests

`own-tests.sh NAME MODULEDIR` converts a module with its tests, runs them, and compares the verdicts with `go test`. To run one
converted test host again by hand, start it in the package's source folder with `GO2CS_MODULE_ROOT` set to the module's folder and
Go's flags (`-test.v -test.run NAME -test.count N`).

Read at 90b6bccf64 on 2026-12-25, linux/amd64:

| Module | Result |
|---|---|
| go.etcd.io/raft/v3 v3.7.0 | six packages; only `TestNodeProposeWaitDropped` fails, a 100 ms limit missed at the first run, met at the next four |
| go.etcd.io/etcd/api/v3 v3.7.5 | 8 tests in 3 packages, all validated |
| go.etcd.io/etcd/client/pkg/v3 v3.7.5 | 113 tests validated, read at 1e78772c53, not repeated |
| go.etcd.io/etcd/pkg/v3 v3.7.5 | all pass but `expect` (it needs a pseudo-terminal: `SysProcAttr.Setctty` is refused) and one time limit in `proxy` at its first run |

etcd's `proxy` tests with TLS need `tests/fixtures` of etcd's repository, which the module does not carry: Go's own run then hangs
until its time limit and leaves unix sockets in the folder. Delete these before the next run: a socket in the module stops the
converted test host with "staging module ... failed".

## large: building a program of 2,000 packages on 16 GB

traefik has 2,384 packages, and `dotnet build` of all of them at once is killed for memory there. Convert it with nothing beside it
(it holds 9.4 GB near its end), restore the generated solution, then:

    python3 large/order.py ROOT && python3 large/build.py ROOT
    cd ROOT; DOTNET_gcServer=0 DOTNET_GCConserveMemory=6 MSBUILDDISABLENODEREUSE=1 dotnet msbuild build.proj -m:2 -p:Configuration=Debug

A stopped build goes on from there: run order.py again. The last 164 projects of traefik took ten minutes and 9 GB this way. The
whole of it was not built from nothing with this script. Build aws-sdk-go-v2's `service/ec2` (20 MB of C#) first and alone, with
`-p:UseSharedCompilation=false`; it takes about 20 minutes. `nocopy.targets`, imported at the end of ROOT's Directory.Build.targets
for every project that is not an Exe, keeps each library from copying all its references; without it the disk fills.
The copies are hard links: change a file in one output folder and every other one has the change too.

## census: which sites a change reaches

`structcast_census_test.go.txt` is a test for `src/go2cs` that loads packages through go/types and prints each site of a shape
(here the conversions between a type parameter and a named struct). Copy it there under a name ending in `_test.go`, set `ZZ_OS`,
`ZZ_P`, `ZZ_DIR` and, for tests too, `ZZ_TESTS`, and run it. It reads the whole standard library in seconds. Do not commit the copy.
