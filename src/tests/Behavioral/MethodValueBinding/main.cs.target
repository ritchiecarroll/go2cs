namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct N /*num:nint*/;

public static N Get(this N n) { return n; }

internal static void send(this N n, channel<bool> gate, channel<N> ch) {
    ᐸꟷ(gate);
    ch.ᐸꟷ(n);
}

partial struct F /*num:float64*/;

public static F Get(this F f) { return f; }

partial struct B /*bool*/;

public static B Get(this B b) { return b; }

partial struct S /*@string*/;

public static S Get(this S s) { return s; }

partial struct node {
    internal nint kind;
}

internal static nint Val(this node n) { return n.kind; }
internal static nint Plus(this node n, nint d) { return n.kind + d; }
internal static nint PVal(this ref node n) { return n.kind * 100; }
internal static void show(this node n) { fmt.Println("show", n.kind); }
internal static void pshow(this ref node n) { fmt.Println("pshow", n.kind); }

partial struct C {
    internal nint n;
}

internal static nint Get⁔(/*this*/ C c) { return c.n; }

internal static void report⁔(/*this*/ C c, channel<bool> gate, channel<nint> ch) {
    ᐸꟷ(gate);
    ch.ᐸꟷ(c.n);
}

internal static void print⁔(/*this*/ C c, @string tag) { fmt.Println(tag, c.n); }

internal static N printed(this N n) {
    fmt.Println("printed", n);
    return n;
}

internal static N gn = 5;

internal static slice<node> gs = [new(1)];
internal static Func<nint> pkgIndex;
internal static void initᴛpkgIndex() {
    var recvᴛ3 = gs[0];
    pkgIndex = [GoWrapper("node.Val-fm")] () => recvᴛ3.Val();
}
internal static N gb = 3;
internal static Func<N> pkgBasic;
internal static void initᴛpkgBasic() {
    var recvᴛ4 = gb;
    pkgBasic = [GoWrapper("N.Get-fm")] () => recvᴛ4.Get();
}
internal static W gw = new W(Ꮡ(new C(4)));
internal static Func<nint> pkgPromoted;
internal static void initᴛpkgPromoted() {
    var recvᴛ5 = gw.C.Value;
    pkgPromoted = [GoWrapper("C.Get-fm")] () => recvᴛ5.Get();
}
internal static Func<nint> pkgForward;
internal static void initᴛpkgForward() {
    var recvᴛ6 = later[0];
    pkgForward = [GoWrapper("node.Val-fm")] () => recvᴛ6.Val();
}
internal static slice<node> later = [new(6)];

partial interface I {
    nint Val();
}

partial struct W {
    /*embed*/ public ж<C> C;
}

partial struct V {
    /*embed*/ public C C;
}

partial interface G {
    nint Get();
}

partial struct SI {
    /*embed*/ public G G;
}

partial struct WP {
    /*embed*/ public ж<SI> SI;
}

partial struct pair {
    internal node a, b;
}

partial struct holder {
    internal Func<nint> f;
}

partial struct VN {
    /*embed*/ internal node node;
}

internal static slice<@string> trace;

internal static node mk() {
    trace = append(trace, (@string)"mk");
    return new node(1);
}

internal static nint hl() {
    trace = append(trace, (@string)"h");
    return 3;
}

internal static partial nint useL(nint a, Func<nint> f) { return a + f(); }

internal static partial nint twice(Func<nint> f) { return f() + f(); }

internal static nint never(Func<nint> f) { return 0; }

internal static Func<nint> kept;

internal static void keep(Func<nint> f) { kept = f; }

internal static partial N callN(Func<N> f) { return f(); }

partial struct buf /*[]nint*/;

internal static nint bump(this buf b) {
    b[0]++;
    return b[0];
}

internal static Func<nint> retIndex(slice<node> s) {
    var recvʗ1 = s[0];
    return [GoWrapper("node.Val-fm")] () => recvʗ1.Val();
}

internal static partial bool apply(Func<nint> f, ref node p) {
    p.kind--;
    return f() == 7;
}

