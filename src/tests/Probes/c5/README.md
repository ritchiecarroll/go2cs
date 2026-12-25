# C5's probe programs

Programs lane C5 (the new-user tester) wrote for release 1.26.12.1, beside the behavioral rows. Each prints what it finds, so one run in
Go and one in C# show a difference. They hold no expected output: Go beside them is the reference. Everything was written by hand
or by the generators here; Go's own test programs and other projects' code are not among them.

| Folder | What | How many |
|---|---|---|
| `libraries/` | One program for each well-known library, or a few that go together, using what a newcomer reaches for first | 56 programs |
| `small/` | One question each: the shapes behind the cures of this release and their neighbors, and longer programs (an interpreter, a parser, a bank, an event queue) | 472 programs |
| `generators/closures.py` | A variable that changes while a closure, a `defer`, a goroutine or a method value holds it | 126 programs with 117,335 functions |
| `generators/csharp-shapes.py` | Types a C# programmer writes with the attribute GoType, in each place they can stand | 15 shapes in 6 places |

## Run them

```bash
GO2CS_SRC=<checkout>/src ./run.sh small/tk4 libraries/lua   # against the library of a checkout
GoStdLibVersion=1.26.12.1 ./run.sh small/*                  # against the packages on nuget.org
```

`run.sh` converts a case, builds it, runs it, and compares standard output and the exit code with Go's. It prints a line for each:
`SAME`, `DIFF`, `BUILD`, `CONV` (refused, with the diagnostic) or `GO`. Its head names the variables. A case takes 10 to 20 seconds,
a library up to five minutes the first time. A build that says a package is missing although its source has it may have run in an MSBuild
process left from a build with another NuGet configuration: set `MSBUILDDISABLENODEREUSE=1`.

The closures:

```bash
python3 generators/closures.py <folder>      # all; or: closures.py <folder> struct_param slice_end
./run.sh <folder>/struct_param
```

Neither generator uses random numbers, so there is no seed: the same call writes the same files. `closures.skip` lists the 32 cells
that Go refuses to compile. `csharp-shapes.py 1.26.11.1 1.26.12.1` prints a line for each shape with a column for each version.

## What is known to differ

Every program printed the same in three runs of Go 1.26.12 on linux/amd64, December 25, 2026. In C#:

- `libraries/badger` panics, `cannot read native memory as skl.node`: its store keeps Go structs in raw memory (docs/KnownIssues.md).
- `libraries/goja` is refused, GO2CS2021, and `libraries/cli` (urfave/cli v3), GO2CS2013, when last run on December 24. `libraries/cli2` is version 2.
- `libraries/gonum` needs `-tags safe,purego,noasm`, which `run.sh` does not pass.
- `small/ml`, `small/lg`, `small/mathexp`: the last bits of `math` are the processor's. On arm64 Go fuses operations and .NET does not.
- `small/j0102`, `jg`, `jr`, `js1`, `pb1` and `t1` use a module, so Go downloads it the first time.
- The small programs were each run when their question was open, over several days, not all together at one commit. A
  difference in one of them can be a known issue; docs/KnownIssues.md comes first.

## Not in here

- **The big programs** (gh, goreleaser, glow, dive, croc, hey, age, yq, mkcert): other projects' code. Clone one, then
  `go2cs -recurse=nuget . <folder>`, build, and run it beside Go's binary with the same arguments.
- **The standard library's own tests** beside a cure: `go2cs -tests -test-action all <GOROOT>/src/<package> src/core/<package>`.
