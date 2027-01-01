namespace go;

using errors = errors_package;
using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct T {
    internal @string s;
    internal array<nint> arr = new(2);
}

public static void V(this T t, @string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    t = t.ΔClone();

    fmt.Println("V", tag, t.s, t.arr, a0, a16);
}
public static void P(this ж<T> Ꮡt, @string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    ref var t = ref Ꮡt.DerefOrNull();

    fmt.Println("P", tag, Ꮡt == nil, a0, a16);
    if (Ꮡt != nil) {
        fmt.Println(t.s, t.arr);
    }
}
public static void Var(this ref T t, @string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, params ꓸꓸꓸstring restʗp) {
    var rest = restʗp.slice();

    fmt.Println("Var", tag, t.s, a14, len(rest), rest);
}
public static ж<T> Self(this ж<T> Ꮡt, @string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    ref var t = ref Ꮡt.DerefOrNull();

    fmt.Println("Self", tag, t.s, a16);
    return Ꮡt;
}

partial interface I {
    void V(@string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16);
}

partial struct Gen<K> {
    internal K k;
}

public static void Do<K>(this ref Gen<K> g, K k, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    k = k.ΔCopy();

    fmt.Println("Do", (g.k.ΔCopy()).OrTypedNilOf(), (k).OrTypedNilOf(), a16);
}
public static void Dv<K>(this Gen<K> g, K k, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    g = g.ΔClone();
    k = k.ΔCopy();

    fmt.Println("Dv", (g.k.ΔCopy()).OrTypedNilOf(), (k).OrTypedNilOf(), a16);
}

partial interface setter<X> {
    //  Type constraints: *X
    // Derived operators: none
    void Set(@string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16);
}
partial struct Num {
    internal nint n;
}

