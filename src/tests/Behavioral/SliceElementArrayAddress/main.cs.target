namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct counter {
    internal nint n;
}

internal static void inc(this ref counter c) { c.n++; }

partial struct row {
    internal array<nint> cells = new(3);
}

partial struct mid {
    internal counter counter;
}

partial struct outer {
    internal array<mid> mids = new(2);
}

partial struct pmid {
    /*embed*/ internal counter counter;
}

partial struct pouter {
    internal array<pmid> mids = new(2, () => new(nil));
}

partial struct holder {
    internal slice<row> rows;
}

partial struct slots {
    internal array<counter> Δslots = new(3);
}

partial struct sh {
    internal slice<slots> sl;
}

internal static readonly ж<slice<row>> Ꮡgt = new StaticBox<slice<row>>([new(), new(), new()]);
internal static ref slice<row> gt => ref ((StaticBox<slice<row>>)Ꮡgt).ValueSlot;

internal static void localSlice() {
    var local = slice<row>([new(), new()]);
    var p = Ꮡ(local, 1).at(row.Ꮡcells, 2);
    p.Value = 5;
    fmt.Println("local slice", local[1].cells);
}

internal static void sliceParam(slice<row> rows) {
    var p = Ꮡ(rows, 1).at(row.Ꮡcells, 2);
    p.Value = 6;
}

internal static void valueRecv(this holder h, nint i, nint j) {
    var p = Ꮡ(h.rows, i).at(row.Ꮡcells, j);
    p.Value = 7;
}

internal static void ptrParam(ж<holder> Ꮡt, nint i, nint j) {
    ref var t = ref Ꮡt.DerefOrNull();

    var p = Ꮡ(t.rows, i).at(row.Ꮡcells, j);
    p.Value = 8;
}

internal static void ptrLocal() {
    var t = Ꮡ(new holder(rows: [new(), new()]));
    var p = Ꮡ(t.rows, 1).at(row.Ꮡcells, 0);
    p.Value = 9;
    fmt.Println("pointer local", t.rows[1].cells);
}

internal static void structLocalSliceField() {
    sh x = default;
    x.sl = new slice<slots>(2, () => new());
    var p = Ꮡ(x.sl, 1).at(slots.ᏑΔslots, 2);
    p.n = 3;
    fmt.Println("struct local slice field", x.sl[1].Δslots[2].n);
}

internal static void sliceOfArrays() {
    var g = GoReflect.WithElemDims(new array<slots>[]{new slots[]{}.array(2, () => new()), new slots[]{}.array(2, () => new())}.slice(), 2);
    var p = Ꮡ(g, 1).at<slots>(1).at(slots.ᏑΔslots, 0);
    p.n = 4;
    fmt.Println("slice of arrays", g[1][1].Δslots[0].n);
}

internal static void nestedField() {
    var s = slice<outer>([new(), new()]);
    var p = Ꮡ(s, 1).at(outer.Ꮡmids, 1).Ꮡcounter;
    p.n = 2;
    s[1].mids[1].counter.inc();
    var f = Ꮡ(s, 0).at(outer.Ꮡmids, 0).Ꮡcounter.inc;
    f();
    fmt.Println("nested field and pointer method", s[1].mids[1].counter.n, s[0].mids[0].counter.n);
}

internal static void promotedMethod() {
    var s = slice<pouter>([new(), new()]);
    s[1].mids[1].counter.inc();
    var g = Ꮡ(s, 0).at(pouter.Ꮡmids, 1).inc;
    g();
    g();
    fmt.Println("promoted method", s[1].mids[1].n, s[0].mids[1].n);
}

internal static void packageSlice() {
    var p = Ꮡ(gt, 1).at(row.Ꮡcells, 2);
    p.Value = 11;
    fmt.Println("package slice", gt[1].cells);
}

partial struct S {
    internal nint n;
}

public static void Inc(this ref S s) { s.n++; }

partial struct Arr /*[2]S*/;
partial struct R {
    internal Arr f;
}

