// BenchmarkRun.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notices they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE:
// - Benchmark, the timer, Loop, Run, RunParallel and BenchmarkResult: INSPIRED BY src/testing/benchmark.go, Go 1.26.12, funcs
//   Benchmark, predictN and prettyPrint; methods of B, PB and BenchmarkResult.
// - TempDir, Setenv, Chdir, Cleanup and Context: INSPIRED BY src/testing/testing.go, Go 1.26.12, methods of common.

using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Text;
using System.Threading;
using go.testing_runtime;
using ꓸꓸꓸany = go.variadic<System.Object>;

// go2cs HAND-OWNED (whole file) — testing.Benchmark, part of the public `testing` shim (see testing.cs).
[module: go.GoManualConversion]

// The Go lines of this file's `go` statements, so a goroutine it starts names its creator's Go position in a traceback's
// "created by" line. Hand-kept: one table entry for each statement, each followed by a zero entry, so every other line of the
// file still reports its own C# position. repoguard's TestHandOwnedGoStatementsMapToGo checks it.
[assembly: go.GoPositionMap("testing/benchmark.go", "BenchmarkRun.cs", "AJwB3AMAANsDAOsCng8AAJ0P")]

namespace go;

// What testing.Benchmark runs. A BenchmarkXxx declaration of a test file is not run (the manifest discloses it); a program or a
// test that calls testing.Benchmark itself gets Go's behavior from here.
public static partial class testing_package
{
    // The part of Go's B that other packages do not see. It is a class beside B, so that B keeps the public members it has.
    internal sealed class BenchmarkRun
    {
        public Action<ж<B>>? Func;
        public (long Duration, nint Count) BenchTime = (1_000_000_000L, 0);
        public channel<bool> Signal = new(0);

        // The timer, in nanoseconds of the monotonic clock.
        public bool TimerOn;
        public long Start;
        public long Duration;
        public long Bytes;
        public ulong StartAllocs;
        public ulong StartBytes;
        public ulong NetAllocs;
        public ulong NetBytes;
        public map<@string, double> Extra;

        public nint PreviousN;
        public long PreviousDuration;
        public nint Parallelism = 1;

        // B.Loop: the target count, and whether Loop has returned false. The count so far is B.LoopIteration.
        public nint LoopTarget;
        public bool LoopDone;

        public BenchmarkResult Result;
        public bool MissingBytes;
        public volatile bool HasSub;
        public volatile bool Finished;

        // Allocations that RunParallel's goroutines counted: golib counts them for each goroutine.
        public long ParallelAllocs;

        public readonly Stack<Action> Cleanups = new();
        public context_package.Context? Context;
        public context_package.CancelFunc? Cancel;
        public string? TempDir;
        public int TempDirSequence;
    }

    public partial struct B
    {
        internal BenchmarkRun? State;
    }

    // Set in B.LoopIteration while the timer is stopped, so that Loop takes its slow path.
    private static nint LoopPoisonTimer => nint.MinValue;

    private const nint MaxBenchPredictIters = 1_000_000_000;

    // Only one benchmark runs at a time.
    private static readonly channel<bool> s_benchmarkLock = new(1);

    private static BenchmarkRun StateOf(ref B b) => b.State ??= new BenchmarkRun();

    // FailNow and SkipNow end the benchmark's goroutine, and the benchmark does not run again.
    private static GoexitException EndOfBenchmark(ref B b)
    {
        StateOf(ref b).Finished = true;
        return new GoexitException();
    }

    private static long NanosecondsNow() => (long)(Stopwatch.GetTimestamp() * (1_000_000_000.0 / Stopwatch.Frequency));

    /// <summary>
    /// Go's <c>testing.Benchmark</c>: runs <paramref name="f"/> with a growing <c>b.N</c> until it takes the time of
    /// <c>-test.benchtime</c>, one second by default, and returns the result. A benchmark that fails returns the zero result.
    /// </summary>
    /// <remarks>
    /// <c>MemBytes</c> is the bytes .NET allocated. .NET does not count objects: <c>MemAllocs</c> is the count of golib's
    /// allocations, a lower bound, and the bytes where golib counted none (see <see cref="AllocsPerRun"/>).
    /// </remarks>
    public static BenchmarkResult Benchmark(Action<ж<B>> f)
    {
        ArgumentNullException.ThrowIfNull(f);
        AllocationCounter.Enable();

        ж<B> b = NewBenchmark(f, BenchTime());

        if (Run1(b))
            DoBench(b);

        return b.Value.State!.Result;
    }

