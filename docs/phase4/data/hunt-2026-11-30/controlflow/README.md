# Hunt programs: Control flow, loops and closures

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
| [`p001_labels`](p001_labels.go) | labeled break and continue out of nested loops | - | MATCH (21 lines, rc 0) |
| [`p002_selectbreak`](p002_selectbreak.go) | break out of select inside for | - | MATCH (24 lines, rc 0) |
| [`p003_goto`](p003_goto.go) | goto forward, backward and out of blocks | - | MATCH (13 lines, rc 0) |
| [`p004_fallthrough`](p004_fallthrough.go) | fallthrough, into and from default | - | MATCH (19 lines, rc 0) |
| [`p009_loopvar`](p009_loopvar.go) | closures over loop variables (1.22 semantics) | - | MATCH (10 lines, rc 0) |
| [`p010_rangeint`](p010_rangeint.go) | range over int | - | MATCH (10 lines, rc 0) |
| [`p011_rangefunc`](p011_rangefunc.go) | range over func (Seq, Seq2, early break) | - | MATCH (27 lines, rc 0) |
| [`p012_rangestring`](p012_rangestring.go) | range over string with invalid UTF-8 | - | MATCH (8 lines, rc 0) |
| [`p013_rangearr`](p013_rangearr.go) | range over array and pointer to array | - | MATCH (10 lines, rc 0) |
| [`p014_rangechan`](p014_rangechan.go) | range over channel | - | MATCH (8 lines, rc 0) |
| [`p024_rangefuncselect`](p024_rangefuncselect.go) | select inside a range-func body | - | MATCH (9 lines, rc 0) |
| [`p026_rangefuncclosure`](p026_rangefuncclosure.go) | closures inside range-func bodies | - | MATCH (6 lines, rc 0) |
| [`p027_typeswitch`](p027_typeswitch.go) | type switches | - | MATCH (9 lines, rc 2) |
| [`p032_rangecopy`](p032_rangecopy.go) | range copies the array it ranges over | - | MATCH (6 lines, rc 0) |
| [`p034_recclosure`](p034_recclosure.go) | recursive closures | - | MATCH (5 lines, rc 0) |
| [`p035_forloopvar`](p035_forloopvar.go) | &i per iteration in a three-clause for | - | MATCH (6 lines, rc 0) |
| [`p036_selectlabel`](p036_selectlabel.go) | labels across select and switch | - | MATCH (8 lines, rc 0) |