internal static partial void main() {
    N n = (N)1;
    var recvʗ1 = n;
    var f = [GoWrapper("N.Get-fm")] () => recvʗ1.Get();
    n = 2;
    Func<N> g = default;
    N m = (N)3;
    var recvʗ2 = m;
    g = [GoWrapper("N.Get-fm")] () => recvʗ2.Get();
    m = 4;
    fmt.Println("basic", f(), g());
    N x = (N)10;
    for (nint i = 0; i < 2; i++) {
        var recvʗ3 = x;
        var fx = [GoWrapper("N.Get-fm")] () => recvʗ3.Get();
        x++;
        fmt.Println("basic loop", fx());
    }
    var fl = (F)1.5D;
    var bo = (B)true;
    S st = (S)(@string)"a";
    var recvʗ4 = fl;
    var recvʗ5 = bo;
    var recvʗ6 = st;
    var ff = [GoWrapper("F.Get-fm")] () => recvʗ4.Get();
    var fb = [GoWrapper("B.Get-fm")] () => recvʗ5.Get();
    var fs = [GoWrapper("S.Get-fm")] () => recvʗ6.Get();
    (fl, bo, st) = (2.5D, false, (@string)"b");
    fmt.Println("basic kinds", ff(), fb(), fs());

    var ch = new channel<N>(20);
    var gate = new channel<bool>(0);
    foreach (var i in range(20)) {
        N r = (N)i;
        goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.send(ᴛ1, ᴛ2), r, gate, ch);
        r = -1000;
        _ = r;
        gate.ᐸꟷ(true);
    }
    N sum = (N)0;
    foreach (var _ᴛ1 in range(20)) {
        sum += ᐸꟷ(ch);
    }
    fmt.Println("basic go", sum);

    ref var w = ref heap<W>(new W(Ꮡ(new C(1))), out var Ꮡw);
    var recvʗ7 = w.C.Value;
    var wf = [GoWrapper("C.Get-fm")] () => recvʗ7.Get();
    w.n = 9;
    var pv = Ꮡ(new V(new C(1)));
    var recvʗ8 = pv.Value.C;
    var pf = [GoWrapper("C.Get-fm")] () => recvʗ8.Get();
    pv.n = 9;
    fmt.Println("promoted", wf(), pf());

    var psi = Ꮡ(new SI(new C(1)));
    var fpsi = psi.Value.G.Get;
    var wp = new WP(Ꮡ(new SI(new C(1))));
    var fwp = wp.SI.Value.G.Get;
    keep(psi.Value.G.Get);
    psi.G = new C(2);
    wp.G = new C(2);
    fmt.Println("promoted iface", fpsi(), fwp(), kept());

    trace = default;
    var recvʗ9 = mk();
    nint t1 = twice([GoWrapper("node.Val-fm")] () => recvʗ9.Val());
    fmt.Println("call arg twice", t1, len(trace));
    trace = default;
    var recvʗ10 = mk();
    never([GoWrapper("node.Val-fm")] () => recvʗ10.Val());
    fmt.Println("call arg never", len(trace));
    var s = slice<node>([new(7)]);
    s[0].kind = 7;
    var recvʗ11 = s[0];
    keep([GoWrapper("node.Val-fm")] () => recvʗ11.Val());
    s[0].kind = 9;
    fmt.Println("index arg", kept());
    var mp = new map<@string, node>{["k"] = new(3)};
    var recvʗ12 = mp["k"];
    keep([GoWrapper("node.Val-fm")] () => recvʗ12.Val());
    mp["k"] = new node(4);
    fmt.Println("map arg", kept());
    any a = new node(5);
    var recvʗ13 = a._<node>();
    keep([GoWrapper("node.Val-fm")] () => recvʗ13.Val());
    a = new node(6);
    fmt.Println("assert arg", kept());
    var nc = new channel<node>(3);
    nc.ᐸꟷ(new node(1));
    nc.ᐸꟷ(new node(2));
    nc.ᐸꟷ(new node(3));
    var recvʗ14 = (ᐸꟷ(nc));
    fmt.Println("recv arg", twice([GoWrapper("node.Val-fm")] () => recvʗ14.Val()), len(nc));
    var loc = new pair(new node(1), new node(2));
    var recvʗ15 = loc.b;
    keep([GoWrapper("node.Val-fm")] () => recvʗ15.Val());
    loc.b.kind = 8;
    var pl = Ꮡ(new pair(new node(1), new node(2)));
    var k1 = kept;
    var recvʗ16 = pl.b;
    keep([GoWrapper("node.Val-fm")] () => recvʗ16.Val());
    pl.b.kind = 8;
    fmt.Println("field arg", k1(), kept());
    s[0].kind = 7;
    var rf = retIndex(s);
    s[0].kind = 9;
    fmt.Println("return", rf());
    s[0].kind = 7;
    var recvʗ17 = s[0];
    var fs2 = new Func<nint>[]{[GoWrapper("node.Val-fm")] () => recvʗ17.Val()}.slice();
    var recvʗ18 = s[0];
    var hs = new holder(f: [GoWrapper("node.Val-fm")] () => recvʗ18.Val());
    var fc = new channel<Func<nint>>(1);
    var recvʗ19 = s[0];
    fc.ᐸꟷ([GoWrapper("node.Val-fm")] () => recvʗ19.Val());
    s[0].kind = 9;
    fmt.Println("literal send", fs2[0](), hs.f(), (ᐸꟷ(fc))());

    N vn = (N)1;

    var vnʗ1 = vn;
    Func<N> fv = [GoWrapper("N.Get-fm")] () => vnʗ1.Get();
    vn = 2;
    I iv = new node(5);
    
    var ivʗ1 = iv;
    var fi = ivʗ1.Val;
    iv = new node(6);
    ref var pn = ref heap<node>(new node(7), out var Ꮡpn);
    var fp = Ꮡpn.PVal;
    pn.kind = 8;
    fmt.Println("near miss", fv(), fi(), fp(), callN([GoWrapper("N.Get-fm")] () => ((N)4).Get()));

    var evalᴛ1 = twice([GoWrapper("node.Val-fm")] () => new node(3).Val());
    var recvʗ20 = new buf(new nint[]{1}.slice());
    fmt.Println("literal receivers", evalᴛ1, twice([GoWrapper("buf.bump-fm")] () => recvʗ20.bump()));
    
    var fk = [GoWrapper("N.Get-fm")] () => ((N)5).Get();
    
    var fl4 = [GoWrapper("node.Val-fm")] () => new node(4).Val();
    fmt.Println("literal assign", fk(), fl4());

    s[0].kind = 7;
    var ok = len(s) > 0 && (s[0] is var recvʗ21 && apply([GoWrapper("node.Val-fm")] () => recvʗ21.Val(), ref s[0]));
    s[0].kind = 7;
    nint c = 0;
    while (c < 3 && (s[0] is var recvʗ22 && apply([GoWrapper("node.Val-fm")] () => recvʗ22.Val(), ref s[0]))) {
        c++;
    }
    fmt.Println("operand loop", ok, c, s[0].kind);

    gs[0].kind = 9;
    gb = 8;
    gw.n = 7;
    later[0].kind = 0;
    fmt.Println("package init", pkgIndex(), pkgBasic(), pkgPromoted(), pkgForward());

    var recvʗ23 = gn;
    
    var gf = [GoWrapper("N.Get-fm")] () => recvʗ23.Get();
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.send(ᴛ1, ᴛ2), gn, gate, ch);
    gn = 6;
    gate.ᐸꟷ(true);
    fmt.Println("package", gf(), ᐸꟷ(ch));

    var ic = new channel<nint>(1);
    var wʗ1 = w;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.report(ᴛ1, ᴛ2), wʗ1.C.Value, gate, ic);
    w.n = 3;
    gate.ᐸꟷ(true);
    fmt.Println("promoted go", ᐸꟷ(ic));
    leftCalls();
    leftCalls2();
    valuePromoted();
    copiedLeft();
    copiedRight();
    boundRight();
    conditionCopies();
    commaOkCopies();
    spreadThunks();
    switchCopies();
    tupleSnapshots();
    deferPromoted();

    deferPair();
    deferBoxed();
    deferBasic();
    arrayCopies();
    funcReceivers();
}

