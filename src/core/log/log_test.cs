// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

// These tests are too simple.
using bufio = bufio_package;
using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;
using testenv = go.@internal.testenv_package;
using Δio = io_package;
using Δos = os_package;
using exec = go.os.exec_package;
using Δregexp = regexp_package;
using Δruntime = runtime_package;
using strings = strings_package;
using Δsync = sync_package;
using testing = testing_package;
using time = time_package;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using go.@internal;
using go.os;
using static go.log_package;

partial class log_internal_test_package {

public static ref readonly @string Rdate => ref Rdateᵇ;
private static readonly @string Rdateᵇ = @"[0-9][0-9][0-9][0-9]/[0-9][0-9]/[0-9][0-9]"u8;
public static ref readonly @string Rtime => ref Rtimeᵇ;
private static readonly @string Rtimeᵇ = @"[0-9][0-9]:[0-9][0-9]:[0-9][0-9]"u8;
public static ref readonly @string Rmicroseconds => ref Rmicrosecondsᵇ;
private static readonly @string Rmicrosecondsᵇ = @"\.[0-9][0-9][0-9][0-9][0-9][0-9]"u8;
public static ref readonly @string Rline => ref Rlineᵇ;
private static readonly @string Rlineᵇ = @"(67|69):"u8; // must update if the calls to l.Printf / l.Print below move
public static ref readonly @string Rlongfile => ref Rlongfileᵇ;
private static readonly @string Rlongfileᵇ = ".*/[A-Za-z0-9_\\-]+\\.go:(67|69):";
public static ref readonly @string Rshortfile => ref Rshortfileᵇ;
private static readonly @string Rshortfileᵇ = "[A-Za-z0-9_\\-]+\\.go:(67|69):";

internal partial struct tester {
    internal nint flag;
    internal @string prefix;
    internal @string pattern; // regexp that log output must match; we add ^ and expected_text$ always
}

internal static slice<tester> tests = [
    // individual pieces:
    new(0, "", ""),
    new(0, "XXX", "XXX"),
    new(Ldate, "", Rdate + " "),
    new(Ltime, "", Rtime + " "),
    new((nint)((nint)Ltime | (nint)Lmsgprefix), "XXX", Rtime + " XXX"),
    new((nint)((nint)Ltime | (nint)Lmicroseconds), "", Rtime + Rmicroseconds + " "),
    new(Lmicroseconds, "", Rtime + Rmicroseconds + " "), // microsec implies time
    new(Llongfile, "", Rlongfile + " "),
    new(Lshortfile, "", Rshortfile + " "),
    new((nint)((nint)Llongfile | (nint)Lshortfile), "", Rshortfile + " "), // shortfile overrides longfile
    // everything at once:
    new((nint)((nint)(UntypedInt)((UntypedInt)(Ldate | Ltime) | Lmicroseconds) | (nint)Llongfile), "XXX", "XXX" + Rdate + " " + Rtime + Rmicroseconds + " " + Rlongfile + " "),
    new((nint)((nint)(UntypedInt)((UntypedInt)(Ldate | Ltime) | Lmicroseconds) | (nint)Lshortfile), "XXX", "XXX" + Rdate + " " + Rtime + Rmicroseconds + " " + Rshortfile + " "),
    new((nint)((nint)(UntypedInt)((UntypedInt)((UntypedInt)(Ldate | Ltime) | Lmicroseconds) | Llongfile) | (nint)Lmsgprefix), "XXX", Rdate + " " + Rtime + Rmicroseconds + " " + Rlongfile + " XXX"),
    new((nint)((nint)(UntypedInt)((UntypedInt)((UntypedInt)(Ldate | Ltime) | Lmicroseconds) | Lshortfile) | (nint)Lmsgprefix), "XXX", Rdate + " " + Rtime + Rmicroseconds + " " + Rshortfile + " XXX")
];

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object helloˢ = (@string)"hello"u8;
internal static readonly object worldˢ = (@string)"world"u8;
internal static readonly object patternDidNotCompileˢ = (@string)"pattern did not compile:"u8;

// Test using Println("hello", 23, "world") or using Printf("hello %d world", 23)
internal static void testPrint(ж<testing.T> t, nint flag, @string prefix, @string pattern, bool useFormat) {
    var buf = @new<strings.Builder>();
    SetOutput(new log_test_package.strings_BuilderжWriter(buf));
    SetFlags(flag);
    SetPrefix(prefix);
    if (useFormat) {
        Printf("hello %d world", (nint)23);
    } else {
        Println(helloˢ, (nint)23, worldˢ);
    }
    @string line = buf.String();
    line = line.slice(0, len(line) - 1);
    pattern = "^"u8 + pattern + "hello 23 world$"u8;
    var (matched, err) = Δregexp.MatchString(pattern, line);
    if (err != nil) {
        t.Fatal(patternDidNotCompileˢ, err);
    }
    if (!matched) {
        t.Errorf("log output should match %q is %q", pattern, line);
    }
    SetOutput(new Δos.FileжWriter(Δos.Stderr));
}

public static partial void TestDefault(ж<testing.T> t) {
    var got = Default(); if (got != std) {
        t.Errorf("Default [%p] should be std [%p]", got.OrTypedNil(), std.OrTypedNil());
    }
}

public static void TestAll(ж<testing.T> t) {
    foreach (var (_, testcase) in range(tests)) {
        testPrint(t, testcase.flag, testcase.prefix, testcase.pattern, false);
        testPrint(t, testcase.flag, testcase.prefix, testcase.pattern, true);
    }
}

// Hoisted Go string constant (single allocation; Go keeps it in RODATA)
internal static ref readonly @string testStringᶜ => ref testStringᶜᵇ;
private static readonly @string testStringᶜᵇ = "test"u8;

public static void TestOutput(ж<testing.T> t) {
    @string testString = testStringᶜ;
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    var l = New(new log_test_package.strings_BuilderжWriter(Ꮡb), ""u8, 0);
    l.Println(testString);
    @string expect = testString + "\n"; if (b.String() != expect) {
        t.Errorf("log output should match %q is %q", expect, b.String());
    }
}

public static void TestNonNewLogger(ж<testing.T> t) {
    ref var l = ref heap(new global::go.log_package.Logger(), out var Ꮡl);
    Ꮡl.SetOutput(new log_test_package.bytes_BufferжWriter(@new<bytes.Buffer>())); // minimal work to initialize a Logger
    Ꮡl.Print(helloˢ);
}

public static partial void TestOutputRace(ж<testing.T> t) {
    ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
    var l = New(new log_test_package.bytes_BufferжWriter(Ꮡb), ""u8, 0);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(100);
    for (nint i = 0; i < 100; i++) {
        var lʗ1 = l;
        goǃ([GoFunc("TestOutputRace.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            lʗ1.SetFlags(0);
            lʗ1.Output(0, ""u8);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string testˢ => ref testˢᵇ;
private static readonly @string testˢᵇ = "Test:"u8;
internal static ref readonly @string realityˢ => ref realityˢᵇ;
private static readonly @string realityˢᵇ = "Reality:"u8;
internal static readonly object messageDidNotMatchˢ = (@string)"message did not match pattern"u8;

public static void TestFlagAndPrefixSetting(ж<testing.T> t) {
    ref var b = ref heap(new bytes.Buffer(), out var Ꮡb);
    var l = New(new log_test_package.bytes_BufferжWriter(Ꮡb), testˢ, LstdFlags);
    nint f = l.Flags();
    if (f != LstdFlags) {
        t.Errorf("Flags 1: expected %x got %x", (nint)(LstdFlags), f);
    }
    l.SetFlags(f | (nint)Lmicroseconds);
    f = l.Flags();
    if (f != (nint)((nint)LstdFlags | (nint)Lmicroseconds)) {
        t.Errorf("Flags 2: expected %x got %x", (nint)((nint)LstdFlags | (nint)Lmicroseconds), f);
    }
    @string p = l.Prefix();
    if (p != "Test:"u8) {
        t.Errorf(@"Prefix: expected ""Test:"" got %q", p);
    }
    l.SetPrefix(realityˢ);
    p = l.Prefix();
    if (p != "Reality:"u8) {
        t.Errorf(@"Prefix: expected ""Reality:"" got %q", p);
    }
    // Verify a log message looks right, with our prefix and microseconds present.
    l.Print(helloˢ);
    @string pattern = "^Reality:" + Rdate + " " + Rtime + Rmicroseconds + " hello\n";
    var (matched, err) = Δregexp.Match(pattern, b.Bytes());
    if (err != nil) {
        t.Fatalf("pattern %q did not compile: %s", pattern, err);
    }
    if (!matched) {
        t.Error(messageDidNotMatchˢ);
    }

    // Ensure that a newline is added only if the buffer lacks a newline suffix.
    b.Reset();
    l.SetFlags(0);
    l.SetPrefix("\n");
    l.Output(0, ""u8);
    @string got = Ꮡb.String(); if (got != "\n"u8) {
        t.Errorf("message mismatch:\ngot  %q\nwant %q", got, (@string)"\n");
    }
}

public static void TestUTCFlag(ж<testing.T> t) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    var l = New(new log_test_package.strings_BuilderжWriter(Ꮡb), testˢ, LstdFlags);
    l.SetFlags((nint)((nint)(UntypedInt)(Ldate | Ltime) | (nint)LUTC));
    // Verify a log message looks right in the right time zone. Quantize to the second only.
    var now = time.Now().UTC();
    l.Print(helloˢ);
    @string want = fmt.Sprintf("Test:%d/%.2d/%.2d %.2d:%.2d:%.2d hello\n"u8,
        now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second());
    @string got = b.String();
    if (got == want) {
        return;
    }
    // It's possible we crossed a second boundary between getting now and logging,
    // so add a second and try again. This should very nearly always work.
    now = now.Add(time.Second);
    want = fmt.Sprintf("Test:%d/%.2d/%.2d %.2d:%.2d:%.2d hello\n"u8,
        now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second());
    if (got == want) {
        return;
    }
    t.Errorf("got %q; want %q", got, want);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string headerˢ => ref headerˢᵇ;
private static readonly @string headerˢᵇ = "Header:"u8;
internal static readonly object nonEmptyˢ = (@string)"non-empty"u8;
internal static ref readonly @string headerˢ2 => ref headerˢ2ᵇ;
private static readonly @string headerˢ2ᵇ = "Header"u8;

public static void TestEmptyPrintCreatesLine(ж<testing.T> t) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    var l = New(new log_test_package.strings_BuilderжWriter(Ꮡb), headerˢ, LstdFlags);
    l.Print();
    l.Println(nonEmptyˢ);
    @string output = b.String();
    {
        nint n = strings.Count(output, headerˢ2); if (n != 2) {
            t.Errorf("expected 2 headers, got %d", n);
        }
    }
    {
        nint n = strings.Count(output, "\n"); if (n != 2) {
            t.Errorf("expected 2 lines, got %d", n);
        }
    }
}

public static void TestDiscard(ж<testing.T> t) {
    var l = New(Δio.Discard, ""u8, 0);
    @string s = strings.Repeat("a", 102400);
    var lʗ1 = l;
    var c = testing.AllocsPerRun(100, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestDiscard.func1")] () => {
        lʗ1.Printf("%s", s);
    });
    // One allocation for slice passed to Printf,
    // but none for formatting of long string.
    if (c > 1D) {
        t.Errorf("got %v allocs, want at most 1", c);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object skippingTestInShortModeˢ = (@string)"skipping test in short mode"u8;
internal static readonly object fatalˢ = (@string)"Fatal"u8;
internal static readonly object fatallnˢ = (@string)"Fatalln"u8;
internal static ref readonly @string outputˢ => ref outputˢᵇ;
private static readonly @string outputˢᵇ = "Output"u8;
internal static readonly object panicˢ = (@string)"Panic"u8;
internal static readonly object defaultFatalˢ = (@string)"Default.Fatal"u8;
internal static readonly object defaultFatallnˢ = (@string)"Default.Fatalln"u8;
internal static ref readonly @string defaultOutputˢ => ref defaultOutputˢᵇ;
private static readonly @string defaultOutputˢᵇ = "Default.Output"u8;
internal static readonly object defaultPanicˢ = (@string)"Default.Panic"u8;
internal static ref readonly @string testCount1ˢ => ref testCount1ˢᵇ;
private static readonly @string testCount1ˢᵇ = "-test.count=1"u8;

internal partial struct TestCallDepth_tests /*dyn*/ {
    internal @string name;
    internal Action log;
}

// Hoisted Go string constant (single allocation; Go keeps it in RODATA)
internal static ref readonly @string envVarᶜ => ref envVarᶜᵇ;
private static readonly @string envVarᶜᵇ = "LOGTEST_CALL_DEPTH"u8;

public static partial void TestCallDepth(ж<testing.T> t) {
    if (testing.Short()) {
        t.Skip(skippingTestInShortModeˢ);
    }

    testenv.MustHaveExec(new log_test_package.testing_TжTB(t));
    var (ep, err) = Δos.Executable();
    if (err != nil) {
        t.Fatalf("Executable failed: %v", err);
    }

    var tests = new TestCallDepth_tests[]{
        new("Fatal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func1")] () => {
            Fatal(fatalˢ);
        }),
        new("Fatalf", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func2")] () => {
            Fatalf("Fatalf");
        }),
        new("Fatalln", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func3")] () => {
            Fatalln(fatallnˢ);
        }),
        new("Output", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func4")] () => {
            Output(1, outputˢ);
        }),
        new("Panic", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func5")] () => {
            Panic(panicˢ);
        }),
        new("Panicf", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func6")] () => {
            Panicf("Panicf");
        }),
        new("Panicln", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func7")] () => {
            Panicf("Panicln");
        }),
        new("Default.Fatal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func8")] () => {
            Default().Fatal(defaultFatalˢ);
        }),
        new("Default.Fatalf", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func9")] () => {
            Default().Fatalf("Default.Fatalf");
        }),
        new("Default.Fatalln", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func10")] () => {
            Default().Fatalln(defaultFatallnˢ);
        }),
        new("Default.Output", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func11")] () => {
            Default().Output(1, defaultOutputˢ);
        }),
        new("Default.Panic", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func12")] () => {
            Default().Panic(defaultPanicˢ);
        }),
        new("Default.Panicf", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func13")] () => {
            Default().Panicf("Default.Panicf");
        }),
        new("Default.Panicln", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestCallDepth.func14")] () => {
            Default().Panicf("Default.Panicln");
        })
    }.slice();

    // calculate the line offset until the first test case
    var (_, _, line, ok) = Δruntime.Caller(0);
    if (!ok) {
        t.Fatalf("runtime.Caller failed");
    }
    line -= len(tests) + 3;

    foreach (var (i, vᴛ1) in range(tests)) {
        ref var tt = ref heap(new TestCallDepth_tests(), out var Ꮡtt);
        tt = vᴛ1;

        var ttʗ1 = tt;
        t.Run(tt.name, [GoFunc("TestCallDepth.func15")] (ж<testing.T> tΔ1) => {
            // some of these calls uses os.Exit() to spawn a command and capture output
            @string envVar = envVarᶜ;
            if (Δos.Getenv(envVar) == "1"u8) {
                SetFlags(Lshortfile);
                ttʗ1.log();
                Δos.Exit(1);
            }

            // spawn test executable
            var evalᴛ1 = tΔ1.Name();
            var evalᴛ2 = Δregexp.QuoteMeta(evalᴛ1);
            var cmd = testenv.Command(new log_test_package.testing_TжTB(tΔ1), ep,
                "-test.run=^"u8 + evalᴛ2 + "$"u8,
                testCount1ˢ);
            cmd.Env = append(cmd.Environ(), envVar + "=1");

            var (@out, errΔ1) = cmd.CombinedOutput();
            var (_, okΔ1) = errors.AsType<ж<exec.ExitError>>(errΔ1); if (!okΔ1) {
                tΔ1.Fatalf("expected exec.ExitError: %v", errΔ1);
            }

            (_, var firstLine, errΔ1) = bufio.ScanLines(@out, true);
            if (errΔ1 != nil) {
                tΔ1.Fatalf("failed to split line: %v", errΔ1);
            }
            @string got = (@string)firstLine;

            @string want = fmt.Sprintf(
                "log_test.go:%d: %s"u8,
                line + i, ttʗ1.name);
            if (got != want) {
                tΔ1.Errorf(
                    "output from %s() mismatch:\n\t got: %s\n\twant: %s",
                    ttʗ1.name, got, want);
            }
        });
    }
}

