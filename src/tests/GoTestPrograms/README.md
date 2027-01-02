# Go's own test programs, converted by go2cs

Go's repository has a folder of test programs, `test`. `run.py` takes every one that Go's own test runner builds and runs as it
stands, `// run` and `// rundir`, in all subfolders: 1,168 programs in Go 1.26.12. It builds and runs each with Go,
converts it, builds and runs the C#, and compares the exit status and what both print. Go's sources are not kept here. They come from
the Go installation.

`states.tsv` holds one state for each program:

- **go**: as in Go.
- **known**: a difference in go2cs, with its entry in [Known issues](../../../docs/KnownIssues.md), its number, or its cause, and how it shows.
- **out**: out of scope, with the reason. The program tests Go's own compiler, linker or runtime, and not what the language
  promises. The programs that need cgo or the race detector are here too, since this run uses neither.

The run fails when a program is not in its state, for better or worse. So a cure changes the line of each program it clears, in
the same commit.

Build the converter and run everything, in PowerShell from the root of a clean checkout:

```powershell
go build -C src/go2cs -o "$env:TEMP\go2cs-programs\go2cs.exe" .
python src/tests/GoTestPrograms/run.py --converter "$env:TEMP\go2cs-programs\go2cs.exe" --tree . --out "$env:TEMP\go2cs-programs"
```

Name programs or folders at the end to run only those, `typeparam/nested ken`. `--shard 2/4` takes a quarter, for machines that share the
work. A run that was stopped goes on where it stopped when it starts again with the same `--out`. `run.py --help` has the rest.

The whole folder takes about 45 minutes on 12 cores with Windows, and about 10 GB of disk beside what the build of the standard library leaves in the
checkout.

Not taken: the programs that Go's runner only compiles, or whose error messages it checks, and the 39 that it runs in
another way (`// runoutput`, `// runindir`, `// buildrun`, `// buildrundir`).