    private static ж<B> NewBenchmark(Action<ж<B>> f, (long, nint) benchTime) =>
        new StandardBox<B>(new B { State = new BenchmarkRun { Func = f, BenchTime = benchTime } });

    // The value of -test.benchtime: a duration, or a count with an x after it.
    private static (long Duration, nint Count) BenchTime()
    {
        if (TestFlagBridge.FlagText("test.benchtime") is not { Length: > 0 } text)
            return (1_000_000_000L, 0);

        if (text.EndsWith('x'))
        {
            if (nint.TryParse(text.AsSpan(0, text.Length - 1), NumberStyles.AllowLeadingSign, CultureInfo.InvariantCulture, out nint count) && count > 0)
                return (0L, count);

            throw new PanicException($"testing: invalid value \"{text}\" for flag -test.benchtime: invalid count");
        }

        (time_package.Duration duration, error err) = time_package.ParseDuration(text);

        if (err is not null || (long)duration <= 0L)
            throw new PanicException($"testing: invalid value \"{text}\" for flag -test.benchtime: invalid duration");

        return ((long)duration, 0);
    }

    // Runs work on a goroutine of its own, as Go does, so that FailNow and SkipNow end only it.
    private static void OnItsGoroutine(BenchmarkRun state, Action work)
    {
        builtin.goǃ(() =>
        {
            try
            {
                work();
            }
            finally
            {
                state.Signal.Send(true);
            }
        });

        state.Signal.Receive();
    }

    // The first iteration. It reports whether more should run.
    private static bool Run1(ж<B> b)
    {
        BenchmarkRun state = b.Value.State!;
        OnItsGoroutine(state, () => RunN(b, 1));

        return !b.Value.DetachedFailed && !state.HasSub && !state.Finished;
    }

    private static void DoBench(ж<B> b)
    {
        BenchmarkRun state = b.Value.State!;

        OnItsGoroutine(state, () =>
        {
            // Loop chooses its own count: a benchmark that used it has run already.
            if (state.LoopTarget == 0)
            {
                if (state.BenchTime.Count > 0)
                {
                    if (state.BenchTime.Count > 1)
                        RunN(b, state.BenchTime.Count);
                }
                else
                {
                    for (nint n = 1; !b.Value.DetachedFailed && state.Duration < state.BenchTime.Duration && n < MaxBenchPredictIters;)
                    {
                        n = PredictN(state.BenchTime.Duration, b.Value.N, state.Duration, n);
                        RunN(b, n);
                    }
                }
            }

            state.Result = new BenchmarkResult
            {
                N = b.Value.N,
                T = (time_package.Duration)state.Duration,
                Bytes = state.Bytes,
                MemAllocs = state.NetAllocs > 0UL ? state.NetAllocs : state.NetBytes,
                MemBytes = state.NetBytes,
                Extra = state.Extra,
                Nanoseconds = state.Duration
            };
        });
    }

    private static nint PredictN(long goal, long previousIterations, long previousNanoseconds, long last)
    {
        if (previousNanoseconds == 0L)
            previousNanoseconds = 1L;

        long n = unchecked(goal * previousIterations) / previousNanoseconds;

        n += n / 5L;
        n = Math.Min(n, 100L * last);
        n = Math.Max(n, last + 1L);
        return (nint)Math.Min(n, MaxBenchPredictIters);
    }

    private static void RunN(ж<B> b, nint n)
    {
        BenchmarkRun state = b.Value.State!;
        s_benchmarkLock.Send(true);

        try
        {
            go.runtime_package.GC();

            b.Value.N = n;
            b.Value.LoopIteration = 0;
            state.LoopTarget = 0;
            state.LoopDone = false;
            (state.Context, state.Cancel) = context_package.WithCancel(context_package.Background());
            state.Parallelism = 1;

            b.Value.ResetTimer();
            b.Value.StartTimer();
            state.Func!(b);
            b.Value.StopTimer();
            state.PreviousN = n;
            state.PreviousDuration = state.Duration;

            if (state.LoopTarget > 0 && !state.LoopDone && !b.Value.DetachedFailed)
                b.Error((@string)"benchmark function returned without B.Loop() == false (break or return in loop?)");
        }
        finally
        {
            try
            {
                state.Cancel?.Invoke();
                RunCleanups(state);
            }
            finally
            {
                s_benchmarkLock.Receive();
            }
        }
    }

