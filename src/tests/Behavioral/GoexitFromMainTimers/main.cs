namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using context = context_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using runtime = runtime_package;
using strings = strings_package;
using time = time_package;
using System.Runtime.CompilerServices;
using go.os;
using Δio = io_package;

partial class main_package {


partial struct armsᴛ1 /*dyn*/ {
    internal @string name;
    internal Action run;
}
[GoLazy] partial class lazyᴛarms { internal static slice<armsᴛ1> arms = [
    new("a: a pending time.AfterFunc runs after main's Goexit and calls os.Exit(0)", armA),
    new("b: the only goroutine ends before the timer is due", armB),
    new("c: each timer sets the next one, three times", armC),
    new("d: the timer starts a goroutine that finishes the work", armD),
    new("e: a context's deadline runs a context.AfterFunc", armE),
    new("f: main's deferred call runs first, then the timer", armF),
    new("g: a timer reset from an hour to fifty milliseconds", armG),
    new("h: the timer only prints, and then no goroutine is left", armH),
    new("i: a time.NewTimer that nobody reads does not keep the program running", armI),
    new("j: a ticker and a time.After that nobody reads do not keep it running either", armJ),
    new("k: a goroutine waits on a channel that a timer closes", armK),
    new("l: the goroutine a timer starts blocks forever in select{}", armL),
    new("m: a goroutine reads a time.After channel after main's Goexit", armM)
]; }

internal static partial void main() {
    @string arm = Δos.Getenv("GOEXIT_MAIN_TIMER_ARM"); if (arm != ""u8) {
        foreach (var (_, a) in range(arms)) {
            if (a.name[..1] == arm) {
                a.run();
            }
        }
        fmt.Println("unreachable: main returned");
        return;
    }

    foreach (var (_, a) in range(arms)) {
        parent(a.name);
    }
}

internal static void armA() {
    time.AfterFunc(100 * time.Millisecond, [GoFunc("armA.func1")] () => {
        fmt.Println("the timer ran");
        Δos.Exit(0);
    });

    runtime.Goexit();
    fmt.Println("unreachable: after Goexit");
}

internal static partial void armB() {
    var done = new channel<EmptyStruct>(0);

    var doneʗ1 = done;
    goǃ([GoFunc("armB.func1")] () => {
        fmt.Println("the goroutine ends");
        close(doneʗ1);
    });

    ᐸꟷ(done);

    time.AfterFunc(100 * time.Millisecond, [GoFunc("armB.func2")] () => {
        fmt.Println("the timer ran");
        Δos.Exit(0);
    });

    runtime.Goexit();
}

internal static void armC() {
    nint n = 0;

    ref var next = ref heap<Action>(out var Ꮡnext);
    next = [GoFunc("armC.func1")] () => {
        n++;
        fmt.Println("timer", n);

        if (n == 3) {
            Δos.Exit(0);
        }

        time.AfterFunc(20 * time.Millisecond, Ꮡnext.ValueSlot);
    };

    time.AfterFunc(20 * time.Millisecond, next);
    runtime.Goexit();
}

internal static void armD() {
    time.AfterFunc(50 * time.Millisecond, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("armD.func1")] () => {
        goǃ([GoFunc("armD.func1.1")] () => {
            time.Sleep(50 * time.Millisecond);
            fmt.Println("the goroutine finished the work");
            Δos.Exit(0);
        });
    });

    runtime.Goexit();
}

internal static void armE() {
    var (ctx, cancel) = context.WithTimeout(context.Background(), 100 * time.Millisecond);
    _ = cancel;

    var ctxʗ1 = ctx;
    context.AfterFunc(ctx, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("armE.func1")] () => {
        fmt.Println("the context ended:", ctxʗ1.Err());
        Δos.Exit(0);
    });

    runtime.Goexit();
}

