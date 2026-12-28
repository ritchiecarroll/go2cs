namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface shape {
    nint area();
}
partial struct sq {
    internal nint n;
}

internal static nint area(this ref sq s) { return 0; }

partial struct tri {
    internal nint n;
}

internal static nint area(this tri t) { return t.n; }

internal static ж<sq> noSquare;

internal static ж<sq> noResult() { return default; }

internal partial struct nilPointers_pair /*dyn*/ {
    internal shape s;
    internal ж<sq> q;
}

internal static void nilPointers() {
    shape i = default;
    any e = default;
    ж<sq> p = default;
    ж<tri> a = default;
    ж<shape> f = default;
    var m = new map<@string, shape>{};
    fmt.Println("local", AreEqual(i, p), AreEqual(p, i), !AreEqual(i, p));
    fmt.Println("package", AreEqual(i, noSquare), AreEqual(noSquare, i));
    fmt.Println("call", AreEqual(i, noResult()), !AreEqual(noResult(), i));
    fmt.Println("any", AreEqual(e, p.OrTypedNil()), AreEqual(e, noSquare.OrTypedNil()), AreEqual(e, a.OrTypedNil()), AreEqual(e, f.OrTypedNil()));
    fmt.Println("map element", AreEqual(m["x"], p), AreEqual(m["x"], noSquare));
    fmt.Println("nil word", i == nil, p == nil);
    fmt.Println("conversion", AreEqual(i, ((shape)new sqжshape(p))), AreEqual(i, ((ж<sq>)nil)), AreEqual(e, ((ж<sq>)nil)), AreEqual(e, ((any)p.OrTypedNil())));
    i = new sqжshape(p);
    fmt.Println("holds nil", AreEqual(i, p), AreEqual(i, noSquare), i == nil, !AreEqual(i, noResult()));
    e = p.OrTypedNil();
    fmt.Println("any holds nil", AreEqual(e, p.OrTypedNil()), AreEqual(e, a.OrTypedNil()), e == nil, AreEqual(e, i));
    channel<nint> ch = default;
    any u = default;
    fmt.Println("chan", AreEqual(u, ch));
    switch (i) {
    case var ᴛ when AreEqual(ᴛ, default): {
        fmt.Println("switch nil");
        break;
    }
    case var ᴛ when AreEqual(ᴛ, noSquare): {
        fmt.Println("switch pointer");
        break;
    }}

    shape z = default;
    switch (z) {
    case var ᴛ when AreEqual(ᴛ, noSquare): {
        fmt.Println("switch pointer");
        break;
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        fmt.Println("switch nil");
        break;
    }}

    nilPointers_pair pr = default;
    fmt.Println("fields", AreEqual(pr.s, pr.q), !AreEqual(pr.q, pr.s));
    var arr = slice<shape>([default, new sqжshape(p)]);
    foreach (var (k, v) in range(arr)) {
        fmt.Println("range", k, AreEqual(v, p), AreEqual(v, noSquare));
    }
}

} // end main_package
