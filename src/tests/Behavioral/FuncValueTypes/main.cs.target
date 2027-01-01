namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct T {
    internal nint n;
}

public static void M(this T t, nint x) { fmt.Println("M", t.n, x); }

public static nint P(this ref T t, nint x) {
    t.n += x;
    return t.n;
}

public static @string V(this T t, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    return fmt.Sprint(t.n, xs);
}

partial interface I {
    void M(nint _);
}

internal static partial void methodValues() {
    ref var t = ref heap<T>(new T(1), out var Ꮡt);
    
    var tʗ1 = t;
    var f = [GoWrapper("T.M-fm")] (nint p1) => tʗ1.M(p1);
    var (g, ok) = ((any)(f).OrTypedNilFunc())._ᶠ<Action<nint>>(ᐧ);
    fmt.Println(ok);
    g(1);
    var tʗ2 = t;
    ((any)([GoWrapper("T.M-fm")] (nint p1) => tʗ2.M(p1)))._ᶠ<Action<nint>>()(2);
    var tʗ3 = t;
    (var h, ok) = ((any)([GoWrapper("T.M-fm")] (nint p1) => tʗ3.M(p1)))._ᶠ<Action<nint>>(ᐧ);
    fmt.Println(ok, h != nil);
    var tʗ4 = t;
    (_, ok) = ((any)([GoWrapper("T.M-fm")] (nint p1) => tʗ4.M(p1)))._ᶠ<Action<@string>>(ᐧ);
    fmt.Println(ok);
    var p = ((any)Ꮡt.P)._ᶠ<Func<nint, nint>>();
    fmt.Println(p(4), t.n);
    I i = t;
    ((any)i.M)._ᶠ<Action<nint>>()(3);
    ((any)((Action<T, nint>)(main_package.M)))._ᶠ<Action<T, nint>>()(t, 4);
    ((any)((Func<ж<T>, nint, nint>)(main_package.P)))._ᶠ<Func<ж<T>, nint, nint>>()(Ꮡt, 5);
    fmt.Println(t.n);
    var tʗ5 = t;
    switch (((any)([GoWrapper("T.M-fm")] (nint p1) => tʗ5.M(p1))).type()) {
    case {} Δm when Δm._ᶠ<Action<@string>>(out var m): {
        fmt.Println("string");
        break;
    }
    case {} Δm when Δm._ᶠ<Action<nint>>(out var m): {
        m(6);
        break;
    }}
    var tʗ6 = t;
    (var v, ok) = ((any)((Funcꓸꓸꓸ<nint, @string>)([GoWrapper("T.V-fm")] (params ꓸꓸꓸnint p1) => tʗ6.V(p1))))._ᶠ<Funcꓸꓸꓸ<nint, @string>>(ᐧ);
    fmt.Println(ok);
    if (ok) {
        fmt.Println(v(1, 2));
    }
}

partial struct Tail {
    internal nint n;
}

public static @string V(this Tail t, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.slice();

    return fmt.Sprint(t.n, xs);
}

public static @string W(this Tail t, @string s, params ꓸꓸꓸany xsʗp) {
    var xs = xsʗp.sslice();

    return fmt.Sprint(t.n, s, len(xs));
}

public static nint P(this ref Tail t, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    t.n += len(xs);
    return t.n;
}

internal static partial @string use(Funcꓸꓸꓸ<nint, @string> f) { return f(7, 8, 9); }

partial struct Slot {
    internal Funcꓸꓸꓸ<nint, @string> f;
}

internal static Funcꓸꓸꓸ<nint, @string> give(Tail t) {
    var tʗ1 = t;
    return [GoWrapper("Tail.V-fm")] (params ꓸꓸꓸnint p1) => tʗ1.V(p1);
}

