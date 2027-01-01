namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using sync;

partial class main_package {

partial struct counter {
    internal nint v;
}

internal static void bump(this ref counter c) { c.v++; }
internal static nint get(this counter c) { return c.v; }

partial struct conn_in /*dyn*/ {
    internal nint x, y;
}

partial struct conn {
    internal nint n;
    internal atomic.Int64 hits;
    internal counter c;
    internal array<nint> arr = new(3);
    internal conn_in @in;
}

internal static void add(this ref conn c) { c.n++; }

internal static nint val(this conn c) {
    c = c.ΔClone();

    return c.n;
}

partial struct session {
    /*embed*/ internal ж<conn> conn;
}
partial struct handler {
    /*embed*/ internal session session;
    internal nint k;
}
partial struct deep {
    /*embed*/ internal ж<handler> handler;
}
partial struct box {
    internal handler h;
}

internal static readonly ж<handler> Ꮡgh = new StaticBox<handler>(new handler(nil));
internal static ref handler gh => ref ((StaticBox<handler>)Ꮡgh).ValueSlot;

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(name, "recovered:", recover());
    }, ref ᒐ);
    f();
    fmt.Println(name, "went on");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<nint> ptrTo(ж<handler> h) { return h.of(handler.Ꮡn); }
internal static ж<nint> ptrToV(handler h) { return Ꮡ(h).of(handler.Ꮡn); }
internal static ж<nint> p(this ж<handler> Ꮡh) { return Ꮡh.of(handler.Ꮡn); }
internal static ж<nint> pv(this handler h) { return Ꮡ(h).of(handler.Ꮡn); }
internal static void use(ж<nint> p) { fmt.Println("use called", p != nil); }

partial struct gen<T> {
    /*embed*/ internal ж<conn> conn;
    internal T t;
}

internal static ж<nint> gptr<T>(ж<gen<T>> g) { return g.of(gen<T>.Ꮡn); }

internal partial struct main_pΔ16 /*dyn*/ {
    internal ж<nint> p;
}

internal partial struct main_local /*dyn*/ {
    /*embed*/ internal ж<handler> handler;
}