public static void BenchmarkItoa(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    ref var dst = ref heap<slice<byte>>(new slice<byte>(0, 64), out var Ꮡdst);
    for (nint i = 0; i < b.N; i++) {
        dst = dst[0..0];
        itoa(ref dst, 2015, 4);   // year
        itoa(ref dst, 1, 2);      // month
        itoa(ref dst, 30, 2);     // day
        itoa(ref dst, 12, 2);     // hour
        itoa(ref dst, 56, 2);     // minute
        itoa(ref dst, 0, 2);      // second
        itoa(ref dst, 987654, 6); // microsecond
    }
}

// Hoisted Go string constant (single allocation; Go keeps it in RODATA)
internal static ref readonly @string testStringᶜ1 => ref testStringᶜ1ᵇ;
private static readonly @string testStringᶜ1ᵇ = "test"u8;

public static void BenchmarkPrintln(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    @string testString = testStringᶜ1;
    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
    var l = New(new log_test_package.bytes_BufferжWriter(Ꮡbuf), ""u8, LstdFlags);
    b.ReportAllocs();
    for (nint i = 0; i < b.N; i++) {
        buf.Reset();
        l.Println(testString);
    }
}

// Hoisted Go string constant (single allocation; Go keeps it in RODATA)
internal static ref readonly @string testStringᶜ2 => ref testStringᶜ2ᵇ;
private static readonly @string testStringᶜ2ᵇ = "test"u8;

