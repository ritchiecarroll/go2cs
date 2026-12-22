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
