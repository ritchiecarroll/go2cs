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

## The 31 that are not Go's, by cause

**What .NET decides, 13 programs.** go2cs does not promise these, and no cure is planned.

| Cause | Programs |
|:--|--:|
| Waits for a finalizer, or watches when it runs | 6 |
| Counts allocations or measures the heap | 4 |
| Keeps an object alive through a `uintptr` | 2 |
| Reads a function's code address through `unsafe` | 1 |

**A [Known issue](../KnownIssues.md), 7 programs.**

| Cause | Programs |
|:--|--:|
| An assignment that panics part way leaves other values than Go (issue 76) | 3 |
| `runtime.Caller` does not follow a `//line` comment that names another file (issue 54) | 2 |
| Two unnamed structs that embed local aliases of one name are one type (issue 48) | 1 |
| A func type in a constraint is refused (issue 141) | 1 |

**Open, 11 programs.** The Known issues page has no entry for them by its headings.

| Cause | Programs |
|:--|--:|
| A trace reports another line than Go | 4 |
| 100 nested slices: the C# compiler does not come back | 2 |
| The text of a panic that comes as in Go: an `append` past the largest length, a `uint64` bound past 2^63 | 2 |
| `runtime.Stack` leaves out the `+0x` offset after the line | 1 |
| Constants with an exponent of hundreds of millions do not convert | 1 |
| A call of `testing.Main` does not build | 1 |

The four lines are near the entry *In optimized code, `runtime.Caller` can report an earlier line of the calling function*;
that they have its cause is not measured. [`results.tsv`](data/fixedbugs-conformance/results.tsv) names the program behind
each number.

## What the first run found

The first run, at `c166309560` on 2026-12-22, had 50 programs that were not Go's. 14 were cured on
`claude/r-conformance-small` and five more by other lanes' branches before this reading. The 405 were the same at
`65e2f23e4c`, the reading before.

## To run it again

[`fixedbugs.py`](data/fixedbugs-conformance/fixedbugs.py) says how at its head. It is the runner of this reading with its
fixed paths made arguments and longer limits for a program; its `list` step gives the same 458 programs, and its `report` step
gives the same verdicts from this reading's result file. Its other steps were tried on the first 12 programs at `41428c7ddc`
with a converter one commit further: 12 equal.
