Per-unit results of the six embed-depths programs, 2026-12-23, Windows x64, Debug builds.
edstate-<seed>-<tag>.txt: one line a unit: its number, then right (equals Go), wrong (differs in silence),
  nobuild (left out because its C# did not build or the converter refused it) or missing.
edskip-<seed>-<tag>.txt: the units left out and the error code of each.
edargs-<seed>.txt: the generator's extra arguments for that seed (with -n=3 -seed=<seed>).
go-seed<seed>.txt: Go's own output, one line a unit, the same in three runs.
Tags: z2 = 35cdde844d (first closing commit); z3 = a642e9fd95 and z4 = 9b809e21a5 (P2's earlier tips);
  z5 = 23788445ee (P2's last tip); z6 = 6ff6fd60b1 (third closing commit, its own converter).
