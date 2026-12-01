namespace go;

using fmt = fmt_package;
using Δnet = net_package;
using Δos = os_package;
using exec = go.os.exec_package;
using Δruntime = runtime_package;
using debug = go.runtime.debug_package;
using sort = sort_package;
using strconv = strconv_package;
using time = time_package;
using go.os;
using go.runtime;
using Δio = io_package;

partial class main_package {

internal static Func<(Action, Action)> newManagedEvent;

internal static Func<(Action, Action)> newNativeFlag;

internal static Func<bool, (Action, Action)> newBracketedFlag;

internal static Func<(int64, int64, int64, int64, bool)> counters;

internal static Action<nint, Action> nestedNative;

internal static Func<(int64, int64, bool)> balance;

internal static bool reading = Δos.Getenv("MN_INV_READING") == "1"u8;

internal static (Action wait, Action set) channelEvent() {
    var ch = new channel<EmptyStruct>(0);
    var chʗ1 = ch;

    var chʗ2 = ch;
    return ([GoFunc("channelEvent.func1")] () => {
        ᐸꟷ(chʗ1);
    }, [GoFunc("channelEvent.func2")] () => {
        close(chʗ2);
    });
}

internal static void blocker(channel<EmptyStruct> gate, Action wait, channel/*<-*/<nint> done) {
    ᐸꟷ(gate);
    wait();
    done.ᐸꟷ(1);
}

internal static nint blockAll(nint k, Action wait, Action set) {
    return blockAllThen(k, wait, set, default);
}

internal static partial nint blockAllThen(nint k, Action wait, Action set, Action blocked) {
    var gate = new channel<EmptyStruct>(0);
    var done = new channel<nint>(k);
    for (nint i = 0; i < k; i++) {
        goǃ(blocker, gate, wait, done.AsSendOnly());
    }
    close(gate);
    time.Sleep(50 * time.Millisecond);
    if (blocked != nil) {
        blocked();
    }
    set();
    nint n = 0;
    for (nint i = 0; i < k; i++) {
        n += ᐸꟷ(done);
    }
    return n;
}

internal static void v1(nint k) {
    var mk = newManagedEvent;
    if (mk == nil) {
        mk = channelEvent;
    }
    var (ww, ws) = channelEvent();
    blockAll(k, ww, ws);
    int64 i0 = default;
    int64 s0 = default;
    int64 i1 = default;
    int64 s1 = default;
    var on = false;
    if (counters != nil) {
        (_, _, i0, s0, _) = counters();
    }
    var (wait, set) = mk();
    var ok = blockAllThen(k, wait, set, [GoFunc("v1.func1")] () => {
        if (counters != nil) {
            (_, _, i1, s1, on) = counters();
        }
    }) == k;
    if (on) {
        ok = ok && s1 > s0 && i1 - i0 < (int64)(k / 3);
    }
    fmt.Println("V1 goroutines released from a managed wait, which the scheduler sensed:", ok);
}

internal static void v2(nint k) {
    var mk = newNativeFlag;
    if (mk == nil) {
        mk = channelEvent;
    }
    var (wait, set) = mk();
    fmt.Println("V2 goroutines released from a native wait:", blockAll(k, wait, set) == k);
}

internal static bool bracketed(nint k, bool blocks) {
    var mk = newBracketedFlag;
    if (mk == nil) {
        mk = [GoFunc("bracketed.func1")] (bool _Δp0) => channelEvent();
    }
    var (ww, ws) = channelEvent();
    blockAll(k, ww, ws);
    int64 h0 = default;
    int64 r0 = default;
    int64 i0 = default;
    int64 h1 = default;
    int64 r1 = default;
    int64 i1 = default;
    var on = false;
    if (counters != nil) {
        (h0, r0, i0, _, _) = counters();
    }
    var (wait, set) = mk(blocks);
    var released = blockAllThen(k, wait, set, [GoFunc("bracketed.func2")] () => {
        if (counters != nil) {
            (h1, r1, i1, _, on) = counters();
        }
    }) == k;
    switch (ᐧ) {
    case {} when !on: {
        return released;
    }
    case {} when blocks: {
        return released && h1 > h0 && r1 == r0;
    }
    default: {
        return released && r1 > r0 && i1 - i0 < (int64)(k / 3);
    }}

}

internal static void nester(channel<EmptyStruct> gate, channel/*<-*/<nint> done) {
    ᐸꟷ(gate);
    nint n = 0;
    var cross = [GoFunc("nester.func1")] () => {
        n++;
    };
    if (nestedNative != nil) {
        nestedNative(2, cross);
    } else {
        cross();
    }
    done.ᐸꟷ(n);
}

internal static (int64 blocked, int64 pFree) quiet() {
    var (b, f, _) = balance();
    for (nint i = 0; i < 100; i++) {
        time.Sleep(50 * time.Millisecond);
        var (b1, f1, _) = balance();
        if (b1 == b && f1 == f) {
            break;
        }
        (b, f) = (b1, f1);
    }
    return (b, f);
}

internal static partial void v9(nint k) {
    var (ww, ws) = channelEvent();
    blockAll(k, ww, ws);
    int64 b0 = default;
    int64 f0 = default;
    var on = false;
    if (balance != nil) {
        (_, _, on) = balance();
    }
    int64 h0 = default;
    if (on) {
        (b0, f0) = quiet();
        (h0, _, _, _, _) = counters();
    }
    var gate = new channel<EmptyStruct>(0);
    var done = new channel<nint>(k);
    for (nint i = 0; i < k; i++) {
        goǃ(nester, gate, done.AsSendOnly());
    }
    close(gate);
    nint n = 0;
    for (nint i = 0; i < k; i++) {
        n += ᐸꟷ(done);
    }
    var ok = n == k;
    if (on) {
        var (h1, _, _, _, _) = counters(); if (h1 - h0 < (int64)(2 * k)) {
            fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "V9 handoffs rose by %d, under 2k = %d: the crossings did not hand off\n"u8, h1 - h0, 2 * k);
            ok = false;
        }
        var deadline = time.Now().Add((time.Duration)(5000000000L));
        for (;;) {
            var (b, f, _) = balance();
            if (b == b0 && f == f0) {
                break;
            }
            if (time.Now().After(deadline)) {
                fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "V9 blocked=%d p-free=%d, the base blocked=%d p-free=%d\n"u8, b, f, b0, f0);
                ok = false;
                break;
            }
            time.Sleep(20 * time.Millisecond);
        }
    }
    fmt.Println("V9 nested native callbacks balanced:", ok);
}

