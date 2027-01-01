namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct C {
    internal nint n;
}

public static void Inc(this ref C c) { c.n++; }

partial struct In {
    internal C x;
}

partial struct St {
    internal C c;
    internal array<C> a = new(2);
    internal In @in;
}

internal static void rStar(this ж<St> Ꮡr) {
    var p = Ꮡr.Ꮡc;
    p.Inc();
}

internal static void rStarParen(this ж<St> Ꮡr) {
    var p = Ꮡr.Ꮡc;
    p.Inc();
}

internal static void rStarNested(this ж<St> Ꮡr) {
    var p = Ꮡr.Ꮡin.Ꮡx;
    p.Inc();
}

internal static void rStarElem(this ref St r) {
    var p = Ꮡ(r.a, 1);
    p.Inc();
}

internal static void rStarElemN(this ref St r) {
    var p = Ꮡ(r.a, 1).Ꮡn;
    p.Value += 10;
}

internal static void qStar(ж<St> q) {
    var p = q.Ꮡc;
    p.Inc();
}

internal static void qStarParen(ж<St> q) {
    var p = q.Ꮡc;
    p.Inc();
}

internal static void qStarNested(ж<St> q) {
    var p = q.Ꮡin.Ꮡx;
    p.Inc();
}

internal static void qStarElem(ж<St> q) {
    var p = q.at(St.Ꮡa, 0);
    p.Inc();
}

partial struct Holder {
    internal ж<St> p;
}

internal static void viaField(Holder o) {
    var p = o.p.Ꮡin.Ꮡx;
    p.Inc();
}

internal static readonly ж<ж<St>> Ꮡg = new StaticBox<ж<St>>(Ꮡ(new St()));
internal static ref ж<St> g => ref ((StaticBox<ж<St>>)Ꮡg).ValueSlot;

internal static void viaGlobal() {
    var p = g.Ꮡin.Ꮡx;
    p.Inc();
}

partial struct PS /*ж<St>*/;

internal static void viaNamed(PS q) {
    var p = q.of(St.Ꮡc);
    p.Inc();
}

partial struct G<T> {
    internal T v;
    internal In @in;
}

internal static void gStar<T>(this ж<G<T>> Ꮡr) {
    var p = Ꮡr.Ꮡin.Ꮡx;
    p.Inc();
}

internal static void ptrptr(ж<ж<St>> Ꮡpp) {
    ref var pp = ref Ꮡpp.DerefOrNull();

    var p = (pp).Ꮡc;
    p.Inc();
}

partial struct V {
    internal C c;
}

partial struct TV {
    public V Value;
    internal C c;
}

internal static void tvStar(this ж<TV> Ꮡr) {
    var p = Ꮡr.Ꮡc;
    p.Inc();
}

internal static void tvValue(this ж<TV> Ꮡr) {
    var p = Ꮡr.of(TV.ᏑValue).Ꮡc;
    p.Inc();
}

internal static void namedDeep(PS q) {
    var p = q.of(St.Ꮡin).Ꮡx;
    p.Inc();
}

internal static void namedStarDeep(PS q) {
    var p = q.of(St.Ꮡin).Ꮡx;
    p.Inc();
}

internal static void namedCall(PS q) { q.of(St.Ꮡin).Ꮡx.Inc(); }

internal static void namedElem(PS q) {
    var p = q.at(St.Ꮡa, 1);
    p.Inc();
}

internal static void namedStarElem(PS q) {
    var p = q.at(St.Ꮡa, 0);
    p.Inc();
}

internal static ж<St> cs = Ꮡ(new St());

internal static ж<St> cur() { return cs; }

internal static void bump(ж<C> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.n += 10;
}

internal static void viaDerefField(ж<Holder> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    var p = o.p.Ꮡin.Ꮡx;
    p.Inc();
}

internal static void viaPtrPtr(ж<ж<St>> Ꮡpp) {
    ref var pp = ref Ꮡpp.DerefOrNull();

    var p = (pp).Ꮡin.Ꮡx;
    p.Inc();
}

