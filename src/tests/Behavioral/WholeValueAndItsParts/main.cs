namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct arr /*[3]nint*/;
partial struct holder {
    internal array<nint> a = new(3);
    internal nint n;
}
partial struct outer {
    internal holder h;
    internal array<array<nint>> rows = new(2, () => new(3));
    internal slice<nint> s;
}
partial struct plain {
    internal nint x, y;
}
partial struct nested {
    internal plain p;
    internal array<nint> a = new(2);
}

internal static nint idx;
internal static array<nint> g = new(3);
internal static holder gh = new();

internal static (/*[3]*/ array<nint>, nint) f() { return (array<nint>([7, 8, 9]), 10); }

internal static (/*[3]*/ array<nint>, nint) fi() {
    idx = 2;
    return (array<nint>([7, 8, 9]), 10);
}

internal static (holder, nint) fh() { return (new holder(array<nint>([1, 2, 3]), 4), 10); }
internal static (/*[3]*/ array<nint>, nint, nint) f3() { return (array<nint>([7, 8, 9]), 10, 11); }
internal static (nint, /*[3]*/ array<nint>, nint) fr() { return (5, array<nint>([7, 8, 9]), 11); }

internal static (slice<nint>, nint) fs() {
    idx = 1;
    return (slice<nint>([1, 2, 3]), 9);
}

internal static nint bump() {
    idx++;
    return idx;
}

internal static nint at(@string name, nint i) {
    fmt.Print(name, " ");
    return i;
}

internal static /*[3]*/ array<T> generic<T>(/*[3]*/ array<T> d, T v) {
    d = d.Clone();

    array<T> a = new(3);
    (var aᴛ1, T aᴛ2) = (d.Clone(), v.ΔCopy());
    a.Assign(aᴛ1);
    a[1] = aᴛ2;
    return a.Clone();
}

internal static void param(/*[3]*/ array<nint> a, ref array<nint> p, ref holder h) {
    a = a.Clone();

    var d = array<nint>([7, 8, 9]);
    (var aᴛ1, nint aᴛ2) = (d.Clone(), 10);
    a.Assign(aᴛ1);
    a[0] = aᴛ2;
    fmt.Println("param", a);
    ref var pᴛ1 = ref p;
    (var pᴛ2, nint pᴛ3) = (d.Clone(), 10);
    pᴛ1.Assign(pᴛ2);
    p[0] = pᴛ3;
    fmt.Println("param ptr", p);
    ref var hᴛ1 = ref h;
    (var hᴛ2, nint hᴛ3) = (new holder(a: d.Clone()), 10);
    hᴛ1.AssignFrom(hᴛ2);
    h.n = hᴛ3;
    fmt.Println("param holder", h);
    ref var hᴛ4 = ref h;
    (var hᴛ5, nint hᴛ6) = (new holder(a: d.Clone()), 10);
    hᴛ4.AssignFrom(hᴛ5);
    h.a[1] = hᴛ6;
    fmt.Println("param holder el", h);
}

internal static holder set(this holder h) {
    h = h.ΔClone();

    (var hᴛ1, nint hᴛ2) = (new holder(), 10);
    h.AssignFrom(hᴛ1);
    h.n = hᴛ2;
    return h.ΔClone();
}

internal static void pset(this ref holder h, /*[3]*/ array<nint> d) {
    d = d.Clone();

    ref var hᴛ1 = ref h.a;
    (var hᴛ2, nint hᴛ3) = (d.Clone(), 10);
    hᴛ1.Assign(hᴛ2);
    h.a[0] = hᴛ3;
    ref var hᴛ4 = ref h;
    (var hᴛ5, nint hᴛ6, nint hᴛ7) = (new holder(a: d.Clone()), 11, 12);
    hᴛ4.AssignFrom(hᴛ5);
    h.n = hᴛ6;
    h.a[2] = hᴛ7;
}

internal static (/*[3]*/ array<nint> a, error err) result() { array<nint> a = new(3); error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("result.func1")] () => {
        a[1]++;
    }, ref ᒐ);
    (var aᴛ1, nint aᴛ2) = (array<nint>([7, 8, 9]), 10);
    a.Assign(aᴛ1);
    a[0] = aᴛ2;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (a, err); }