internal static nint busy(time.Duration d) {
    nint x = 0;
    for (var began = time.Now(); time.Since(began) < d; ) {
        for (nint i = 0; i < 1000; i++) {
            x += (i ^ (x >> 3));
        }
    }
    return x;
}

internal static void cpu(channel<EmptyStruct> gate, channel<EmptyStruct> stop, time.Duration step, channel/*<-*/<nint> sinks) {
    ᐸꟷ(gate);
    nint sink = 0;
    for (;;) {
        var stopᴛ1 = stop;
        switch (builtin.trySelect(ᐸꟷ(stopᴛ1, ꓸꓸꓸ))) {
        case 0 when stopᴛ1.ꟷᐳ(out _): {
            sinks.ᐸꟷ(sink);
            return;
        }
        default: {
            break;
        }}
        sink += busy(step);
        Δruntime.Gosched();
    }
}

internal static partial void v4(nint procs) {
    var step = 200 * time.Millisecond;
    var (s, err) = strconv.Atoi(Δos.Getenv("MN_INV_STEP_MS")); if (err == nil && s > 0) {
        step = ((time.Duration)(int64)s) * time.Millisecond;
    }
    var (gate, stop) = (new channel<EmptyStruct>(0), new channel<EmptyStruct>(0));
    var sinks = new channel<nint>(procs);
    for (nint p = 0; p < procs; p++) {
        goǃ(cpu, gate, stop, step, sinks.AsSendOnly());
    }
    close(gate);

    const nint wakes = 200;
    var lat = new slice<time.Duration>(0, wakes);
    for (nint i = 0; i < wakes; i++) {
        var began = time.Now();
        time.Sleep(25 * time.Millisecond);
        var evalᴛ1 = time.Since(began);
        lat = append(lat, evalᴛ1 - 25 * time.Millisecond);
    }
    close(stop);
    for (nint p = 0; p < procs; p++) {
        ᐸꟷ(sinks);
    }
    if (reading) {
        var latʗ1 = lat;
        sort.Slice(lat, [GoFunc("v4.func1")] (nint i, nint j) => latʗ1[i] < latʗ1[j]);
        var evalᴛ2 = step.Milliseconds();
        var evalᴛ3 = len(lat);
        var evalᴛ4 = len(lat);
        var evalᴛ5 = ms(lat[evalᴛ4 / 2]);
        var evalᴛ6 = len(lat);
        var evalᴛ7 = ms(lat[evalᴛ6 * 99 / 100]);
        var evalᴛ8 = len(lat);
        var evalᴛ9 = ms(lat[evalᴛ8 - 1]);
        fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "reading: V4 step_ms=%d wakes=%d p50_ms=%.1f p99_ms=%.1f max_ms=%.1f\n"u8, evalᴛ2, evalᴛ3,
            evalᴛ5, evalᴛ7, evalᴛ9);
    }
    fmt.Println("V4 every wake ran:", len(lat) == wakes);
}