internal static void k1NamedArrayField() {
    ref var r = ref heap<R>(new R(f: new Arr(new S[]{new(n: 1), new(n: 1)}.array())), out var Ꮡr);
    var p = Ꮡr.of(R.Ꮡf).at<S>(1);
    p.n += 5;
    fmt.Println("k1 field", r.f[1].n);

    ref var q = ref heap<R>(new R(f: new Arr(new S[]{new(n: 1), new(n: 1)}.array())), out var Ꮡq);
    var f = Ꮡq.of(R.Ꮡf).at<S>(1).Inc;
    f();
    fmt.Println("k1 method", q.f[1].n);
}

partial struct El {
    internal Arr f;
}
partial struct Sl /*[]El*/;
partial struct Sa /*[]Arr*/;
partial struct E {
    internal Arr e;
}
partial struct O {
    /*embed*/ public ж<E> E;
}

internal static void k3UnderElement() {
    var r = new Sl(new El[]{new(f: new Arr(new S[]{new(n: 1), new(n: 1)}.array())), new(f: new Arr(new S[]{new(n: 1), new(n: 1)}.array()))}.slice());
    var p = Ꮡ(r, 1).of(El.Ꮡf).at<S>(1);
    p.n += 5;
    fmt.Println("k3 slice-field-array", r[1].f[1].n);

    var s = new Sa(GoReflect.WithElemDims(new Arr[]{new S[]{new(n: 1), new(n: 1)}.array(), new S[]{new(n: 1), new(n: 1)}.array()}.slice(), 2));
    var q = Ꮡ(s, 1).at<S>(1);
    q.n += 5;
    fmt.Println("k3 slice-array", s[1][1].n);

    var o = new O(Ꮡ(new E(e: new Arr(new S[]{new(n: 1), new(n: 1)}.array()))));
    var t = Ꮡ(o).of(O.Ꮡe).at<S>(1);
    t.n += 5;
    fmt.Println("k3 embedptr-array", o.e[1].n);
}

partial struct Row /*[2]S*/;
partial struct Grid /*[2]Row*/;

[GoLazy] partial class lazyᴛgg { internal static readonly ж<Grid> Ꮡgg = new StaticBox<Grid>(new Grid(new Row[]{new S[]{new(n: 1), new(n: 1)}.array(), new S[]{new(n: 1), new(n: 1)}.array()}.array())); }
internal static ref Grid gg => ref ((StaticBox<Grid>)Ꮡgg).ValueSlot;

internal static void bump(this ref Grid r) {
    var p = Ꮡ(r.Value[1].Value, 1);
    p.n += 5;
}

internal static void k4ArrayOfArrays() {
    var p = Ꮡgg.at<Row>(1).at<S>(1);
    p.n += 5;
    fmt.Println("k4 pkgvar", gg[1][1].n);

    var x = new Grid(new Row[]{new S[]{new(n: 1), new(n: 1)}.array(), new S[]{new(n: 1), new(n: 1)}.array()}.array());
    x.bump();
    fmt.Println("k4 ptrrecv", x[1][1].n);
}

partial struct A1 /*[2]S*/;
partial struct A2 /*[2]A1*/;
partial struct A3 /*[2]A2*/;
partial struct E3 {
    internal A3 e;
}
partial struct R3 {
    /*embed*/ public E3 E3;
}

internal static void k7UnderEmbed() {
    ref var r = ref heap(new R3(), out var Ꮡr);
    r.e[1][1][1].n = 1;
    var p = Ꮡr.of(R3.Ꮡe).at<A2>(1).at<A1>(1).at<S>(1);
    p.n += 5;
    fmt.Println("k7 embed-array3", r.e[1][1][1].n);
}

partial struct Ep {
    internal S e;
}
partial struct Elp {
    /*embed*/ public ж<Ep> Ep;
}
partial struct Ap /*[2]Elp*/;