internal static partial void variadicMethodValues() {
    ref var t = ref heap<Tail>(new Tail(1), out var Ꮡt);
    
    var tʗ1 = t;
    Funcꓸꓸꓸ<nint, @string> f = [GoWrapper("Tail.V-fm")] (params ꓸꓸꓸnint p1) => tʗ1.V(p1);
    fmt.Println(f(1, 2), f(), f(slice<nint>([3]).ꓸꓸꓸ));

    var tʗ2 = t;
    Funcꓸꓸꓸ<nint, @string> g = [GoWrapper("Tail.V-fm")] (params ꓸꓸꓸnint p1) => tʗ2.V(p1);
    t.n = 5;
    var evalᴛ1 = g(1);
    var tʗ3 = t;
    var evalᴛ2 = use([GoWrapper("Tail.V-fm")] (params ꓸꓸꓸnint p1) => tʗ3.V(p1));
    var tʗ4 = t;
    fmt.Println(evalᴛ1, evalᴛ2, new Slot([GoWrapper("Tail.V-fm")] (params ꓸꓸꓸnint p1) => tʗ4.V(p1)).f(4), give(t)(5, 6));
    
    var tʗ5 = t;
    Funcꓸꓸꓸ<@string, any, @string> w = [GoWrapper("Tail.W-fm")] (@string p1, params ꓸꓸꓸany p2) => tʗ5.W(p1, p2);
    fmt.Println(w("a", (nint)1, (@string)"b"), w("c"));
    Funcꓸꓸꓸ<nint, nint> p = Ꮡt.P;
    fmt.Println(p(1, 2), t.n);
    var tʗ6 = t;
        g = [GoWrapper("Tail.V-fm")] (params ꓸꓸꓸnint p1) => tʗ6.V(p1);
    fmt.Println(g(1, 1));
    var tʗ7 = t;
    var m = new map<@string, Funcꓸꓸꓸ<nint, @string>>{["v"] = [GoWrapper("Tail.V-fm")] (params ꓸꓸꓸnint p1) => tʗ7.V(p1)};
    fmt.Println(m["v"](2));
    var tʗ8 = t;
    var fs = new Funcꓸꓸꓸ<nint, @string>[]{[GoWrapper("Tail.V-fm")] (params ꓸꓸꓸnint p1) => tʗ8.V(p1), [GoWrapper("Tail.V-fm")] (params ꓸꓸꓸnint p1) => new Tail(9).V(p1)}.slice();
    fmt.Println(fs[0](), fs[1](1));
}

internal static nint sum(params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    return len(xs);
}

internal static nint lead(@string s, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    return len(s) + len(xs);
}

internal static nint sliced(slice<nint> xs) { return len(xs); }

internal static void act(params ꓸꓸꓸstring xsʗp) {
    var xs = xsʗp.sslice();

    fmt.Println("act", len(xs));
}

public delegate nint Fn(params ꓸꓸꓸnint _ʗp);

partial struct box {
    internal any f;
}

