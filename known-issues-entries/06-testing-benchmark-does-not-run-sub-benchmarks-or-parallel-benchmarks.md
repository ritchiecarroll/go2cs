## <a id="testing-benchmark-does-not-run-sub-benchmarks-or-parallel-benchmarks"></a>With go2cs 1.26.12.3 or earlier, `testing.Benchmark` does not run sub-benchmarks or parallel benchmarks, and its timer cannot be stopped

**Symptom.** In a program, or in a test, that calls `testing.Benchmark`:

* the function given to `b.Run` never runs, and `b.Run` returns `true`;
* the function given to `b.RunParallel` never runs;
* `b.StopTimer`, `b.StartTimer` and `b.ResetTimer` do nothing, so the result includes the time of the preparation;
* `b.Fatal`, `b.FailNow` and `b.Skip` end the program with an unhandled `GoexitException`. In Go they end the benchmark.

Only the last one gives an error. The others give a wrong time or skip the work, and say nothing.

A program that uses more of the result than `N` and `NsPerOp` does not build. `T`, `Bytes`, `MemAllocs`, `MemBytes`, `Extra`,
`AllocsPerOp`, `AllocedBytesPerOp`, `String` and `MemString` of `testing.BenchmarkResult` give `CS1061` or `CS1929`.

**Cause.** `testing` is written by hand in go2cs. Its `Benchmark` called the function and measured the whole of it, and most methods of
`B` were empty.

**Workaround.** Call `testing.Benchmark` once for each part, with a plain loop over `b.N`, and do the preparation before the call:

```go
data := prepare()
r := testing.Benchmark(func(b *testing.B) {
	for i := 0; i < b.N; i++ {
		work(data)
	}
})
fmt.Println(r.N, r.NsPerOp())
```

**Fixed in the release after 1.26.12.3.** Build with that release. The `Benchmark` functions of `_test.go` files still do not run;
see [Limitations](Limitations.md).

With that release `testing.Benchmark` runs for one second, as in Go, where it ran for a tenth of a second before. `-test.benchtime` changes it.
Allocations are those of .NET, so they can differ from Go's. Where go2cs cannot count them, `MemAllocs` and `AllocsPerOp` give the number of
bytes, as `testing.AllocsPerRun` does.
<!-- 2026-12-29 (P2, claude/p2-benchmark-result), found by the tests of wazero's internal/leb128, which read AllocsPerOp. Each form was run
     with the published 1.26.12.2 beside go1.26.12, and the workaround too.
     The fault is the same in the rehearsal of 1.26.12.3 at f43c991f31.
     Cured on the branch claude/p2-benchmark-result, with its guards. -->