internal static void viaCall() {
    var p = cur().Ꮡin.Ꮡx;
    p.Inc();
    bump(cur().Ꮡin.Ꮡx);
}

internal static void viaIndex(slice<ж<St>> ps) {
    var p = ps[0].Ꮡin.Ꮡx;
    p.Inc();
}

internal static void viaCallElem() {
    var p = cur().at(St.Ꮡa, 0);
    p.Inc();
}

internal static nint viaAddr() {
    ref var s = ref heap<St>(new St(), out var Ꮡs);
    var p = Ꮡs.Ꮡin.Ꮡx;
    p.Inc();
    return s.@in.x.n;
}

internal static nint viaAddrParen() {
    ref var s = ref heap<St>(new St(), out var Ꮡs);
    var p = Ꮡs.Ꮡin.Ꮡx;
    p.Inc();
    return s.@in.x.n;
}

internal static partial ж<St> id(ж<St> q, Func<nint> f) {
    _ = f();
    return q;
}

internal static nint flCall(ж<St> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    var p = func([GoFunc("flCall.func1")] ж<St> () => {
        return Ꮡt;
    })().Ꮡin.Ꮡx;
    p.Inc();
    bump(func([GoFunc("flCall.func2")] ж<St> () => {
        return Ꮡt;
    })().Ꮡin.Ꮡx);
    return t.@in.x.n;
}

internal static nint flArg(ж<St> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    var p = id(Ꮡt, [GoFunc("flArg.func1")] () => 1).Ꮡin.Ꮡx;
    p.Inc();
    return t.@in.x.n;
}

internal static nint flIndex(slice<ж<St>> ts) {
    var p = ts[func([GoFunc("flIndex.func1")] nint () => {
        return 0;
    })()].Ꮡin.Ꮡx;
    p.Inc();
    return ts[0].@in.x.n;
}

internal static nint flElem(ж<St> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    var p = func([GoFunc("flElem.func1")] ж<St> () => {
        return Ꮡt;
    })().at(St.Ꮡa, 1);
    p.Inc();
    return t.a[1].n;
}

internal static ж<St> gsh = Ꮡ(new St());

internal static nint flShadow() {
    var p = func([GoFunc("flShadow.func1")] ж<St> (ж<St> gshΔ1) => {
        return gshΔ1;
    })(gsh).Ꮡin.Ꮡx;
    p.Inc();
    return gsh.@in.x.n;
}

internal static nint flParam(ж<St> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    var p = func([GoFunc("flParam.func1")] ж<St> (ж<St> sΔ1) => {
        return sΔ1;
    })(Ꮡs).Ꮡin.Ꮡx;
    p.Inc();
    return s.@in.x.n;
}

internal static nint iifeArg(ж<St> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    func([GoFunc("iifeArg.func1")] (ж<St> q) => {
        q.Ꮡin.Ꮡx.Inc();
    })(Ꮡs);
    var p = Ꮡs.Ꮡin.Ꮡx;
    p.Inc();
    return s.@in.x.n;
}

internal static nint iifeRecv(this ж<St> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var p = Ꮡr.Ꮡc;
    func([GoFunc("(*St).iifeRecv.func1")] (ж<St> q) => {
        q.Ꮡc.Inc();
    })(Ꮡr);
    p.Inc();
    return r.c.n;
}

partial struct Sv {
    internal nint n;
}

public static @string String(this ref Sv s) { return fmt.Sprint("Sv", s.n); }

internal static bool iifeAny(ж<Sv> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.n++;
    return func([GoFunc("iifeAny.func1")] bool (any x) => {
        var (q, ok) = x._<ж<Sv>>(ᐧ);
        return ok && q == Ꮡp;
    })(Ꮡp.OrTypedNil());
}

internal static partial @string iifeStringer(ж<Sv> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p.n++;
    return func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("iifeStringer.func1")] @string (fmt.Stringer x) => {
        return x.String();
    })(new SvжStringer(Ꮡp));
}

