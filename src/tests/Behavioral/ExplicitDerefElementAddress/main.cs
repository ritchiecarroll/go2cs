namespace go;

using fmt = fmt_package;
using Δsync = sync_package;

partial class main_package {

partial struct row /*[2]nint*/;
partial struct grid /*[2]row*/;
partial struct cube /*[2]grid*/;
partial struct inner {
    internal array<nint> f = new(2);
    internal nint n;
    internal grid g;
}
partial struct outer {
    internal inner @in;
    internal array<inner> a = new(2, () => new());
    internal ж<inner> p;
}

internal static readonly ж<ж<array<array<nint>>>> Ꮡglobal = new StaticBox<ж<array<array<nint>>>>(Ꮡ(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array()));
internal static ref ж<array<array<nint>>> global => ref ((StaticBox<ж<array<array<nint>>>>)Ꮡglobal).ValueSlot;

internal static void param(/*[2][2]*/ ж<array<array<nint>>> Ꮡp, ж<grid> Ꮡd, ж<outer> Ꮡo) {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var d = ref Ꮡd.DerefOrNull();
    ref var o = ref Ꮡo.DerefOrNull();

    (Ꮡp.at<array<nint>>(1).at<nint>(0)).Value++;
    var r = Ꮡp.at<array<nint>>(1).at<nint>(1);
    r.Value = 50;
    var q = Ꮡd.at<row>(0).at<nint>(1);
    q.Value = 60;
    var w = Ꮡo.Ꮡin.at(inner.Ꮡf, 1);
    w.Value = 70;
    var x = Ꮡo.at(outer.Ꮡa, 1).at(inner.Ꮡf, 0);
    x.Value = 80;
    fmt.Println("param", p, d, o.@in, o.a, r == Ꮡp.at<array<nint>>(1).at<nint>(1), q == Ꮡd.at<row>(0).at<nint>(1), w == Ꮡo.Ꮡin.at(inner.Ꮡf, 1), x == Ꮡo.at(outer.Ꮡa, 1).at(inner.Ꮡf, 0));
}

internal static (ж<nint>, ж<nint>, ж<row>) recv(this ref outer o) {
    return (Ꮡ(o.@in.f, 0), Ꮡ(o.a, 0).Ꮡn, Ꮡ(o.@in.g.Value, 1));
}

internal static ж<nint> at(this ref grid g, nint i, nint j) { return Ꮡ(g.Value[i].Value, j); }

partial struct counter {
    internal Δsync.Mutex mu;
    internal nint n;
}

internal static void inc(this ref counter c) { c.n++; }

internal static nint next(this ref counter c) {
    c.n++;
    return c.n;
}

internal static void keep(this ж<counter> Ꮡc) { kept = Ꮡc; }

internal static ж<counter> kept;

/*[2]*/ partial struct counters /*ж<array<counter>>*/;

partial struct wrap {
    /*embed*/ internal counter counter;
}
partial struct outerWrap {
    internal nint id;
    /*embed*/ internal wrap wrap;
}

internal static void promoted(/*[2]*/ ж<array<outerWrap>> Ꮡp, /*[2][2]*/ ж<array<array<outerWrap>>> Ꮡq) {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var q = ref Ꮡq.DerefOrNull();

    (p)[1].wrap.counter.inc();
    Ꮡp.at<outerWrap>(1).keep();
    kept.n += 10;
    fmt.Print(kept == Ꮡp.at<outerWrap>(1).of(outerWrap.Ꮡcounter), " ");
    Ꮡp.at<outerWrap>(0).keep();
    fmt.Print(kept == Ꮡp.at<outerWrap>(0).of(outerWrap.Ꮡcounter), " ");
    Ꮡq.at<array<outerWrap>>(1).at<outerWrap>(0).of(outerWrap.Ꮡcounter).keep();
    kept.n += 20;
    fmt.Print(kept == Ꮡq.at<array<outerWrap>>(1).at<outerWrap>(0).of(outerWrap.Ꮡcounter), " ", Ꮡq.at<array<outerWrap>>(1).at<outerWrap>(0).of(outerWrap.Ꮡcounter).next(), " ");
    var inc = Ꮡq.at<array<outerWrap>>(1).at<outerWrap>(0).inc;
    inc();
    func([GoFunc("promoted.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡp.at<outerWrap>(1).keep, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("promoted", kept == Ꮡp.at<outerWrap>(1).of(outerWrap.Ꮡcounter), p[1].n, q[1][0].n);
}

internal static void methods(/*[2]*/ ж<array<counter>> Ꮡp, counters d, ж<ж<array<array<counter>>>> Ꮡpp) {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var pp = ref Ꮡpp.DerefOrNull();

    (p)[1].inc();
    fmt.Print(Ꮡp.at<counter>(1).next(), " ");
    var inc = Ꮡp.at<counter>(1).inc;
    var next = d.at<counter>(0).next;
    inc();
    fmt.Print(next(), next(), " ");
    func([GoFunc("methods.func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡp.at<counter>(1).inc, ref ᒐ);
        defer(ᴛ1 => fmt.Print(ᴛ1, " "), d.Value[1].next(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    (pp.Value)[1][0].inc();
    fmt.Print(pp.Value[1][0].next(), " ");
    var f = pp.at<array<counter>>(1).at<counter>(0).inc;
    f();

    Ꮡp.at<counter>(1).keep();
    kept.n += 10;
    fmt.Print(kept == Ꮡp.at<counter>(1), " ");
    pp.at<array<counter>>(1).at<counter>(0).keep();
    kept.n += 20;
    fmt.Print(kept == (pp).at<array<counter>>(1).at<counter>(0), " ");

    Ꮡp.at<counter>(0).Ꮡmu.Lock();
    fmt.Print(Ꮡp.at<counter>(0).Ꮡmu.TryLock(), " ");
    Ꮡp.at<counter>(0).Ꮡmu.Unlock();
    pp.at<array<counter>>(0).at<counter>(1).Ꮡmu.Lock();
    fmt.Print((pp).at<array<counter>>(0).at<counter>(1).Ꮡmu.TryLock(), " ");
    pp.at<array<counter>>(0).at<counter>(1).Ꮡmu.Unlock();
    var m = d.at<counter>(1).Ꮡmu;
    m.Lock();
    fmt.Print(Ꮡp.at<counter>(1).Ꮡmu.TryLock(), " ");
    m.Unlock();
    fmt.Println("methods", p[0].n, p[1].n, (pp).Value[1][0].n);
}

internal static ж<T> core<A, T>(ж<A> p, T v)
    where A : /* ~[2]T */ IArray<T>, new()
{
    var e = p.at<T>(1);
    global::go.golib.GoValueAssign.CopyInto(ref e.ValueSlot, v);
    return e;
}

internal static ж<T> corePointer<P, T>(P p, T v)
    where P : /* ~*[2][2]T */ ICorePointer<P, array<array<T>>>
{
    v = v.ΔCopy();

    var e = (p?.Box).at<array<T>>(1).at<T>(0);
    global::go.golib.GoValueAssign.CopyInto(ref e.ValueSlot, v);
    var row = (p?.Box).at<array<T>>(0);
    global::go.golib.GoValueAssign.CopyInto(ref row.Value[1], v);
    return e;
}

internal static ж<T> elem<T>(/*[2][2]*/ ж<array<array<T>>> p, T v) {
    var e = p.at<array<T>>(0).at<T>(0);
    global::go.golib.GoValueAssign.CopyInto(ref e.ValueSlot, v);
    return e;
}

internal static nint calls;

internal static /*[2][2]*/ ж<array<array<nint>>> counted(/*[2][2]*/ ж<array<array<nint>>> p) {
    calls++;
    return p;
}

internal static nint index(nint i) {
    calls = calls * 10 + i;
    return i;
}

internal static void setSecond(ж<row> p) { (p.at<nint>(1)).Value = 6; }

internal static /*[2][2]*/ ж<array<array<nint>>> get(/*[2][2]*/ ж<array<array<nint>>> p) { return p; }

internal static void main() {
    ref var m = ref heap<array<array<nint>>>(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array(), out var Ꮡm);
    ref var p = ref heap<ж<array<array<nint>>>>(Ꮡm, out var Ꮡp);
    var r = p.at<array<nint>>(1).at<nint>(0);
    r.Value = 30;
    var r1 = p.at<array<nint>>(0).at<nint>(1);
    r1.Value = 20;
    var r2 = p.at<array<nint>>(1);
    r2.Value[1] = 40;
    fmt.Println("local", m, r == Ꮡm.at<array<nint>>(1).at<nint>(0), r1 == p.at<array<nint>>(0).at<nint>(1), r2 == p.at<array<nint>>(1));
    var pa = Ꮡp;
    var r3 = (pa.ValueSlot).at<array<nint>>(0).at<nint>(0);
    r3.Value = 10;
    var r4 = pa.ValueSlot.at<array<nint>>(1).at<nint>(1);
    r4.Value = 44;
    fmt.Println("twice", m, r3 == Ꮡm.at<array<nint>>(0).at<nint>(0), r4 == Ꮡm.at<array<nint>>(1).at<nint>(1));
    var evalᴛ1 = get(global);
    fmt.Println("global", (global.at<array<nint>>(1).at<nint>(1)).Value, (evalᴛ1.at<array<nint>>(0).at<nint>(1)).Value);

    ref var c3 = ref heap(new array<array<array<nint>>>(2, () => new(2, () => new(2))), out var Ꮡc3);
    var q = Ꮡc3;
    var three = q.at<array<array<nint>>>(1).at<array<nint>>(0).at<nint>(1);
    three.Value = 7;
    var two = q.at<array<array<nint>>>(1).at<array<nint>>(1);
    two.Value[0] = 8;
    fmt.Println("three", c3, three == q.at<array<array<nint>>>(1).at<array<nint>>(0).at<nint>(1));
    var c = Ꮡ(new cube(new grid[2].array()));
    var n = c.at<grid>(1).at<row>(0).at<nint>(1);
    n.Value = 9;
    var nr = c.at<grid>(0).at<row>(1);
    nr.Value[1] = 5;
    var evalᴛ2 = n == c.at<grid>(1).at<row>(0).at<nint>(1);
    var evalᴛ3 = c.at<grid>(1).at(0, 1);
    var evalᴛ4 = c.at<grid>(1).at(0, 1);
    fmt.Println("defined", c.Value.Clone(), evalᴛ2, evalᴛ3.Value, evalᴛ4 == n);

    ref var zero = ref heap(new row(), out var Ꮡzero);
    var zp = Ꮡzero;
    var z = zp.at<nint>(0);
    z.Value = 5;
    setSecond(zp);
    var zg = @new<grid>();
    var zr = zg.at<row>(1);
    zr.Value[0] = 7;
    fmt.Println("zero", zero, z == Ꮡzero.at<nint>(0), zg.Value);

    var o = Ꮡ(new outer(p: Ꮡ(new inner())));
    var f = o.Ꮡin.at(inner.Ꮡf, 1);
    f.Value = 1;
    var fg = o.Ꮡin.of(inner.Ꮡg).at<row>(1).at<nint>(0);
    fg.Value = 2;
    var fa = o.at(outer.Ꮡa, 1).of(inner.Ꮡg).at<row>(0).at<nint>(1);
    fa.Value = 3;
    var fp = o.p.at(inner.Ꮡf, 1);
    fp.Value = 4;
    var fp2 = o.p.of(inner.Ꮡg).at<row>(1).at<nint>(1);
    fp2.Value = 5;
    fmt.Println("field", o.@in, o.a, o.p.Value, f == o.Ꮡin.at(inner.Ꮡf, 1), fg == o.Ꮡin.of(inner.Ꮡg).at<row>(1).at<nint>(0), fa == o.at(outer.Ꮡa, 1).of(inner.Ꮡg).at<row>(0).at<nint>(1), fp == o.p.at(inner.Ꮡf, 1));
    var (a, b, d) = o.recv();
    (a.Value, b.Value, d.Value[0]) = (11, 12, 13);
    fmt.Println("recv", o.@in, o.a);

    var s = Ꮡ(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2));
    var se = Ꮡ((s.ValueSlot), 1).at<nint>(0);
    se.Value = 33;
    var sa = Ꮡ(array<slice<nint>>([[1], [2]]));
    var sae = Ꮡ(sa.Value[1], 0);
    sae.Value = 22;
    var ar = Ꮡ(array<ж<array<nint>>>([Ꮡ(array<nint>([1, 2])), Ꮡ(array<nint>([3, 4]))]));
    var are = ar.Value[1].at<nint>(0);
    are.Value = 34;
    var are2 = ar.Value[1].at<nint>(1);
    are2.Value = 35;
    var st = Ꮡ(new inner[]{}.array(2, () => new()));
    var ste = st.at<inner>(1).at(inner.Ꮡf, 0);
    ste.Value = 36;
    var stn = st.at<inner>(1).Ꮡn;
    stn.Value = 37;
    fmt.Println("mixed", s.ValueSlot.OrTypedNil(2L), sa.Value, ar.Value[1].Value, st.Value, se == Ꮡ((s.ValueSlot), 1).at<nint>(0), are == ar.Value[1].at<nint>(0), ste == st.at<inner>(1).at(inner.Ꮡf, 0));
    param(Ꮡm, c.at<grid>(0), o);
    fmt.Println("sliced", (p.Value)[1][..1], cap((p.Value)[1][..1]));
    var cs = Ꮡ(new counter[]{}.array(2));
    ref var cs2 = ref heap<ж<array<array<counter>>>>(Ꮡ(new array<counter>[]{}.array(2, () => new(2))), out var Ꮡcs2);
    methods(cs, cs, Ꮡcs2);
    promoted(Ꮡ(new array<outerWrap>(2, () => new(nil))), Ꮡ(new array<array<outerWrap>>(2, () => new(2, () => new(nil)))));

    var (ge, gp, gt) = (core(Ꮡm.at<array<nint>>(1), (nint)91), corePointer(Ꮡm, (nint)92), elem(Ꮡm, (nint)93));
    fmt.Println("generic", m, ge == Ꮡm.at<array<nint>>(1).at<nint>(1), gp == Ꮡm.at<array<nint>>(1).at<nint>(0), gt == Ꮡm.at<array<nint>>(0).at<nint>(0));

    var once = counted(Ꮡm).at<array<nint>>(index(1)).at<nint>(index(0));
    once.Value = 94;
    fmt.Println("once", calls, m[1][0], once == Ꮡm.at<array<nint>>(1).at<nint>(0));

    var sl = slice<nint>([1, 2, 3, 4]);
    var ce = (Ꮡ(array<nint>.Alias(sl, 4))).at<nint>(2);
    ce.Value = 95;
    var ne = Ꮡ(new array<array<nint>>(2, () => new(2))).at<array<nint>>(1).at<nint>(1);
    ne.Value = 96;
    fmt.Println("converted", sl, ne.Value, ce == Ꮡ(sl, 2));

    [GoFunc("main.func1")] ж<nint> lit() => Ꮡp.ValueSlot.at<array<nint>>(0).at<nint>(1);
    lit().Value = 97;
    foreach (var i in range(/* *p */ 2)) {
        foreach (var j in range(/* (*p)[i] */ 2)) {
            var v = p.at<array<nint>>(i).at<nint>(j);
            v.Value += i * 10 + j;
        }
    }
    fmt.Println("closure", m);

    func([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func2.1")] () => {
            fmt.Println("nil:", recover());
        }, ref ᒐ);
        ж<array<array<nint>>> np = ж<array<array<nint>>>.NilBoxOfDims(2L, 2L);
        fmt.Println((np.at<array<nint>>(1).at<nint>(0)).Value);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
