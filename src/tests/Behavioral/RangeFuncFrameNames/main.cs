namespace go;

using fmt = fmt_package;
using iter = iter_package;
using runtime = runtime_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial iter.Seq<nint> count(nint n) {
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("count.func1")] (Func<nint, bool> yield) => {
        foreach (var i in range(n)) {
            if (!yield(i)) {
                return;
            }
        }
    };
    return (walk is {} fnᴛ1 ? new iter.Seq<nint>(fnᴛ1) : null);
}

internal static partial @string here() {
    var (pc, _, _, _) = runtime.Caller(1);
    return runtime.FuncForPC(pc).Name();
}

internal static partial void call(Action f) { f(); }

internal static partial void noop() { }

partial struct walker {
    internal nint n;
}

internal static partial void walk(this ref walker w) {
    // for range count(1)
    var seqᴛ1 = count(1);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*walker).walk-range1")] (nint _) => {
        rangeᴛ1.Enter();
        fmt.Println("loop in a method:", here());
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
}

internal static partial void f() {
    fmt.Println("the function:", here());
    call([MethodImpl(MethodImplOptions.NoInlining), GoFunc("f.func1")] () => {
        fmt.Println("literal before the loops:", here());
    });
    // for range count(1)
    var seqᴛ1 = count(1);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("f-range1")] (nint _) => {
        rangeᴛ1.Enter();
        fmt.Println("first loop:", here());
        // for range count(1)
        var seqᴛ2 = count(1);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([MethodImpl(MethodImplOptions.NoInlining), GoFunc("f-range2")] (nint _) => {
            rangeᴛ2.Enter();
            fmt.Println("loop in the first loop:", here());
            call([MethodImpl(MethodImplOptions.NoInlining), GoFunc("f.func2")] () => {
                fmt.Println("literal in the inner loop:", here());
            });
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        call([MethodImpl(MethodImplOptions.NoInlining), GoFunc("f.func3")] () => {
            fmt.Println("literal in the first loop:", here());
        });
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for range count(1)
    var seqᴛ3 = count(1);
    var rangeᴛ3 = new golib.RangeFuncState();
    seqᴛ3([MethodImpl(MethodImplOptions.NoInlining), GoFunc("f-range3")] (nint _) => {
        rangeᴛ3.Enter();
        fmt.Println("second loop:", here());
        return rangeᴛ3.Continue();
    });
    rangeᴛ3.Exit();
    call([MethodImpl(MethodImplOptions.NoInlining), GoFunc("f.func4")] () => {
        fmt.Println("literal after the loops:", here());
        // for range count(1)
        var seqᴛ4 = count(1);
        var rangeᴛ4 = new golib.RangeFuncState();
        seqᴛ4([MethodImpl(MethodImplOptions.NoInlining), GoFunc("f.func4-range1")] (nint _) => {
            rangeᴛ4.Enter();
            fmt.Println("loop in that literal:", here());
            return rangeᴛ4.Continue();
        });
        rangeᴛ4.Exit();
    });
}

internal static partial void keptFirst() { GoFrame ᒐ = default; try {
    fmt.Println("before the kept loop:", here());
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(count(1).Invoke, loopᴛ1)) {
        fmt.Println("kept loop with a defer:", here());
        defer(ᴛ1 => fmt.Println("a defer's argument in it:", ᴛ1), here(), ref ᒐ);
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("keptFirst.func1")] () => {
            fmt.Println("its deferred literal:", here());
        }, ref ᒐ);
        call([MethodImpl(MethodImplOptions.NoInlining), GoFunc("keptFirst.func2")] () => {
            fmt.Println("literal in the kept loop:", here());
        });
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    fmt.Println("between the loops:", here());
    // for range count(1)
    var seqᴛ1 = count(1);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("keptFirst-range2")] (nint _) => {
        rangeᴛ1.Enter();
        fmt.Println("loop after a kept loop:", here());
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void keptOuter() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(count(1).Invoke, loopᴛ1)) {
        defer(noop, ref ᒐ);
        // for range count(1)
        var seqᴛ1 = count(1);
        var rangeᴛ1 = new golib.RangeFuncState();
        seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("keptOuter-range2")] (nint _) => {
            rangeᴛ1.Enter();
            fmt.Println("loop in a kept loop:", here());
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        fmt.Println("after the inner loop, in the kept loop:", here());
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void keptNested() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(count(1).Invoke, loopᴛ1)) {
        defer(noop, ref ᒐ);
        // range over func on a coroutine: defer in body
        var loopᴛ2 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ2 in range<nint>(count(1).Invoke, loopᴛ2)) {
            fmt.Println("kept loop in a kept loop:", here());
            defer(noop, ref ᒐ);
        } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
        fmt.Println("the outer kept loop again:", here());
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void keptInside() {
    call([MethodImpl(MethodImplOptions.NoInlining), GoFunc("keptInside.func1")] () => { GoFrame ᒐ = default; try {
        // range over func on a coroutine: defer in body
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ1 in range<nint>(count(1).Invoke, loopᴛ1)) {
            fmt.Println("kept loop in a literal:", here());
            defer(noop, ref ᒐ);
        } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
        fmt.Println("the literal:", here());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    // for range count(1)
    var seqᴛ1 = count(1);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("keptInside-range1")] (nint _) => {
        rangeᴛ1.Enter();
        fmt.Println("lowered loop:", here());
        var loopᴛ2 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ2 in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("keptInside.func2")] (Func<nint, bool> yield) => {
            yield(1);
        }, loopᴛ2)) {
            fmt.Println("kept loop in a lowered one:", here());
        } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
        fmt.Println("the lowered loop again:", here());
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
}

internal static partial void keep(this ref walker w) { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(count(1).Invoke, loopᴛ1)) {
        fmt.Println("kept loop in a method:", here());
        defer(noop, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void keptRecover() { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(count(1).Invoke, loopᴛ1)) {
        fmt.Println("kept loop with a recover:", here(), recover(calledByDefer));
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void keptBlocks(channel<nint> ch) {
    // range over func on a coroutine: body can park
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(count(1).Invoke, loopᴛ1)) {
        ch.ᐸꟷ(1);
        fmt.Println("kept loop that can block:", here(), ᐸꟷ(ch));
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
}

internal static partial void generic<T>(T v) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();

    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(count(1).Invoke, loopᴛ1)) {
        fmt.Println("kept loop in a generic function:", here(), (v.ΔCopy()).OrTypedNilOf());
        defer(noop, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void otherRanges() {
    foreach (var _ᴛ1 in range(2)) {
    }
    foreach (var _ᴛ2 in range(len(slice<nint>([1])))) {
    }
    var ch = new channel<nint>(0);
    close(ch);
    foreach (var _ᴛ3 in ch) {
    }
    // for range count(1)
    var seqᴛ1 = count(1);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([MethodImpl(MethodImplOptions.NoInlining), GoFunc("otherRanges-range1")] (nint _) => {
        rangeᴛ1.Enter();
        fmt.Println("loop after an int, a slice and a channel:", here());
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
}

internal static partial void main() {
    f();
    (Ꮡ(new walker())).walk();
    keptFirst();
    keptOuter();
    keptNested();
    keptInside();
    (Ꮡ(new walker())).keep();
    keptRecover();
    keptBlocks(new channel<nint>(1));
    generic<nint>(7);
    otherRanges();
}

} // end main_package
