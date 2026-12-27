using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Threading;
using go;
using static go.builtin;

// Prints the first go.sort frame above a sort.Slice comparator, as the converted runtime resolves it (runtime.Caller):
// "<file>.go:<line>" when go.sort's .pdb is beside the application, "none" when it is not. The file:line of a std frame
// comes from the PACKAGE's symbol file and nowhere else, so this is what a NuGet consumer's traceback can show.
public static class Program
{
    public static int Main(string[] args)
    {
    #if PLATFORM_SYMBOLS
        // The panic of a callback of os.Expand, uncaught: its text gives the frame of os.Expand its line (J420).
        if (args.Length == 1 && args[0] == "panic")
            os_package.Expand("$A"u8, _ => throw panic("in a callback of os.Expand"));
    #endif

        slice<nint> s = new nint[] { 3, 1, 2 }.slice();
        string found = "none";

        sort_package.Slice(s, (nint i, nint j) =>
        {
            for (nint skip = 1; skip < 8 && found == "none"; skip++)
            {
                (uintptr _, @string file, nint line, bool ok) = runtime_package.Caller(skip);
                string name = System.IO.Path.GetFileName(file.ToString());

                if (ok && line > 0 && (name == "zsortfunc.go" || name == "slice.go"))
                    found = $"{name}:{line}";
            }

            return s[i] < s[j];
        });

        System.Console.WriteLine("PACKAGE-SYMBOLS: " + found);
    #if PLATFORM_SYMBOLS
        System.Console.WriteLine("PLATFORM-SYMBOLS: " + PlatformFrame());
    #endif
        System.Console.WriteLine("STRUCTURAL-ASSERT: " + StructuralAssert());
        System.Console.WriteLine("GENERIC-ASSERT: " + genericassert_package.Read());
        System.Console.WriteLine("GOSCHED-ESCALATION: " + MeasureGoschedEscalation());
        return 0;
    }

#if PLATFORM_SYMBOLS
    // The line of the os.Expand frame above its callback, through runtime.CallersFrames. go.os has a build for each
    // platform, so its symbol file is the running platform's or the line is another function's (J420).
    private static string PlatformFrame()
    {
        string found = "none";

        os_package.Expand("$A"u8, _ =>
        {
            slice<uintptr> pcs = new uintptr[16].slice();
            var frames = runtime_package.CallersFrames(pcs[..(int)runtime_package.Callers(0, pcs)]);

            for (bool more = true; more;)
            {
                (runtime_package.Frame frame, more) = frames.Next();

                if (frame.Function.ToString() == "os.Expand")
                    found = $"{System.IO.Path.GetFileName(frame.File.ToString())}:{frame.Line}";
            }

            return "";
        });

        return found;
    }
#endif

    // Two type assertions the runtime settles from the value's method set, as a Go program's v.(I) does whenever the
    // value's managed type does not declare I (P2, 2026-11-21, COORD ruling for train 2). In Go:
    //     var v any = sort.IntSlice{3, 1, 2}
    //     _, ok := v.(runtime.Error)    // false: IntSlice has no Error or RuntimeError method
    //     var p any = new(runtime.PanicNilError)
    //     _, ok = p.(error)             // true: *PanicNilError has Error
    // Both reach builtin.Implements, then StructurallyImplements and the extension-method scan, keyed by a type of a
    // go.* package. Under Native AOT that scan read a metadata token the runtime does not have and threw (train 1, B3
    // A1), so every AOT program that took such an assertion died. The second also needs an error shell over the
    // pointer box, which declares no error: the generic shell is error<PanicNilError box>, a generic type closed at
    // run time that Native AOT did not compile ahead, so it reads TRUE only through a shell that closes nothing.
    // Judged: false, then true.
    private static string StructuralAssert()
    {
        object v = new sort_package.IntSlice(new nint[] { 3, 1, 2 }.slice());
        (runtime_package.Error _, bool miss) = v._<runtime_package.Error>(ᐧ);

        object p = @new<runtime_package.PanicNilError>();
        (error _, bool hit) = p._<error>(ᐧ);

        return $"sort.IntSlice is runtime.Error: {(miss ? "true" : "false")}; " +
            $"*runtime.PanicNilError is error: {(hit ? "true" : "false")}";
    }

    // The Gosched escalation's clock as THIS deployment binds it (C1, 2026-11-08, COORD ruling for the .3 release
    // aot-smoke).
    // runtime.Gosched escalates every 64th consecutive inert yield to a 1 ms wait: on macOS a kqueue timer with
    // NOTE_CRITICAL, reached through golib's [LibraryImport("libc")], with Thread.Sleep(1) as the fallback when the
    // import does not bind (~9 ms on osx-arm64; docs/phase4/DESIGN-darwin-gosched-clock.md). 6,400 lone calls on a
    // fresh thread make about 100 escalations, and the slowest 1 in 64 calls are those escalations: their p50 and max
    // are printed.
    // MEASURED, NOT JUDGED: the driver prints the line and never fails on it.
    private static string MeasureGoschedEscalation()
    {
        const int calls = 64 * 100;
        double[] ms = new double[calls];

        var worker = new Thread(() =>
        {
            for (int i = 0; i < calls; i++)
            {
                long started = Stopwatch.GetTimestamp();
                runtime_package.Gosched();
                ms[i] = (Stopwatch.GetTimestamp() - started) * 1000.0 / Stopwatch.Frequency;
            }
        });

        worker.Start();
        worker.Join();

        System.Array.Sort(ms);
        int slowest = calls / 64;
        double p50 = ms[calls - slowest + slowest / 2];

        return $"slowest {slowest} of {calls} calls p50={p50:F3} ms max={ms[calls - 1]:F3} ms " +
            $"({RuntimeInformation.RuntimeIdentifier})";
    }
}