    private static void RunCleanups(BenchmarkRun state)
    {
        while (true)
        {
            Action? cleanup;

            lock (state.Cleanups)
            {
                if (!state.Cleanups.TryPop(out cleanup))
                    return;
            }

            try
            {
                cleanup();
            }
            catch (GoexitException)
            {
                // The cleanups after one that calls FailNow run too.
                RunCleanups(state);
                throw;
            }
        }
    }

    private static (ulong Allocs, ulong Bytes) ReadAllocations(BenchmarkRun state) =>
        ((ulong)(AllocationCounter.CurrentThreadCount + Interlocked.Read(ref state.ParallelAllocs)), (ulong)GC.GetTotalAllocatedBytes(precise: true));

    /// <summary>Go's <c>B.StartTimer</c>: starts timing, or resumes it after <see cref="StopTimer"/>.</summary>
    [GoRecv] public static void StartTimer(this ref B b)
    {
        BenchmarkRun state = StateOf(ref b);

        if (state.TimerOn)
            return;

        (state.StartAllocs, state.StartBytes) = ReadAllocations(state);
        state.Start = NanosecondsNow();
        state.TimerOn = true;
        b.LoopIteration &= ~LoopPoisonTimer;
    }

    /// <summary>Go's <c>B.StopTimer</c>: stops timing.</summary>
    [GoRecv] public static void StopTimer(this ref B b)
    {
        BenchmarkRun state = StateOf(ref b);

        if (!state.TimerOn)
            return;

        state.Duration += NanosecondsNow() - state.Start;
        (ulong allocs, ulong bytes) = ReadAllocations(state);
        state.NetAllocs += allocs - state.StartAllocs;
        state.NetBytes += bytes - state.StartBytes;
        state.TimerOn = false;
        b.LoopIteration |= LoopPoisonTimer;
    }

    /// <summary>Go's <c>B.ResetTimer</c>: zeroes the time and the allocations, and deletes the reported metrics.</summary>
    [GoRecv] public static void ResetTimer(this ref B b)
    {
        BenchmarkRun state = StateOf(ref b);

        // Go clears the map, which an earlier result may hold too.
        if (state.Extra == builtin.nil)
            state.Extra = new map<@string, double>(16);
        else
            builtin.clear(state.Extra);

        if (state.TimerOn)
        {
            (state.StartAllocs, state.StartBytes) = ReadAllocations(state);
            state.Start = NanosecondsNow();
        }

        state.Duration = 0L;
        state.NetAllocs = 0UL;
        state.NetBytes = 0UL;
    }

    /// <summary>Go's <c>B.Elapsed</c>: the time measured so far.</summary>
    [GoRecv] public static time_package.Duration Elapsed(this ref B b) => (time_package.Duration)ElapsedNanoseconds(StateOf(ref b));

    private static long ElapsedNanoseconds(BenchmarkRun state) =>
        state.TimerOn ? state.Duration + (NanosecondsNow() - state.Start) : state.Duration;

    /// <summary>Go's <c>B.SetBytes</c>: the number of bytes one iteration processes.</summary>
    [GoRecv] public static void SetBytes(this ref B b, long n) => StateOf(ref b).Bytes = n;

    /// <summary>Go's <c>B.ReportAllocs</c>. It chooses what <c>go test</c> prints; a result has the allocations either way.</summary>
    [GoRecv] public static void ReportAllocs(this ref B b) { }

    /// <summary>Go's <c>B.SetParallelism</c>: <see cref="RunParallel"/> uses p*GOMAXPROCS goroutines.</summary>
    [GoRecv] public static void SetParallelism(this ref B b, nint p)
    {
        if (p >= 1)
            StateOf(ref b).Parallelism = p;
    }

    /// <summary>Go's <c>B.ReportMetric</c>: adds a metric to the result, or replaces one that has the same unit.</summary>
    [GoRecv] public static void ReportMetric(this ref B b, double n, @string unit)
    {
        string text = unit.ToString();

        if (text.Length == 0)
            throw builtin.panic("metric unit must not be empty");

        foreach (Rune rune in text.EnumerateRunes())
        {
            if (Rune.IsWhiteSpace(rune))
                throw builtin.panic("metric unit must not contain whitespace");
        }

        StateOf(ref b).Extra[unit] = n;
    }

    /// <summary>Go's <c>B.Loop</c>: true while the benchmark should go on. The first call resets the timer.</summary>
    [GoRecv] public static bool Loop(this ref B b)
    {
        // A stopped timer makes the count negative, and so greater than any target here.
        if (b.State is { } state && (nuint)b.LoopIteration < (nuint)state.LoopTarget)
        {
            b.LoopIteration++;
            return true;
        }

        return LoopSlowPath(ref b);
    }