internal static void k3EmbedPtrUnderArrayElement() {
    Ap r = new Ap(new Elp[]{new Elp(Ꮡ(new Ep(e: new S(n: 1)))), new Elp(Ꮡ(new Ep(e: new S(n: 1))))}.array());
    {
        var p = Ꮡ(r[1]).of(Elp.Ꮡe);
        p.n += 5;
    }
    fmt.Println("k3 array-embedptr", r[1].e.n);
}

internal static partial void deferGoPromoted() {
    var ps = slice<pouter>([new(), new()]);
    var psʗ1 = ps;
    func([GoFunc("deferGoPromoted.func1")] () => {
        GoFrame ᒐ = default;
        try {
            var psʗ2 = psʗ1;
            defer(Ꮡ(psʗ2, 0).at(pouter.Ꮡmids, 1).of(pmid.Ꮡcounter).inc, ref ᒐ);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    var psʗ3 = ps;
    goǃ([GoFunc("deferGoPromoted.func2")] () => {
        GoFrame ᒐ = default;
        try {
            var doneʗ2 = doneʗ1;
            defer([GoFunc("deferGoPromoted.func2.1")] () => {
                doneʗ2.ᐸꟷ(true);
            }, ref ᒐ);
            var psʗ4 = psʗ3;
            defer(Ꮡ(psʗ4, 1).at(pouter.Ꮡmids, 0).of(pmid.Ꮡcounter).inc, ref ᒐ);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    });
    ᐸꟷ(done);
    fmt.Println("defer go promoted", ps[0].mids[1].n, ps[1].mids[0].n);
}

internal static void pointerToArrayRoot() {
    var pr = Ꮡ(new row[]{}.array(2, () => new()));
    var p = pr.at<row>(1).at(row.Ꮡcells, 2);
    p.Value = 8;
    fmt.Println("pointer to array", pr.Value[1].cells);
}

internal static Ap mkAp() { return new Ap(new Elp[]{new Elp(Ꮡ(new Ep())), new Elp(Ꮡ(new Ep()))}.array()); }

public static void Bump(this ref Ep e) { e.e.n++; }

partial struct Hp {
    internal Ap a;
}

internal static void methodValueEmbedPtr() {
    var r = mkAp();
    var f = Ꮡ(r[0]).Bump;
    f();
    Hp h = new();
    h.a[1] = new Elp(Ꮡ(new Ep()));
    var g = Ꮡ(h.a[1]).Bump;
    g();
    g();
    fmt.Println("method value embedptr", r[0].e.n, h.a[1].e.n);
}

internal static void shiftIndexDefer(nint i) {
    var pss = slice<slice<pouter>>([[new(), new()], [new(), new()]]);
    var pssʗ1 = pss;
    func([GoFunc("shiftIndexDefer.func1")] () => {
        GoFrame ᒐ = default;
        try {
            var pssʗ2 = pssʗ1;
            defer(Ꮡ(pssʗ2[(i >> 1)], 0).at(pouter.Ꮡmids, 1).of(pmid.Ꮡcounter).inc, ref ᒐ);
            var pssʗ3 = pssʗ1;
            defer(Ꮡ(pssʗ3[((i >> 1) << 0)], 1).at(pouter.Ꮡmids, 0).of(pmid.Ꮡcounter).inc, ref ᒐ);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();
    fmt.Println("shift index defer", pss[1][0].mids[1].n, pss[1][1].mids[0].n);
}

internal static void stringKeyDefer() {
    var mss = new map<@string, slice<pouter>>{["a)b"] = [new(), new()], ["e]"] = [new(), new()], ["q\"]"] = [new(), new()]};
    var mr = new map<rune, slice<pouter>>{[')'] = [new(), new()]};
    var mrʗ1 = mr;
    var mssʗ1 = mss;
    func([GoFunc("stringKeyDefer.func1")] () => {
        GoFrame ᒐ = default;
        try {
            var mssʗ2 = mssʗ1;
            defer(Ꮡ(mssʗ2["a)b"], 1).at(pouter.Ꮡmids, 0).of(pmid.Ꮡcounter).inc, ref ᒐ);
            var mssʗ3 = mssʗ1;
            defer(Ꮡ(mssʗ3["e]"], 0).at(pouter.Ꮡmids, 1).of(pmid.Ꮡcounter).inc, ref ᒐ);
            var mssʗ4 = mssʗ1;
            defer(Ꮡ(mssʗ4["q\"]"], 1).at(pouter.Ꮡmids, 1).of(pmid.Ꮡcounter).inc, ref ᒐ);
            var mrʗ2 = mrʗ1;
            defer(Ꮡ(mrʗ2[(rune)')'], 0).at(pouter.Ꮡmids, 0).of(pmid.Ꮡcounter).inc, ref ᒐ);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();
    var msr = new map<@string, slice<pouter>>{[@"""q"] = [new(), new()], [@"a""]""b"] = [new(), new()]};
    var msrʗ1 = msr;
    func([GoFunc("stringKeyDefer.func2")] () => {
        GoFrame ᒐ = default;
        try {
            var msrʗ2 = msrʗ1;
            defer(Ꮡ(msrʗ2[@"""q"], 1).at(pouter.Ꮡmids, 0).of(pmid.Ꮡcounter).inc, ref ᒐ);
            var msrʗ3 = msrʗ1;
            defer(Ꮡ(msrʗ3[@"a""]""b"], 0).at(pouter.Ꮡmids, 1).of(pmid.Ꮡcounter).inc, ref ᒐ);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    })();
    fmt.Println("raw string key defer", msr[@"""q"][1].mids[0].n, msr[@"a""]""b"][0].mids[1].n);
    fmt.Println("string key defer", mss["a)b"][1].mids[0].n, mss["e]"][0].mids[1].n, mss["q\"]"][1].mids[1].n, mr[(rune)')'][0].mids[0].n);
}

partial struct wrap {
    internal Elp @in;
}
partial struct wrap2 {
    internal wrap w;
}

internal static void methodValueFieldHop() {
    var r = array<wrap>([new(new Elp(Ꮡ(new Ep()))), new(new Elp(Ꮡ(new Ep())))]);
    var f = Ꮡ(r[0].@in).Bump;
    f();
    f();
    array<wrap2> q = new(2, () => new());
    q[1].w.@in = new Elp(Ꮡ(new Ep()));
    var g = Ꮡ(q[1].w.@in).Bump;
    g();
    fmt.Println("method value field hop", r[0].@in.e.n, q[1].w.@in.e.n);
}

internal static void nearMisses() {
    var s = slice<outer>([new(), new()]);
    var pm = Ꮡ(s, 1).Ꮡmids;
    pm.Value[0].counter.n = 6;
    ref var a = ref heap(new array<row>(2, () => new()), out var Ꮡa);
    var pa = Ꮡa.at<row>(1).at(row.Ꮡcells, 1);
    pa.Value = 7;
    fmt.Println("near miss", s[1].mids[0].counter.n, a[1].cells);
}

internal static void main() {
    localSlice();
    var rows = slice<row>([new(), new()]);
    sliceParam(rows);
    fmt.Println("slice param", rows[1].cells);
    ref var h = ref heap<holder>(new holder(rows: [new(), new()]), out var Ꮡh);
    h.valueRecv(1, 1);
    fmt.Println("value receiver", h.rows[1].cells);
    ptrParam(Ꮡh, 0, 2);
    fmt.Println("pointer param", h.rows[0].cells);
    ptrLocal();
    structLocalSliceField();
    sliceOfArrays();
    nestedField();
    promotedMethod();
    packageSlice();
    k1NamedArrayField();
    k3UnderElement();
    k4ArrayOfArrays();
    k7UnderEmbed();
    k3EmbedPtrUnderArrayElement();
    deferGoPromoted();
    pointerToArrayRoot();
    methodValueEmbedPtr();
    shiftIndexDefer(2);
    stringKeyDefer();
    methodValueFieldHop();
    nearMisses();
}

} // end main_package
