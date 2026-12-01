# Hunt programs: Controls

The positive control of the P2 generics hunt of 2026-11-30: a program whose C# output differs from Go's by design
(`reflect.TypeOf(1).NumField()` panics in Go with exit 2; the converted program prints 1 and exits 0), run through the
same harness to show the comparison can fail. Base master `4e3850f0b8`, linux/amd64, Debug.

Command, for a program `<name>.go` (each is a single-file `package main`):

```
mkdir <name> && cp <name>.go <name>/main.go && printf 'module go2cs/<name>\n\ngo 1.26\n' > <name>/go.mod
(cd <name> && go build -o gobin . && ./gobin > go.out; echo $?)
go2cs -go2cspath <repo>/src <name> <name>
(cd <name> && dotnet build -c Debug -p:GoTargetOS=linux -p:go2csPath=<repo>/src/ && dotnet bin/Debug/net10.0/<name>.dll > cs.out; echo $?)
cmp <name>/go.out <name>/cs.out
```

MATCH means stdout and the exit code agreed. DIFF gives both exit codes; when they are equal, stdout differed.
COMPILE-FAIL counts the C# errors by code; TRANSPILE-FAIL means go2cs refused the program.

| Program | Exercises | Base `4e3850f0b8` |
|---|---|---|
| [`G99PositiveControl`](G99PositiveControl.go) | a divergence by design, so the harness is shown to compare | DIFF (Go exit 2, C# exit 0), as intended |