internal static void computer(channel<EmptyStruct> gate, time.Duration step, channel/*<-*/<nint> done) {
    ᐸꟷ(gate);
    if (busy(step) == -1) {
        done.ᐸꟷ(0);
        return;
    }
    done.ᐸꟷ(1);
}

internal static partial void v8(nint procs) {
    nint max = 2 * procs;
    {
        var (s, err) = strconv.Atoi(Δos.Getenv("MN_INV_V8_MAX")); if (err == nil && s >= 0) {
            max = s;
        }
    }
    nint n = 2 * max;
    {
        var (s, err) = strconv.Atoi(Δos.Getenv("MN_INV_V8_N")); if (err == nil && s > 0) {
            n = s;
        }
    }
    if (max > 0) {
        fmt.Println("V8 SetMaxThreads returned the old ceiling:", debug.SetMaxThreads(max));
    }
    int64 i0 = default;
    if (counters != nil) {
        (_, _, i0, _, _) = counters();
    }
    var step = 50 * time.Millisecond;
    var (gate, done) = (new channel<EmptyStruct>(0), new channel<nint>(n));
    for (nint i = 0; i < n; i++) {
        goǃ(computer, gate, step, done.AsSendOnly());
    }
    var began = time.Now();
    close(gate);
    nint c = 0;
    for (nint i = 0; i < n; i++) {
        c += ᐸꟷ(done);
    }
    if (reading) {
        int64 i1 = default;
        if (counters != nil) {
            (_, _, i1, _, _) = counters();
        }
        var evalᴛ1 = time.Since(began);
        var evalᴛ2 = evalᴛ1.Milliseconds();
        fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "reading: V8 n=%d max=%d procs=%d elapsed_ms=%d injections=%d\n"u8, n, max, procs,
            evalᴛ2, i1 - i0);
    }
    fmt.Println("V8 compute goroutines past the thread ceiling completed:", c == n);
}

internal static float64 ms(time.Duration d) { return (float64)d.Microseconds() / 1000D; }

internal static void pipeReader(channel<EmptyStruct> gate, ж<Δos.File> r, channel/*<-*/<nint> done) {
    ᐸꟷ(gate);
    var b = new slice<byte>(1);
    var (n, _) = r.Read(b);
    done.ᐸꟷ(n);
}

internal static partial nint censusPipe(nint k) {
    var (r, w, err) = Δos.Pipe();
    if (err != nil) {
        return -1;
    }
    var (gate, done) = (new channel<EmptyStruct>(0), new channel<nint>(k));
    for (nint i = 0; i < k; i++) {
        goǃ(pipeReader, gate, r, done.AsSendOnly());
    }
    close(gate);
    time.Sleep(300 * time.Millisecond);
    w.Write(new slice<byte>(k));
    nint n = 0;
    for (nint i = 0; i < k; i++) {
        n += ᐸꟷ(done);
    }
    return n;
}

internal static void acceptor(channel<EmptyStruct> gate, Δnet.Listener l, channel/*<-*/<nint> done) {
    ᐸꟷ(gate);
    var (c, err) = l.Accept();
    if (err == nil) {
        c.Close();
        done.ᐸꟷ(1);
        return;
    }
    done.ᐸꟷ(0);
}

