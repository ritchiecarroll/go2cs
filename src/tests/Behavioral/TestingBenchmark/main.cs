namespace go;

using context = context_package;
using errors = errors_package;
using flag = flag_package;
using fmt = fmt_package;
using os = os_package;
using atomic = sync.atomic_package;
using testing = testing_package;
using time = time_package;
using System.Runtime.CompilerServices;
using fs = io.fs_package;
using io;
using sync;

partial class main_package {

internal static partial void panics(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("panics.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panics:", r);
        }
    }, ref ᒐ);

    f();
    fmt.Println(name, "does not panic");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void results() {
    ref var r = ref heap<testing.BenchmarkResult>(new testing.BenchmarkResult(N: 100, T: 240 * time.Nanosecond), out var Ꮡr);
    fmt.Printf("%q %d\n"u8, r.String(), r.NsPerOp());

    r = new testing.BenchmarkResult(
        N: 7, T: 123456789, Bytes: 4096, MemAllocs: 21, MemBytes: 7000,
        Extra: new map<@string, float64>{["z/op"] = 1e-5D, ["a/op"] = 12.3456D}
    );
    fmt.Printf("%q %q\n"u8, r.String(), r.MemString());
    var evalᴛ1 = r.AllocsPerOp();
    var evalᴛ2 = r.AllocedBytesPerOp();
    fmt.Println(r, evalᴛ1, evalᴛ2);

    (r.Extra["ns/op"], r.Extra["MB/s"], r.Extra["allocs/op"], r.Extra["B/op"]) = (5D, 2.5D, 9D, 11D);
    var evalᴛ3 = r.NsPerOp();
    var evalᴛ4 = r.AllocsPerOp();
    var evalᴛ5 = r.AllocedBytesPerOp();
    fmt.Println(r, evalᴛ3, evalᴛ4, evalᴛ5);

    var rʗ1 = r;
    panics("a comparison of two results", [GoFunc("results.func1")] () => {
        fmt.Println(AreEqual(((any)rʗ1), ((any)rʗ1)));
    });
}

internal static void timer() {
    ref var counts = ref heap<slice<nint>>(out var Ꮡcounts);

    var r = testing.Benchmark([GoFunc("timer.func1")] (ж<testing.B> b) => {
        Ꮡcounts.ValueSlot = append(Ꮡcounts.ValueSlot, (~b).N);
        b.StopTimer();
        time.Sleep(400 * time.Millisecond);
        b.StartTimer();

        for (nint i = 0; i < (~b).N; i++) {
            time.Sleep(20 * time.Millisecond);
        }

        b.SetBytes(3);
        b.ReportMetric((float64)(~b).N, "rounds");
    });
    var evalᴛ1 = r.NsPerOp();
    var evalᴛ2 = evalᴛ1 >= 20000000;
    var evalᴛ3 = r.NsPerOp();
    fmt.Println(counts, r.N, r.Bytes, r.Extra, evalᴛ2, evalᴛ3 < 120000000);

    r = testing.Benchmark([GoFunc("timer.func2")] (ж<testing.B> b) => {
        time.Sleep(400 * time.Millisecond);
        b.ReportMetric(1D, "gone");
        b.ResetTimer();
    });
    fmt.Println(r.T < 100 * time.Millisecond, r.Extra);
}

internal static void loop() {
    nint runs = 0;
    nint rounds = 0;

    var r = testing.Benchmark([GoFunc("loop.func1")] (ж<testing.B> b) => {
        runs++;

        while (b.Loop()) {
            rounds++;
        }
    });
    fmt.Println(runs, rounds, r.N);

    r = testing.Benchmark([GoFunc("loop.func2")] (ж<testing.B> b) => {
        while (b.Loop()) {
            b.StopTimer();
        }

        fmt.Println("not reached");
    });
    fmt.Println(r.N);
}

internal static void sub() {
    nint outer = 0;

    var r = testing.Benchmark([GoFunc("sub.func1")] (ж<testing.B> b) => {
        outer++;

        var a = b.Run("a", [GoFunc("sub.func1.1")] (ж<testing.B> bΔ1) => {
            bΔ1.SetBytes(8);
            bΔ1.ReportMetric(100D, "ns/op");
            bΔ1.ReportMetric(3D, "allocs/op");
            bΔ1.ReportMetric(5D, "B/op");
        });
        var c = b.Run("c", [GoFunc("sub.func1.2")] (ж<testing.B> bΔ2) => {
            bΔ2.SetBytes(4);
            bΔ2.ReportMetric(50D, "ns/op");
            bΔ2.ReportMetric(1D, "allocs/op");
            bΔ2.ReportMetric(6D, "B/op");
        });
        var evalᴛ1 = b.Failed();
        fmt.Println(a, c, (~b).N, evalᴛ1);
    });
    fmt.Println(outer, r);

    testing.Benchmark([GoFunc("sub.func2")] (ж<testing.B> b) => {
        fmt.Println(b.Run("skips", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("sub.func2.1")] (ж<testing.B> bΔ1) => {
            bΔ1.Skip((@string)"skipped");
        }), b.Failed(), b.Skipped());
        fmt.Println(b.Run("fails", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("sub.func2.2")] (ж<testing.B> bΔ2) => {
            bΔ2.Error((@string)"failed");
        }), b.Failed());
    });
}

