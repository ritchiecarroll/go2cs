# Module proof run

Converts, builds and tests each converted module at one go2cs commit and reports what is worse than its recorded
baseline.

```
bash module-proof.sh <clean clone at the commit> <work folder outside the clone> <C2 | R | extra | all | part of a module path>
```

- It needs Go (the corpus release), .NET 10 and Python 3, and a C compiler for go-sqlite3.
- Results are appended to `<work folder>/summary.tsv`. The last lines printed list every module that is not SAME.
- An interrupted run continues with the same command: a module already measured at that commit is skipped.
- Modules run one at a time, and each module's output is deleted after its records are copied to `records/`.
- `modules.tsv` holds the modules, the two halves and the baselines. "raw" baselines come from the candidates scout of
  2026-12-08, because no 1.26.11.1 reading of those modules exists.

## Final reading of the C2 group

Commit 65e2f23e4c (the closing commit of 1.26.12.1), linux/amd64, Go 1.26.12, 2026-12-23: 15 of 16 modules SAME, and
`uuid` differs by a known timing test. Machine time: 25 minutes.

"Now" is matched/disclosed for a module with a proof page, and matched/total for the others.

| Module | Verdict | Baseline | Now |
|:--|:--|:--|:--|
| `github.com/ritchiecarroll/hashset@v1.0.0` | SAME | hashset=37/0 | hashset=37/0 |
| `github.com/google/uuid@v1.6.0` | CHANGED | uuid=54/0 | uuid=53/1 |
| `github.com/golang-jwt/jwt/v5@v5.3.1` | SAME | v5=186/0 request=3/0 | v5=186/0 request=3/0 |
| `golang.org/x/sync@v0.19.0` | SAME | errgroup=5/0 semaphore=7/1 singleflight=12/0 syncmap=3/0 | errgroup=5/0 semaphore=7/1 singleflight=12/0 syncmap=3/0 |
| `github.com/spf13/pflag@v1.0.9` | SAME | pflag=177/0 | pflag=177/0 |
| `github.com/inconshreveable/mousetrap@v1.1.0` | SAME | output equals go run | equal, exit 0 |
| `github.com/spf13/cobra@v1.10.2` | SAME | cobra=405/0 doc=19/0 | cobra=405/0 doc=19/0 |
| `github.com/itchyny/timefmt-go@v0.1.8` | SAME | timefmt-go=417/0 | timefmt-go=417/0 |
| `github.com/itchyny/gojq@v0.12.19` | SAME | gojq=164/0 cli=914/0 | gojq=164/0 cli=914/0 |
| `github.com/mattn/go-sqlite3@v1.14.53` | SAME | 101/101 | 101/101 |
| `github.com/go-sql-driver/mysql@v1.10.0` | SAME | 246/246 | 246/246 |
| `github.com/go-chi/chi/v5@v5.3.2` | SAME | 267/268 | 267/268 |
| `golang.org/x/time@v0.15.0` | SAME | 32/32 | 32/32 |
| `github.com/rs/cors@v1.11.1` | SAME | 174/174 | 174/174 |
| `github.com/dustin/go-humanize@v1.0.1` | SAME | 32/32 | 32/32 |
| `gopkg.in/natefinch/lumberjack.v2@v2.2.1` | SAME | 21/21 | 21/21 |

### `uuid`: `TestVersion6` ("time reversed")

The test fails when the clock crosses a multiple of 409.6 microseconds between its two calls. A committed disclosure
(`src/tests/ModuleDisclosures`) names it. Five more runs of the module at the closing commit gave 53/1 four times and 54/0 once.
To see whether it became more frequent, the whole converted suite ran 40 times in fresh processes at three commits:

| Commit | Runs that failed the test |
|:--|--:|
| ec3e170e4b (1.26.11.1, Go 1.26.11) | 17 of 40 |
| 16aeac95da (2026-12-22) | 16 of 40 |
| 65e2f23e4c (closing) | 17 of 40 |

The rate did not change. Go 1.26.12 failed the test 5 times in 20,000 runs in one process. The converted test run alone, in a
fresh process, failed 0 of 40 at each of the last two commits. Why the converted suite fails it so much more often is not known.
