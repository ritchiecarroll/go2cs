# D7 osx-arm64 re-bank at 138845e316: read record

P5, 2026-11-28. The bank seat of `docs/phase4/DESIGN-darwin-arm64-flavour.md` section 7 (D7): every darwin roster row
re-read on macos-15 with the osx-arm64 leg converting **darwin/arm64** (the interim pin of section 6 removed by D7 step 1,
`5ad290fb06`), osx-x64 on the same tip as the control. 15 os-matrix `sweep-shard` dispatches at the D7 tip `138845e316`
(master `ca3af91e62` after train 19, plus the step-1 commit and the section 7 "As run" line), one tip ref per shard
(`claude/p5-tip-138845e316-<shard>`), dealt by the .4 deal's darwin half (`docs/phase4/data/rebank-1.26.11.1/deal.py`):
DW-1 to DW-14, plus DW-5N, which reads `net` alone with the sweep-shard `dns` option (the lesson in
`docs/PLAN-rebank-1-26-11-1.md` section 9).

## Files

- `shards.tsv`: the dealt shards (shard, projected seconds, rows). The DW-5N `dns` value is written as a pointer to the plan.
- `runs.tsv`: shard, run id, status, conclusion, head. Every run is at `138845e316`. DW-10 concludes `failure`: see reflect below.
- `flavour.tsv`: the flavour assertion per (shard, RID). Each leg's sweep log header must read `target OS darwin (flavor
  arch arm64)` on osx-arm64 and `amd64` on osx-x64; the reader refuses a shard otherwise. sweep-shard uploads no timing
  file, so the header is the only flavour evidence. 30 of 30 legs read `ok`.
- `ev/<shard>.tsv`: evidence per shard, via `docs/phase4/la64-s7/collect_darwin.py`.
- `score.tsv`: every (row, RID) cell against the roster dumped at the tip (byte-identical to the dump at `4a56f17a3a`:
  238 rows, 236 with a darwin cell). The expected value is the osx-arm64 per-RID note where the row carries one
  (`crypto/subtle`, `go/internal/gcimporter`, `runtime`), else the shared darwin cell.
- `d7read.py`: the reader that produced `flavour.tsv`, `ev/` and `score.tsv` (arguments: the kit directory and a clone).
  It scores AT or ABOVE from the matched count and the new-verdict count alone, and reads neither `status` nor a
  disclosed count. `score.tsv`'s `disclosed` column is the length of the comparison record's disclosed list, not the
  banked disclosed count, so eight AT cells print a number that differs from their expected cell (`runtime`,
  `runtime/pprof`, `internal/synctest`, `runtime/debug`). The banked disclosed count is `divergent` in `ev/`. All 470 AT
  cells are `validated`.

## Result

472 (row, RID) cells, 236 rows on each of osx-arm64 and osx-x64: **470 AT, 2 ABOVE, 0 BELOW**. Converting darwin/arm64
moves no osx-arm64 cell below its bank, and no row needs a new per-RID note. The three existing osx-arm64 notes read AT.

## reflect, ABOVE on both RIDs

DW-10 (46175061073), both legs: 446 matched + 20 disclosed against the darwin cell 445 + 21, 0 failed. The sweep reports
the row as `DISC` and fails the leg on the disclosed-count difference, which is why the run concludes `failure`. The
comparison names one orphaned disclosure: `TestValuePointerAndUnsafePointer/pointer` is in
`src/core/reflect/go2cs_test_disclosures.json` and now matches Go on both Macs. Both RIDs agree, so this is not an
arm64 difference. No roster edit is made here: whether the darwin cell moves to 446 + 20 and the disclosure is retired
is COORD's ruling, with the reflect lane.
