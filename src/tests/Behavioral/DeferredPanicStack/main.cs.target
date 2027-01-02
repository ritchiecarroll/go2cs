namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δruntime = runtime_package;
using debug = go.runtime.debug_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using go.runtime;

partial class main_package {

internal static partial void show(@string label) {
    slice<@string> names = default;
    var lines = strings.Split((@string)debug.Stack(), "\n");
    foreach (var (i, line) in range(lines)) {
        if (strings.HasPrefix(line, "main.")) {
            var evalᴛ1 = strings.LastIndex(lines[i + 1], ":");
            @string at = lines[i + 1].slice(evalᴛ1 + 1);
            (at, _, _) = strings.Cut(at, " ");
            names = append(names, line.slice(0, strings.LastIndex(line, "(")) + ":" + at);
        }
        if (strings.HasPrefix(line, "panic(")) {
            names = append(names, (@string)"panic");
        }
    }
    fmt.Println(label, "stack  :", strings.Join(names, " "));

    var pc = new slice<uintptr>(64);
    var frames = Δruntime.CallersFrames(pc.slice(0, Δruntime.Callers(1, pc)));
    names = default;
    for (;;) {
        var (f, more) = frames.Next();
        if (strings.HasPrefix(f.Function, "main.") || f.Function == "runtime.gopanic"u8) {
            names = append(names, fmt.Sprintf("%s:%d"u8, f.Function, f.Line));
        }
        if (!more) {
            break;
        }
    }
    fmt.Println(label, "callers:", strings.Join(names, " "));
}

internal static partial void handle(@string label) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    var r = recover(calledByDefer); if (r != nil) {
        show(label);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct span {
    internal nint n;
}

internal static partial void End(this ж<span> Ꮡs) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    ref var s = ref Ꮡs.DerefOrNull();

    {
        var r = recover(calledByDefer); if (r != nil) {
            defer([GoFunc("(*span).End.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), r, ref ᒐ);
            s.n++;
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void otelShape(ж<span> s) { GoFrame ᒐ = default; try {
    defer(() => handle("otel"), ref ᒐ, recovers: true);
    defer(s.End, ref ᒐ, recovers: true);
    throw panic(errors.New("boom"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void inner(ж<span> s) { GoFrame ᒐ = default; try {
    defer(s.End, ref ᒐ, recovers: true);
    throw panic(errors.New("boom"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void outer(ж<span> s) { GoFrame ᒐ = default; try {
    defer(() => handle("outer"), ref ᒐ, recovers: true);
    inner(s);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void low() { throw panic("low"); }

internal static partial void viaLiteral() { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("viaLiteral.func1")] () => {
        low();
    }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void literalOuter() { GoFrame ᒐ = default; try {
    defer(() => handle("literal"), ref ᒐ, recovers: true);
    viaLiteral();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void named() { GoFrame ᒐ = default; try {
    defer([GoFunc("named.func1")] () => {
        recover();
    }, ref ᒐ);
    throw panic("quiet");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void raiser() { throw panic("raiser"); }

internal static partial void viaNamed() { GoFrame ᒐ = default; try {
    defer(raiser, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void namedOuter() { GoFrame ᒐ = default; try {
    defer(() => handle("named"), ref ᒐ, recovers: true);
    viaNamed();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void repanic() { GoFrame ᒐ = default; try {
    defer([GoFunc("repanic.func1")] () => {
        throw panic(recover());
    }, ref ᒐ);
    throw panic("again");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void repanicOuter() { GoFrame ᒐ = default; try {
    defer(() => handle("repanic"), ref ᒐ, recovers: true);
    repanic();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void three() { inner(Ꮡ(new span())); }

internal static partial void middle() { GoFrame ᒐ = default; try {
    defer([GoFunc("middle.func1")] () => {
    }, ref ᒐ);
    three();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deepOuter() { GoFrame ᒐ = default; try {
    defer(() => handle("deep"), ref ᒐ, recovers: true);
    middle();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deferred(nint n) { throw panic(n); }

internal static partial void viaDeferred() { GoFrame ᒐ = default; try {
    defer(() => deferred(1), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deferredOuter() { GoFrame ᒐ = default; try {
    defer(() => handle("argument"), ref ᒐ, recovers: true);
    viaDeferred();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nothing() { }

internal static void note(this ref span s) { }

internal static void send(channel/*<-*/<nint> done, nint v) { done.ᐸꟷ(v); }

internal const bool debugging = false;

internal static void generic<T>() { }

internal static partial void numbered(ж<span> s) { GoFrame ᒐ = default; try {
    defer(() => handle("numbered"), ref ᒐ, recovers: true);
    defer([GoFunc("numbered.func1")] () => {
    }, ref ᒐ);
    defer(nothing, ref ᒐ);
    defer(() => fmt.Print(), ref ᒐ);
    defer(s.note, ref ᒐ);
    var done = new channel<nint>(0);
    goǃ(ᴛ1 => send(ᴛ1, 1), done.AsSendOnly());
    ᐸꟷ(done);
    func([GoFunc("numbered.func2")] () => { GoFrame ᒐ = default; try {
        defer(() => fmt.Print(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    foreach (var _ᴛ1 in range(1)) {
        defer(s.note, ref ᒐ);
    }
    defer(generic<nint>, ref ᒐ);
    if (debugging) {
        defer(s.note, ref ᒐ);
    }
    while (false) {
        defer(s.note, ref ᒐ);
    }
    switch (ᐧ) {
    case {} when false: {
        defer(s.note, ref ᒐ);
        break;
    }}

    defer([GoFunc("numbered.deferwrap7")] (ᴛ1) => throw panic(ᴛ1), (@string)"numbered", ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    otelShape(Ꮡ(new span()));
    outer(Ꮡ(new span()));
    literalOuter();
    named();
    namedOuter();
    repanicOuter();
    deepOuter();
    deferredOuter();
    numbered(Ꮡ(new span()));
}

} // end main_package