internal static @string kind(any v) {
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._ᶠ<Func<slice<nint>, nint>>(out var _): {
        return "slice";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Funcꓸꓸꓸ<nint, nint>>(out var _): {
        return "variadic";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Funcꓸꓸꓸ<@string, nint, nint>>(out var _): {
        return "lead";
    }
    case {} ᴛ0 when ᴛ0._ᶠ<Funcꓸꓸꓸ<any, @string>>(out var _): {
        return "sprint";
    }}

    return "none";
}

partial struct holder {
    internal nint n;
}

internal static nint join(this holder h, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    return h.n + len(xs);
}

internal static void every(params ꓸꓸꓸany vsʗp) {
    var vs = vsʗp.sslice();

    foreach (var (_, v) in range(vs)) {
        fmt.Print(kind(v), " ");
    }
    fmt.Println();
}

internal static any routes() { GoFrame ᒐ = default; try {
    ref var h = ref heap<holder>(new holder(2), out var Ꮡh);
    var hʗ1 = h;
    every(((Funcꓸꓸꓸ<nint, nint>)(sum)), ((Funcꓸꓸꓸ<@string, nint, nint>)(lead)), ((Funcꓸꓸꓸ<any, @string>)(fmt.Sprint)), ((Funcꓸꓸꓸ<nint, nint>)([GoWrapper("holder.join-fm")] (params ꓸꓸꓸnint p1) => hʗ1.join(p1))), ((Funcꓸꓸꓸ<nint, nint>)([GoFunc("routes.func1")] nint (params ꓸꓸꓸnint xsʗp) => {
        var xs = xsʗp.sslice();
        return 0;
    })), (Fn)(new Fn(sum)));
    var hʗ2 = h;
    var all = append(slice<any>([(Funcꓸꓸꓸ<nint, nint>)(sum)]), (any)((Funcꓸꓸꓸ<nint, nint>)(sum)), (any)((Funcꓸꓸꓸ<nint, nint>)([GoWrapper("holder.join-fm")] (params ꓸꓸꓸnint p1) => hʗ2.join(p1))), (any)(sliced));
    every(all.ꓸꓸꓸ);
    var m = new map<@string, any>{["a"] = ((Funcꓸꓸꓸ<nint, nint>)(sum))};
    var hʗ3 = h;
        m["b"] = ((Funcꓸꓸꓸ<nint, nint>)([GoWrapper("holder.join-fm")] (params ꓸꓸꓸnint p1) => hʗ3.join(p1)));
    every(m["a"], m["b"]);
    var c = new channel<any>(1);
    c.ᐸꟷ(((Funcꓸꓸꓸ<nint, nint>)(sum)));
    every(ᐸꟷ(c));
    var hʗ4 = h;
    defer((ᴛ1, ᴛ2) => every(ᴛ1, ᴛ2), ((Funcꓸꓸꓸ<nint, nint>)(sum)), ((Funcꓸꓸꓸ<nint, nint>)([GoWrapper("holder.join-fm")] (params ꓸꓸꓸnint p1) => hʗ4.join(p1))), ref ᒐ);
    defer([GoFunc("routes.func2")] (any vΔ1) => {
        fmt.Println("deferred", kind(vΔ1));
    }, ((Funcꓸꓸꓸ<nint, nint>)(sum)), ref ᒐ);

    var hʗ5 = h;
    any v = ((Funcꓸꓸꓸ<nint, nint>)([GoWrapper("holder.join-fm")] (params ꓸꓸꓸnint p1) => hʗ5.join(p1)));
    every(v);
    return ((Funcꓸꓸꓸ<nint, nint>)(sum));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial void variadicTypes() { GoFrame ᒐ = default; try {
    every(routes());
    var (_, ok) = ((any)((Funcꓸꓸꓸ<any, @string>)(fmt.Sprint)))._ᶠ<Funcꓸꓸꓸ<any, @string>>(ᐧ);
    fmt.Println("lib", ok);
    (_, ok) = ((any)((Funcꓸꓸꓸ<any, @string>)(fmt.Sprint)))._ᶠ<Func<slice<any>, @string>>(ᐧ);
    fmt.Println("lib slice", ok);
    (_, ok) = ((any)((Funcꓸꓸꓸ<nint, nint>)(sum)))._ᶠ<Funcꓸꓸꓸ<nint, nint>>(ᐧ);
    fmt.Println("own", ok);
    (_, ok) = ((any)((Funcꓸꓸꓸ<nint, nint>)(sum)))._ᶠ<Func<slice<nint>, nint>>(ᐧ);
    fmt.Println("own slice", ok);
    (_, ok) = ((any)sliced)._ᶠ<Funcꓸꓸꓸ<nint, nint>>(ᐧ);
    fmt.Println("sliced as variadic", ok);
    (_, ok) = ((any)sliced)._ᶠ<Func<slice<nint>, nint>>(ᐧ);
    fmt.Println("sliced", ok);
    (_, ok) = ((any)((Funcꓸꓸꓸ<@string, nint, nint>)(lead)))._ᶠ<Funcꓸꓸꓸ<@string, nint, nint>>(ᐧ);
    fmt.Println("lead", ok);
    (_, ok) = ((any)((Actionꓸꓸꓸ<@string>)(act)))._ᶠ<Actionꓸꓸꓸ<@string>>(ᐧ);
    fmt.Println("act", ok);
    Funcꓸꓸꓸ<nint, nint> f = sum;
    (_, ok) = ((any)(((Funcꓸꓸꓸ<nint, nint>)(f))).OrTypedNilFunc())._ᶠ<Funcꓸꓸꓸ<nint, nint>>(ᐧ);
    fmt.Println("var", ok);
    Funcꓸꓸꓸ<nint, nint> lit = [GoFunc("variadicTypes.func1")] (params ꓸꓸꓸnint xsʗp) => {
        var xs = xsʗp.sslice();
        return len(xs);
    };
    (_, ok) = ((any)(((Funcꓸꓸꓸ<nint, nint>)(lit))).OrTypedNilFunc())._ᶠ<Funcꓸꓸꓸ<nint, nint>>(ᐧ);
    fmt.Println("lit", ok);
    any a = ((Funcꓸꓸꓸ<nint, nint>)(sum));
    var (g, okΔ1) = a._ᶠ<Funcꓸꓸꓸ<nint, nint>>(ᐧ); if (okΔ1) {
        fmt.Println("call", g(1, 2, 3), g(slice<nint>([4]).ꓸꓸꓸ), g());
    }
    (_, ok) = ((any)((Fn)(new Fn(sum))))._ᶠ<Fn>(ᐧ);
    fmt.Println("defined", ok);
    (_, ok) = ((any)((Fn)(new Fn(sum))))._ᶠ<Funcꓸꓸꓸ<nint, nint>>(ᐧ);
    fmt.Println("defined as plain", ok);
    (_, ok) = new box((Funcꓸꓸꓸ<nint, nint>)(sum)).f._ᶠ<Funcꓸꓸꓸ<nint, nint>>(ᐧ);
    fmt.Println("field", ok);
    fmt.Println(kind(((Funcꓸꓸꓸ<nint, nint>)(sum))), kind(sliced), kind(((Funcꓸꓸꓸ<@string, nint, nint>)(lead))), kind(((Funcꓸꓸꓸ<any, @string>)(fmt.Sprint))), kind((f).OrTypedNilFunc()), kind((lit).OrTypedNilFunc()));
    fmt.Printf("%T %T %T %T %T %T\n"u8, ((Funcꓸꓸꓸ<nint, nint>)(sum)), sliced, ((Funcꓸꓸꓸ<@string, nint, nint>)(lead)), ((Funcꓸꓸꓸ<any, @string>)(fmt.Sprint)), (f).OrTypedNilFunc(), (lit).OrTypedNilFunc());
    fmt.Println(reflect.TypeOf(((Funcꓸꓸꓸ<nint, nint>)(sum))), reflect.TypeOf(((Funcꓸꓸꓸ<nint, nint>)(sum))).IsVariadic(), reflect.TypeOf(sliced).IsVariadic(), reflect.TypeOf(((Funcꓸꓸꓸ<any, @string>)(fmt.Sprint))).IsVariadic());
    fmt.Println(AreEqual(reflect.TypeOf(((Funcꓸꓸꓸ<nint, nint>)(sum))), reflect.TypeOf(sliced)), AreEqual(reflect.TypeOf(((Funcꓸꓸꓸ<nint, nint>)(sum))), reflect.TypeOf((lit).OrTypedNilFunc())));
    defer([GoFunc("variadicTypes.func2")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    _ = ((any)((Funcꓸꓸꓸ<nint, nint>)(sum)))._ᶠ<Func<slice<nint>, nint>>();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    methodValues();
    variadicMethodValues();
    variadicTypes();
}

} // end main_package
