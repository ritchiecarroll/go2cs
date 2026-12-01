# Hunt programs: Names and shadowing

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
| [`p017_shadow`](p017_shadow.go) | shadowing in blocks, if/switch init and named results | - | MATCH (15 lines, rc 0) |
| [`p037_builtinshadow`](p037_builtinshadow.go) | shadowed builtin names | - | MATCH (9 lines, rc 0) |
| [`p038_cskeywords`](p038_cskeywords.go) | Go names that are C# keywords | - | MATCH (5 lines, rc 0) |
| [`p039_pkgshadow`](p039_pkgshadow.go) | a local shadowing an imported package name | - | MATCH (10 lines, rc 0) |
