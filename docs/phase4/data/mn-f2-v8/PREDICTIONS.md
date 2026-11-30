# F2 V8 predictions, written before any run (R, 2026-11-30T18:58Z)
Tree: detached worktree at claude/g-row17-stdlib-twins-flip 0f5284ac67, plus an uncommitted V8 row in
src/tests/Behavioral/MnInvisible/main.go (MN_INV_ONLY=V8 only; never in the compared run). Box: Windows, nproc 16 (P=16).
V8: debug.SetMaxThreads(MAX) (default 2P = 32), then N (default 2 x MAX = 64) goroutines each compute 50 ms once, after a
gate (a park point, so they run on the scheduler under GO2CS_MN=1). Prints "V8 ... completed: true".
Arms, 3 runs each:
A  Go (go run): completes 3/3, exit 0. (Compute needs Ps, not threads; about 20 threads at P=16.)
B  converted, GO2CS_MN unset (M:N off, the default): completes 3/3. SetMaxThreads only records the ceiling there
   (s_carriers stays empty; AddCarrier is the only ceiling check), so the default path cannot reach the death.
C  converted, GO2CS_MN=1: DIES 3/3 -- "runtime: program exceeds 32-thread limit", "fatal error: thread exhaustion",
   exit 2. Mechanism: each 50 ms step re-earns an injected P every 10 ms (GO2CS_MN_PREEMPT_MS) while 48 wait, so
   carriers pass 16 + 16 well inside the first round.
D  converted, GO2CS_MN=1, GO2CS_MN_REARM=0 (pre-N5 rule, one injection per step, cap P): completes 3/3 (peak <= 2P = 32
   carriers plus the monitor... if it reads exactly 33 it dies; stated as the falsifier of "re-arm is the cause").
E  no SetMaxThreads (MAX=0), N = 12000 (above the default ceiling 10000), one run each:
   E-on GO2CS_MN=1: completes (injection is bounded by work waiting per tick, and steps end at 50 ms; I do not expect
   10000 carriers) -- LOW confidence; E-off: completes.
Falsifiers: C completing 3/3 means re-arm does not answer compute steps as feared; B dying means the default path
reaches it (then: hold, not disclose).
