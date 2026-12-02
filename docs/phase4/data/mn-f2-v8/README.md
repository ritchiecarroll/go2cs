# M:N F2, the V8 row: raw readings (R, 2026-11-30)

The record is [DATA-mn-f2-v8.md](../../DATA-mn-f2-v8.md). The files, in the order they were taken:

- PREDICTIONS.md, written before any run.
- A-go.txt, Go at N = 64 (go run at go1.26.10, before the go1.26.11 environment was sourced; the go code is the same).
- BCD-plainbuild-VACUOUS.txt, BCD-lambda-VACUOUS.txt, the two vacuous passes (record, section 3).
- BCD.txt, arms B, C and D at N = 64 on the valid twinned build.
- sweep-on.txt, M:N on at N 256/1024/4096 x MAX 32/20. Each run is cut to its last 6 lines, so the death text is not
  in it; the exit codes and READING lines are.
- C-death-full.txt, one death captured whole.
- A-go-sweep.txt, Go at the sweep sizes (a go1.26.11 build).
- BD-sweep.txt, M:N off and GO2CS_MN_REARM=0 at the sweep sizes.
- E-sweep.txt, no ceiling or a high one, and N = 12000.
- v8-row.diff, the V8 row against MnInvisible/main.go at 0f5284ac67, uncommitted there. It is the source of the red
  row for the post-.5 fix G ruled (COORD 20261130T194131Z): apply it to MnInvisible/main.go to reproduce.

The goroutine reports in C-death-full.txt and sweep-on.txt name main.go by its repository path. The measurement
worktree's machine prefix was removed from those lines; nothing else was edited.
