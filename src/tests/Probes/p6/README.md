# P6's programs: Go programs as native executables, compared with Go

Six programs, none generated at random, so there are no seeds. Each is converted, published with Native AOT
(`-p:PublishAot=true`) and compared with the same source built by Go. They were run on linux/amd64 for go2cs 1.26.12.1 with
go1.26.12 and .NET SDK 10.0.404.

| Program | What it reaches | Cases, and how they are compared |
|---|---|---|
| `colordemo` | the program of docs/ConvertingAModule.md, over fatih/color | 2: standard output to a file and on a terminal |
| `gen2` | json, gob, xml and reflect.New over types that only a generic function names; a second package with generic decoders | 26 lines, each a decode; a panic is caught and printed as its line |
| `gojq` v0.12.21 | parser, big numbers, regular expressions, dates, YAML | 945 cases of its own `cli/test.yaml`: exit code, output and error output |
| `esbuild` v0.28.2 | a large program with many goroutines: parser, bundler, minifier, source maps, CSS | 12 runs over `esbuild/web` (own TypeScript, React, Svelte, three.js, RxJS): every written file and message, 37 files |
| `age` v1.4.0 | cryptography, ssh keys, plugins as processes, a pseudo-terminal | its own 18 test scripts, run against the program |
| `caddyc` | caddy v2.11.9's command over its core, 137 packages | 7 command lines, then `caddy run` with 13 requests to the admin interface: status, headers, bodies and the log |

## Running them

`WORK` is an empty folder, `GO2CS` the converter, `VERSION` the version of the packages, `FEED` a folder with the packages when they
are not on nuget.org.

```bash
WORK=... ./setup.sh                                    # sources, the Go builds, the npm packages (needs go, git, npm, python3 with yaml)
WORK=... ./compare.sh gojq "$WORK/go/gojq"             # control: Go against itself, must be equal
WORK=... ./compare.sh gojq /bin/false                  # control: must differ
WORK=... GO2CS=... VERSION=... FEED=... ./native.sh gojq    # convert and publish
WORK=... ./compare.sh gojq                             # the native program against Go
```

Any program can be given to `compare.sh`, so a build for the JIT is compared in the same way.

Time and memory of one native compile on 4 cores with 16 GB: `gojq` 12 minutes and 5 GB; `esbuild` 52 minutes with 8 GB of swap;
`caddyc`
did not finish there: after 70 minutes the compiler held 21 GB and swapped, and it was stopped at 1 h 54 min. It needs a machine
with 32 GB or more; its comparison was made with a build for the JIT. `native.sh` sets .NET's smaller collector, which lowers the
peak. Publish one at a time. `DOTNET_GCHeapHardLimit` (hexadecimal) lets the compiler use the swap.

## What is known to differ, and why

- `gen2`, 1.26.12.1: decodes in generic code stop by name when published natively (Known issues, a cure is on
  `claude/p6-escape-registry-2`: with it 22 of 26 are equal, and the four left are generic functions of another package that
  make a slice over their own type parameter). Under the JIT all 26 are equal.
- `age`: script `pqc` fails now and then, with Go's own program too, when the machine is busy: age prints "waiting on batchpass
  plugin..." after a few seconds. Run it again on a quiet machine.
- `caddyc`: `build-info` lacks three lines (`-buildmode`, `-compiler`, `GOAMD64`). The first change of the configuration may answer
  with or without `Connection: close`; that is a matter of timing in caddy.
- `compare.sh` for `gojq` counts one case as equal for `/bin/false`: the case expects exit code 1 and no output.
- The clock and the ports are taken out of caddy's log and answers before they are compared.
- A program must come from `-recurse` or from the packages. A project under src/tests does not get go2cs's own publish settings
  (golib/buildTransitive/go.lib.aot.targets), and the native compiler then does not finish.