public static void Set(this ref Num n, @string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    n.n += a16;
    fmt.Println("Set", tag, n.n);
}
internal static partial void viaPT<X, PTΔsetter>(ж<X> x)
    /* where PT : setter[X] (erased: PT renders as ж<X>) */
    where PTΔsetter : struct, setterΔshape<ж<X>, X> { GoFrame ᒐ = default; try
{
    defer(ᴛ1 => PTΔsetter.Set(ᴛ1.Item1, ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (x, (@string)"witness", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
    fmt.Println("viaPT");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void arrs(ref array<nint> p, /*[2]*/ array<nint> a, T st, error e, Func<@string> f, map<@string, nint> m, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13) {
    a = a.Clone();
    st = st.ΔClone();

    var evalᴛ1 = f();
    fmt.Println("arrs", p.Clone(), a.Clone(), st.ΔClone(), e, evalᴛ1, m, a13);
}
internal static void grow(ref nint p, ref nint q, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) {
    p += a16;
    q += p;
    fmt.Println("grow", p, q);
}

internal static nint ev(@string s, nint i) {
    fmt.Println("ev", s, i);
    return i;
}

internal static ж<T> recv(@string s) {
    fmt.Println("recv", s);
    return Ꮡ(new T(s: s));
}

internal static void strs(@string a, @string b, @string c, @string d, @string e, @string f, @string g, @string h, @string i, @string j, @string k, @string l, @string m, @string n, @string o, @string p, @string q) {
    fmt.Println(a + b + c + d + e + f + g + h + i + j + k + l + m + n + o + p + q);
}
internal static void anys(any a0, any a1, any a2, any a3, any a4, any a5, any a6, any a7, any a8, any a9, any a10, any a11, any a12, any a13, any a14, any a15, any a16) {
    fmt.Println(a0, a1, a2, a16);
}
internal static void floats(float32 a0, float32 a1, float32 a2, float32 a3, float32 a4, float32 a5, float32 a6, float32 a7, float32 a8, float32 a9, float32 a10, float32 a11, float32 a12, float32 a13, float32 a14, float32 a15, float32 a16) {
    fmt.Println(a0, a1, a2, a16);
}

internal static ж<T> pkg = Ꮡ(new T(s: "pkg"));
[GoLazy] partial class lazyᴛfn { internal static Action<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint> fn = [GoFunc("init.func1")] (nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) => {
    fmt.Println("fn one", a16);
}; }

partial struct box {
    internal ж<T> t;
    internal Action<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint> f;
    internal Gen<@string> g;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "recovered:", r);
        }
    }, ref ᒐ);
    fmt.Println("--", name);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    nint x = 5;
    @try("literal", [GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        @string s = "seen";
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (((Action<@string, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>)([GoFunc("main.func1.1")] (@string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) => {
            fmt.Println("lit", tag, s, a0, a16);
        })), (@string)"l", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        (s, x) = ("changed", 6);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("literal recovers", [GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18), (((Action<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>)([GoFunc("main.func2.1")] (nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) => {
            fmt.Println("in", recover(), a0);
        })), x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        throw panic("boom");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("variadic literal", [GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19, ᴛ1.Item20, ᴛ1.Item21), (((Actionꓸꓸꓸ<@string, nint, nint, nint, nint, nint, nint, nint>)([GoFunc("main.func3.1")] (@string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, params ꓸꓸꓸnint restʗp) => { GoFrame ᒐ = default; try {
            var rest = restʗp.slice();
            defer([GoFunc("main.func3.1.1")] (nint z) => {
                fmt.Println("z", z, recover());
            }, a5, ref ᒐ);
            fmt.Println("vl", tag, rest);
            throw panic("again");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })), (@string)"v", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18), ref ᒐ);
        x++;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("literal result", [GoFunc("main.func4")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18), (((Func<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, (nint, error)>)([GoFunc("main.func4.1")] (nint, error) (nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) => {
            fmt.Println("res", a0);
            return (a0, default);
        })), x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        x++;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("order", [GoFunc("main.func5")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => ᴛ1.Item1.P(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (recv("a"), (@string)"t", ev("1", 1), ev("2", 2), 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, ev("last", 9)), ref ᒐ);
        fmt.Println("body");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("nil pointer", [GoFunc("main.func6")] () => { GoFrame ᒐ = default; try {
        ж<T> t = default;
        var tʗ1 = t;
        defer(ᴛ1 => tʗ1.P("nil", ᴛ1, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), x, ref ᒐ);
        t = pkg;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("nil interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => { GoFrame ᒐ = default; try {
        I i = default;
        defer(() => fmt.Println("runs"), ref ᒐ);
        var iʗ1 = i;
        defer(ᴛ1 => ᴛ1.Item1.V(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (builtin.nonnil(iʗ1), (@string)"nil", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("nil func", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => { GoFrame ᒐ = default; try {
        Action<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint> f = default;
        var fʗ1 = f;
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18), (fʗ1, x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        fmt.Println("reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("nil deref", [GoFunc("main.func9")] () => { GoFrame ᒐ = default; try {
        ж<T> t = default;
        var tʗ2 = t;
        defer(ᴛ1 => ᴛ1.Item1.V(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), ((~tʗ2).ΔClone(), (@string)"nil", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("variadic", [GoFunc("main.func10")] () => { GoFrame ᒐ = default; try {
        var t = Ꮡ(new T(s: "one"));
        var r = slice<@string>(["a", "b"]);
        ref var bΔ1 = ref heap<box>(new box(t: t), out var ᏑbΔ1);
        var bʗ1 = bΔ1;
        defer(ᴛ1 => ᴛ1.Item1.Var(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18.ꓸꓸꓸ), (bʗ1.t, (@string)"spread", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, r), ref ᒐ);
        var bʗ2 = bΔ1;
        defer(ᴛ1 => ᴛ1.Item1.Var(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (bʗ2.t, (@string)"loose", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, (@string)"p", r[0]), ref ᒐ);
        var bʗ3 = bΔ1;
        defer(ᴛ1 => ᴛ1.Item1.Var(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17), (bʗ3.t, (@string)"none", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14), ref ᒐ);
        r[0] = "A";
        bΔ1.t = Ꮡ(new T(s: "two"));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("fields", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => { GoFrame ᒐ = default; try {
        var bΔ2 = Ꮡ(new box(t: Ꮡ(new T(s: "one")), f: fn, g: new Gen<@string>("g")));
        var bʗ4 = bΔ2;
        defer(ᴛ1 => ᴛ1.Item1.P(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (bʗ4.t, (@string)"field", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        var bʗ5 = bΔ2;
        defer(ᴛ1 => ᴛ1.Item1.V(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), ((~bʗ5.t).ΔClone(), (@string)"field", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        var bʗ6 = bΔ2;
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18), (bʗ6.f, x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        var bʗ7 = bΔ2;
        defer(ᴛ1 => ᴛ1.Item1.Do(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (bʗ7.Ꮡg, (@string)"do", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        var bʗ8 = bΔ2;
        defer(ᴛ1 => ᴛ1.Item1.Dv(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (bʗ8.g, (@string)"dv", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        var bʗ9 = bΔ2;
        defer(ᴛ1 => ᴛ1.Item1.Self(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (bʗ9.t.Self("inner", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), (@string)"outer", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        bΔ2.t = Ꮡ(new T(s: "two"));
        bΔ2.g.k = "changed";
        bΔ2.f = default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("package", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => ᴛ1.Item1.P(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (pkg, (@string)"package", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        defer(ᴛ1 => ᴛ1.Item1.V(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), ((~pkg).ΔClone(), (@string)"package", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18), (fn, x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        var (old, of) = (pkg, fn);
        (pkg, fn) = (Ꮡ(new T(s: "new")), default);
        var ofʗ1 = of;
        var oldʗ1 = old;
        defer([GoFunc("main.func12.1")] () => {
            (pkg, fn) = (oldʗ1, ofʗ1);
        }, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("array receiver", [GoFunc("main.func13")] () => { GoFrame ᒐ = default; try {
        ref var t = ref heap<T>(new T(s: "arr", arr: array<nint>([1, 2])), out var Ꮡt);
        var tʗ3 = t;
        defer(ᴛ1 => ᴛ1.Item1.V(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (tʗ3.ΔClone(), (@string)"copy", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        defer(ᴛ1 => Ꮡt.P("addr", ᴛ1, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), x, ref ᒐ);
        (t.arr[0], t.s) = (9, "arr2");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("args", [GoFunc("main.func14")] () => { GoFrame ᒐ = default; try {
        ref var a = ref heap<array<nint>>(out var Ꮡa);
        a = array<nint>([1, 2]);
        nint n = 1;
        var m = new map<@string, nint>{["k"] = 1};
        ref var p = ref heap<nint>(out var Ꮡp);
        Ꮡp.Value = 1;
        ref var q = ref heap<nint>(out var Ꮡq);
        Ꮡq.Value = 2;
        defer([GoFunc("main.func14.1")] () => {
            fmt.Println("p q", Ꮡp.Value, Ꮡq.Value);
        }, ref ᒐ);
        defer((ᴛ1, ᴛ2, ᴛ3) => grow(ref ᴛ1.DerefOrNull(), ref ᴛ2.DerefOrNull(), ᴛ3, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), Ꮡp, Ꮡq, x, ref ᒐ);
        var evalᴛ1 = errors.New("e");
        defer((ᴛ1, ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7) => arrs(ref ᴛ1.DerefOrNull(), ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13), Ꮡa, a.Clone(), new T(arr: a.Clone()), evalᴛ1, [GoFunc("main.func14.2")] @string () => fmt.Sprint("n", n), m, x, ref ᒐ);
        defer((ᴛ1, ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7) => arrs(ref ᴛ1.DerefOrNull(), ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13), Ꮡa, a.Clone(), new T(), (error)(default), [GoFunc("main.func14.3")] @string () => "s", (map<@string, nint>)(default), x, ref ᒐ);
        (a[0], n, m["k"]) = (7, 8, 9);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("typed", [GoFunc("main.func15")] () => { GoFrame ᒐ = default; try {
        @string s = "s";
        defer(ᴛ1 => strs(ᴛ1, "a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p"), s, ref ᒐ);
        defer(ᴛ1 => ᴛ1.Item1.V(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), ((~pkg).ΔClone(), s + "x", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        defer((ᴛ1, ᴛ2) => anys(ᴛ1, "str", ᴛ2, (nint)3, (nint)4, (nint)5, (nint)6, (nint)7, (nint)8, (nint)9, (nint)10, (nint)11, (nint)12, (nint)13, (nint)14, (nint)15, (rune)'c'), x, (any)(default), ref ᒐ);
        defer((ᴛ1, ᴛ2, ᴛ3) => anys(ᴛ1, ᴛ2, 2.5D, (nint)3, (nint)4, (nint)5, (nint)6, (nint)7, (nint)8, (nint)9, (nint)10, (nint)11, (nint)12, (nint)13, (nint)14, (nint)15, ᴛ3), x, s, x, ref ᒐ);
        var f = (float32)1.5F;
        defer((ᴛ1, ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7, ᴛ8, ᴛ9, ᴛ10, ᴛ11, ᴛ12, ᴛ13, ᴛ14) => floats(ᴛ1, 2F, 'a', ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7, ᴛ8, ᴛ9, ᴛ10, ᴛ11, ᴛ12, ᴛ13, ᴛ14, 1 << 3), f, 3F + f, 4F + f, 5F + f, 6F + f, 7F + f, 8F + f, 9F + f, 10F + f, 11F + f, 12F + f, 13F + f, 14F + f, 15F + f, ref ᒐ);
        s = "t";
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("boxed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => { GoFrame ᒐ = default; try {
        ref var f = ref heap<Action<nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>>(fn, out var Ꮡf);
        [GoFunc("main.func16.1")] void set() {
            Ꮡf.ValueSlot = default;
        }
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18), (Ꮡf.ValueSlot, x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        set();
        ref var i = ref heap<I>(out var Ꮡi);

        i = new T(s: "i");
        [GoFunc("main.func16.2")] void seti() {
            Ꮡi.ValueSlot = new T(s: "j");
        }
        defer(ᴛ1 => ᴛ1.Item1.V(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (builtin.nonnil(Ꮡi.ValueSlot), (@string)"boxed", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        seti();
        ref var v = ref heap<T>(new T(s: "v"), out var Ꮡv);
        var pv = Ꮡv;
        var vʗ1 = v;
        defer(ᴛ1 => ᴛ1.Item1.V(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (vʗ1.ΔClone(), (@string)"boxed", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        pv.s = "w";
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("witness", [GoFunc("main.func17")] () => {
        ref var n = ref heap<Num>(new Num(1), out var Ꮡn);
        viaPT<Num, NumжsetterΔshape>(Ꮡn);
        fmt.Println(n);
    });
    @try("method values", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => { GoFrame ᒐ = default; try {
        ref var t = ref heap<T>(new T(s: "mv"), out var Ꮡt);
        var recvʗ1 = t.ΔClone();
        
        var tʗ4 = t;
        var f = [GoWrapper("T.V-fm")] (@string p1, nint p2, nint p3, nint p4, nint p5, nint p6, nint p7, nint p8, nint p9, nint p10, nint p11, nint p12, nint p13, nint p14, nint p15, nint p16, nint p17, nint p18) => recvʗ1.V(p1, p2, p3, p4, p5, p6, p7, p8, p9, p10, p11, p12, p13, p14, p15, p16, p17, p18);
        
        var g = ((Action<ж<T>, @string, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>)(main_package.P));
        var fʗ2 = f;
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (fʗ2, (@string)"value", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        var gʗ1 = g;
        defer(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19, ᴛ1.Item20), (gʗ1, Ꮡt, (@string)"expr", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), ref ᒐ);
        defer((ᴛ1, ᴛ2) => ((Action<T, @string, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>)(main_package.V))(ᴛ1, "texpr", ᴛ2, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), t.ΔClone(), x, ref ᒐ);
        defer((ᴛ1, ᴛ2) => ((Action<I, @string, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>)([GoWrapper("I.V")] (p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, p10, p11, p12, p13, p14, p15, p16, p17, p18) => builtin.wrapperRecv(p0).V(p1, p2, p3, p4, p5, p6, p7, p8, p9, p10, p11, p12, p13, p14, p15, p16, p17, p18)))(ᴛ1, "iexpr", ᴛ2, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16), t.ΔClone(), x, ref ᒐ);
        t.s = "changed";
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var done = new channel<bool>(0);
    var b = Ꮡ(new box(t: Ꮡ(new T(s: "go"))));
    var doneʗ1 = done;
    goǃ(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (((Action<@string, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>)([GoFunc("main.func19")] (@string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) => {
        fmt.Println("golit", tag, a0);
        doneʗ1.ᐸꟷ(true);
    })), (@string)"g", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16));
    ᐸꟷ(done);
    var doneʗ2 = done;
    goǃ(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19, ᴛ1.Item20, ᴛ1.Item21), (((Actionꓸꓸꓸ<@string, nint, nint, nint, nint, nint, nint, nint>)([GoFunc("main.func20")] (@string tag, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, params ꓸꓸꓸnint restʗp) => {
        var rest = restʗp.slice();
        fmt.Println("govl", tag, rest);
        doneʗ2.ᐸꟷ(true);
    })), (@string)"g", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18));
    ᐸꟷ(done);
    var bʗ10 = b;
    goǃ(ᴛ1 => ᴛ1.Item1(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (((Action<channel<bool>, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint, nint>)([GoFunc("main.func21")] (channel<bool> c, nint a0, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6, nint a7, nint a8, nint a9, nint a10, nint a11, nint a12, nint a13, nint a14, nint a15, nint a16) => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => close(ᴛ1), c, ref ᒐ);
        bʗ10.t.Self("gosync", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16).Var("x", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, "r");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })), done, x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16));
    ᐸꟷ(done);
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func22")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func22.1")] () => {
            fmt.Println("go nil interface", recover() != nil);
        }, ref ᒐ);
        I i = default;
        var iʗ2 = i;
        goǃ(ᴛ1 => ᴛ1.Item1.V(ᴛ1.Item2, ᴛ1.Item3, ᴛ1.Item4, ᴛ1.Item5, ᴛ1.Item6, ᴛ1.Item7, ᴛ1.Item8, ᴛ1.Item9, ᴛ1.Item10, ᴛ1.Item11, ᴛ1.Item12, ᴛ1.Item13, ᴛ1.Item14, ᴛ1.Item15, ᴛ1.Item16, ᴛ1.Item17, ᴛ1.Item18, ᴛ1.Item19), (builtin.nonnil(iʗ2), (@string)"nil", x, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
