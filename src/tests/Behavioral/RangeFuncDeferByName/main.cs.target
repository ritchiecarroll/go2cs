namespace go;

using fmt = fmt_package;
using iter = iter_package;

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

internal static void up(this counter c, Func<nint, bool> yield) {
    foreach (var i in range(c.n)) {
        if (!yield(i)) {
            return;
        }
    }
}

internal static void each(this ж<counter> Ꮡc, Func<ж<counter>, nint, bool> yield) {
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
    foreach (var x in range<nint>(one)) {
        defer(ᴛ1 => fmt.Println("one", ᴛ1), x, ref ᒐ);
    }
    fmt.Println("after one");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint /*n*/ noVariable() { nint n = default; GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    foreach (var _ᴛ1 in range<nint>(one)) {
        defer([GoFunc("noVariable.func1")] () => {
            n++;
        }, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (object _ᴛ2 in range(none)) {
        defer([GoFunc("noVariable.func2")] () => {
            n += 10;
        }, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach ((_, _) in range<nint, @string>(pairs)) {
        defer([GoFunc("noVariable.func3")] () => {
            n += 100;
        }, ref ᒐ);
    }
    n = 1000;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static void byPair() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    foreach (var (k, s) in range<nint, @string>(pairs)) {
        defer((ᴛ1, ᴛ2) => fmt.Println("pair", ᴛ1, ᴛ2), k, s, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var (k, _) in range<nint, @string>(pairs)) {
        defer(ᴛ1 => fmt.Println("key", ᴛ1), k, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var (_, s) in range<nint, @string>(pairs)) {
        defer(ᴛ1 => fmt.Println("value", ᴛ1), s, ref ᒐ);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void byMethod(walker w) { GoFrame ᒐ = default; try {
    ref var c = ref heap<counter>(new counter(2), out var Ꮡc);
    // range over func on a coroutine: defer in body
    var cʗ1 = c;
    foreach (var i in range<nint>((Func<nint, bool> p1) => cʗ1.up(p1))) {
        defer(ᴛ1 => fmt.Println("method", ᴛ1), i, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var i in range<nint>((Func<nint, bool> p1) => (new counter(1)).up(p1))) {
        defer(ᴛ1 => fmt.Println("literal's method", ᴛ1), i, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var (p, i) in range<ж<counter>, nint>(Ꮡc.each)) {
        defer((ᴛ1, ᴛ2) => fmt.Println("pointer method", ᴛ1, ᴛ2), p.n, i, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var i in range<nint>(w.up)) {
        defer(ᴛ1 => fmt.Println("interface method", ᴛ1), i, ref ᒐ);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void byInstance() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    foreach (var s in range<@string>(repeat<@string>)) {
        defer(ᴛ1 => fmt.Printf("instance %q\n"u8, ᴛ1), s, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var s in range<slice<@string>>(words)) {
        defer(ᴛ1 => fmt.Println("slice", ᴛ1), len(s), ref ᒐ);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void byValue(iter.Seq<nint> seq) { GoFrame ᒐ = default; try {
    var f = one;
    // range over func on a coroutine: defer in body
    foreach (var x in range(f)) {
        defer(ᴛ1 => fmt.Println("variable", ᴛ1), x, ref ᒐ);
    }
    // range over func on a coroutine: defer in body
    foreach (var x in range<nint>(seq.Invoke)) {
        defer(ᴛ1 => fmt.Println("iter.Seq", ᴛ1), x, ref ᒐ);
    }
    foreach (var x in range([GoFunc("byValue.func1")] (Func<nint, bool> yield) => {
        yield(7);
    })) {
        defer(ᴛ1 => fmt.Println("literal", ᴛ1), x, ref ᒐ);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint /*n*/ early() { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("early.func1")] () => {
        fmt.Println("recovered", recover());
    }, ref ᒐ);
    // range over func on a coroutine: defer in body
    foreach (var x in range<nint>(one)) {
        defer([GoFunc("early.func2")] () => {
            n += x;
        }, ref ᒐ);
        if (x == 2) {
            throw panic("two");
        }
    }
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