internal static partial void main() {
    ref var d = ref heap<array<nint>>(array<nint>([7, 8, 9]), out var Ꮡd);
    ref var a = ref heap(new array<nint>(3), out var Ꮡa);
    (var aᴛ1, nint aᴛ2) = (d.Clone(), 10);
    a.Assign(aᴛ1);
    a[0] = aᴛ2;
    fmt.Println("arr", a);
    (a[0], var aᴛ3) = (11, d.Clone());
    a.Assign(aᴛ3);
    fmt.Println("el first", a);
    (var aᴛ4, nint aᴛ5, nint aᴛ6) = (d.Clone(), 10, 11);
    a.Assign(aᴛ4);
    a[0] = aᴛ5;
    a[1] = aᴛ6;
    fmt.Println("two", a);
    (a[2], var aᴛ7, nint aᴛ8) = (1, d.Clone(), 10);
    a.Assign(aᴛ7);
    a[0] = aᴛ8;
    fmt.Println("mixed", a);
    nint i = 1;
    (var aᴛ9, nint aᴛ10) = (d.Clone(), 10);
    a.Assign(aᴛ9);
    a[i] = aᴛ10;
    fmt.Println("index", a);
    ref var aᴛ12 = ref a[i];
    (var aᴛ11, i, nint aᴛ13) = (d.Clone(), 2, 10);
    a.Assign(aᴛ11);
    aᴛ12 = aᴛ13;
    fmt.Println("index changes", a, i);
    ref var aᴛ15 = ref a[a[0] - 6];
    (var aᴛ14, nint aᴛ16) = (d.Clone(), 20);
    a.Assign(aᴛ14);
    aᴛ15 = aᴛ16;
    fmt.Println("index in a", a);
    arr b = default;
    (var bᴛ1, nint bᴛ2) = (new arr(new nint[]{7, 8, 9}.array()), 10);
    b.Assign(bᴛ1);
    b[0] = bᴛ2;
    fmt.Println("named", b);
    ref var h = ref heap(new holder(), out var Ꮡh);
    (var hᴛ1, nint hᴛ2) = (new holder(), 10);
    h.AssignFrom(hᴛ1);
    h.n = hᴛ2;
    fmt.Println("struct", h);
    ref var hᴛ4 = ref h.a;
    (var hᴛ3, var hᴛ5) = (new holder(n: 1), d.Clone());
    h.AssignFrom(hᴛ3);
    hᴛ4.Assign(hᴛ5);
    fmt.Println("struct arr", h);
    ref var hᴛ7 = ref h.a;
    (var hᴛ6, var hᴛ8, nint hᴛ9) = (new holder(n: 1), d.Clone(), 5);
    h.AssignFrom(hᴛ6);
    hᴛ7.Assign(hᴛ8);
    h.a[2] = hᴛ9;
    fmt.Println("struct arr el", h);
    ref var hᴛ10 = ref h.a;
    (var hᴛ11, nint hᴛ12) = (d.Clone(), 10);
    hᴛ10.Assign(hᴛ11);
    h.a[0] = hᴛ12;
    fmt.Println("field", h);
    ref var hᴛ13 = ref h.a;
    (var hᴛ14, h.n) = (d.Clone(), 12);
    hᴛ13.Assign(hᴛ14);
    fmt.Println("field and other", h);
    outer o = new();
    (var oᴛ1, nint oᴛ2, nint oᴛ3, slice<nint> oᴛ4) = (new outer(), 3, 4, slice<nint>([1]));
    o.AssignFrom(oᴛ1);
    o.h.n = oᴛ2;
    o.rows[1][2] = oᴛ3;
    o.s = oᴛ4;
    fmt.Println("outer", o);
    ref var oᴛ5 = ref o.rows;
    ref var oᴛ7 = ref o.rows[0];
    (var oᴛ6, var oᴛ8, nint oᴛ9) = (new array<nint>[]{}.array(2, () => new(3)), d.Clone(), 6);
    oᴛ5.Assign(oᴛ6);
    oᴛ7.Assign(oᴛ8);
    o.rows[1][0] = oᴛ9;
    fmt.Println("rows", o);
    ref var oᴛ10 = ref o.rows[1];
    (var oᴛ11, nint oᴛ12) = (d.Clone(), 6);
    oᴛ10.Assign(oᴛ11);
    o.rows[1][0] = oᴛ12;
    fmt.Println("row", o);
    (var aᴛ17, nint aᴛ18) = f();
    a.Assign(aᴛ17);
    a[0] = aᴛ18;
    fmt.Println("call", a);
    var (ᴛ1, ᴛ2) = fi();
    ref var aᴛ20 = ref a[idx];
    (var aᴛ19, nint aᴛ21) = (ᴛ1, ᴛ2);
    a.Assign(aᴛ19);
    aᴛ20 = aᴛ21;
    fmt.Println("call index", a, idx);
    (var aᴛ22, nint aᴛ23, nint aᴛ24) = f3();
    a.Assign(aᴛ22);
    a[0] = aᴛ23;
    a[1] = aᴛ24;
    fmt.Println("call3", a);
    (a[2], var aᴛ25, nint aᴛ26) = fr();
    a.Assign(aᴛ25);
    a[1] = aᴛ26;
    fmt.Println("callr", a);
    (var hᴛ15, nint hᴛ16) = fh();
    h.AssignFrom(hᴛ15);
    h.n = hᴛ16;
    fmt.Println("call holder", h);
    idx = 0;
    var rows = new array<nint>[]{}.array(4, () => new(3));
    var (ᴛ3, ᴛ4) = fi();
    ref var rowsᴛ1 = ref rows[idx];
    (var rowsᴛ2, h.n) = (ᴛ3, ᴛ4);
    rowsᴛ1.Assign(rowsᴛ2);
    fmt.Println("rows idx", rows, h.n);
    idx = 0;
    var (ᴛ5, ᴛ6) = fi();
    ref var rowsᴛ3 = ref rows[idx];
    ref var rowsᴛ5 = ref rows[idx][1];
    (var rowsᴛ4, nint rowsᴛ6) = (ᴛ5, ᴛ6);
    rowsᴛ3.Assign(rowsᴛ4);
    rowsᴛ5 = rowsᴛ6;
    fmt.Println("rows idx el", rows);
    idx = 0;
    ref var ss = ref heap<array<slice<nint>>>(new slice<nint>[]{}.array(4), out var Ꮡss);
    var ps = array<ж<slice<nint>>>([Ꮡss.at<slice<nint>>(0), Ꮡss.at<slice<nint>>(1), Ꮡss.at<slice<nint>>(2), Ꮡss.at<slice<nint>>(3)]);
    var (ᴛ7, ᴛ8) = fs();
    (ps[idx].ValueSlot, idx) = (ᴛ7, ᴛ8);
    fmt.Println("headers", ss, idx);
    (ps[0].ValueSlot, ss[0]) = (slice<nint>([1]), slice<nint>([2]));
    fmt.Println("header twice", ss);
    (ss[0], ps[0].ValueSlot) = (slice<nint>([1]), slice<nint>([2]));
    fmt.Println("header twice b", ss);
    (ps[0].ValueSlot, ss[0][0]) = (slice<nint>([5]), 6);
    fmt.Println("header el", ss);
    var p = Ꮡa;
    var pᴛ1 = p;
    ref var pᴛ3 = ref p.Value[0];
    (var pᴛ2, nint pᴛ4) = (d.Clone(), 10);
    pᴛ1.Assign(pᴛ2);
    pᴛ3 = pᴛ4;
    fmt.Println("ptr", a);
    var pᴛ5 = p;
    (var pᴛ6, nint aᴛ27) = (d.Clone(), 10);
    pᴛ5.Assign(pᴛ6);
    a[1] = aᴛ27;
    fmt.Println("ptr var", a);
    ref var pᴛ7 = ref p.Value[1];
    (var aᴛ28, nint pᴛ8) = (d.Clone(), 13);
    a.Assign(aᴛ28);
    pᴛ7 = pᴛ8;
    fmt.Println("var ptr", a);
    var pe = Ꮡa.at<nint>(2);
    ref var peᴛ1 = ref pe.Value;
    (var aᴛ29, nint peᴛ2) = (d.Clone(), 14);
    a.Assign(aᴛ29);
    peᴛ1 = peᴛ2;
    fmt.Println("el ptr", a);
    var hp = Ꮡh;
    ref var hpᴛ1 = ref hp.Value;
    ref var hpᴛ3 = ref hp.n;
    (var hpᴛ2, nint hpᴛ4) = (new holder(a: d.Clone()), 10);
    hpᴛ1.AssignFrom(hpᴛ2);
    hpᴛ3 = hpᴛ4;
    fmt.Println("hp", h);
    ref var hpᴛ5 = ref hp.a;
    ref var hpᴛ7 = ref hp.a[0];
    (var hpᴛ6, nint hpᴛ8) = (d.Clone(), 10);
    hpᴛ5.Assign(hpᴛ6);
    hpᴛ7 = hpᴛ8;
    fmt.Println("hp.a", h);
    ref var hpᴛ9 = ref hp.n;
    (var hᴛ17, nint hpᴛ10) = (new holder(), 15);
    h.AssignFrom(hᴛ17);
    hpᴛ9 = hpᴛ10;
    fmt.Println("h hp", h);
    var pn = Ꮡh.Ꮡn;
    ref var pnᴛ1 = ref pn.Value;
    (var hᴛ18, nint pnᴛ2) = (new holder(), 16);
    h.AssignFrom(hᴛ18);
    pnᴛ1 = pnᴛ2;
    fmt.Println("h pn", h);
    var sl = a[..];
    ref var slᴛ1 = ref sl[1];
    (var aᴛ30, nint slᴛ2) = (d.Clone(), 17);
    a.Assign(aᴛ30);
    slᴛ1 = slᴛ2;
    fmt.Println("slice", a, sl);
    var sh = slice<holder>([new(), new()]);
    ref var shᴛ1 = ref sh[1];
    ref var shᴛ3 = ref sh[1].n;
    (var shᴛ2, nint shᴛ4) = (new holder(a: d.Clone()), 18);
    shᴛ1.AssignFrom(shᴛ2);
    shᴛ3 = shᴛ4;
    fmt.Println("sh", sh);
    ref var shᴛ5 = ref sh[0];
    ref var shᴛ7 = ref sh[1];
    (var shᴛ6, var shᴛ8) = (sh[1].ΔClone(), sh[0].ΔClone());
    shᴛ5.AssignFrom(shᴛ6);
    shᴛ7.AssignFrom(shᴛ8);
    fmt.Println("swap", sh);
    ref var shᴛ9 = ref sh[at("a", 0)];
    ref var shᴛ11 = ref sh[at("b", 0)].n;
    (var shᴛ10, nint shᴛ12) = (new holder(a: d.Clone()), at("c", 19));
    shᴛ9.AssignFrom(shᴛ10);
    shᴛ11 = shᴛ12;
    fmt.Println("sh calls", sh);
    (var gᴛ1, nint gᴛ2) = (d.Clone(), 10);
    g.Assign(gᴛ1);
    g[0] = gᴛ2;
    (var ghᴛ1, nint ghᴛ2) = (new holder(a: d.Clone()), 10);
    gh.AssignFrom(ghᴛ1);
    gh.n = ghᴛ2;
    fmt.Println("global", g, gh);
    fmt.Println(generic(array<@string>(["a", "b", "c"]), (@string)"z"));
    param(a, ref a, ref h);
    fmt.Println(h.set());
    h.pset(d);
    fmt.Println(h);
    var (ᴛ9, ᴛ10) = result();
    fmt.Println(ᴛ9, ᴛ10);
    var dʗ1 = d;
    [GoFunc("main.func1")] void fn() {
        (var aᴛ31, nint aᴛ32) = (dʗ1.Clone(), 20);
        Ꮡa.Value.Assign(aᴛ31);
        Ꮡa.Value[0] = aᴛ32;
    }
    fn();
    fmt.Println("closure", a);
    for ((var aᴛ33, nint aᴛ34) = (d.Clone(), 0), a.Assign(aᴛ33), a[0] = aᴛ34; a[0] < 3; ) {
        fmt.Print(a, " ");
        array<nint> aᴛ35;
        nint aᴛ36;
        (aᴛ35, aᴛ36) = (d.Clone(), a[0] + 1); a.Assign(aᴛ35); a[0] = aᴛ36;
    }
    fmt.Println();
    (var aᴛ37, nint aᴛ38) = (d.Clone(), 30);
    a.Assign(aᴛ37);
    a[1] = aᴛ38; if (a[1] == 30) {
        fmt.Println("if", a);
    }
    plain pl = default;
    (pl, pl.x) = (new plain(1, 2), 3);
    fmt.Println("plain", pl);
    nested ne = new();
    (var neᴛ1, plain neᴛ2, nint neᴛ3) = (new nested(), new plain(1, 2), 3);
    ne.AssignFrom(neᴛ1);
    ne.p = neᴛ2;
    ne.p.y = neᴛ3;
    fmt.Println("nested", ne);
    var m = new map<@string, nint>{};
    (var aᴛ39, m["k"], nint aᴛ40) = (d.Clone(), 5, 6);
    a.Assign(aᴛ39);
    a[0] = aᴛ40;
    fmt.Println("map", a, m);
    var c = d.Clone();
    a.Assign(d);
    nint e = 4;
    (var aᴛ41, e, nint aᴛ42) = (c.Clone(), a[0], e);
    a.Assign(aᴛ41);
    a[0] = aᴛ42;
    fmt.Println("reads", a, c, e);
    (var aᴛ43, nint aᴛ44) = (array<nint>([1, 2, 3]), a[1]);
    a.Assign(aᴛ43);
    a[0] = aᴛ44;
    fmt.Println("lit", a);
    ref var aᴛ46 = ref a[bump() % 3];
    (var aᴛ45, nint aᴛ47) = (d.Clone(), bump());
    a.Assign(aᴛ45);
    aᴛ46 = aᴛ47;
    fmt.Println("bump", a, idx);
    array<arr> arrs = new(2);
    ref var arrsᴛ2 = ref arrs[0];
    (var arrsᴛ1, var arrsᴛ3, nint arrsᴛ4) = (new arr[]{}.array(2), new arr(new nint[]{1, 2, 3}.array()), 9);
    arrs.Assign(arrsᴛ1);
    arrsᴛ2.Assign(arrsᴛ3);
    arrs[0][1] = arrsᴛ4;
    fmt.Println("arrs", arrs);
    any x = default;
    (x, var aᴛ48, nint aᴛ49) = (d.Clone(), d.Clone(), 77);
    a.Assign(aᴛ48);
    a[2] = aᴛ49;
    fmt.Println("any", x, a.Clone());
    func([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func2.1")] () => {
            fmt.Println("panic", recover(), Ꮡa.Value.Clone());
        }, ref ᒐ);
        nint k = 5;
        (var aᴛ50, nint aᴛ51) = (array<nint>([1, 1, 1]), 10);
        Ꮡa.Value.Assign(aᴛ50);
        Ꮡa.Value[k] = aᴛ51;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    maps();
}

