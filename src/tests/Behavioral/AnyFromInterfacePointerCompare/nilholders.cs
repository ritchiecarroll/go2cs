namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct ring {
    internal nint n;
}

internal static nint area(this ref ring r) { return 1; }

partial struct fault {
    internal nint n;
}

internal static @string Error(this ref fault f) { return "fault"; }

partial struct valueFault {
    internal nint n;
}

internal static @string Error(this valueFault f) { return "value fault"; }

partial struct drawing {
    internal shape s;
    internal nint n;
}

partial struct outer {
    internal drawing d;
    internal error e;
}

partial struct namedPair /*[2]shape*/;

internal static ж<fault> noFault;
internal static ж<fault> sentinel = Ꮡ(new fault(1));

internal static error fail(nint how) {
    switch (how) {
    case 0: {
        return default;
    }
    case 1: {
        return new faultжerror(noFault);
    }}

    return new faultжerror(sentinel);
}

internal static bool same<T>(T a, T b) { return AreEqual(a, b); }
internal static bool holds(error err, ж<fault> want) { return AreEqual(err, ((error)new faultжerror(want))); }
internal static @string pick(shape s) {
    ж<ring> noRing = default;
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, noRing): {
        return "nil ring";
    }
    case var ᴛ when AreEqual(ᴛ, noSquare): {
        return "nil square";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil";
    }
    default: {
        return "other";
    }}

}

internal partial struct nilPointerHolders_sp /*dyn*/ {
    internal ж<sq> q;
}

