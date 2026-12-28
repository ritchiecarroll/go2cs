global using Any = object;

namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

partial struct T {
    internal nint n;
}

internal static (ж<T>, error) f() { return (default, errors.New("e")); }

internal static ж<T> one() { return default; }

internal static bool two(any x, error err) { return x == nil; }

internal static (any, error) ret() {
    var (ᴛ1, ᴛ2) = f();
    return (ᴛ1.OrTypedNil(), ᴛ2);
}

partial struct box {
    internal any v;
    internal error e;
}

internal static void main() {
    any key = default;
    error err = default;
    (var keyᴛ1, err) = f();
    key = keyᴛ1.OrTypedNil();
    fmt.Println("assign", key == nil, err);
    key = one().OrTypedNil();
    fmt.Println("single", key == nil);
    (var x, err) = ret();
    fmt.Println("return", x == nil, err);
    var (ᴛ3, ᴛ4) = f();
    fmt.Println("spread", two(ᴛ3.OrTypedNil(), ᴛ4));
    box b = default;
    var (ᴛ5, ᴛ6) = f();
    (b.v, b.e) = (ᴛ5.OrTypedNil(), ᴛ6);
    fmt.Println("field", b.v == nil, b.e);
    var m = new map<@string, any>{};
    var (ᴛ7, ᴛ8) = f();
    (m["a"], err) = (ᴛ7.OrTypedNil(), ᴛ8);
    fmt.Println("map", m["a"] == nil, len(m));

    var (vᴛ1, eᴛ1) = f();
    any v = vᴛ1.OrTypedNil();
    any e = eᴛ1;
    fmt.Println("var", v == nil, e == nil);
    var mt = new map<nint, ж<T>>{};
    bool ok = default;
    (var keyᴛ2, ok) = mt[1, ꟷ];
    key = keyᴛ2.OrTypedNil();
    fmt.Println("commaok", key == nil, ok);
    (key, err) = (one().OrTypedNil(), default);
    fmt.Println("parallel", key == nil);
    var s = slice<any>([(nint)1]);
    var (ᴛ9, ᴛ10) = f();
    (s[0], err) = (ᴛ9.OrTypedNil(), ᴛ10);
    fmt.Println("elem", s[0] == nil);
    more();
    kinds();
}

internal static partial void pairs(Func<nint, ж<T>, bool> yield) { yield(1, nil); }

internal static (Action, nint) fn2() { return (default, 1); }

internal static (P, error) gen<P>(P p) {
    p = p.ΔCopy();

    return (p, default);
}

internal static any genAny<P>(P p) {
    any x = default;
    error err = default;
    (var xᴛ1, err) = gen(p);
    x = (xᴛ1).OrTypedNilOf();
    _ = err;
    return x;
}

internal static void more() {
    ref var v = ref heap<any>(out var Ꮡv);
    ref var k = ref heap<any>(out var Ꮡk);
    foreach (var (_, vᴛ1) in range(slice<ж<T>>([default]))) {
        v = vᴛ1.OrTypedNil();

        fmt.Println("range", v == nil);
    }
    foreach (var (kᴛ1, vᴛ2) in new map<ж<T>, ж<T>>{[default] = default}) {
        k = kᴛ1.OrTypedNil();
        v = vᴛ2.OrTypedNil();

        fmt.Println("rangemap", k == nil, v == nil);
    }
    // for k, v = range pairs
    var rangeᴛ1 = new golib.RangeFuncState();
    pairs([GoFunc("more-range1")] (nint pᴛ1, ж<T> pᴛ2) => {
        Ꮡk.ValueSlot = pᴛ1;
        Ꮡv.ValueSlot = pᴛ2.OrTypedNil();
        rangeᴛ1.Enter();
        fmt.Println("rangefunc", Ꮡk.ValueSlot, Ꮡv.ValueSlot == nil);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    Any a = default;
    nint n = default;
    (var aᴛ1, n) = fn2();
    a = (aᴛ1).OrTypedNilFunc();
    fmt.Println("func", a == nil, n);
    fmt.Println("generic", genAny<ж<T>>(nil) == nil, genAny<error>(default) == nil, genAny<nint>(3));
    var c = new channel<ж<T>>(2);
    c.ᐸꟷ(default);
    bool ok = default;
    (var vᴛ3, ok) = ᐸꟷ(c, ꟷ);
    v = vᴛ3.OrTypedNil();
    fmt.Println("recv", v == nil, ok);
    any i = ((ж<T>)nil);
    (var vᴛ4, ok) = i._<ж<T>>(ᐧ);
    v = vᴛ4.OrTypedNil();
    fmt.Println("assert", v == nil, ok);
    var s = slice<any>([(nint)1, (nint)2]);
    nint j = 0;
    var (ᴛ11, ᴛ12) = tn();
    for ((s[j], n) = (ᴛ11.OrTypedNil(), ᴛ12); n < 2; ) {
        fmt.Println("for", s[j] == nil);
        j++;
        var (ᴛ13, ᴛ14) = tn();
        (s[j], n) = (ᴛ13.OrTypedNil(), ᴛ14);
    }
    (var vᴛ5, n) = tn();
    v = vᴛ5.OrTypedNil(); if (v == nil) {
        fmt.Println("if nil");
    }
    (var vᴛ6, n) = tn();
    v = vᴛ6.OrTypedNil();
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, default): {
        fmt.Println("switch nil");
        break;
    }
    case var ᴛ when AreEqual(ᴛ, ((ж<T>)nil)): {
        fmt.Println("switch typed nil");
        break;
    }}

    func([GoFunc("more.func1")] () => {
        (var vᴛ7, n) = tn();
        Ꮡv.ValueSlot = vᴛ7.OrTypedNil();
    })();
    fmt.Println("closure", v == nil);
}

internal static nint count;

internal static (ж<T>, nint) tn() {
    count++;
    return (default, count);
}

} // end main_package