partial struct table /*map[@string, nint]*/;

partial struct page {
    internal table rows;
    internal array<nint> a = new(2);
}

internal static map<@string, nint> shared;

internal static map<@string, nint> fresh() { return new map<@string, nint>{["k"] = 2}; }

internal static (map<@string, nint>, nint) both() { return (fresh(), 10); }

internal static (map<@string, nint>, nint) replace() {
    shared = new map<@string, nint>{["k"] = 5};
    return (fresh(), 10);
}

internal static (T, T) replaced<K, V, T>(T m, T with, K k, V v)
    where T : /* ~map[K]V */ IMap<K, V>, ISupportMake<T>, new()
{
    k = k.ΔCopy();

    var old = m;
    var mᴛ1 = m;
    (m, mᴛ1[k]) = (with, v.ΔCopy());
    return (old, m);
}

internal static void maps() { GoFrame ᒐ = default; try {
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["k"] = 1}, out var Ꮡm);
    var old = m;
    var evalᴛ1 = fresh();
    var mᴛ1 = m;
    (m, mᴛ1["k"]) = (evalᴛ1, 10);
    fmt.Println("map", old, m);
    (m["k"], m) = (11, new map<@string, nint>{});
    fmt.Println("entry first", m);
    m = fresh();
    old = m;
    var evalᴛ2 = fresh();
    var mᴛ2 = m;
    var mᴛ3 = m;
    (m, mᴛ2["k"], mᴛ3["j"]) = (evalᴛ2, 12, 13);
    fmt.Println("two entries", old, m);
    old = m;
    var (ᴛ11, ᴛ12) = both();
    var mᴛ4 = m;
    (m, mᴛ4["k"]) = (ᴛ11, ᴛ12);
    fmt.Println("call", old, m);
    @string k = "k";
    (k, m[k]) = ("z", 14);
    fmt.Println("key", m, k);
    shared = new map<@string, nint>{["k"] = 1};
    old = shared;
    var evalᴛ3 = fresh();
    var mᴛ5 = shared;
    (shared, mᴛ5["k"]) = (evalᴛ3, 10);
    fmt.Println("global", old, shared);
    old = shared;
    var (ᴛ13, ᴛ14) = replace();
    var mᴛ6 = shared;
    (shared, mᴛ6["k"]) = (ᴛ13, ᴛ14);
    fmt.Println("global call", old, shared);
    var p = Ꮡ(new page(rows: new table(new map<@string, nint>{["k"] = 1})));
    var rows = p.rows;
    var mᴛ7 = p.rows;
    (p.rows, mᴛ7["k"]) = (new table(new map<@string, nint>{["k"] = 2}), 10);
    fmt.Println("field", rows, p.Value);
    rows = p.rows;
    ref var pᴛ1 = ref p.Value;
    var mᴛ8 = p.rows;
    (var pᴛ2, mᴛ8["k"]) = (new page(rows: new table(new map<@string, nint>{["k"] = 3})), 11);
    pᴛ1.AssignFrom(pᴛ2);
    fmt.Println("whole struct", rows, p.Value);
    var pm = Ꮡm;
    old = m;
    var evalᴛ4 = fresh();
    var mᴛ9 = m;
    (pm.ValueSlot, mᴛ9["k"]) = (evalᴛ4, 15);
    fmt.Println("pointer", old, m);
    var s = slice<map<@string, nint>>([new map<@string, nint>{["k"] = 1}, new map<@string, nint>{["k"] = 3}]);
    old = s[0];
    var evalᴛ5 = fresh();
    var mᴛ10 = s[0];
    (s[0], mᴛ10["k"], s[1]["k"]) = (evalᴛ5, 10, 16);
    fmt.Println("element", old, s);
    var (x, y) = (new map<@string, nint>{["k"] = 1}, new map<@string, nint>{["k"] = 2});
    var mᴛ11 = x;
    var mᴛ12 = y;
    (x, y, mᴛ11["k"], mᴛ12["k"]) = (y, x, 10, 20);
    fmt.Println("swap", x, y);
    old = m;
    for (nint i = 0; i < 2; ) {
        var evalᴛ6 = fresh();
        var mᴛ13 = m;
        (i, m, mᴛ13["k"]) = (i + 1, evalᴛ6, 20 + i);
    }
    fmt.Println("for", old, m);
    old = m;
    var evalᴛ7 = fresh();
    var mᴛ14 = m;
    (m, mᴛ14["k"]) = (evalᴛ7, 17); if (m["k"] == 2) {
        fmt.Println("if", old, m);
    }
    var (ᴛ15, ᴛ16) = replaced<@string, nint, table>(new table(new map<@string, nint>{["k"] = 1}), new table(new map<@string, nint>{["k"] = 2}), (@string)"k", 10);
    fmt.Println(ᴛ15, ᴛ16);
    defer([GoFunc("maps.func1")] () => {
        fmt.Println("nil map", recover(), len(Ꮡm.ValueSlot));
    }, ref ᒐ);
    m = default;
    var evalᴛ8 = fresh();
    var mᴛ15 = m;
    (m, mᴛ15["k"]) = (evalᴛ8, 10);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