    private static bool LoopSlowPath(ref B b)
    {
        BenchmarkRun state = StateOf(ref b);

        if (!state.TimerOn)
            b.Fatal((@string)"B.Loop called with timer stopped");

        if (state.LoopTarget == 0)
        {
            state.LoopTarget = state.BenchTime.Count > 0 ? state.BenchTime.Count : 1;

            // Go keeps b.N at 0 inside the loop.
            b.N = 0;
            b.ResetTimer();
            b.LoopIteration++;
            return true;
        }

        if (state.BenchTime.Count == 0 && ElapsedNanoseconds(state) is var elapsed && elapsed < state.BenchTime.Duration)
        {
            nint previous = state.LoopTarget;
            state.LoopTarget = PredictN(state.BenchTime.Duration, previous, elapsed, previous);

            if (previous < state.LoopTarget)
            {
                b.LoopIteration++;
                return true;
            }
        }

        b.StopTimer();
        b.N = state.LoopTarget;
        state.LoopDone = true;
        return false;
    }

    /// <summary>
    /// Go's <c>B.Run</c>: benchmarks <paramref name="benchmark"/> under <see cref="Benchmark"/>, and reports whether it did not
    /// fail. A benchmark that calls Run is not measured itself: its result is the sum of the ones it ran.
    /// </summary>
    [GoRecv] public static bool Run(this ref B b, @string name, Action<ж<B>> benchmark)
    {
        BenchmarkRun state = StateOf(ref b);
        state.HasSub = true;

        if (!s_benchmarkLock.TryReceive(out _))
            builtin.fatal("sync: unlock of unlocked mutex");

        try
        {
            ж<B> sub = NewBenchmark(benchmark, state.BenchTime);

            if (Run1(sub))
                DoBench(sub);

            BenchmarkResult other = sub.Value.State!.Result;
            ref BenchmarkResult result = ref state.Result;

            result.N = 1;
            result.T += (time_package.Duration)other.NsPerOp();
            result.Nanoseconds = (long)result.T;

            if (other.Bytes == 0L)
            {
                state.MissingBytes = true;
                result.Bytes = 0L;
            }

            if (!state.MissingBytes)
                result.Bytes += other.Bytes;

            result.MemAllocs += (ulong)other.AllocsPerOp();
            result.MemBytes += (ulong)other.AllocedBytesPerOp();

            // A benchmark whose sub-benchmark fails has failed.
            if (sub.Value.DetachedFailed)
                b.DetachedFailed = true;

            return !sub.Value.DetachedFailed;
        }
        finally
        {
            s_benchmarkLock.Send(true);
        }
    }

    // The iterations that the goroutines of one RunParallel share.
    internal sealed class ParallelIterations(ulong grain, ulong total)
    {
        public ulong Taken;
        public readonly ulong Grain = grain;
        public readonly ulong Total = total;
    }

    public partial struct PB
    {
        internal ParallelIterations? Iterations;
        internal ulong Cache;
    }

    /// <summary>
    /// Go's <c>B.RunParallel</c>: runs <paramref name="body"/> in several goroutines, which share the b.N iterations.
    /// </summary>
    [GoRecv] public static void RunParallel(this ref B b, Action<ж<PB>> body)
    {
        if (b.N == 0)
            return;

        BenchmarkRun state = StateOf(ref b);

        // The iterations that take about 100 µs, 10,000 at most.
        ulong grain = 0UL;

        if (state.PreviousN > 0 && state.PreviousDuration > 0L)
            grain = 100_000UL * (ulong)state.PreviousN / (ulong)state.PreviousDuration;

        ParallelIterations iterations = new(Math.Clamp(grain, 1UL, 10_000UL), (ulong)b.N);
        nint count = state.Parallelism * go.runtime_package.GOMAXPROCS(0);
        channel<bool> done = new(count);

        for (nint i = 0; i < count; i++)
        {
            builtin.goǃ(() =>
            {
                long allocs = AllocationCounter.CurrentThreadCount;

                try
                {
                    body(new StandardBox<PB>(new PB { Iterations = iterations }));
                }
                finally
                {
                    Interlocked.Add(ref state.ParallelAllocs, AllocationCounter.CurrentThreadCount - allocs);
                    done.Send(true);
                }
            });
        }

        for (nint i = 0; i < count; i++)
            done.Receive();

        if (Interlocked.Read(ref iterations.Taken) <= (ulong)b.N && !b.Failed())
            b.Fatal((@string)"RunParallel: body exited without pb.Next() == false");
    }