internal static partial nint censusAccept(nint k) {
    GoFrame ᒐ = default;
    try {
        var (l, err) = Δnet.Listen("tcp", "127.0.0.1:0");
        if (err != nil) {
            return -1;
        }
        var lʗ1 = l;
        defer(() => lʗ1.Close(), ref ᒐ);
        var (gate, done) = (new channel<EmptyStruct>(0), new channel<nint>(k));
        for (nint i = 0; i < k; i++) {
            goǃ(acceptor, gate, l, done.AsSendOnly());
        }
        close(gate);
        time.Sleep(300 * time.Millisecond);
        for (nint i = 0; i < k; i++) {
            {
                var (c, errΔ1) = Δnet.Dial("tcp", l.Addr().String()); if (errΔ1 == nil) {
                    var cʗ1 = c;
                    defer(() => cʗ1.Close(), ref ᒐ);
                }
            }
        }
        nint n = 0;
        for (nint i = 0; i < k; i++) {
            n += ᐸꟷ(done);
        }
        return n;
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return default; }
    finally { ᒐ.Run(); }
}

internal static void connReader(channel<EmptyStruct> gate, Δnet.Conn c, channel/*<-*/<nint> done) {
    ᐸꟷ(gate);
    var b = new slice<byte>(1);
    var (n, _) = c.Read(b);
    done.ᐸꟷ(n);
}

internal static partial nint censusNetRead(nint k) {
    GoFrame ᒐ = default;
    try {
        var (l, err) = Δnet.Listen("tcp", "127.0.0.1:0");
        if (err != nil) {
            return -1;
        }
        var lʗ1 = l;
        defer(() => lʗ1.Close(), ref ᒐ);
        var accepted = new channel<Δnet.Conn>(k);
        var acceptedʗ1 = accepted;
        var lʗ2 = l;
        goǃ([GoFunc("censusNetRead.func1")] () => {
            for (nint i = 0; i < k; i++) {
                var (c, errΔ1) = lʗ2.Accept();
                if (errΔ1 != nil) {
                    close(acceptedʗ1);
                    return;
                }
                acceptedʗ1.ᐸꟷ(c);
            }
        });
        var writers = new slice<Δnet.Conn>(0, k);
        for (nint i = 0; i < k; i++) {
            var (c, errΔ2) = Δnet.Dial("tcp", l.Addr().String());
            if (errΔ2 != nil) {
                return -1;
            }
            writers = append(writers, c);
        }
        var (gate, done) = (new channel<EmptyStruct>(0), new channel<nint>(k));
        for (nint i = 0; i < k; i++) {
            goǃ(connReader, gate, ᐸꟷ(accepted), done.AsSendOnly());
        }
        close(gate);
        time.Sleep(300 * time.Millisecond);
        foreach (var (_, c) in range(writers)) {
            c.Write([1]);
        }
        nint n = 0;
        for (nint i = 0; i < k; i++) {
            n += ᐸꟷ(done);
        }
        return n;
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); return default; }
    finally { ᒐ.Run(); }
}

internal static void waiter(channel<EmptyStruct> gate, ж<exec.Cmd> cmd, channel/*<-*/<nint> done) {
    ᐸꟷ(gate);
    if (cmd.Wait() == nil) {
        done.ᐸꟷ(1);
        return;
    }
    done.ᐸꟷ(0);
}

internal static partial nint censusExec(nint k) {
    var (gate, done) = (new channel<EmptyStruct>(0), new channel<nint>(k));
    for (nint i = 0; i < k; i++) {
        var cmd = exec.Command("sleep", "0.3");
        if (Δruntime.GOOS == "windows"u8) {
            cmd = exec.Command("cmd", "/c", "ping -n 2 127.0.0.1 > nul");
        }
        if (cmd.Start() != nil) {
            return -1;
        }
        goǃ(waiter, gate, cmd, done.AsSendOnly());
    }
    close(gate);
    nint n = 0;
    for (nint i = 0; i < k; i++) {
        n += ᐸꟷ(done);
    }
    return n;
}

internal static void sleeper(channel<EmptyStruct> gate, channel/*<-*/<nint> done) {
    ᐸꟷ(gate);
    time.Sleep(300 * time.Millisecond);
    done.ᐸꟷ(1);
}

internal static partial nint censusSleep(nint k) {
    var (gate, done) = (new channel<EmptyStruct>(0), new channel<nint>(k));
    for (nint i = 0; i < k; i++) {
        goǃ(sleeper, gate, done.AsSendOnly());
    }
    close(gate);
    nint n = 0;
    for (nint i = 0; i < k; i++) {
        n += ᐸꟷ(done);
    }
    return n;
}

