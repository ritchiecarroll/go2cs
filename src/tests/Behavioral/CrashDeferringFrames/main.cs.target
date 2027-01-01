namespace go;

using bufio = bufio_package;
using bytes = bytes_package;
using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using Δregexp = regexp_package;
using strings = strings_package;
using Δsync = sync_package;
using time = time_package;
using System.Runtime.CompilerServices;
using go.os;
using Δio = io_package;

partial class main_package {

internal static readonly ж<Δsync.Mutex> Ꮡmu = new StaticBox<Δsync.Mutex>(default(Δsync.Mutex));
internal static ref Δsync.Mutex mu => ref ((StaticBox<Δsync.Mutex>)Ꮡmu).ValueSlot;

internal static partial void nothing() { }

internal static partial void low() { GoFrame ᒐ = default; try {
    Ꮡmu.Lock();
    defer(Ꮡmu.Unlock, ref ᒐ);
    throw panic("end");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void mid() { low(); }

internal static partial void two() { GoFrame ᒐ = default; try {
    defer(nothing, ref ᒐ);
    mid();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deep(nint n) { GoFrame ᒐ = default; try {
    defer(nothing, ref ᒐ);
    if (n == 0) {
        index(n);
    }
    deep(n - 1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void index(nint n) {
    slice<nint> s = default;
    _ = s[n];
}

internal static partial void recursion() { deep(2); }

internal static partial void outer() { GoFrame ᒐ = default; try {
    defer(nothing, ref ᒐ);
    between();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void between() { plain(); }

internal static partial void plain() { inner(); }

internal static partial void inner() { GoFrame ᒐ = default; try {
    defer(nothing, ref ᒐ);
    map<@string, nint> m = default;
    m["x"] = 1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void worker() { GoFrame ᒐ = default; try {
    defer(nothing, ref ᒐ);
    mid();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void goroutine() {
    goǃ(worker);
    time.Sleep(time.Minute);
}

internal static partial void again() { GoFrame ᒐ = default; try {
    defer([GoFunc("again.func1")] () => {
        var r = recover();
        throw panic(r);
    }, ref ᒐ);
    two();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void repanic() { GoFrame ᒐ = default; try {
    defer(nothing, ref ᒐ);
    again();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void late() { GoFrame ᒐ = default; try {
    defer([GoFunc("late.func1")] () => {
        throw panic("late");
    }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void lateCaller() { late(); }

internal static partial void passedOn() { GoFrame ᒐ = default; try {
    defer(nothing, ref ᒐ);
    lateCaller();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct span {
}

internal static partial void end(this ref span s) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    {
        var r = recover(calledByDefer); if (r != nil) {
            defer([GoFunc("(*span).end.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), r, ref ᒐ);
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void ended(ж<span> s) { GoFrame ᒐ = default; try {
    defer(s.end, ref ᒐ, recovers: true);
    throw panic("ended");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void endedCaller() { GoFrame ᒐ = default; try {
    defer(nothing, ref ᒐ);
    ended(Ꮡ(new span()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void alone() { GoFrame ᒐ = default; try {
    defer([GoFunc("alone.func1")] () => {
        throw panic("alone");
    }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void aloneCaller() { alone(); }

internal static partial void boom() { throw panic("boom"); }

internal static partial void declared() { GoFrame ᒐ = default; try {
    defer(boom, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void declaredCaller() { declared(); }

internal static partial void wrapped() { GoFrame ᒐ = default; try {
    defer([GoFunc("wrapped.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), (@string)"wrapped", ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void wrappedCaller() { wrapped(); }

internal static partial void deferring() { GoFrame ᒐ = default; try {
    defer(nothing, ref ᒐ);
    throw panic("deferring");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deferringDeferred() { GoFrame ᒐ = default; try {
    defer(deferring, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deferringCaller() { deferringDeferred(); }


partial struct casesᴛ1 /*dyn*/ {
    internal @string name;
    internal Action run;
}
[GoLazy] partial class lazyᴛcases { internal static slice<casesᴛ1> cases = new casesᴛ1[]{
    new("two", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func1")] () => {
        two();
    }),
    new("recursion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2")] () => {
        recursion();
    }),
    new("apart", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func3")] () => {
        outer();
    }),
    new("goroutine", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func4")] () => {
        goroutine();
    }),
    new("repanic", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func5")] () => {
        repanic();
    }),
    new("late", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func6")] () => {
        passedOn();
    }),
    new("ended", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func7")] () => {
        endedCaller();
    }),
    new("alone", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func8")] () => {
        aloneCaller();
    }),
    new("declared", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func9")] () => {
        declaredCaller();
    }),
    new("wrapped", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func10")] () => {
        wrappedCaller();
    }),
    new("deferring", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func11")] () => {
        deferringCaller();
    })
}.slice(); }

internal static partial void main() {
    @string name = Δos.Getenv("CRASH_DEFERRING_CHILD"); if (name != ""u8) {
        foreach (var (_, c) in range(cases)) {
            if (c.name == name) {
                c.run();
            }
        }
        return;
    }
    foreach (var (_, c) in range(cases)) {
        parent(c.name);
    }
}

internal static ж<Δregexp.Regexp> function = Δregexp.MustCompile(@"^(main\.(?:\(\*[A-Za-z]+\)\.)?[A-Za-z]+)((?:\.func|\.deferwrap)[0-9.]+)?\(");

internal static void parent(@string name) {
    var cmd = exec.Command(Δos.Args[0]);
    cmd.Env = append(Δos.Environ(), "CRASH_DEFERRING_CHILD="u8 + name, (@string)"GOTRACEBACK=single");
    ref var stderr = ref heap(new bytes.Buffer(), out var Ꮡstderr);
    cmd.Stderr = new bytes_BufferжWriter(Ꮡstderr);
    var err = cmd.Run();

    nint code = -1;
    var (exit, ok) = err._<ж<exec.ExitError>>(ᐧ); if (ok) {
        code = exit.Value.ProcessState.ExitCode();
    }
    fmt.Println(name, "exit code:", code);

    var scanner = bufio.NewScanner(new bytes_BufferжReader(Ꮡstderr));
    while (scanner.Scan()) {
        @string line = scanner.Text();
        if (strings.HasPrefix(line, "panic: ")) {
            fmt.Println(" ", line);
        } else if (function.FindStringSubmatch(line) is var match && match != nil) {
            if (match[1] != "main.main" && !strings.HasPrefix(line, "main.init")) {
                fmt.Println("   ", match[1] + match[2]);
            }
        }
    }
}

} // end main_package
