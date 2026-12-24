namespace go;

using fmt = fmt_package;
using iter = iter_package;
using runtime = runtime_package;

partial class main_package {

internal static partial iter.Seq<nint> count(nint n) {
    return [GoFunc("count.func1")] (Func<nint, bool> yield) => {
        foreach (var i in range(n)) {
            if (!yield(i)) {
                return;
            }
        }
    };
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
    seqᴛ1([GoFunc("(*walker).walk-range1")] (nint _) => {
        rangeᴛ1.Enter();
        fmt.Println("loop in a method:", here());
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
}

internal static partial void f() {
    fmt.Println("the function:", here());
    call([GoFunc("f.func1")] () => {
        fmt.Println("literal before the loops:", here());
    });
    // for range count(1)
    var seqᴛ1 = count(1);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("f-range1")] (nint _) => {
        rangeᴛ1.Enter();
        fmt.Println("first loop:", here());
        // for range count(1)
        var seqᴛ2 = count(1);
        var rangeᴛ2 = new golib.RangeFuncState();
        seqᴛ2([GoFunc("f-range2")] (nint _) => {
            rangeᴛ2.Enter();
            fmt.Println("loop in the first loop:", here());
            call([GoFunc("f.func2")] () => {
                fmt.Println("literal in the inner loop:", here());
            });
            return rangeᴛ2.Continue();
        });
        rangeᴛ2.Exit();
        call([GoFunc("f.func3")] () => {
            fmt.Println("literal in the first loop:", here());
        });
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for range count(1)
    var seqᴛ3 = count(1);
    var rangeᴛ3 = new golib.RangeFuncState();
    seqᴛ3([GoFunc("f-range3")] (nint _) => {
        rangeᴛ3.Enter();
        fmt.Println("second loop:", here());
        return rangeᴛ3.Continue();
    });
    rangeᴛ3.Exit();
    call([GoFunc("f.func4")] () => {
        fmt.Println("literal after the loops:", here());
        // for range count(1)
        var seqᴛ4 = count(1);
        var rangeᴛ4 = new golib.RangeFuncState();
        seqᴛ4([GoFunc("f.func4-range1")] (nint _) => {
            rangeᴛ4.Enter();
            fmt.Println("loop in that literal:", here());
            return rangeᴛ4.Continue();
        });
        rangeᴛ4.Exit();
    });
}

internal static partial void keptFirst() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(count(1).Invoke, loopᴛ1)) {
        defer(noop, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    // for range count(1)
    var seqᴛ1 = count(1);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("keptFirst-range2")] (nint _) => {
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
        seqᴛ1([GoFunc("keptOuter-range2")] (nint _) => {
            rangeᴛ1.Enter();
            fmt.Println("loop in a kept loop:", here());
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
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
    seqᴛ1([GoFunc("otherRanges-range1")] (nint _) => {
        rangeᴛ1.Enter();
        fmt.Println("loop after an int, a slice and a channel:", here());
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
}

internal static void main() {
    f();
    (Ꮡ(new walker())).walk();
    keptFirst();
    keptOuter();
    otherRanges();
}

} // end main_package