internal static void armF() { GoFrame ᒐ = default; try {
    defer(() => fmt.Println("main's deferred call ran"), ref ᒐ);

    time.AfterFunc(100 * time.Millisecond, [GoFunc("armF.func1")] () => {
        fmt.Println("the timer ran");
        Δos.Exit(0);
    });

    runtime.Goexit();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void armG() {
    var t = time.AfterFunc(time.Hour, [GoFunc("armG.func1")] () => {
        fmt.Println("the reset timer ran");
        Δos.Exit(0);
    });

    t.Reset(50 * time.Millisecond);
    runtime.Goexit();
}

internal static void armH() {
    time.AfterFunc(100 * time.Millisecond, [GoFunc("armH.func1")] () => {
        fmt.Println("the timer ran");
    });

    runtime.Goexit();
}

internal static ж<time.Timer> keptTimer;
internal static ж<time.Ticker> keptTicker;
internal static /*<-*/channel<time.Time> keptAfter = /*<-*/channel<time.Time>.RecvOnly;

internal static void armI() {
    keptTimer = time.NewTimer(time.Hour);
    runtime.Goexit();
}

internal static void armJ() {
    keptTicker = time.NewTicker(time.Millisecond);
    keptAfter = time.After(time.Hour);
    runtime.Goexit();
}

internal static partial void armK() {
    var wake = new channel<EmptyStruct>(0);

    var wakeʗ1 = wake;
    goǃ([GoFunc("armK.func1")] () => {
        ᐸꟷ(wakeʗ1);
        fmt.Println("the goroutine was woken by the timer");
        Δos.Exit(0);
    });

    var wakeʗ2 = wake;
    time.AfterFunc(100 * time.Millisecond, [GoFunc("armK.func2")] () => {
        close(wakeʗ2);
    });
    runtime.Goexit();
}

internal static void armL() {
    time.AfterFunc(50 * time.Millisecond, [GoFunc("armL.func1")] () => {
        fmt.Println("the goroutine blocks forever");
        select();
    });

    runtime.Goexit();
}

internal static partial void armM() {
    var started = new channel<EmptyStruct>(0);

    var startedʗ1 = started;
    goǃ([GoFunc("armM.func1")] () => {
        var after = time.After(100 * time.Millisecond);
        close(startedʗ1);
        ᐸꟷ(after);
        fmt.Println("the goroutine read the timer's channel");
        Δos.Exit(0);
    });

    ᐸꟷ(started);
    runtime.Goexit();
}

internal static partial void parent(@string name) {
    var cmd = exec.Command(Δos.Args[0]);
    cmd.Env = append(Δos.Environ(), "GOEXIT_MAIN_TIMER_ARM=" + name[..1]);
    ref var stdout = ref heap(new bytes.Buffer(), out var Ꮡstdout);
    ref var stderr = ref heap(new bytes.Buffer(), out var Ꮡstderr);
    cmd.Stdout = new bytes_BufferжWriter(Ꮡstdout);
    cmd.Stderr = new bytes_BufferжWriter(Ꮡstderr);

    fmt.Println("== arm", name);

    var errΔ1 = cmd.Start(); if (errΔ1 != nil) {
        fmt.Println("  not started:", errΔ1);
        return;
    }

    var waited = new channel<error>(1);
    var cmdʗ1 = cmd;
    var waitedʗ1 = waited;
    goǃ([GoFunc("parent.func1")] () => {
        waitedʗ1.ᐸꟷ(cmdʗ1.Wait());
    });

    error err = default;
    var killed = false;

    var waitedᴛ1 = waited;
    var selᴛ2 = time.After((time.Duration)(20000000000L));
    switch (select(ᐸꟷ(waitedᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when waitedᴛ1.ꟷᐳ(out err): {
        break;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        killed = true;
        cmd.Process.Kill();
        err = ᐸꟷ(waited);
        break;
    }}

    nint code = 0;
    var (exit, ok) = err._<ж<exec.ExitError>>(ᐧ); if (ok) {
        code = exit.Value.ProcessState.ExitCode();
    } else if (err != nil) {
        code = -1;
    }

    foreach (var (_, line) in range(strings.Split(strings.TrimRight(Ꮡstdout.String(), "\n"), "\n"))) {
        if (line != ""u8) {
            fmt.Println("  stdout:", line);
        }
    }

    if (killed) {
        fmt.Println("  still running after twenty seconds: killed");
        return;
    }

    @string first = "";
    var scanner = bufio.NewScanner(new bytes_BufferжReader(Ꮡstderr)); if (scanner.Scan()) {
        first = scanner.Text();
    }
    fmt.Println("  stderr first line:", first);
    fmt.Println("  exit status:", code);
}

} // end main_package