internal static void stdinReader(channel<EmptyStruct> gate) {
    ᐸꟷ(gate);
    var b = new slice<byte>(1);
    Δos.Stdin.Read(b);
}

internal static partial void censusStdin(nint k) {
    var gate = new channel<EmptyStruct>(0);
    for (nint i = 0; i < k; i++) {
        goǃ(stdinReader, gate);
    }
    close(gate);
    time.Sleep(300 * time.Millisecond);
    fmt.Println("C-stdin blocked:", k);
    Δos.Exit(0);
}

internal static void resolver(channel<EmptyStruct> gate, channel/*<-*/<nint> done) {
    ᐸꟷ(gate);
    Δnet.LookupHost("go2cs-census.invalid");
    done.ᐸꟷ(1);
}

internal static partial nint censusDNS(nint k) {
    var (gate, done) = (new channel<EmptyStruct>(0), new channel<nint>(k));
    for (nint i = 0; i < k; i++) {
        goǃ(resolver, gate, done.AsSendOnly());
    }
    close(gate);
    nint n = 0;
    for (nint i = 0; i < k; i++) {
        n += ᐸꟷ(done);
    }
    return n;
}

internal static void census(@string row, nint k, Func<nint, nint> pass) {
    if (Δos.Getenv("MN_INV_WARM") == "1"u8) {
        pass(k);
    }
    int64 h0 = default;
    int64 r0 = default;
    int64 i0 = default;
    int64 s0 = default;
    if (counters != nil) {
        (h0, r0, i0, s0, _) = counters();
    }
    var released = pass(k) == k;
    if (counters != nil && reading) {
        var (h1, r1, i1, s1, _) = counters();
        fmt.Fprintf(new Δos.FileжWriter(Δos.Stderr), "reading: %s handoffs=%d retakes=%d injections=%d sensed=%d\n"u8, row, h1 - h0, r1 - r0, i1 - i0, s1 - s0);
    }
    fmt.Println(row, "released:", released);
}

internal static bool runs(@string row) {
    @string only = Δos.Getenv("MN_INV_ONLY");
    return only == ""u8 || only == row;
}

internal static void main() {
    nint procs = Δruntime.GOMAXPROCS(0);
    nint k = 4 * procs;

    var exprᴛ1 = Δos.Getenv("MN_INV_ONLY");
    switch (ᐧ) {
    case {} when exprᴛ1 == "C-pipe"u8: {
        census("C-pipe", k, censusPipe);
        return;
    }
    case {} when exprᴛ1 == "C-accept"u8: {
        census("C-accept", k, censusAccept);
        return;
    }
    case {} when exprᴛ1 == "C-netread"u8: {
        census("C-netread", k, censusNetRead);
        return;
    }
    case {} when exprᴛ1 == "C-exec"u8: {
        census("C-exec", k, censusExec);
        return;
    }
    case {} when exprᴛ1 == "C-sleep"u8: {
        census("C-sleep", k, censusSleep);
        return;
    }
    case {} when exprᴛ1 == "C-chan"u8: {
        census("C-chan", k, [GoFunc("main.func1")] (nint kΔ2) => {
            var (wait, set) = channelEvent();
            return blockAll(kΔ2, wait, set);
        });
        return;
    }
    case {} when exprᴛ1 == "C-stdin"u8: {
        censusStdin(k);
        return;
    }
    case {} when exprᴛ1 == "V7"u8: {
        fmt.Println("V7 SetMaxThreads returned the old ceiling:", debug.SetMaxThreads(16));
        v2(k);
        return;
    }
    case {} when exprᴛ1 == "V8"u8: {
        v8(procs);
        return;
    }
    case {} when exprᴛ1 == "C-dns"u8: {
        census("C-dns", k, censusDNS);
        return;
    }}

    if (runs("V1")) {
        v1(k);
    }
    if (runs("V2")) {
        v2(k);
    }
    if (runs("V4")) {
        v4(procs);
    }
    if (runs("V5")) {
        fmt.Println("V5 a Blocks native call hands its P off at once:", bracketed(k, true));
    }
    if (runs("V6")) {
        fmt.Println("V6 a MayBlock native call has its P retaken, not injected:", bracketed(k, false));
    }
    if (runs("V9")) {
        v9(k);
    }
}

} // end main_package
