# Hunt programs: Method values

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
| [`m02_namedmv`](m02_namedmv.go) | method value on a named basic and a named array receiver, assigned | W3, W4 | DIFF go rc=0 cs rc=0 |
| [`m03_namedmvctx`](m03_namedmvctx.go) | named method values passed, returned and deferred | W4 | COMPILE-FAIL 2 errors |
| [`m09_gonamedint`](m09_gonamedint.go) | `go n.send(ch)` with a named int receiver reassigned after the go | W3 | DIFF go rc=0 cs rc=0 |
| [`m12_embedptrmv`](m12_embedptrmv.go) | promoted value method through an embedded pointer | W5 | DIFF go rc=0 cs rc=0 |
| [`m13_ptrpromotedmv`](m13_ptrpromotedmv.go) | promoted value method bound through a pointer to the outer struct | W5 | DIFF go rc=0 cs rc=0 |
| [`p015_methodvals`](p015_methodvals.go) | method values on value, pointer and named receivers | W3 | DIFF go rc=0 cs rc=0 |
| [`p020_gomethodval`](p020_gomethodval.go) | method values in go statements | W3 | DIFF go rc=0 cs rc=0 |
| [`p029_mvnearmiss`](p029_mvnearmiss.go) | near misses of W3: named float and bool, var-decl and boxed forms | W3 | DIFF go rc=0 cs rc=0 |
| [`p030_fieldmv`](p030_fieldmv.go) | method values of struct fields, array elements and slice elements | - | MATCH (3 lines, rc 0) |
| [`p040_embedptrmv`](p040_embedptrmv.go) | more embedded-pointer promoted method values | W5 | DIFF go rc=0 cs rc=0 |
| [`p042_promotedmv2`](p042_promotedmv2.go) | promoted method values two levels deep | W5 | DIFF go rc=0 cs rc=0 |
| [`p046_namedrefmv`](p046_namedrefmv.go) | method values on named func, map, chan and pointer types | - | MATCH (3 lines, rc 0) |