public static void BenchmarkPrintlnNoFlags(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    @string testString = testStringᶜ2;
    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
    var l = New(new log_test_package.bytes_BufferжWriter(Ꮡbuf), ""u8, 0);
    b.ReportAllocs();
    for (nint i = 0; i < b.N; i++) {
        buf.Reset();
        l.Println(testString);
    }
}

// discard is identical to io.Discard,
// but copied here to avoid the io.Discard optimization in Logger.
internal partial struct discard {
}

internal static (nint, error) Write⁔(/*this*/ discard _, slice<byte> p) {
    return (len(p), default);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string prefixˢ => ref prefixˢᵇ;
private static readonly @string prefixˢᵇ = "prefix: "u8;
internal static ref readonly @string helloWorldˢ => ref helloWorldˢᵇ;
private static readonly @string helloWorldˢᵇ = "hello, world!"u8;

public static partial void BenchmarkConcurrent(ж<testing.B> b) {
    var l = New(new discard(), prefixˢ, (nint)((nint)(UntypedInt)((UntypedInt)((UntypedInt)(Ldate | Ltime) | Lmicroseconds) | Llongfile) | (nint)Lmsgprefix));
    ref var group = ref heap(new Δsync.WaitGroup(), out var Ꮡgroup);
    for (nint i = Δruntime.NumCPU(); i > 0; i--) {
        Ꮡgroup.Add(1);
        var lʗ1 = l;
        goǃ([GoFunc("BenchmarkConcurrent.func1")] () => { GoFrame ᒐ = default; try {
            for (nint iΔ1 = 0; iΔ1 < b.Value.N; iΔ1++) {
                lʗ1.Output(0, helloWorldˢ);
            }
            defer(Ꮡgroup.Done, ref ᒐ);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡgroup.Wait();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object fizzbuzzˢ = (@string)"fizzbuzz"u8;

public static void BenchmarkDiscard(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    var l = New(Δio.Discard, ""u8, (nint)((nint)LstdFlags | (nint)Lshortfile));
    b.ReportAllocs();
    for (nint i = 0; i < b.N; i++) {
        l.Printf("processing %d objects from bucket %q", (nint)1234, fizzbuzzˢ);
    }
}

} // end log_internal_test_package
