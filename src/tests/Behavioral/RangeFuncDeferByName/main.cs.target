namespace go;

using fmt = fmt_package;
using iter = iter_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial void one(Func<nint, bool> yield) { _ = yield(1) && yield(2); }
internal static partial void pairs(Func<nint, @string, bool> yield) { _ = yield(1, "a") && yield(2, "b"); }
internal static partial void none(Func<bool> yield) { _ = yield() && yield(); }

internal static partial void repeat<T>(Func<T, bool> yield) {
    T zero = builtin.GoZero<T>();
    _ = yield(zero) && yield(zero);
}

internal static partial void words(Func<slice<@string>, bool> yield) { _ = yield(["x", "y"]) && yield(default); }

partial struct counter {
    internal nint n;
}

internal static partial void up(this counter c, Func<nint, bool> yield) {
    foreach (var i in range(c.n)) {
        if (!yield(i)) {
            return;
        }
    }
}

internal static partial void each(this ж<counter> Ꮡc, Func<ж<counter>, nint, bool> yield) {
    ref var c = ref Ꮡc.DerefOrNull();

    while (c.n > 0 && yield(Ꮡc, c.n)) {
        c.n--;
    }
}

partial interface walker {
    void up(Func<nint, bool> yield);
}

internal static void byName() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var x in range<nint>(one, loopᴛ1)) {
        defer(ᴛ1 => fmt.Println("one", ᴛ1), x, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    fmt.Println("after one");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint /*n*/ noVariable() { nint n = default; GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(one, loopᴛ1)) {
        defer([GoFunc("noVariable.func1")] () => {
            n++;
        }, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (object _ᴛ2 in range(none, loopᴛ2)) {
        defer([GoFunc("noVariable.func2")] () => {
            n += 10;
        }, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ3 = new golib.RangeFuncLoop();
    try { foreach ((_, _) in range<nint, @string>(pairs, loopᴛ3)) {
        defer([GoFunc("noVariable.func3")] () => {
            n += 100;
        }, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ3.Unwinds(ᒐe)) { throw; }
    n = 1000;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static void byPair() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var (k, s) in range<nint, @string>(pairs, loopᴛ1)) {
        defer((ᴛ1, ᴛ2) => fmt.Println("pair", ᴛ1, ᴛ2), k, s, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var (k, _) in range<nint, @string>(pairs, loopᴛ2)) {
        defer(ᴛ1 => fmt.Println("key", ᴛ1), k, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ3 = new golib.RangeFuncLoop();
    try { foreach (var (_, s) in range<nint, @string>(pairs, loopᴛ3)) {
        defer(ᴛ1 => fmt.Println("value", ᴛ1), s, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ3.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void byMethod(walker w) { GoFrame ᒐ = default; try {
    ref var c = ref heap<counter>(new counter(2), out var Ꮡc);
    // range over func on a coroutine: defer in body
    var cʗ1 = c;
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var i in range<nint>([GoWrapper("counter.up-fm")] (Func<nint, bool> p1) => cʗ1.up(p1), loopᴛ1)) {
        defer(ᴛ1 => fmt.Println("method", ᴛ1), i, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var i in range<nint>([GoWrapper("counter.up-fm")] (Func<nint, bool> p1) => (new counter(1)).up(p1), loopᴛ2)) {
        defer(ᴛ1 => fmt.Println("literal's method", ᴛ1), i, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ3 = new golib.RangeFuncLoop();
    try { foreach (var (p, i) in range<ж<counter>, nint>(Ꮡc.each, loopᴛ3)) {
        defer((ᴛ1, ᴛ2) => fmt.Println("pointer method", ᴛ1, ᴛ2), p.n, i, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ3.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ4 = new golib.RangeFuncLoop();
    try { foreach (var i in range<nint>(w.up, loopᴛ4)) {
        defer(ᴛ1 => fmt.Println("interface method", ᴛ1), i, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ4.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void byInstance() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var s in range<@string>(repeat<@string>, loopᴛ1)) {
        defer(ᴛ1 => fmt.Printf("instance %q\n"u8, ᴛ1), s, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var s in range<slice<@string>>(words, loopᴛ2)) {
        defer(ᴛ1 => fmt.Println("slice", ᴛ1), len(s), ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void byValue(iter.Seq<nint> seq) { GoFrame ᒐ = default; try {
    var f = one;
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var x in range(f, loopᴛ1)) {
        defer(ᴛ1 => fmt.Println("variable", ᴛ1), x, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var x in range<nint>(seq.Invoke, loopᴛ2)) {
        defer(ᴛ1 => fmt.Println("iter.Seq", ᴛ1), x, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
    var loopᴛ3 = new golib.RangeFuncLoop();
    try { foreach (var x in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("byValue.func1")] (Func<nint, bool> yield) => {
        yield(7);
    }, loopᴛ3)) {
        defer(ᴛ1 => fmt.Println("literal", ᴛ1), x, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ3.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint /*n*/ early() { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("early.func1")] () => {
        fmt.Println("recovered", recover());
    }, ref ᒐ);
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var x in range<nint>(one, loopᴛ1)) {
        defer([GoFunc("early.func2")] () => {
            n += x;
        }, ref ᒐ);
        if (x == 2) {
            throw panic("two");
        }
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    n = 5;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static void main() {
    byName();
    fmt.Println(noVariable());
    byPair();
    byMethod(new counter(1));
    byInstance();
    byValue(new iter.Seq<nint>(one));
    fmt.Println(early());
}

} // end main_package