internal static void parallel() {
    ref var rounds = ref heap(new atomic.Int64(), out var Ꮡrounds);
    ref var workers = ref heap(new atomic.Int64(), out var Ꮡworkers);

    var r = testing.Benchmark([GoFunc("parallel.func1")] (ж<testing.B> b) => {
        Ꮡrounds.Store(0);
        Ꮡworkers.Store(0);
        b.SetParallelism(3);
        b.RunParallel([GoFunc("parallel.func1.1")] (ж<testing.PB> pb) => {
            Ꮡworkers.Add(1);

            while (pb.Next()) {
                Ꮡrounds.Add(1);
            }
        });
    });
    fmt.Println(r.N, Ꮡrounds.Load(), Ꮡworkers.Load() % 3, Ꮡworkers.Load() > 0);

    r = testing.Benchmark([GoFunc("parallel.func2")] (ж<testing.B> b) => {
        b.RunParallel([GoFunc("parallel.func2.1")] (ж<testing.PB> pb) => {
        });
        fmt.Println("not reached");
    });
    fmt.Println(r.N);
}

internal static void ends() {
    nint runs = 0;
    var fails = testing.Benchmark([GoFunc("ends.func1")] (ж<testing.B> b) => {
        runs++;
        b.Fatal((@string)"failed");
    });
    var skips = testing.Benchmark([GoFunc("ends.func2")] (ж<testing.B> b) => {
        runs++;
        b.SkipNow();
    });
    fmt.Println(runs, fails.N, skips.N);
}

internal static void common() {
    ref var order = ref heap<slice<@string>>(out var Ꮡorder);
    @string dir = default;
    os.Setenv("GO2CS_BENCHMARK", "before");
    var (wd, _) = os.Getwd();

    testing.Benchmark([MethodImpl(MethodImplOptions.NoInlining), GoFunc("common.func1")] (ж<testing.B> b) => {
        if (dir != ""u8) {
            return;
        }

        var ctx = b.Context();
        dir = b.TempDir();
        var (info, errΔ1) = os.Stat(b.TempDir());
        fmt.Println(info.IsDir(), errΔ1, ctx.Err());
        b.Setenv("GO2CS_BENCHMARK", "in");
        b.Chdir(dir);
        var ctxʗ1 = ctx;
        b.Cleanup([MethodImpl(MethodImplOptions.NoInlining), GoFunc("common.func1.1")] () => {
            var evalᴛ1 = ctxʗ1.Err();
            var evalᴛ2 = errors.Is(evalᴛ1, context.Canceled);
            var evalᴛ3 = fmt.Sprint(evalᴛ2);
            Ꮡorder.ValueSlot = append(Ꮡorder.ValueSlot, (@string)"first", evalᴛ3);
        });
        b.Cleanup([GoFunc("common.func1.2")] () => {
            Ꮡorder.ValueSlot = append(Ꮡorder.ValueSlot, (@string)"second");
        });
        var evalᴛ4 = os.Getenv("GO2CS_BENCHMARK");
        Ꮡorder.ValueSlot = append(Ꮡorder.ValueSlot, evalᴛ4);
    });

    var (_, err) = os.Stat(dir);
    var (now, _) = os.Getwd();
    var evalᴛ5 = os.IsNotExist(err);
    var evalᴛ6 = os.Getenv("GO2CS_BENCHMARK");
    fmt.Println(order, evalᴛ5, evalᴛ6, now == wd);

    panics("a metric without a unit", [GoFunc("common.func2")] () => {
        @new<testing.B>().ReportMetric(1D, "");
    });
    panics("a unit with a space", [GoFunc("common.func3")] () => {
        @new<testing.B>().ReportMetric(1D, "a b");
    });
}

internal static void main() {
    panics("a log before testing.Init", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
        @new<testing.B>().Log((@string)"x");
    });
    testing.Init();

    var err = flag.Set("test.benchtime", "3x"); if (err != nil) {
        fmt.Println(err);
    }

    results();
    timer();
    loop();
    sub();
    parallel();
    ends();
    common();
}

} // end main_package
