# Hunt programs: Package initialization

Go programs from the P5 pre-freeze hunt of 2026-11-30, kept as regression cover. Each was built with `go build` and run,
then converted by go2cs at master `4e3850f0b8`, built at Release for linux/amd64 and run; stdout and the exit code were
compared. The base column is that comparison. A finding id names the hunt report entry (W1 to W5, C1); `-` is a shape
that matched and is kept as cover.

Command, for a program `<name>` (a single `<name>.go`, or a directory holding `go.mod` and its packages):

```
go run <name>.go > go.out; echo $?            # or: (cd <name> && go run .)
go2cs -go2cspath <repo>/src <dir holding the program> <out>
(cd <out> && dotnet build -c Release -p:GoTargetOS=linux -p:go2csPath=<repo>/src/ && ./bin/Release/net10.0/<name> > cs.out; echo $?)
cmp go.out <out>/cs.out
```

A single-file program needs a `go.mod` beside it before go2cs converts it (`module <name>`, `go 1.26`).

| Program | Exercises | Finding | Base `4e3850f0b8` |
|---|---|---|---|
| [`m04_initorder1`](m04_initorder1.go) | initializers with side effects across dependencies (A reads B) | W2 | DIFF go rc=0 cs rc=0 |
| [`m05_varbeforeinit`](m05_varbeforeinit.go) | a package var initializer runs before init and before main | W1 | DIFF go rc=0 cs rc=0 |
| [`m06_blankvarreg`](m06_blankvarreg.go) | `var _ = register(..)` runs at package initialization | W1 | DIFF go rc=0 cs rc=0 |
| [`m07_subblankvar`](m07_subblankvar/) | an imported package's `var _ = mk(..)` runs though nothing reads it | W1 | DIFF go rc=0 cs rc=0 |
| [`m10_flagvar`](m10_flagvar.go) | `var verbose = flag.Bool(..)` registers before flag.Parse | W1 | DIFF go rc=0 cs rc=2 |
| [`m11_flagparse`](m11_flagparse.go) | flag registered in init, parsed in main (control) | - | MATCH (1 lines, rc 0) |
| [`m15_initpanic`](m15_initpanic.go) | a panic in init | - | MATCH (0 lines, rc 2) |
| [`m16_varpanic`](m16_varpanic.go) | a panic in a package var initializer | - | MATCH (0 lines, rc 2) |
| [`m17_vargoroutine`](m17_vargoroutine.go) | an initializer starts a goroutine that calls back into the package (hangs; Known issue) | W1 | DIFF go rc=0 cs rc=124 |
| [`m17w_initfunc`](m17w_initfunc.go) | m17's shape moved into an init function (the Known-issue workaround) | W1 | not run at base (written on the seat branch, where it matches) |
| [`m18_initgoroutine`](m18_initgoroutine.go) | init starts a goroutine that calls a package function and waits | W1 | DIFF go rc=0 cs rc=124 |
| [`m19_initgofunc`](m19_initgofunc.go) | init starts a goroutine running a package function and waits | W1 | DIFF go rc=0 cs rc=124 |
| [`m20_initgoclosure`](m20_initgoclosure.go) | init starts a goroutine running a closure and waits | - | MATCH (2 lines, rc 0) |
| [`m21_initgotype`](m21_initgotype.go) | a goroutine started by init builds values of the package's types | - | MATCH (2 lines, rc 0) |
| [`p018_initorder`](p018_initorder/) | initializer order across three files | W2 | DIFF go rc=0 cs rc=0 |
| [`p019_pkginit`](p019_pkginit/) | var and init order across an imported package and main | W1 | DIFF go rc=0 cs rc=0 |
| [`p031_initfuncdep`](p031_initfuncdep.go) | an initializer that calls a function reading a later var | - | MATCH (2 lines, rc 0) |

W1 and W2 are fixed on `claude/p5-package-var-init`, guarded there by the `PackageVar*` behavioral rows.
`m17_vargoroutine` (an initializer whose goroutine calls back into the package) still hangs there and is a Known issue;
`m17w_initfunc` is its workaround, the same work moved into an init function, and matches.
