namespace go;

using errors = errors_package;
using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct Tok {
    public nint K, V;
}

internal static void show(this Tok t, @string s) { fmt.Println(s, t); }

internal static Tok /*t*/ structResult() { Tok t = default; GoFrame ᒐ = default; try {
    defer([GoFunc("structResult.func1")] () => {
        fmt.Println("struct", t);
    }, ref ᒐ);
    t = new Tok(1, 2);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return t; }

internal static (slice<nint> xs, error err) sliceResult(nint n) { slice<nint> xs = default; error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("sliceResult.func1")] () => {
        fmt.Println("slice", len(xs), xs, err);
    }, ref ᒐ);
    if (n == 0) {
        (xs, err) = (default, errors.New("empty")); goto ᒐdone;
    }
    (xs, err) = (new slice<nint>(n), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (xs, err); }

internal static map<@string, nint> /*m*/ mapResult() { map<@string, nint> m = default; GoFrame ᒐ = default; try {
    defer([GoFunc("mapResult.func1")] () => {
        if (m != nil) {
            m["seen"]++;
        }
    }, ref ᒐ);
    m = new map<@string, nint>{["a"] = 1};
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return m; }

internal static /*[3]*/ array<nint> /*a*/ arrayResult() { array<nint> a = new(3); GoFrame ᒐ = default; try {
    defer([GoFunc("arrayResult.func1")] () => {
        fmt.Println("array", a);
    }, ref ᒐ);
    a.Assign(array<nint>([1, 2, 3]));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return a; }

internal static channel<nint> /*c*/ chanResult() { channel<nint> c = default; GoFrame ᒐ = default; try {
    defer([GoFunc("chanResult.func1")] () => {
        fmt.Println("chan", c != nil, cap(c));
    }, ref ᒐ);
    c = new channel<nint>(4);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return c; }

internal static (Tok t, slice<nint> xs) spread() { Tok t = default; slice<nint> xs = default; GoFrame ᒐ = default; try {
    defer([GoFunc("spread.func1")] () => {
        fmt.Println("spread", t, xs);
    }, ref ᒐ);
    (t, xs) = pair();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (t, xs); }

internal static (Tok, slice<nint>) pair() { return (new Tok(5, 6), slice<nint>([7])); }

internal static (Tok t, nint n) same() { Tok t = default; nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("same.func1")] () => {
        fmt.Println("same", t, n);
    }, ref ᒐ);
    t = new Tok(8, 9);
    (t, n) = (t, 3);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (t, n); }

internal static (Tok a, Tok b) swap() { Tok a = default; Tok b = default; GoFrame ᒐ = default; try {
    defer([GoFunc("swap.func1")] () => {
        fmt.Println("swap", a, b);
    }, ref ᒐ);
    (a, b) = (new Tok(1, 1), new Tok(2, 2));
    (a, b) = (b, a);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (a, b); }

internal static partial Tok inLiteral() {
    [GoFunc("inLiteral.func1")] Tok /*t*/ f(nint n) { Tok t = default; GoFrame ᒐ = default; try {
        defer([GoFunc("inLiteral.func1.1")] () => {
            fmt.Println("literal", t);
        }, ref ᒐ);
        t = new Tok(n, n); goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return t; }
    return f(6);
}

internal static partial Tok /*t*/ nested() { Tok t = default; GoFrame ᒐ = default; try {
    defer([GoFunc("nested.func1")] () => {
        func([GoFunc("nested.func1.1")] () => {
            t.show("nested");
        })();
    }, ref ᒐ);
    [GoFunc("nested.func2")] Tok /*u*/ inner() {
        return new Tok(40, 41);
    }
    t = inner();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return t; }

internal static (Tok t, error err) panics(nint n) { Tok t = default; error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("panics.func1")] () => {
        var r = recover(); if (r != nil) {
            err = fmt.Errorf("%v with %v"u8, r, t);
        }
    }, ref ᒐ);
    t.K = 7;
    defer([GoFunc("panics.func2")] () => {
        fmt.Println("before", t);
    }, ref ᒐ);
    (t, err) = (new Tok(10 / n, 1), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (t, err); }

internal static Tok /*t*/ loop() { Tok t = default; GoFrame ᒐ = default; try {
    defer([GoFunc("loop.func1")] () => {
        fmt.Println("loop", t);
    }, ref ᒐ);
    foreach (var i in range(5)) {
        if (i == 3) {
            t = new Tok(i, i); goto ᒐdone;
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return t; }

internal static (@string name, error err) cleanup(nint n) { @string name = default; heap<error>(out var Ꮡerr); GoFrame ᒐ = default; try {
    ref var err = ref Ꮡerr.ValueSlot;

    (var opened, err) = open(n);
    if (err != nil) {
        (name, err) = ("", err); goto ᒐdone;
    }
    defer([GoFunc("cleanup.func1")] () => {
        if (Ꮡerr.ValueSlot != nil) {
            fmt.Println("removing", opened, Ꮡerr.ValueSlot);
        }
    }, ref ᒐ);
    if (n > 1) {
        (name, err) = ("", errors.New("too big")); goto ᒐdone;
    }
    (name, err) = (opened, default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (name, Ꮡerr.ValueSlot); }

internal static (@string, error) open(nint n) {
    if (n < 0) {
        return ("", errors.New("negative"));
    }
    return (fmt.Sprint("file", n), default);
}

internal static Tok /*t*/ argument() { Tok t = default; GoFrame ᒐ = default; try {
    defer([GoFunc("argument.func1")] (Tok at) => {
        fmt.Println("argument", at, t);
    }, t, ref ᒐ);
    t = new Tok(1, 9);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return t; }

internal static (T r, slice<T> rs) generic<T, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims { T r = GoArrayZero.Of<T, Tᴀ>(); slice<T> rs = default; GoFrame ᒐ = default; try
{
    v = v.ΔCopy();

    defer([GoFunc("generic[...].func1")] () => {
        fmt.Println("generic", (r.ΔCopy()).OrTypedNilOf(), rs);
    }, ref ᒐ);
    (r, rs) = (v.ΔCopy(), slice<T>([v.ΔCopy()]));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (r, rs); }

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

[GoLazy] partial class lazyᴛpackageVar { internal static Func<Tok> packageVar = [GoFunc("init.func1")] () => { Tok t = default; GoFrame ᒐ = default; try {
    defer([GoFunc("init.func1.1")] () => {
        fmt.Println("package", t);
    }, ref ᒐ);
    t = new Tok(11, 12); goto ᒐdone;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return t; }; }

[GoLazy] partial class lazyᴛpackageLocal { internal static Action packageLocal = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2")] () => {
    ref var x = ref heap<Tok>(new Tok(1, 1), out var Ꮡx);
    [GoFunc("init.func2.1")] Tok get() => Ꮡx.Value;
    Ꮡx.Value = new Tok(2, 2);
    fmt.Println("package local", get());
}; }

internal static partial void main() {
    fmt.Println(structResult());
    var (ᴛ1, ᴛ2) = sliceResult(0);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = sliceResult(2);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(mapResult());
    fmt.Println(arrayResult(), cap(chanResult()));
    var (ᴛ5, ᴛ6) = spread();
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = same();
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = swap();
    fmt.Println(ᴛ9, ᴛ10);
    fmt.Println(inLiteral(), nested());
    var (ᴛ11, ᴛ12) = panics(0);
    fmt.Println(ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14) = panics(5);
    fmt.Println(ᴛ13, ᴛ14);
    fmt.Println(loop(), argument());
    foreach (var n in range(4)) {
        var (ᴛ15, ᴛ16) = cleanup(n - 1);
        fmt.Println(ᴛ15, ᴛ16);
    }
    var (ᴛ17, ᴛ18) = generic<Tok, ᴀnone>(new Tok(1, 2));
    fmt.Println(ᴛ17, ᴛ18);
    var (ᴛ19, ᴛ20) = generic<array<nint>, ᴀ2>(array<nint>([3, 4]));
    fmt.Println(ᴛ19, ᴛ20.OrTypedNil(2L));
    fmt.Println(packageVar());
    packageLocal();
}

} // end main_package