internal static partial void main() {
    ref var h = ref heap(new handler(), out var Ꮡh);
    @try("addr", [GoFunc("main.func1")] () => {
        var pΔ1 = Ꮡh.of(handler.Ꮡn);
        _ = pΔ1;
    });
    @try("arr", [GoFunc("main.func2")] () => {
        var pΔ2 = Ꮡh.of(handler.Ꮡarr);
        _ = pΔ2;
    });
    @try("elem", [GoFunc("main.func3")] () => {
        var pΔ3 = Ꮡh.at(handler.Ꮡarr, 1);
        _ = pΔ3;
    });
    @try("slice", [GoFunc("main.func4")] () => {
        var pΔ4 = Ꮡh.Value.arr[..];
        _ = pΔ4;
    });
    @try("nested", [GoFunc("main.func5")] () => {
        var pΔ5 = Ꮡh.of(handler.Ꮡin).of(conn_in.Ꮡx);
        _ = pΔ5;
    });
    @try("struct", [GoFunc("main.func6")] () => {
        var pΔ6 = Ꮡh.of(handler.Ꮡc);
        _ = pΔ6;
    });
    @try("methodvalue", [GoFunc("main.func7")] () => {
        var fΔ1 = Ꮡh.of(handler.Ꮡhits).Add;
        _ = fΔ1;
    });
    @try("methodvalue2", [GoFunc("main.func8")] () => {
        var fΔ2 = Ꮡh.of(handler.Ꮡc).bump;
        _ = fΔ2;
    });
    @try("methodvalue3", [GoFunc("main.func9")] () => {
        var recvʗ1 = Ꮡh.Value.c;
        var fΔ3 = [GoWrapper("counter.get-fm")] () => recvʗ1.get();
        _ = fΔ3;
    });
    @try("promoted ptr method", [GoFunc("main.func10")] () => {
        var recvʗ2 = Ꮡh.Value.session.conn;
        var fΔ4 = recvʗ2.add;
        fmt.Println(fΔ4 != nil);
    });
    @try("promoted val method", [GoFunc("main.func11")] () => {
        var hʗ1 = Ꮡh.Value;
        var recvʗ3 = Ꮡh.Value.session.conn.Value.ΔClone();
        var fΔ5 = [GoWrapper("conn.val-fm")] () => recvʗ3.val();
        fmt.Println(fΔ5 != nil);
    });
    @try("arg", [GoFunc("main.func12")] () => {
        use(Ꮡh.of(handler.Ꮡn));
    });
    @try("func", [GoFunc("main.func13")] () => {
        use(ptrTo(Ꮡh));
    });
    @try("funcv", [GoFunc("main.func14")] () => {
        use(ptrToV(Ꮡh.Value));
    });
    @try("method", [GoFunc("main.func15")] () => {
        use(Ꮡh.p());
    });
    @try("methodv", [GoFunc("main.func16")] () => {
        use(Ꮡh.Value.pv());
    });
    @try("global", [GoFunc("main.func17")] () => {
        var pΔ7 = Ꮡgh.of(handler.Ꮡn);
        _ = pΔ7;
    });
    var ph = Ꮡ(new handler());
    var phʗ1 = ph;
    @try("pointer", [GoFunc("main.func18")] () => {
        var pΔ8 = phʗ1.of(handler.Ꮡn);
        _ = pΔ8;
    });
    var phʗ2 = ph;
    @try("pointer mv", [GoFunc("main.func19")] () => {
        var fΔ6 = phʗ2.of(handler.Ꮡhits).Add;
        _ = fΔ6;
    });
    ref var d = ref heap(new deep(), out var Ꮡd);
    @try("deep", [GoFunc("main.func20")] () => {
        var pΔ9 = Ꮡd.of(deep.Ꮡn);
        _ = pΔ9;
    });
    @try("deep k", [GoFunc("main.func21")] () => {
        var pΔ10 = Ꮡd.of(deep.Ꮡk);
        _ = pΔ10;
    });
    d.handler = ph;
    @try("deep2", [GoFunc("main.func22")] () => {
        var pΔ11 = Ꮡd.of(deep.Ꮡn);
        _ = pΔ11;
    });
    @try("deep2 k", [GoFunc("main.func23")] () => {
        var pΔ12 = Ꮡd.of(deep.Ꮡk);
        _ = pΔ12;
    });
    var bs = slice<box>([new()]);
    var bsʗ1 = bs;
    @try("sliceel", [GoFunc("main.func24")] () => {
        var pΔ13 = Ꮡ(bsʗ1, 0).Ꮡh.of(handler.Ꮡn);
        _ = pΔ13;
    });
    var m = new map<@string, ж<handler>>{["a"] = ph};
    var mʗ1 = m;
    @try("map", [GoFunc("main.func25")] () => {
        var pΔ14 = mʗ1["a"].of(handler.Ꮡn);
        _ = pΔ14;
    });
    ref var g = ref heap(new gen<@string>(), out var Ꮡg);
    @try("generic", [GoFunc("main.func26")] () => {
        use(gptr(Ꮡg));
    });
    @try("generic2", [GoFunc("main.func27")] () => {
        var pΔ15 = Ꮡg.of(gen<@string>.Ꮡn);
        _ = pΔ15;
    });
    @try("lit", [GoFunc("main.func28")] () => {
        var pΔ16 = Ꮡ(new main_pΔ16(Ꮡh.of(handler.Ꮡn)));
        _ = pΔ16;
    });
    @try("defer", [GoFunc("main.func29")] () => { GoFrame ᒐ = default; try {
        defer(use, Ꮡh.of(handler.Ꮡn), ref ᒐ);
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("defer2", [GoFunc("main.func30")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡh.of(handler.Ꮡhits).Add, (int64)1, ref ᒐ);
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("go", [GoFunc("main.func31")] () => {
        var ch = new channel<ж<nint>>(1);
        ch.ᐸꟷ(Ꮡh.of(handler.Ꮡn));
    });

    var (a, b) = (Ꮡ(new conn(n: 1)), Ꮡ(new conn(n: 2)));
    h.conn = a;
    var p = Ꮡh.of(handler.Ꮡn);
    var f = Ꮡh.of(handler.Ꮡhits).Add;
    var bump = Ꮡh.of(handler.Ꮡc).bump;
    var arr = Ꮡh.of(handler.Ꮡarr);
    var el = Ꮡh.at(handler.Ꮡarr, 1);
    var x = Ꮡh.of(handler.Ꮡin).of(conn_in.Ꮡx);
    h.conn = b;
    p.Value = 10;
    f(5);
    bump();
    arr.Value[0] = 7;
    el.Value = 8;
    x.Value = 9;
    var evalᴛ1 = a.hits.Load();
    var evalᴛ2 = b.hits.Load();
    fmt.Println(a.n, evalᴛ1, a.c.v, a.arr.Clone(), a.@in, b.n, evalᴛ2, b.c.v, b.arr.Clone(), b.@in);
    fmt.Println(p == a.Ꮡn, p == Ꮡh.of(handler.Ꮡn), p == b.Ꮡn);
    gh.conn = a;
    var gp = Ꮡgh.of(handler.Ꮡn);
    gh.conn = b;
    gp.Value = 11;
    ph.conn = a;
    var pp = ph.of(handler.Ꮡn);
    var pf = ph.of(handler.Ꮡhits).Add;
    ph.conn = b;
    pp.Value += 5;
    pf(1);
    var evalᴛ3 = a.hits.Load();
    var evalᴛ4 = b.hits.Load();
    fmt.Println(a.n, evalᴛ3, b.n, evalᴛ4);
    d.handler = ph;
    var dp = Ꮡd.of(deep.Ꮡn);
    var dk = Ꮡd.of(deep.Ꮡk);
    d.handler = Ꮡ(new handler(new session(a), 3));
    dp.Value = 20;
    dk.Value = 30;
    fmt.Println(a.n, b.n, ph.k, d.k);
    bs[0].h.conn = a;
    var bp = Ꮡ(bs, 0).Ꮡh.of(handler.Ꮡn);
    bs[0].h.conn = b;
    bp.Value = 40;
    fmt.Println(a.n, b.n);
    g.conn = a;
    var g1 = gptr(Ꮡg);
    var g2 = Ꮡg.of(gen<@string>.Ꮡn);
    g.conn = b;
    g1.Value = 50;
    g2.Value++;
    fmt.Println(a.n, b.n);
    h.conn = a;
    var recvʗ4 = h.session.conn;
    var hʗ2 = h;
    var recvʗ5 = h.session.conn.Value.ΔClone();
    var add = recvʗ4.add;
    var val = [GoWrapper("conn.val-fm")] () => recvʗ5.val();
    h.conn = b;
    add();
    var evalᴛ5 = val();
    fmt.Println(a.n, b.n, evalᴛ5);
    h.conn = a;
    var bʗ1 = b;
    func([GoFunc("main.func32")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡh.of(handler.Ꮡhits).Add, (int64)100, ref ᒐ);
        defer(Ꮡh.Value.session.conn.add, ref ᒐ);
        Ꮡh.Value.conn = bʗ1;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var evalᴛ6 = a.hits.Load();
    var evalᴛ7 = b.hits.Load();
    fmt.Println(a.n, evalᴛ6, b.n, evalᴛ7);
    h.conn = a;
    Ꮡh.of(handler.Ꮡhits).Add(1);
    h.c.bump();
    h.arr[2]++;
    h.conn.@in.y = 4;
    {
        var pΔ17 = Ꮡh.of(handler.Ꮡin).of(conn_in.Ꮡy);
        h.conn = b;
        pΔ17.Value = 44;
    }
    fmt.Println(a.hits.Load(), a.c, a.arr.Clone(), a.@in, b.@in);
    var l = new main_local(Ꮡh);
    var lp = Ꮡ(l).of(main_local.Ꮡn);
    h.conn = a;
    lp.Value = 70;
    fmt.Println(a.n, b.n);
    array<handler> hs = new(2, () => new(nil));
    nint i = 1;
    hs[i].conn = a;
    var hp = Ꮡ(hs[i]).of(handler.Ꮡn);
    hs[i].conn = b;
    hp.Value = 80;
    fmt.Println(a.n, b.n);
    [GoFunc("main.func33")] handler mk() => Ꮡh.Value;
    var mp = mk().conn.Ꮡn;
    h.conn = b;
    mp.Value = 90;
    fmt.Println(a.n, b.n);
    [GoFunc("main.func34")] ж<nint> inc(ж<handler> hΔ1) => hΔ1.of(handler.Ꮡn);
    h.conn = a;
    var i1 = inc(Ꮡh);
    h.conn = b;
    i1.Value = 60;
    fmt.Println(a.n, b.n);
}

} // end main_package
