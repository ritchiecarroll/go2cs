# Programs that are compared with Go

`run.py` takes a Go program, runs it with Go, converts it, builds the C#, runs that, and compares the two: the exit code, the standard
output, and the standard error up to the first goroutine trace. No conversion and no output is stored, which is the difference to
`src/tests/Behavioral`. Two sources of programs are read:

- **`gotest`**: the programs of Go's own `test` folder that Go's runner builds and runs, 1,168 of them. They start in that folder and with the
  settings that Go's runner gives them. Go's sources are not kept here: the runner fetches them from the release's archive, or takes them
  from `--tests FOLDER`.
- **`random`**: what the generators in `generators/` write. Each has fixed seeds, three or a few more, and `--seed N` runs all of them at another one.
  The same seed always writes the same program.

## Run

It needs Python 3.9 or later with its standard library alone, Go and .NET on the path, and stops by name when one is missing. `go` has to
be the release that the library is converted from. Build the converter first, from the commit under test.

```bash
cd src/go2cs && go build -o go2cs-programs . && cd ../..
```

```bash
python3 src/tests/GoPrograms/run.py --converter src/go2cs/go2cs-programs --tree . --work WORK
```

`WORK` is an empty folder outside the repository. A run that was stopped goes on from there when it is started again. The library's
packages are built on the way, which takes 20 to 30 minutes on a cold tree.

| Option | What it does |
|---|---|
| a name, or the beginning of one | reads only these: `gotest/typeparam/cons`, `gotest/chan`, `random/swaps`, `random/swaps/2` |
| `--shard I/N` | reads the programs whose name falls to part I of N; a new program moves no other to another part |
| `--seed N` | runs the generators at this seed; can be given more than once |
| `--packages VERSION` | takes the library from NuGet instead of `--tree`; `--feed FOLDER` when the packages are not on nuget.org |
| `--mn` | runs the C# on the scheduler (`GO2CS_MN=1`) |
| `--beside VERSION --beside-converter FILE` | reads what does not equal Go with an older release too, and names what is right there and not here |
| `--write` | writes what it read into `known.tsv` and `masked.tsv` |

## What is green and what is red

A program is green when it equals Go, or when it differs in the way its line in `known.tsv` says. All else is red, and the exit code is 1:

- a program that differs and has no line, or a line without a reason;
- a program that is **worse** than its line: another state, more lines, another first line;
- a program that is **better** than its line, so that the list never says something that is no longer so. Take the line out;
- a mask that explains another number of lines than `masked.tsv` says;
- a line in a list for a program that there is not (only in a run without names);
- a program that did not end in its time: it is `not-measured`, and no difference;
- a `gotest` folder with another number of programs than the runner knows for the release.

What is red is read a second time, alone, before it counts, since a busy machine is no difference. Two programs of the runner's own are in every
shard: one prints another line in C# and has to read as different, and one has a broken C# file and must not build. If either reads as
anything else, the run is red whatever the others say.

| State | Meaning |
|---|---|
| `equal` | as Go |
| `differs` | the same exit code, another output |
| `exits` | another exit code |
| `no-build` | the C# does not build; the detail has the codes of the errors |
| `refused` | the converter stops, or names what it does not convert |
| `not-measured` | a time limit |
| `no-go` | Go does not build it, or it does not end in Go. At `--seed` it is left out: a generator can write what Go refuses |
| `unstable` | two runs of Go print another number of lines |

At `094c687c2f`, linux/amd64: 1,090 of the 1,144 programs of `gotest` that can be read equal Go, and 99 of the 119 random ones.

The report also counts the programs that end with an error in Go itself: that C# ends the same way says less there.

## The lists

- **`known.tsv`**: a line for each program that does not equal Go: its state, how many lines differ, the first of them, and the reason. A `#`
  in a detail stands for a number that is another one in each run, and a lone `*` for anything. To add one: run with `--write`, then replace the `?`
  by a reason that a reader can check: an entry of Known issues, a J number, or what the program asks for that the language does not promise.
- **`skipped.tsv`**: the 24 programs that cannot be read, with the reason: they need cgo, the race detector, an experiment or another system, Go
  builds no program from them, or their C# takes over an hour to build.
- **`masks.tsv`**: differences with one reason in many programs. A mask names a text in the C# line and what Go may have in its place, and
  nothing else in that line may differ.
- **`masked.tsv`**: how many lines each mask explains in each program at its fixed seeds. A count that changes is red, so a new fault cannot
  hide behind an old reason.
- **`generators.tsv`**: how each generator is called, its fixed seeds, what it presses on and which lane wrote it.

A word that differs between two runs of Go, such as an address, may differ in the C# too. Every other word of that line has to be Go's. The
report says how many such lines there were.

When the outputs have another number of lines, they are aligned first, so that one missing line counts once.

## A generator

A script in `generators/` that writes `main.go`, and more packages if it likes, into a folder. Its line in `generators.tsv` has the command
with `{seed}` and `{name}`, the folder, which is there already and has a `go.mod`. It must write the same bytes for the same seed, and it
should print a line with a number for each case, so that a difference leads to its source. A folder in place of a script is a Go program and is
run with `go run`.

## How long it takes

Read on 2026-12-25 on a virtual machine with 4 cores of an Intel Xeon at 2.1 GHz and 16 GB, linux/amd64, with the library built:

| | Programs | Minutes |
|---|---|---|
| `gotest` | 1,144 | 33 |
| `random`, 108 of the fixed seeds | 108 | 11 |
