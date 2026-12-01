# Hunt programs: Defer, panic and recover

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
| [`m01_defervalrecvboxed`](m01_defervalrecvboxed.go) | defer of a value method and a pointer method on one local | C1 | COMPILE-FAIL 2 errors |
| [`m08_defernamedint`](m08_defernamedint.go) | defer of methods on named int and string receivers | - | MATCH (2 lines, rc 0) |
| [`m14_boxeddefer`](m14_boxeddefer.go) | a boxed local's value method, deferred and passed to a goroutine | C1 | COMPILE-FAIL 2 errors |
| [`p005_defernamed`](p005_defernamed.go) | defer changing named results | - | MATCH (7 lines, rc 0) |
| [`p006_repanic`](p006_repanic.go) | panic replacing a panic | - | MATCH (8 lines, rc 0) |
| [`p007_recoverhelper`](p007_recoverhelper.go) | recover called from a helper returns nil | - | MATCH (7 lines, rc 2) |
| [`p008_deferargs`](p008_deferargs.go) | defer arguments evaluated at the defer statement, value and pointer receivers | C1 | COMPILE-FAIL 2 errors |
| [`p021_namedresclosure`](p021_namedresclosure.go) | a closure over named results, and a deferred wrap of a named error | - | MATCH (5 lines, rc 0) |
| [`p022_gotodefer`](p022_gotodefer.go) | defer inside a goto loop | - | MATCH (6 lines, rc 0) |
| [`p023_methodrepanic`](p023_methodrepanic.go) | re-panic from a method with named results | - | MATCH (6 lines, rc 0) |
| [`p025_deferrecvmethod`](p025_deferrecvmethod.go) | a deferred method that recovers, on pointer and value receivers | - | MATCH (5 lines, rc 0) |
| [`p028_panicchain`](p028_panicchain.go) | nested panics and recovers | - | MATCH (2 lines, rc 3) |
| [`p033_ifacedefer`](p033_ifacedefer.go) | defer of an interface method | - | MATCH (5 lines, rc 0) |
| [`p041_godefercl`](p041_godefercl.go) | go and defer of closures | - | MATCH (5 lines, rc 0) |
| [`p043_gopanic`](p043_gopanic.go) | a panic in a goroutine recovered there | - | MATCH (1 lines, rc 2) |
| [`p044_repanicexit`](p044_repanicexit.go) | os.Exit in a deferred recover | - | MATCH (2 lines, rc 2) |
| [`p045_goexit`](p045_goexit.go) | runtime.Goexit runs deferred calls | - | MATCH (4 lines, rc 0) |