    /// <summary>Go's <c>PB.Next</c>: whether there are more iterations.</summary>
    [GoRecv] public static bool Next(this ref PB pb)
    {
        if (pb.Cache == 0UL)
        {
            // Go's zero PB has a nil pointer here.
            if (pb.Iterations is not { } iterations)
                throw golib.RuntimeErrorPanic.NilPointerDereference();

            ulong n = Interlocked.Add(ref iterations.Taken, iterations.Grain);

            if (n <= iterations.Total)
                pb.Cache = iterations.Grain;
            else if (n < iterations.Total + iterations.Grain)
                pb.Cache = iterations.Total + iterations.Grain - n;
            else
                return false;
        }

        pb.Cache--;
        return true;
    }

    // What Go's B has from common. Go discards the output of testing.Benchmark, so Log, Output and Attr write nothing.

    /// <summary>Go's <c>B.Cleanup</c>: <paramref name="cleanup"/> runs when the current run of the benchmark ends.</summary>
    [GoRecv] public static void Cleanup(this ref B b, Action cleanup)
    {
        BenchmarkRun state = StateOf(ref b);

        lock (state.Cleanups)
            state.Cleanups.Push(cleanup);
    }

    /// <summary>Go's <c>B.Context</c>: a context that ends just before the cleanups of the current run.</summary>
    [GoRecv] public static context_package.Context Context(this ref B b) => b.State?.Context ?? context_package.Background();

    /// <summary>Go's <c>B.TempDir</c>: a new directory, removed after the current run.</summary>
    [GoRecv] public static @string TempDir(this ref B b) => MakeTempDir(ref b, "TempDir: %v");

    /// <summary>Go's <c>B.ArtifactDir</c>: without <c>-test.artifacts</c>, a new directory that is removed after the run.</summary>
    [GoRecv] public static @string ArtifactDir(this ref B b) => MakeTempDir(ref b, "ArtifactDir: %v");

    private static @string MakeTempDir(ref B b, string failure)
    {
        BenchmarkRun state = StateOf(ref b);

        if (state.TempDir is null || !Directory.Exists(state.TempDir))
        {
            (@string parent, error err) = os_package.MkdirTemp(os_package.Getenv("GOTMPDIR"), "Benchmark");

            if (err is not null)
                b.Fatalf(failure, err);

            state.TempDir = parent.ToString();
            state.TempDirSequence = 0;
            b.Cleanup(() => os_package.RemoveAll(parent));
        }

        state.TempDirSequence++;
        string dir = Path.Combine(state.TempDir, state.TempDirSequence.ToString("D3", CultureInfo.InvariantCulture));

        if (os_package.Mkdir(dir, 0x1FF) is { } mkdirError)
            b.Fatalf(failure, mkdirError);

        return dir;
    }

    /// <summary>Go's <c>B.Setenv</c>: sets an environment variable until the current run ends.</summary>
    [GoRecv] public static void Setenv(this ref B b, @string key, @string value)
    {
        (@string previous, bool had) = os_package.LookupEnv(key);

        if (os_package.Setenv(key, value) is { } err)
            b.Fatalf("cannot set environment variable: %v", err);

        b.Cleanup(() =>
        {
            if (had)
                os_package.Setenv(key, previous);
            else
                os_package.Unsetenv(key);
        });
    }

    /// <summary>Go's <c>B.Chdir</c>: changes the working directory until the current run ends.</summary>
    [GoRecv] public static void Chdir(this ref B b, @string dir)
    {
        (@string previous, error err) = os_package.Getwd();

        if (err is null)
            err = os_package.Chdir(dir);

        if (err is not null)
            b.Fatal(err);

        if (!OperatingSystem.IsWindows())
        {
            string pwd = dir.ToString();

            if (!Path.IsPathRooted(pwd))
                pwd = TestExecution.GoWorkingDirectory();

            b.Setenv("PWD", pwd);
        }

        b.Cleanup(() =>
        {
            if (os_package.Chdir(previous) is { } restoreError)
                throw builtin.panic("testing.Chdir: " + restoreError.Error());
        });
    }

