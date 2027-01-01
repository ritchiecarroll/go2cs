namespace go;

using fmt = fmt_package;
using iter = iter_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static @string gen<T>(T v) {
    v = v.ΔCopy();

    return fmt.Sprint(reflect.TypeOf((v).OrTypedNilOf()));
}

internal static @string kind<T>(T v) {
    v = v.ΔCopy();

    switch (((any)(v).OrTypedNilOf()).type()) {
    case channel<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Both): {
        return "both";
    }
    case /*<-*/channel<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Recv): {
        return "recv";
    }
    case channel/*<-*/<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Send): {
        return "send";
    }}

    return "other";
}

partial struct C /*chan nint*/;
partial struct N {
    internal ж<N> next;
    internal /*<-*/channel<nint> r = /*<-*/channel<nint>.RecvOnly;
    internal channel/*<-*/<nint> w = channel/*<-*/<nint>.SendOnly;
}

internal static (channel<nint>, channel<nint>) two() { return (new channel<nint>(1), new channel<nint>(2)); }
internal static (channel<nint>, bool) ok2() { return (new channel<nint>(1), true); }
internal static (channel<nint>, nint, error) three() { return (new channel<nint>(1), 7, default); }
internal static (channel<T>, channel<T>) par<T>(nint n) { return (new channel<T>(n), new channel<T>(n)); }

internal static (/*<-*/channel<T>, channel/*<-*/<T>) fwd<T>(nint n) {
    var (ᴛ1, ᴛ2) = par<T>(n);
    return (ᴛ1.AsRecvOnly(), ᴛ2.AsSendOnly());
}

internal static (channel<nint>, C) both(this ref N n) { return (new channel<nint>(0), new C(0)); }

internal static (/*<-*/channel<nint>, channel/*<-*/<nint>) fw(this ref N n) {
    var (ᴛ3, ᴛ4) = n.both();
    return (ᴛ3.AsRecvOnly(), ((channel<nint>)(ᴛ4)).AsSendOnly());
}

internal static iter.Seq<channel<nint>> seq() {
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("seq.func1")] (Func<channel<nint>, bool> y) => {
        y(new channel<nint>(0));
    };
    return (walk is {} fnᴛ1 ? new iter.Seq<channel<nint>>(fnᴛ1) : null);
}
internal static iter.Seq2<channel<nint>, C> seq2() {
    var walk = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("seq2.func1")] (Func<channel<nint>, C, bool> y) => {
        y(new channel<nint>(0), new C(0));
    };
    return (walk is {} fnᴛ1 ? new iter.Seq2<channel<nint>, C>(fnᴛ1) : null);
}