internal static partial void nilPointerHolders() {
    ж<ring> noRing = default;
    shape i = default;
    fmt.Println("other type", AreEqual(i, noRing), !AreEqual(i, noRing));
    i = new sqжshape(noSquare);
    fmt.Println("other type held", AreEqual(i, noRing), !AreEqual(i, noRing), AreEqual(i, noSquare), !AreEqual(i, noSquare));
    i = new sqжshape(Ꮡ(new sq(1)));
    fmt.Println("live held", AreEqual(i, noRing), AreEqual(i, noSquare), !AreEqual(noSquare, i));

    fmt.Println("switch", pick(default), pick(new sqжshape(noSquare)), pick(new ringжshape(noRing)), pick(new sqжshape(Ꮡ(new sq()))));

    for (nint how = 0; how < 3; how++) {
        var err = fail(how);
        fmt.Println("error", how, AreEqual(err, noFault), !AreEqual(err, noFault), AreEqual(noFault, err), AreEqual(err, sentinel), err == nil);
        ж<valueFault> vf = default;
        fmt.Println("error value type", how, AreEqual(err, vf), !AreEqual(vf, err));
        fmt.Println("generic", how, holds(err, noFault), same<error>(err, new faultжerror(noFault)), same<shape>(i, new sqжshape(noSquare)));
    }

    drawing d = default;
    fmt.Println("struct", d == new drawing(s: new sqжshape(noSquare)), d == new drawing(), new drawing(s: new sqжshape(noSquare)) == new drawing(s: new sqжshape(noSquare)), new drawing(s: new sqжshape(noSquare)) == new drawing(s: new ringжshape(noRing)));
    d.s = new sqжshape(noSquare);
    fmt.Println("struct assigned", d == new drawing(s: new sqжshape(noSquare)), d != new drawing(), AreEqual(d.s, noSquare), AreEqual(d.s, noRing));
    var o = new outer(d: d, e: new faultжerror(noFault));
    fmt.Println("nested", o == new outer(d: d, e: new faultжerror(noFault)), o == new outer(d: d), o == new outer(e: new faultжerror(noFault)), AreEqual(o.d.s, noSquare), AreEqual(o.e, noFault));

    array<shape> a = new(2);
    var b = array<shape>([new sqжshape(noSquare), default]);
    fmt.Println("array", a == b, a != b, b == array<shape>(2, [new sqжshape(noSquare)]), b == array<shape>(2, [new ringжshape(noRing)]), AreEqual(b[0], noSquare), AreEqual(a[0], noSquare));
    a[0] = new sqжshape(noSquare);
    fmt.Println("array assigned", a == b);
    namedPair np = default;
    fmt.Println("named array", np == new namedPair(new shape[]{new sqжshape(noSquare)}.array(2)), np == new namedPair(new shape[2].array()));

    var m = new map<shape, @string>{[default] = "nil", [new sqжshape(noSquare)] = "square"};
    fmt.Println("key", len(m), m[default], m[new sqжshape(noSquare)], m[new ringжshape(noRing)] == "", m[((shape)new sqжshape(noSquare))]);
    m[new ringжshape(noRing)] = "ring";
    delete(m, new sqжshape(noSquare));
    var (_, ok) = m[new sqжshape(noSquare), ꟷ];
    fmt.Println("key deleted", len(m), ok, m[default], m[new ringжshape(noRing)]);
    var ma = new map<any, nint>{[default] = 1, [noSquare.OrTypedNil()] = 2};
    ma[noRing.OrTypedNil()] = 3;
    fmt.Println("any key", len(ma), ma[default], ma[noSquare.OrTypedNil()], ma[noRing.OrTypedNil()]);
    var ms = new map<drawing, nint>{[new()] = 1, [new(s: new sqжshape(noSquare))] = 2};
    fmt.Println("struct key", len(ms), ms[new drawing()], ms[new drawing(s: new sqжshape(noSquare))], ms[new drawing(s: new ringжshape(noRing))]);
    foreach (var (k, _) in new map<shape, nint>{[new sqжshape(noSquare)] = 1}) {
        fmt.Println("range key", AreEqual(k, noSquare), AreEqual(k, noRing), k == nil);
    }

    any e = default;
    fmt.Println("any other type", AreEqual(e, noRing.OrTypedNil()), !AreEqual(e, noRing.OrTypedNil()));
    e = noSquare.OrTypedNil();
    fmt.Println("any held", AreEqual(e, noRing.OrTypedNil()), AreEqual(e, noSquare.OrTypedNil()), AreEqual(e, i), e != nil);
    switch (e) {
    case var ᴛ when AreEqual(ᴛ, noRing.OrTypedNil()): {
        fmt.Println("any switch ring");
        break;
    }
    case var ᴛ when AreEqual(ᴛ, noSquare.OrTypedNil()): {
        fmt.Println("any switch square");
        break;
    }}

    ref var p = ref heap<ж<sq>>(noSquare, out var Ꮡp);
    var pp = Ꮡp;
    shape ip = default;
    fmt.Println("through a pointer", AreEqual(ip, pp.ValueSlot), !AreEqual(pp.ValueSlot, ip));
    [GoFunc("nilPointerHolders.func1")] (ж<sq>, shape) f() => (default, default);
    var (q, r) = f();
    fmt.Println("results", AreEqual(r, q), !AreEqual(q, r));
    {
        var err = fail(0); if (AreEqual(err, noFault) || err != nil) {
            fmt.Println("wrong");
        }
    }
    func([GoFunc("nilPointerHolders.func2")] (ж<sq> qΔ1, shape s) => {
        fmt.Println("parameters", AreEqual(s, qΔ1), AreEqual(qΔ1, s));
    })(nil, default);
    var ch = new channel<shape>(2);
    ch.ᐸꟷ(new sqжshape(noSquare));
    ch.ᐸꟷ(default);
    fmt.Println("receive", AreEqual(ᐸꟷ(ch), noSquare), AreEqual(ᐸꟷ(ch), noSquare));
    ref var sp = ref heap(new nilPointerHolders_sp(), out var Ꮡsp);
    fmt.Println("field", AreEqual(ip, sp.q), !AreEqual(ip, (~(Ꮡsp)).q));
    fmt.Println("assertion", i._<shape, ж<sq>>() == noSquare, ((shape)new sqжshape(noSquare))._<shape, ж<sq>>() == noSquare, AreEqual(((shape)new sqжshape(noSquare)), ((any)noSquare.OrTypedNil())._<ж<sq>>()));
}

} // end main_package
