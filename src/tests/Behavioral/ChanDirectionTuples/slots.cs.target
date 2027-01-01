namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

internal static (channel<nint>, error) mixed() { return (new channel<nint>(1), default); }
internal static (C, C) defd() { return (new C(1), new C(0)); }
internal static (/*<-*/channel<channel<nint>>, Func<channel<nint>>) nested() {
    return (new channel<channel<nint>>(1).AsRecvOnly(), [GoFunc("nested.func1")] () => new channel<nint>(0));
}

internal static (channel<nint>, channel<nint>) tupleᴛ1ʗ = two();
public static readonly ж</*<-*/channel<nint>> ᏑP1 = new StaticBox</*<-*/channel<nint>>(tupleᴛ1ʗ.Item1.AsRecvOnly());
public static ref /*<-*/channel<nint> P1 => ref ((StaticBox</*<-*/channel<nint>>)ᏑP1).ValueSlot;
public static /*<-*/channel<nint> P2 = tupleᴛ1ʗ.Item2.AsRecvOnly();
internal static (C, C) tupleᴛ2ʗ = defd();
public static channel/*<-*/<nint> D1 = ((channel<nint>)(tupleᴛ2ʗ.Item1)).AsSendOnly();
public static channel/*<-*/<nint> D2 = ((channel<nint>)(tupleᴛ2ʗ.Item2)).AsSendOnly();
public static /*<-*/channel<nint> P3 = two().Item2.AsRecvOnly();

internal static void typ(@string name, params ꓸꓸꓸany vsʗp) {
    var vs = vsʗp.sslice();

    fmt.Print(name);
    foreach (var (_, v) in range(vs)) {
        fmt.Print(" ", v);
    }
    fmt.Println();
}

internal static @string ptr<T>(ж<T> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return fmt.Sprint(reflect.TypeOf(Ꮡp.OrTypedNil()), reflect.TypeOf((p.ΔCopy()).OrTypedNilOf()));
}

internal static @string sl<T>(params variadic<T> vʗp) {
    var v = vʗp.sslice();

    return fmt.Sprint(reflect.TypeOf((v[0].ΔCopy()).OrTypedNilOf()), reflect.TypeOf((v[1].ΔCopy()).OrTypedNilOf()));
}

internal static (/*<-*/channel<nint>, channel/*<-*/<nint>) forward() {
    var (ᴛ1, ᴛ2) = two();
    return (ᴛ1.AsRecvOnly(), ᴛ2.AsSendOnly());
}

internal static (/*<-*/channel<nint> r, error err) forwardNamed() {
    /*<-*/channel<nint> r = /*<-*/channel<nint>.RecvOnly;
    error err = default;

    (var rᴛ1, err) = mixed();
    r = rᴛ1.AsRecvOnly();
    return (r, err);
}

internal static (/*<-*/channel<nint> a, /*<-*/channel<nint> b) forward3() {
    var (ᴛ3, ᴛ4) = two();
    return (ᴛ3.AsRecvOnly(), ᴛ4.AsRecvOnly());
}

internal static (/*<-*/channel<nint>, error) forwardErr() {
    var (ᴛ5, ᴛ6) = mixed();
    return (ᴛ5.AsRecvOnly(), ᴛ6);
}

internal static void take(/*<-*/channel<nint> a, channel/*<-*/<nint> b) {
    typ("take", gen(a), gen(b));
    fmt.Println(cap(a), cap(b));
}

internal static void takeV(/*<-*/channel<nint> a, params variadic</*<-*/channel<nint>> bʗp) {
    var b = bʗp.sslice();

    typ("takeV", gen(a), gen(b[0]));
}

internal static void takeAny(any a, any b) { typ("takeAny", gen(a), gen(b)); }

partial struct S {
    public /*<-*/channel<nint> R = /*<-*/channel<nint>.RecvOnly;
    public channel/*<-*/<nint> W = channel/*<-*/<nint>.SendOnly;
}