internal static void show(/*<-*/channel<nint> r, channel/*<-*/<nint> w) { fmt.Println(gen(r), gen(w), kind(r), kind(w), len(r), cap(w)); }
internal static void param(/*<-*/channel<nint> r, channel/*<-*/<nint> w) {
    (var rᴛ1, var wᴛ1) = two();
    r = rᴛ1.AsRecvOnly();
    w = wᴛ1.AsSendOnly();
    show(r, w);
    func([GoFunc("param.func1")] () => {
        (var rᴛ2, var wᴛ2) = (Ꮡ(new N())).both();
        r = rᴛ2.AsRecvOnly();
        w = ((channel<nint>)(wᴛ2)).AsSendOnly();
        show(r, w);
    })();
    show(r, w);
}
internal static void vari(params variadic</*<-*/channel<nint>> xsʗp) {
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        fmt.Print(gen(x), " ");
    }
    fmt.Println();
}
internal static (/*<-*/channel<nint> r, channel/*<-*/<nint> w, error err) result() { /*<-*/channel<nint> r = /*<-*/channel<nint>.RecvOnly; channel/*<-*/<nint> w = channel/*<-*/<nint>.SendOnly; error err = default; GoFrame ᒐ = default; try {
    (var rᴛ1, _, err) = three();
    r = rᴛ1.AsRecvOnly();
    (_, var wᴛ1) = two();
    w = wᴛ1.AsSendOnly();
    defer([GoFunc("result.func1")] () => {
        (var rᴛ2, var wᴛ2) = two();
        r = rᴛ2.AsRecvOnly();
        w = wᴛ2.AsSendOnly();
    }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (r, w, err); }

internal static partial void main() {
    slots();

    ref var r = ref heap(/*<-*/channel<nint>.RecvOnly, out var Ꮡr);
    ref var w = ref heap(channel/*<-*/<nint>.SendOnly, out var Ꮡw);
    bool ok = default;
    var m = new map<@string, channel<nint>>{["a"] = new channel<nint>(0)};
    (var rᴛ1, ok) = m["a", ꟷ];
    r = rᴛ1.AsRecvOnly(); if (ok) {
        fmt.Println("if", gen(r), kind(r));
    }
    (var rᴛ2, ok) = ok2();
    r = rᴛ2.AsRecvOnly(); if (ok) {
        fmt.Println("if call", gen(r), kind(r));
    } else {
        (var rᴛ3, var wᴛ1) = two();
        r = rᴛ3.AsRecvOnly();
        w = wᴛ1.AsSendOnly(); if (r != nil) {
            fmt.Println("no");
        }
    }
    (var rᴛ4, var wᴛ2) = two();
    r = rᴛ4.AsRecvOnly();
    w = wᴛ2.AsSendOnly();
    switch (ᐧ) {
    default: {
        show(r, w);
        break;
    }}

    nint i = 0;
    for ((var rᴛ5, var wᴛ3) = two(), r = rᴛ5.AsRecvOnly(), w = wᴛ3.AsSendOnly(); i < 3; ) {
        show(r, w);
        i++;
        channel<nint> rᴛ6;
        C wᴛ4;
        (rᴛ6, wᴛ4) = (Ꮡ(new N())).both(); r = rᴛ6.AsRecvOnly(); w = ((channel<nint>)(wᴛ4)).AsSendOnly();
    }
    for ((var rᴛ7, ok) = m["a", ꟷ], r = rᴛ7.AsRecvOnly(); i < 5; ) {
        fmt.Println("for", gen(r), ok);
        i++;
        channel<nint> rᴛ8;
        (rᴛ8, ok) = ok2(); r = rᴛ8.AsRecvOnly();
    }
    any a = default;
    (var rᴛ9, a) = two();
    r = rᴛ9.AsRecvOnly();
    fmt.Println("mixed any", gen(r), gen(a));
    error e = default;
    any n = default;
    (var rᴛ10, n, e) = three();
    r = rᴛ10.AsRecvOnly();
    fmt.Println("mixed iface", gen(r), gen(n), e);
    (var rᴛ11, var x) = two();
    r = rᴛ11.AsRecvOnly();
    fmt.Println("redeclare", gen(r), gen(x), cap(x));
    (r, x) = (x.AsRecvOnly(), new channel<nint>(9));
    fmt.Println("parallel", gen(r), gen(x));
    (r, w) = (x.AsRecvOnly(), x.AsSendOnly());
    show(r, w);
    var nd = Ꮡ(new N(next: Ꮡ(new N())));
    var (ᴛ5, ᴛ6) = two();
    (nd.r, nd.next.w) = (ᴛ5.AsRecvOnly(), ᴛ6.AsSendOnly());
    show(nd.r, nd.next.w);
    (nd.r, nd.w) = nd.fw();
    show(nd.r, nd.w);
    // for r = range seq()
    var seqᴛ1 = seq();
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("main-range1")] (channel<nint> pᴛ1) => {
        Ꮡr.ValueSlot = pᴛ1.AsRecvOnly();
        rangeᴛ1.Enter();
        fmt.Println("seq", gen(Ꮡr.ValueSlot));
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for r, w = range seq2()
    var seqᴛ2 = seq2();
    var rangeᴛ2 = new golib.RangeFuncState();
    seqᴛ2([GoFunc("main-range2")] (channel<nint> pᴛ2, C pᴛ3) => {
        Ꮡr.ValueSlot = pᴛ2.AsRecvOnly();
        Ꮡw.ValueSlot = ((channel<nint>)(pᴛ3)).AsSendOnly();
        rangeᴛ2.Enter();
        show(Ꮡr.ValueSlot, Ꮡw.ValueSlot);
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    // for _, w = range seq2()
    var seqᴛ3 = seq2();
    var rangeᴛ3 = new golib.RangeFuncState();
    seqᴛ3([GoFunc("main-range3")] (channel<nint> _, C pᴛ4) => {
        Ꮡw.ValueSlot = ((channel<nint>)(pᴛ4)).AsSendOnly();
        rangeᴛ3.Enter();
        fmt.Println("seq2", gen(Ꮡw.ValueSlot));
        return rangeᴛ3.Continue();
    });
    rangeᴛ3.Exit();
    foreach (var (iᴛ1, vᴛ1) in range(slice<channel<nint>>([new channel<nint>(0), new channel<nint>(0)]))) {
        i = iᴛ1;
        r = vᴛ1.AsRecvOnly();

        fmt.Println("slice", i, gen(r));
    }
    foreach (var (iᴛ2, vᴛ2) in range(new C[]{}.array(2))) {
        i = iᴛ2;
        r = ((channel<nint>)(vᴛ2)).AsRecvOnly();

        fmt.Println("array", i, gen(r), r == nil);
    }
    foreach (var (kᴛ1, vᴛ3) in new map<channel<nint>, C>{[new channel<nint>(0)] = default}) {
        r = kᴛ1.AsRecvOnly();
        w = ((channel<nint>)(vᴛ3)).AsSendOnly();

        show(r, w);
    }
    var (g1, g2) = fwd<@string>(3);
    fmt.Println("generic", gen(g1), gen(g2), cap(g1));

    var (s1ᴛ1, s2ᴛ1) = par<@string>(2);
    channel/*<-*/<@string> s1 = s1ᴛ1.AsSendOnly();
    channel/*<-*/<@string> s2 = s2ᴛ1.AsSendOnly();
    fmt.Println("generic var", gen(s1), gen(s2));
    var (ᴛ7, ᴛ8) = two();
    param(ᴛ7.AsRecvOnly(), ᴛ8.AsSendOnly());
    var (ᴛ9, ᴛ10) = two();
    vari(ᴛ9.AsRecvOnly(), ᴛ10.AsRecvOnly());
    var (ᴛ11, ᴛ12) = par<nint>(1);
    vari(ᴛ11.AsRecvOnly(), ᴛ12.AsRecvOnly());
    (r, w, e) = result();
    show(r, w);
    var h = [GoFunc("main.func1")] () => {
        var (aΔ1, b) = two();
        return (aΔ1.AsRecvOnly(), b.AsSendOnly());
    };
    (r, w) = h();
    show(r, w);
    h = [GoFunc("main.func2")] (/*<-*/channel<nint>, channel/*<-*/<nint>) () => {
        var (ᴛ13, ᴛ14) = two();
        return (ᴛ13.AsRecvOnly(), ᴛ14.AsSendOnly());
    };
    var (ᴛ15, ᴛ16) = h();
    show(ᴛ15, ᴛ16);
    var ch = new channel<C>(3);
    ch.ᐸꟷ(new C(4));
    ch.ᐸꟷ(new C(4));
    ch.ᐸꟷ(default);
    (var rᴛ12, ok) = ᐸꟷ(ch, ꟷ);
    r = ((channel<nint>)(rᴛ12)).AsRecvOnly();
    fmt.Println("recv", gen(r), ok, cap(r));
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var wᴛ5, out ok): {
        w = ((channel<nint>)(wᴛ5)).AsSendOnly();
        fmt.Println("select", gen(w), ok, cap(w));
        break;
    }}
    var chᴛ2 = ch;
    switch (select(ᐸꟷ(chᴛ2, ꓸꓸꓸ))) {
    case 0 when chᴛ2.ꟷᐳ(out var ndᴛ1): {
        nd.r = ((channel<nint>)(ndᴛ1)).AsRecvOnly();
        fmt.Println("select nil", gen(nd.r), nd.r == nil);
        break;
    }}
    var mr = new map<@string, /*<-*/channel<nint>>{};
    var (ᴛ17, ᴛ18) = m["a", ꟷ];
    (mr["x"], ok) = (ᴛ17.AsRecvOnly(), ᴛ18);
    var (ᴛ19, ᴛ20) = two();
    (mr["y"], mr["z"]) = (ᴛ19.AsRecvOnly(), ᴛ20.AsRecvOnly());
    foreach (var (_, k) in range(slice<@string>(["x", "y", "z"]))) {
        fmt.Println(k, gen(mr[k]), fmt.Sprintf("%T"u8, (mr[k]).AsRecvOnly()));
    }
    var pr = Ꮡr;
    var (ᴛ21, ᴛ22) = two();
    (pr.ValueSlot, w) = (ᴛ21.AsRecvOnly(), ᴛ22.AsSendOnly());
    show(pr.ValueSlot, w);
    fmt.Println(gen(pr));
    var c = new channel<nint>(1);
    var cʗ1 = c;
    [GoFunc("main.func3")] (channel<nint>, channel<nint>) d() => (cʗ1, cʗ1);
    (var rᴛ13, var wᴛ6) = d();
    r = rᴛ13.AsRecvOnly();
    w = wᴛ6.AsSendOnly();
    w.ᐸꟷ(5);
    fmt.Println(ᐸꟷ(r), r == c, w == c);
    goǃ(ᴛ1 => ((Action</*<-*/channel<nint>, channel/*<-*/<nint>>)([GoFunc("main.func4")] (/*<-*/channel<nint> rΔ1, channel/*<-*/<nint> wΔ1) => {
        wΔ1.ᐸꟷ(6);
    }))(ᴛ1.Item1.AsRecvOnly(), ᴛ1.Item2.AsSendOnly()), d());
    fmt.Println(ᐸꟷ(c));
}

} // end main_package
