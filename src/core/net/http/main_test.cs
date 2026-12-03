// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.net;

using fmt = fmt_package;
using io = io_package;
using log = log_package;
using Δhttp = global::go.net.http_package;
using os = os_package;
using runtime = runtime_package;
using slices = slices_package;
using strings = strings_package;
using testing = testing_package;
using time = time_package;
using global::go.net;
using iter = iter_package;
using static global::go.net.http_internal_test_package;

partial class http_test_package {

internal static ж<log.Logger> quietLog = log.New(io.Discard, "", 0);

public static void TestMain(ж<testing.M> m) {
    http_internal_test_package.MaxWriteWaitBeforeConnReuse.Value = (time.Duration)(3600000000000L);
    nint v = m.Run();
    if (v == 0 && goroutineLeaked()) {
        os.Exit(1);
    }
    os.Exit(v);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string testingMBeforeFunc1ˢ => ref testingMBeforeFunc1ˢᵇ;
private static readonly @string testingMBeforeFunc1ˢᵇ = "testing.(*M).before.func1"u8;
internal static ref readonly @string osSignalSignalRecvˢ => ref osSignalSignalRecvˢᵇ;
private static readonly @string osSignalSignalRecvˢᵇ = "os/signal.signal_recv"u8;
internal static ref readonly @string createdByNetStartServerˢ => ref createdByNetStartServerˢᵇ;
private static readonly @string createdByNetStartServerˢᵇ = "created by net.startServer"u8;
internal static ref readonly @string createdByTestingRunTestsˢ => ref createdByTestingRunTestsˢᵇ;
private static readonly @string createdByTestingRunTestsˢᵇ = "created by testing.RunTests"u8;
internal static ref readonly @string closeWriteAndWaitˢ => ref closeWriteAndWaitˢᵇ;
private static readonly @string closeWriteAndWaitˢᵇ = "closeWriteAndWait"u8;
internal static ref readonly @string testingMainˢ => ref testingMainˢᵇ;
private static readonly @string testingMainˢᵇ = "testing.Main("u8;
internal static ref readonly @string runtimeGoexitˢ => ref runtimeGoexitˢᵇ;
private static readonly @string runtimeGoexitˢᵇ = "runtime.goexit"u8;
internal static ref readonly @string createdByRuntimeGcˢ => ref createdByRuntimeGcˢᵇ;
private static readonly @string createdByRuntimeGcˢᵇ = "created by runtime.gc"u8;
internal static ref readonly @string interestingGoroutinesˢ => ref interestingGoroutinesˢᵇ;
private static readonly @string interestingGoroutinesˢᵇ = "interestingGoroutines"u8;
internal static ref readonly @string runtimeMHeapScavengerˢ => ref runtimeMHeapScavengerˢᵇ;
private static readonly @string runtimeMHeapScavengerˢᵇ = "runtime.MHeap_Scavenger"u8;

internal static partial slice<@string> /*gs*/ interestingGoroutines() {
    slice<@string> gs = default;

    var buf = new slice<byte>((2 << 20));
    buf = buf.slice(0, runtime.Stack(buf, true));
    // for g := range strings.SplitSeq(string(buf), "\n\n")
    var seqᴛ1 = strings.SplitSeq((@string)buf, "\n\n");
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("interestingGoroutines-range1")] (@string g) => {
        rangeᴛ1.Enter();
        var (_, stack, _) = strings.Cut(g, "\n");
        stack = strings.TrimSpace(stack);
        if (stack == ""u8 || strings.Contains(stack, testingMBeforeFunc1ˢ) || strings.Contains(stack, osSignalSignalRecvˢ) || strings.Contains(stack, createdByNetStartServerˢ) || strings.Contains(stack, createdByTestingRunTestsˢ) || strings.Contains(stack, closeWriteAndWaitˢ) || strings.Contains(stack, testingMainˢ) ||
            // These only show up with GOTRACEBACK=2; Issue 5005 (comment 28)
            strings.Contains(stack, runtimeGoexitˢ) || strings.Contains(stack, createdByRuntimeGcˢ) || strings.Contains(stack, interestingGoroutinesˢ) || strings.Contains(stack, runtimeMHeapScavengerˢ)) {
            return rangeᴛ1.Continue();
        }
        gs = append(gs, stack);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    slices.Sort<slice<@string>, @string>(gs);
    return gs;
}

// Verify the other tests didn't leave any goroutines running.
internal static bool goroutineLeaked() {
    if (testing.Short() || runningBenchmarks()) {
        // Don't worry about goroutine leaks in -short mode or in
        // benchmark mode. Too distracting when there are false positives.
        return false;
    }

    map<@string, nint> stackCount = default;
    for (nint i = 0; i < 5; i++) {
        nint n = 0;
        stackCount = new map<@string, nint>();
        var gs = interestingGoroutines();
        foreach (var (_, g) in range(gs)) {
            stackCount[g]++;
            n++;
        }
        if (n == 0) {
            return false;
        }
        // Wait for goroutines to schedule and die off:
        time.Sleep(100 * time.Millisecond);
    }
    fmt.Fprintf(new os.FileжWriter(os.Stderr), "Too many goroutines running after net/http test(s).\n"u8);
    foreach (var (stack, count) in stackCount) {
        fmt.Fprintf(new os.FileжWriter(os.Stderr), "%d instances of:\n%s\n"u8, count, stack);
    }
    return true;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string http2ˢ => ref http2ˢᵇ;
private static readonly @string http2ˢᵇ = "HTTP2"u8;

// setParallel marks t as a parallel test if we're in short mode
// (all.bash), but as a serial test otherwise. Using t.Parallel isn't
// compatible with the afterTest func in non-short mode.
internal static void setParallel(ж<testing.T> t) {
    if (strings.Contains(t.Name(), http2ˢ)) {
        http_internal_test_package.CondSkipHTTP2(new http_test_package.testing_TжTB(t));
    }
    if (testing.Short()) {
        t.Parallel();
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string testBenchˢ => ref testBenchˢᵇ;
private static readonly @string testBenchˢᵇ = "-test.bench="u8;

internal static bool runningBenchmarks() {
    foreach (var (i, arg) in range(os.Args)) {
        if (strings.HasPrefix(arg, testBenchˢ) && !strings.HasSuffix(arg, "=")) {
            return true;
        }
        if (arg == "-test.bench"u8 && i < len(os.Args) - 1 && os.Args[i + 1] != "") {
            return true;
        }
    }
    return false;
}

internal static bool leakReported;

internal static void afterTest(testing.TB t) {
    Δhttp.DefaultTransport._<ж<Δhttp.Transport>>().CloseIdleConnections();
    if (testing.Short()) {
        return;
    }
    if (leakReported) {
        // To avoid confusion, only report the first leak of each test run.
        // After the first leak has been reported, we can't tell whether the leaked
        // goroutines are a new leak from a subsequent test or just the same
        // goroutines from the first leak still hanging around, and we may add a lot
        // of latency waiting for them to exit at the end of each test.
        return;
    }

    // We shouldn't be running the leak check for parallel tests, because we might
    // report the goroutines from a test that is still running as a leak from a
    // completely separate test that has just finished. So we use non-atomic loads
    // and stores for the leakReported variable, and store every time we start a
    // leak check so that the race detector will flag concurrent leak checks as a
    // race even if we don't detect any leaks.
    leakReported = true;

    @string bad = default;
    var badSubstring = new map<@string, @string>{
        [").readLoop("] = "a Transport",
        [").writeLoop("] = "a Transport",
        ["created by net/http/httptest.(*Server).Start"] = "an httptest.Server",
        ["timeoutHandler"] = "a TimeoutHandler",
        ["net.(*netFD).connect("] = "a timing out dial",
        [").noteClientGone("] = "a closenotifier sender"
    };
    @string stacks = default;
    for (nint i = 0; i < 2500; i++) {
        bad = ""u8;
        stacks = strings.Join(interestingGoroutines(), "\n\n");
        foreach (var (substr, what) in badSubstring) {
            if (strings.Contains(stacks, substr)) {
                bad = what;
            }
        }
        if (bad == ""u8) {
            leakReported = false;
            return;
        }
        // Bad stuff found, but goroutines might just still be
        // shutting down, so give it some time.
        time.Sleep(1 * time.Millisecond);
    }
    t.Errorf("Test appears to have leaked %s:\n%s", bad, stacks);
}

// waitCondition waits for fn to return true,
// checking immediately and then at exponentially increasing intervals.
internal static void waitCondition(testing.TB t, time.Duration delay, Func<time.Duration, bool> fn) {
    t.Helper();
    var start = time.Now();
    time.Duration since = default;
    while (!fn(since)) {
        time.Sleep(delay);
        delay = 2 * delay - (delay / 2); // 1.5x, rounded up
        since = time.Since(start);
    }
}

} // end http_test_package