internal static bool iifeRecvAny(this ж<Sv> Ꮡr) {
    var q = Ꮡr.Ꮡn;
    q.Value++;
    return func([GoFunc("(*Sv).iifeRecvAny.func1")] bool (any x) => {
        var (s, ok) = x._<ж<Sv>>(ᐧ);
        return ok && s == Ꮡr;
    })(Ꮡr.OrTypedNil());
}

internal static @string iifeConst() {
    return func([GoFunc("iifeConst.func1")] @string (any x) => {
        return fmt.Sprintf("%T"u8, x);
    })((nint)5);
}

internal static bool iifeNilPtr() {
    ж<Sv> p = default;
    return func([GoFunc("iifeNilPtr.func1")] bool (any x) => {
        return x != nil;
    })(p.OrTypedNil());
}

internal static void main() {
    ref var s = ref heap<ж<St>>(Ꮡ(new St()), out var Ꮡs);
    s.rStar();
    s.rStarParen();
    s.rStarNested();
    s.rStarElem();
    s.rStarElemN();
    fmt.Println("receiver", s.c.n, s.@in.x.n, s.a[1].n);

    var t = Ꮡ(new St());
    qStar(t);
    qStarParen(t);
    qStarNested(t);
    qStarElem(t);
    fmt.Println("parameter", t.c.n, t.@in.x.n, t.a[0].n);

    var l = Ꮡ(new St());
    var lp = l.Ꮡin.Ꮡx;
    lp.Inc();
    var le = l.at(St.Ꮡa, 1);
    le.Inc();
    fmt.Println("local", l.@in.x.n, l.a[1].n);

    var h = new Holder(p: Ꮡ(new St()));
    viaField(h);
    viaGlobal();
    var n = Ꮡ(new St());
    viaNamed(n);
    var gr = Ꮡ(new G<@string>(v: "g"));
    gr.gStar();
    fmt.Println("field", h.p.@in.x.n, "global", g.@in.x.n, "named", n.c.n, "generic", gr.@in.x.n);

    ptrptr(Ꮡs);
    fmt.Println("double pointer", s.c.n);

    var tv = Ꮡ(new TV());
    tv.tvStar();
    tv.tvValue();
    fmt.Println("field named Value", tv.c.n, (~tv).Value.c.n);

    var nd = Ꮡ(new St());
    namedDeep(nd);
    namedStarDeep(nd);
    namedCall(nd);
    PS nl = Ꮡ(new St());
    var nlp = nl.of(St.Ꮡin).Ꮡx;
    nlp.Inc();
    fmt.Println("named pointer chain", nd.@in.x.n, nl.@in.x.n);

    var ne = Ꮡ(new St());
    namedElem(ne);
    namedStarElem(ne);
    fmt.Println("named pointer element", ne.a[0].n, ne.a[1].n);

    var ho = Ꮡ(new Holder(p: Ꮡ(new St())));
    viaDerefField(ho);
    ref var pps = ref heap<ж<St>>(Ꮡ(new St()), out var Ꮡpps);
    viaPtrPtr(Ꮡpps);
    viaCall();
    var ps = slice<ж<St>>([Ꮡ(new St())]);
    viaIndex(ps);
    viaCallElem();
    var evalᴛ1 = viaAddr();
    var evalᴛ2 = viaAddrParen();
    fmt.Println("other bases", ho.p.@in.x.n, pps.@in.x.n, cs.@in.x.n, ps[0].@in.x.n, cs.a[0].n, evalᴛ1, evalᴛ2);

    fmt.Println("function literal bases", flCall(Ꮡ(new St())), flArg(Ꮡ(new St())), flIndex([Ꮡ(new St())]), flShadow(), flElem(Ꮡ(new St())));
    fmt.Println("pointer parameter argument", flParam(Ꮡ(new St())), iifeArg(Ꮡ(new St())), (Ꮡ(new St())).iifeRecv());
    fmt.Println("interface parameter argument", iifeAny(Ꮡ(new Sv())), iifeStringer(Ꮡ(new Sv())), (Ꮡ(new Sv())).iifeRecvAny(), iifeConst(), iifeNilPtr());
}

} // end main_package