internal static partial void slots() {
    typ("package", gen(P1), gen(P2), gen(D1), gen(D2), gen(P3));
    fmt.Println(gen(P1), gen(D1), cap(P1), cap(P2));

    var (l1ᴛ1, l2ᴛ1) = two();
    /*<-*/channel<nint> l1 = l1ᴛ1.AsRecvOnly();
    /*<-*/channel<nint> l2 = l2ᴛ1.AsRecvOnly();
    typ("local", gen(l1), gen(l2));

    var (e1ᴛ1, e2ᴛ1) = two();
    ref var e1 = ref heap</*<-*/channel<nint>>(out var Ꮡe1);
    e1 = e1ᴛ1.AsRecvOnly();
    /*<-*/channel<nint> e2 = e2ᴛ1.AsRecvOnly();
    var pe = Ꮡe1;
    typ("escaped", gen(e1), gen(e2), gen(pe.ValueSlot), gen(pe));

    var (d1ᴛ1, d2ᴛ1) = defd();
    /*<-*/channel<nint> d1 = ((channel<nint>)(d1ᴛ1)).AsRecvOnly();
    /*<-*/channel<nint> d2 = ((channel<nint>)(d2ᴛ1)).AsRecvOnly();
    typ("defined", gen(d1), gen(d2));
    ref var r = ref heap(/*<-*/channel<nint>.RecvOnly, out var Ꮡr);
    channel/*<-*/<nint> w = channel/*<-*/<nint>.SendOnly;
    (var rᴛ1, var wᴛ1) = two();
    r = rᴛ1.AsRecvOnly();
    w = wᴛ1.AsSendOnly();
    typ("assign", gen(r), gen(w));
    (var rᴛ2, var wᴛ2) = defd();
    r = ((channel<nint>)(rᴛ2)).AsRecvOnly();
    w = ((channel<nint>)(wᴛ2)).AsSendOnly();
    typ("assign defined", gen(r), gen(w));
    S s = default;
    var (ᴛ7, ᴛ8) = two();
    (s.R, s.W) = (ᴛ7.AsRecvOnly(), ᴛ8.AsSendOnly());
    typ("field", gen(s.R), gen(s.W));
    var arr = new slice</*<-*/channel<nint>>(2);
    var (ᴛ9, ᴛ10) = two();
    (arr[0], arr[1]) = (ᴛ9.AsRecvOnly(), ᴛ10.AsRecvOnly());
    typ("element", gen(arr[0]), gen(arr[1]));
    var m = new map<@string, /*<-*/channel<nint>>{};
    var (ᴛ11, ᴛ12) = two();
    (m["a"], m["b"]) = (ᴛ11.AsRecvOnly(), ᴛ12.AsRecvOnly());
    typ("map element", gen(m["a"]), gen(m["b"]));
    var (a, b) = forward();
    typ("forward", gen(a), gen(b));
    var (fr, err) = forwardNamed();
    typ("named", gen(fr), gen(err));
    (var fe, err) = forwardErr();
    typ("forward err", gen(fe), gen(err));
    var (ᴛ13, ᴛ14) = two();
    take(ᴛ13.AsRecvOnly(), ᴛ14.AsSendOnly());
    var (ᴛ15, ᴛ16) = two();
    takeV(ᴛ15.AsRecvOnly(), ᴛ16.AsRecvOnly());
    var (ᴛ17, ᴛ18) = two();
    takeAny(ᴛ17, ᴛ18);
    var (ᴛ19, ᴛ20) = two();
    func([GoFunc("slots.func1")] (/*<-*/channel<nint> aΔ1, any bΔ1) => {
        typ("literal", gen(aΔ1), gen(bΔ1));
    })(ᴛ19.AsRecvOnly(), ᴛ20);

    var src = new map<@string, channel<nint>>{["x"] = new channel<nint>(0)};
    bool ok = default;
    (var rᴛ3, ok) = src["x", ꟷ];
    r = rᴛ3.AsRecvOnly();
    typ("map ok", gen(r), gen(ok));
    var cc = new channel<channel<nint>>(5);
    foreach (var _ᴛ1 in range(5)) {
        cc.ᐸꟷ(new channel<nint>(0));
    }
    (var rᴛ4, ok) = ᐸꟷ(cc, ꟷ);
    r = rᴛ4.AsRecvOnly();
    typ("receive ok", gen(r), gen(ok));
    r = ᐸꟷ(cc).AsRecvOnly();
    typ("receive", gen(r));
    any x = new channel<nint>(0);
    (var rᴛ5, ok) = x._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both);
    r = rᴛ5.AsRecvOnly();
    typ("assert ok", gen(r), gen(ok));
    r = x._ᶜʰ<channel<nint>>(GoChanDir.Both).AsRecvOnly();
    typ("assert", gen(r));
    var ccᴛ1 = cc;
    switch (select(ᐸꟷ(ccᴛ1, ꓸꓸꓸ))) {
    case 0 when ccᴛ1.ꟷᐳ(out var rᴛ6): {
        r = rᴛ6.AsRecvOnly();
        typ("select", gen(r));
        break;
    }}
    var ccᴛ2 = cc;
    switch (select(ᐸꟷ(ccᴛ2, ꓸꓸꓸ))) {
    case 0 when ccᴛ2.ꟷᐳ(out var rᴛ7, out ok): {
        r = rᴛ7.AsRecvOnly();
        typ("select ok", gen(r), gen(ok));
        break;
    }}
    foreach (var (_, vᴛ1) in range(slice<channel<nint>>([new channel<nint>(0)]))) {
        r = vᴛ1.AsRecvOnly();

        typ("range", gen(r));
    }
    foreach (var (kᴛ1, _) in new map<channel<nint>, bool>{[new channel<nint>(0)] = true}) {
        w = kᴛ1.AsSendOnly();

        typ("range key", gen(w));
    }
    foreach (var iᴛ1 in cc) {
        r = iᴛ1.AsRecvOnly();
        typ("range chan", gen(r));
        break;
    }

    var (v1ᴛ1, vokᴛ1) = src["x", ꟷ];
    any v1 = v1ᴛ1;
    any vok = vokᴛ1;
    typ("any map ok", gen(v1), gen(vok));
    [GoFunc("slots.func2")] (/*<-*/channel<nint> r, channel/*<-*/<nint> w) f() {
        var (ᴛ21, ᴛ22) = two();
        return (ᴛ21.AsRecvOnly(), ᴛ22.AsSendOnly());
    }
    var (f1, f2) = f();
    typ("literal forward", gen(f1), gen(f2));

    var (i1ᴛ1, i2ᴛ1) = forward();
    any i1 = i1ᴛ1.AsRecvOnly();
    any i2 = i2ᴛ1.AsSendOnly();
    typ("any", gen(i1), gen(i2));
    var (a1, a2) = (slice</*<-*/channel<nint>>([r]), array<channel/*<-*/<nint>>([w]));
    typ("containers", gen(a1[0]), gen(a2[0]));
    /*<-*/channel<nint> rr = func([GoFunc("slots.func3")] channel<nint> () => {
        return new channel<nint>(0);
    })().AsRecvOnly();
    typ("call", gen(rr));
    var p = Ꮡ(/*<-*/channel<nint>.RecvOnly);
    var (ᴛ23, ᴛ24) = src["x", ꟷ];
    (p.ValueSlot, ok) = (ᴛ23.AsRecvOnly(), ᴛ24);
    typ("pointer", gen(p.ValueSlot));
    var (ᴛ25, ᴛ26) = two();
    var evalᴛ1 = sl(ᴛ25, ᴛ26);
    var (ᴛ27, ᴛ28) = forward3();
    fmt.Println(evalᴛ1, sl(ᴛ27, ᴛ28), ptr(Ꮡe1), ptr(Ꮡr), ptr(ᏑP1));
    var (n1, n2) = nested();
    typ("nested", gen(n1), gen(n2));
    func([GoFunc("slots.func4")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => ((Action</*<-*/channel<nint>, channel/*<-*/<nint>>)([GoFunc("slots.func4.1")] (/*<-*/channel<nint> aΔ2, channel/*<-*/<nint> bΔ2) => {
            typ("defer", gen(aΔ2), gen(bΔ2));
        }))(ᴛ1.Item1.AsRecvOnly(), ᴛ1.Item2.AsSendOnly()), two(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