internal static void deferPromoted() { GoFrame ᒐ = default; try {
    ref var w = ref heap<W>(new W(Ꮡ(new C(1))), out var Ꮡw);
    var wʗ1 = w;
    defer((ᴛ0, ᴛ1) => ᴛ0.print(ᴛ1), wʗ1.C.Value, (@string)"promoted defer", ref ᒐ);
    w.n = 4;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deferBoxed() { GoFrame ᒐ = default; try {
    var c = new channel<N>(2);
    var gate = new channel<bool>(1);
    ref var t = ref heap<N>((N)1, out var Ꮡt);
    var tʗ1 = t;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.send(ᴛ1, ᴛ2), tʗ1, gate, c);
    var cʗ1 = c;
    defer([GoFunc("deferBoxed.func1")] () => {
        fmt.Println("boxed defer", ᐸꟷ(cʗ1));
    }, ref ᒐ);
    var tʗ2 = t;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.send(ᴛ1, ᴛ2), tʗ2, gate, c, ref ᒐ);
    [GoFunc("deferBoxed.func2")] N g() => Ꮡt.Value;
    var pt = Ꮡt;
    pt.Value = 2;
    gate.ᐸꟷ(true);
    fmt.Println("boxed", g(), ᐸꟷ(c));
    gate.ᐸꟷ(true);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferBasic() { GoFrame ᒐ = default; try {
    N n = (N)1;
    defer(ᴛ0 => ᴛ0.printed(), n, ref ᒐ);
    n = 9;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferPair() { GoFrame ᒐ = default; try {
    ref var t = ref heap<node>(new node(1), out var Ꮡt);
    var tʗ1 = t;
    defer(ᴛ0 => ᴛ0.show(), tʗ1, ref ᒐ);
    defer(Ꮡt.pshow, ref ᒐ);
    t.kind = 5;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void leftCalls() {
    trace = default;
    var evalᴛ1 = hl();
    var recvʗ1 = mk();
    nint r = useL(evalᴛ1, [GoWrapper("node.Val-fm")] () => recvʗ1.Val());
    var evalᴛ2 = hl();
    var recvʗ2 = mk();
    nint a = evalᴛ2;
    var f = [GoWrapper("node.Val-fm")] () => recvʗ2.Val();
    nint x = default;
    Func<nint> k = default;
    var evalᴛ3 = hl();
    var recvʗ3 = mk();
    (x, k) = (evalᴛ3, [GoWrapper("node.Val-fm")] () => recvʗ3.Val());
    var ch = new channel<node>(1);
    ch.ᐸꟷ(new node(2));
    var evalᴛ4 = hl();
    var recvʗ4 = (ᐸꟷ(ch));
    nint q = useL(evalᴛ4, [GoWrapper("node.Val-fm")] () => recvʗ4.Val());
    var evalᴛ5 = hl();
    var recvʗ5 = mk();
    var lit = new holder(f: useLf(evalᴛ5, [GoWrapper("node.Val-fm")] () => recvʗ5.Val()));
    fmt.Println("left calls", r, a, f(), x, k(), q, lit.f(), trace);
}

internal static Func<nint> useLf(nint a, Func<nint> f) { return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("useLf.func1")] () => a + f(); }

internal static partial void leftCalls2() {
    trace = default;
    var evalᴛ1 = hl();
    var recvʗ1 = mk();
    nint s = evalᴛ1 + twice([GoWrapper("node.Val-fm")] () => recvʗ1.Val());
    var (ra, rf) = leftReturn();
    var evalᴛ2 = hl();
    var recvʗ2 = mk();
    nint p = useP(evalᴛ2, [GoWrapper("node.Plus-fm")] (nint p1) => recvʗ2.Plus(p1));
    leftDefer();
    fmt.Println("left calls 2", s, ra, rf(), p, trace);
}

internal static (nint, Func<nint>) leftReturn() {
    var evalᴛ1 = hl();
    var recvʗ1 = mk();
    return (evalᴛ1, [GoWrapper("node.Val-fm")] () => recvʗ1.Val());
}

internal static partial nint useP(nint a, Func<nint, nint> f) { return f(a); }

internal static void leftDefer() { GoFrame ᒐ = default; try {
    var evalᴛ1 = hl();
    var recvʗ1 = mk();
    defer(useL, evalᴛ1, [GoWrapper("node.Val-fm")] () => recvʗ1.Val(), ref ᒐ);
    trace = append(trace, (@string)"body");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static VN mkvn() {
    trace = append(trace, (@string)"mkvn");
    return new VN(new node(3));
}

internal static ж<node> mkpn() {
    trace = append(trace, (@string)"mkpn");
    return Ꮡ(new node(2));
}

internal static partial void valuePromoted() {
    trace = default;
    var evalᴛ1 = hl();
    var recvʗ1 = mkvn();
    nint b = useL(evalᴛ1, [GoWrapper("node.Val-fm")] () => recvʗ1.Val());
    var recvʗ2 = mkvn();
    nint t = twice([GoWrapper("node.Val-fm")] () => recvʗ2.Val());
    var vs = slice<VN>([new(new node(5))]);
    var recvʗ3 = vs[0];
    var g = [GoWrapper("node.Val-fm")] () => recvʗ3.Val();
    var recvʗ4 = vs[0];
    var keep = func([GoFunc("valuePromoted.func1")] Func<nint> (Func<nint> fΔ1) => {
        return fΔ1;
    })([GoWrapper("node.Val-fm")] () => recvʗ4.Val());
    vs[0].kind = 9;
    var evalᴛ2 = hl();
    var recvʗ5 = mkpn();
    nint a = evalᴛ2;
    var f = [GoWrapper("(*node).PVal-fm")] () => recvʗ5.PVal();
    fmt.Println("value promoted", b, t, g(), keep(), a, f(), trace);
}

partial struct CI {
    internal nint n;
}

public static nint Get(this CI c) { return c.n; }

public static nint Inc(this ref CI c) {
    c.n++;
    return 0;
}

partial struct WI {
    /*embed*/ public ж<CI> CI;
}

internal static CI pci;
internal static slice<node> tis = [new(1)];

internal static nint bumpPci() {
    pci.n = 10;
    return 0;
}

internal static nint writeTis() {
    tis[0].kind = 9;
    return 0;
}

internal static partial void copiedLeft() {
    CI c = default;
    var evalᴛ1 = c.Inc();
    var cʗ1 = c;
    nint a = useL(evalᴛ1, [GoWrapper("CI.Get-fm")] () => cʗ1.Get());
    var evalᴛ2 = bumpPci();
    var pciʗ1 = pci;
    nint b = useL(evalᴛ2, [GoWrapper("CI.Get-fm")] () => pciʗ1.Get());
    var w = new WI(Ꮡ(new CI()));
    var evalᴛ3 = w.Inc();
    var recvʗ1 = w.CI.Value;
    nint d = useL(evalᴛ3, [GoWrapper("CI.Get-fm")] () => recvʗ1.Get());
    var evalᴛ4 = writeTis();
    var recvʗ2 = tis[0];
    nint e = useL(evalᴛ4, [GoWrapper("node.Val-fm")] () => recvʗ2.Val());
    tis[0].kind = 1;
    var evalᴛ5 = writeTis();
    var recvʗ3 = tis[0];
    var m = new map<nint, Func<nint>>{[evalᴛ5] = [GoWrapper("node.Val-fm")] () => recvʗ3.Val()};
    fmt.Println("copied left", a, b, d, e, m[0]());
}

partial struct VI {
    /*embed*/ public CI CI;
}

internal static partial nint use3(nint a, Func<nint> f, nint b) { return a + f() + b; }

internal static nint store(Func<nint> f) {
    kept = f;
    stores++;
    return 0;
}

internal static nint stores;

internal static nint setCI(ref CI p, nint v) {
    p.n = v;
    return 0;
}

internal static void copiedRight() {
    var c = new CI(100);
    var evalᴛ1 = c.Inc();
    var cʗ1 = c;
    nint a = use3(0, [GoWrapper("CI.Get-fm")] () => cʗ1.Get(), evalᴛ1);
    var v = new VI(new CI(100));
    var evalᴛ2 = v.CI.Inc();
    var vʗ1 = v;
    nint b = use3(0, [GoWrapper("CI.Get-fm")] () => vʗ1.Get(), evalᴛ2);
    var m = new CI(100);
    var evalᴛ3 = m.Inc();
    var evalᴛ4 = m.Inc();
    var mʗ1 = m;
    nint d = use3(evalᴛ3, [GoWrapper("CI.Get-fm")] () => mʗ1.Get(), evalᴛ4);
    var w = new WI(Ꮡ(new CI(100)));
    var evalᴛ5 = w.Inc();
    var recvʗ1 = w.CI.Value;
    nint e = use3(0, [GoWrapper("CI.Get-fm")] () => recvʗ1.Get(), evalᴛ5);
    var s = slice<CI>([new(100)]);
    var evalᴛ6 = s[0].Inc();
    var recvʗ2 = s[0];
    nint g = use3(0, [GoWrapper("CI.Get-fm")] () => recvʗ2.Get(), evalᴛ6);
    fmt.Println("copied right", a, b, d, e, g);
}

internal static partial void switchCopies() {
    var c = new CI(1);
    var cʗ1 = c;
    switch (store([GoWrapper("CI.Get-fm")] () => cʗ1.Get())) {
    case 0: {
        c.Inc();
        fmt.Println("switch tag", kept());
        break;
    }}

    var d = new CI(2);
    switch (ᐧ) {
    case {} when d.n is > 5: {
        break;
    }
    case {} when (d is var dʗ1 && store([GoWrapper("CI.Get-fm")] () => dʗ1.Get()) is 0): {
        d.Inc();
        fmt.Println("switch label", kept());
        break;
    }}

    var e = new CI(3);
    var matchᴛ1 = false;
    if ((e is var eʗ1 && store([GoWrapper("CI.Get-fm")] () => eʗ1.Get()) is 0)) {
        e.Inc();
        fallthrough = true;
    }
    if (fallthrough || !matchᴛ1 && e.n is > 100) { matchᴛ1 = true;
        fmt.Println("switch fallthrough", kept());
    }

    var g = new CI(4);
    stores = 0;
    var gʗ1 = g;
    var switchᴛ1 = ((any)store([GoWrapper("CI.Get-fm")] () => gʗ1.Get()));
    switch (switchᴛ1.type()) {
    case nint _:
    case @string _: {
        var v = switchᴛ1;
        g.Inc();
        fmt.Println("switch guard", v, kept(), stores);
        break;
    }}
    var k = new CI(100);
    nint r1 = 0;
    nint r2 = 0;
    nint r3 = 0;
    nint r4 = 0;
    var evalᴛ1 = k.Inc();
    var kʗ1 = k;
    var switchᴛ2 = ((any)use3(0, [GoWrapper("CI.Get-fm")] () => kʗ1.Get(), evalᴛ1));
    switch (switchᴛ2.type()) {
    case nint _:
    case int8 _: {
        var x = switchᴛ2;
        r1 = x._<nint>();
        break;
    }}
    var evalᴛ2 = k.Inc();
    var kʗ2 = k;
    switch (((any)use3(0, [GoWrapper("CI.Get-fm")] () => kʗ2.Get(), evalᴛ2)).type()) {
    case nint x: {
        r2 = x;
        break;
    }}
    var p = Ꮡ(new CI(100));
    var evalᴛ3 = p.Inc();
    var recvʗ1 = ~p;
    switch (((any)use3(0, [GoWrapper("CI.Get-fm")] () => recvʗ1.Get(), evalᴛ3)).type()) {
    case nint x: {
        r3 = x;
        break;
    }}
    gi = new C(100);
    var evalᴛ4 = resetGI();
    switch (((any)use3(0, gi.Get, evalᴛ4)).type()) {
    case nint x: {
        r4 = x;
        break;
    }}
    fmt.Println("switch guard right", r1, r2, r3, r4);
}

internal static partial void tupleSnapshots() {
    var d = new CI(0);
    var evalᴛ1 = d.Inc();
    
    var dʗ1 = d;
    var fn = [GoWrapper("CI.Get-fm")] () => dʗ1.Get();
    nint a = evalᴛ1;
    var e = new CI(0);
    var evalᴛ2 = setCI(ref e, 7);
    
    var eʗ1 = e;
    var fn2 = [GoWrapper("CI.Get-fm")] () => eʗ1.Get();
    nint a2 = evalᴛ2;
    ref var g = ref heap<CI>(new CI(3), out var Ꮡg);
    
    var gʗ1 = g;
    var fn3 = [GoWrapper("CI.Get-fm")] () => gʗ1.Get();
    var p = Ꮡg;
    p.n = 30;
    ref var k = ref heap<CI>(new CI(4), out var Ꮡk);
    
    var kʗ1 = k;
    var fn5 = [GoWrapper("CI.Get-fm")] () => kʗ1.Get();
    var fn6 = Ꮡk.Inc;
    fn6();
    var evalᴛ3 = fn();
    var evalᴛ4 = fn2();
    var evalᴛ5 = fn3();
    var evalᴛ6 = fn5();
    fmt.Println("tuple snapshots", evalᴛ3, a, d.n, evalᴛ4, a2, e.n, evalᴛ5, g.n, evalᴛ6, k.n);
}

public static nint PGet(this ref CI c) { return c.n; }

internal static void boundRight() {
    ref var i = ref heap<G>(out var Ꮡi);

    i = new C(5);
    var evalᴛ1 = func([GoFunc("boundRight.func1")] nint () => {
        Ꮡi.ValueSlot = new C(6);
        return 0;
    })();
    nint a = use3(0, i.Get, evalᴛ1);
    ref var p = ref heap<ж<CI>>(Ꮡ(new CI(7)), out var Ꮡp);
    var evalᴛ2 = func([GoFunc("boundRight.func2")] nint () => {
        Ꮡp.ValueSlot = Ꮡ(new CI(8));
        return 0;
    })();
    nint b = use3(0, p.PGet, evalᴛ2);
    fmt.Println("bound right", a, b);
}

internal static readonly ж<CI> Ꮡpcc = new StaticBox<CI>(new CI(50));
internal static ref CI pcc => ref ((StaticBox<CI>)Ꮡpcc).ValueSlot;
internal static nint pkgRight;
internal static void initᴛpkgRight() {
    var evalᴛ3 = pcc.Inc();
    var recvᴛ7 = pcc;
    pkgRight = use3(0, [GoWrapper("CI.Get-fm")] () => recvᴛ7.Get(), evalᴛ3);
}

internal static void conditionCopies() {
    var b = new CI(100);
    switch (ᐧ) {
    case {} when ((b.Inc()) is var evalᴛ1 && b is var bʗ1 && use3(0, [GoWrapper("CI.Get-fm")] () => bʗ1.Get(), evalᴛ1) is 101): {
        fmt.Println("condition lone label case");
        break;
    }
    default: {
        fmt.Println("condition lone label default");
        break;
    }}

    var k = new CI(0);
    switch (ᐧ) {
    case {} when (((k.Inc()) is var evalᴛ2 && k is var kʗ1 && use3(0, [GoWrapper("CI.Get-fm")] () => kʗ1.Get(), evalᴛ2) == 1)) || ((k is var kʗ2 && store([GoWrapper("CI.Get-fm")] () => kʗ2.Get()) == 7)): {
        fmt.Println("condition two labels case");
        break;
    }
    default: {
        fmt.Println("condition two labels default");
        break;
    }}

    var a = new CI(100);
    if (len(trace) >= 0 && ((a.Inc()) is var evalᴛ3 && a is var aʗ1 && use3(0, [GoWrapper("CI.Get-fm")] () => aʗ1.Get(), evalᴛ3) == 101)) {
        fmt.Println("condition and true");
    } else {
        fmt.Println("condition and false");
    }
    var d = new CI(100);
    nint n = 0;
    for (;;) {
        var evalᴛ4 = d.Inc();
        var dʗ1 = d;
        if (!(use3(0, [GoWrapper("CI.Get-fm")] () => dʗ1.Get(), evalᴛ4) < 103 && n < 10)) break;
        n++;
    }
    var e = Ꮡ(new CI(100));
    var evalᴛ5 = e.Inc();
    var recvʗ1 = ~e;
    nint x = use3(0, [GoWrapper("CI.Get-fm")] () => recvʗ1.Get(), evalᴛ5);
    var v = Ꮡ(new VI(new CI(100)));
    var evalᴛ6 = v.of(VI.ᏑCI).Inc();
    var recvʗ2 = v.Value.CI;
    nint y = use3(0, [GoWrapper("CI.Get-fm")] () => recvʗ2.Get(), evalᴛ6);
    nint z = 0;
    var evalᴛ7 = e.Inc();
    var recvʗ3 = ~e;
    if (use3(0, [GoWrapper("CI.Get-fm")] () => recvʗ3.Get(), evalᴛ7) == 102) {
        z = 1;
    }
    fmt.Println("condition loop and pointee", n, d.n, x, y, z, pkgRight);
}

internal static G gi;

internal static nint resetGI() {
    gi = new C(200);
    return 0;
}

internal static void commaOkCopies() {
    var g = new CI(100);
    var evalᴛ1 = g.Inc();
    var gʗ1 = g;
    var (v, isInt) = ((any)use3(0, [GoWrapper("CI.Get-fm")] () => gʗ1.Get(), evalᴛ1))._<nint>(ᐧ);
    var m = new map<nint, @string>{[0] = "x"};
    var h = new CI(100);
    var evalᴛ2 = h.Inc();
    var hʗ1 = h;
    var (w, has) = m[use3(0, [GoWrapper("CI.Get-fm")] () => hʗ1.Get(), evalᴛ2) - 101, ꟷ];
    var chs = slice<channel<nint>>([new channel<nint>(1), new channel<nint>(1)]);
    chs[1].ᐸꟷ(7);
    var a = new CI(100);
    nint got = 0;
    var evalᴛ3 = a.Inc();
    var aʗ1 = a;
    var selᴛ1 = chs[use3(0, [GoWrapper("CI.Get-fm")] () => aʗ1.Get(), evalᴛ3) - 100];
    switch (builtin.trySelect(ᐸꟷ(selᴛ1, ꓸꓸꓸ))) {
    case 0 when selᴛ1.ꟷᐳ(out var r): {
        got = r;
        break;
    }
    default: {
        got = -1;
        break;
    }}
    fmt.Println("comma ok", v, isInt, w, has, got);
}

internal static channel<bool> spreadDone = new channel<bool>(4);

internal static (nint, nint) two() { return (1, 2); }

public static void Pair(this N n, nint a, nint b) {
    fmt.Println("spread pair N", (nint)n, a, b);
    spreadDone.ᐸꟷ(true);
}

internal static void Pair⁔(/*this*/ C c, nint a, nint b) {
    fmt.Println("spread pair C", c.n, a, b);
    spreadDone.ᐸꟷ(true);
}

internal static void spreadThunks() {
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("spreadThunks.func1")] () => { GoFrame ᒐ = default; try {
        N n = (N)3;
        defer((ᴛ0, ᴛ1) => ᴛ0.Pair(ᴛ1.Item1, ᴛ1.Item2), n, two(), ref ᒐ);
        goǃ((ᴛ0, ᴛ1) => ᴛ0.Pair(ᴛ1.Item1, ᴛ1.Item2), n, two());
        n = 30;
        ᐸꟷ(spreadDone);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    ᐸꟷ(spreadDone);
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("spreadThunks.func2")] () => { GoFrame ᒐ = default; try {
        ref var w = ref heap<W>(new W(Ꮡ(new C(4))), out var Ꮡw);
        var wʗ1 = w;
        defer((ᴛ0, ᴛ1) => ᴛ0.Pair(ᴛ1.Item1, ᴛ1.Item2), wʗ1.C.Value, two(), ref ᒐ);
        var wʗ2 = w;
        goǃ((ᴛ0, ᴛ1) => ᴛ0.Pair(ᴛ1.Item1, ᴛ1.Item2), wʗ2.C.Value, two());
        w.n = 40;
        ᐸꟷ(spreadDone);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    ᐸꟷ(spreadDone);
}

} // end main_package
