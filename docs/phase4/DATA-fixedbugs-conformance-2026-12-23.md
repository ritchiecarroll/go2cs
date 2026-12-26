# DATA: Go's own fixedbugs programs against go2cs (R, 2026-12-23)

> **A point-in-time record.** Go keeps a program for almost every compiler bug it has fixed, in `test/fixedbugs`. This
> record runs those named `issue*.go` whose first directive is `// run` through go2cs and compares each with Go. It
> holds the result of each program, the reason where the result is not Go's, and the runner that made it.

## The reading

| | |
|:--|:--|
| Tree | `35cdde844dee03b190b8c9b451d9f56f24a76d23`, clean before and after |
| Machine | windows/amd64, 16 cores, Go 1.26.12, packages and converter built from the tree |
| Time | 2026-12-23, 09:17Z to 10:10Z |

This is not the commit of 1.26.12.1 (`41428c7ddc`). The programs were not run again there. Linux and macOS were not run.

| Result | Programs |
|:--|--:|
| Equal to Go: exit code, stdout and stderr | **405** |
| Stops: a panic where Go ends well | 23 |
| Runs to its end with other output | 4 |
| Does not build | 3 |
| Refused by the converter, by name | 1 |
| **Programs that Go itself builds and passes here** | **436** |
| Go does not build it here (a constraint or a flag the runner does not pass) | 7 |
| Go's own program fails here (it wants Go's test directory or driver) | 3 |
| **Taken** | **446** |

12 more of the 458 `// run` programs are for other platforms. `issue19658` ran alone: Go took 34 s, over the runner's
limit of that day, and go2cs 43 s.

## The 31 that are not Go's

[`results.tsv`](data/fixedbugs-conformance/results.tsv) has the reason for each, in one of three classes:

- **`out`, 13 programs.** They watch what .NET decides and go2cs does not promise: when an object is collected, how many
  allocations a call makes, or the address of code. No cure is planned.
- **`known`, 7 programs.** A [Known issue](../KnownIssues.md) covers it, and the file gives the
  number of its GitHub issue.
- **`open`, 11 programs.** The Known issues page has no entry for it by its headings. The four lines are near *In optimized
  code, `runtime.Caller` can report an earlier line of the calling function*; that they have its cause is not measured:
  - the line a trace reports (`issue4562`, `issue22083`, `issue29504`, `issue34123`) and the `+0x` offset that
    `runtime.Stack` leaves out (`issue27201`);
  - the text of a panic that comes as in Go (`issue29190`, `issue30116u`);
  - constants with an exponent of hundreds of millions (`issue11326b`), 100 nested slices (`issue29264`,
    `issue29312`) and a call of `testing.Main` (`issue56990`).

## What the first run found

The first run, at `c166309560` on 2026-12-22, had 50 programs that were not Go's. 14 were cured on
`claude/r-conformance-small` and five more by other lanes' branches before this reading. The 405 were the same at
`65e2f23e4c`, the reading before.

## To run it again

[`fixedbugs.py`](data/fixedbugs-conformance/fixedbugs.py) says how at its head. It is the runner of this reading with its
fixed paths made arguments and longer limits for a program; its `list` step gives the same 458 programs, and its `report` step
gives the same verdicts from this reading's result file. Its other steps were tried on the first 12 programs at `41428c7ddc`
with a converter one commit further: 12 equal.