    /// <summary>
    /// Go's <c>testing.BenchmarkResult</c>: the result of one benchmark run.
    /// </summary>
    [GoType] public partial struct BenchmarkResult
    {
        public nint N;                       // The number of iterations.
        public time_package.Duration T;      // The total time taken.
        public long Bytes;                   // Bytes processed in one iteration.
        public ulong MemAllocs;              // The total number of memory allocations.
        public ulong MemBytes;               // The total number of bytes allocated.
        public map<@string, double> Extra;   // The metrics of B.ReportMetric.

        // T as a number. Not a field in Go: releases to 1.26.12.2 had it in place of T.
        [GoReflectCompanion] public long Nanoseconds;

        /// <summary>The constructor of releases to 1.26.12.2.</summary>
        public BenchmarkResult(nint N, long Nanoseconds)
        {
            this.N = N;
            this.Nanoseconds = Nanoseconds;
            T = (time_package.Duration)Nanoseconds;
        }

        /// <summary>Go's method <c>NsPerOp</c>, as releases to 1.26.12.2 had it: the "ns/op" metric.</summary>
        public readonly long NsPerOp() => testing_package.NsPerOp(this);
    }

    private static bool Reported(in BenchmarkResult r, string unit, out double value)
    {
        (value, bool ok) = r.Extra[(@string)unit, false];
        return ok;
    }

    /// <summary>Go's <c>BenchmarkResult.NsPerOp</c>: the "ns/op" metric.</summary>
    public static long NsPerOp(this BenchmarkResult r)
    {
        if (Reported(r, "ns/op", out double value))
            return (long)value;

        return r.N <= 0 ? 0L : (long)r.T / r.N;
    }

    /// <summary>Go's <c>BenchmarkResult.AllocsPerOp</c>: the "allocs/op" metric.</summary>
    public static long AllocsPerOp(this BenchmarkResult r)
    {
        if (Reported(r, "allocs/op", out double value))
            return (long)value;

        return r.N <= 0 ? 0L : (long)r.MemAllocs / r.N;
    }

    /// <summary>Go's <c>BenchmarkResult.AllocedBytesPerOp</c>: the "B/op" metric.</summary>
    public static long AllocedBytesPerOp(this BenchmarkResult r)
    {
        if (Reported(r, "B/op", out double value))
            return (long)value;

        return r.N <= 0 ? 0L : (long)r.MemBytes / r.N;
    }

    private static double MbPerSec(in BenchmarkResult r)
    {
        if (Reported(r, "MB/s", out double value))
            return value;

        return r.Bytes <= 0L || (long)r.T <= 0L || r.N <= 0 ? 0D : r.Bytes * (double)r.N / 1e6 / ((long)r.T / 1e9);
    }

    /// <summary>Go's <c>BenchmarkResult.String</c>: the line of <c>go test -bench</c>, without the name and the allocations.</summary>
    public static @string String(this BenchmarkResult r)
    {
        StringBuilder line = new();
        line.Append(Sprintf("%8d", [r.N]));

        if (!Reported(r, "ns/op", out double ns))
            ns = (long)r.T / (double)r.N;

        if (ns != 0D)
            line.Append('\t').Append(Metric(ns, "ns/op"));

        if (MbPerSec(r) is var mbs && mbs != 0D)
            line.Append(Sprintf("\t%7.2f MB/s", [mbs]));

        List<@string> units = [];

        foreach ((@string unit, _) in r.Extra)
        {
            if (unit.ToString() is not ("ns/op" or "MB/s" or "B/op" or "allocs/op"))
                units.Add(unit);
        }

        units.Sort();

        foreach (@string unit in units)
            line.Append('\t').Append(Metric(r.Extra[unit], unit));

        return line.ToString();
    }

    /// <summary>Go's <c>BenchmarkResult.MemString</c>: the allocations of the line of <c>go test -benchmem</c>.</summary>
    public static @string MemString(this BenchmarkResult r) =>
        Sprintf("%8d B/op\t%8d allocs/op", [r.AllocedBytesPerOp(), r.AllocsPerOp()]);

    // Go's prettyPrint: ten places before the point, and four significant figures for a small number.
    private static string Metric(double x, @string unit) => Sprintf(Math.Abs(x) switch
    {
        0D or >= 999.95 => "%10.0f %s",
        >= 99.995 => "%12.1f %s",
        >= 9.9995 => "%13.2f %s",
        >= 0.99995 => "%14.3f %s",
        >= 0.099995 => "%15.4f %s",
        >= 0.0099995 => "%16.5f %s",
        >= 0.00099995 => "%17.6f %s",
        _ => "%18.7f %s"
    }, [x, unit]);
}
