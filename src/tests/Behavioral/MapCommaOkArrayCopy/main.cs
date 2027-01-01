namespace go;

using fmt = fmt_package;
using maps = maps_package;
using reflect = reflect_package;
using sort = sort_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;
using iter = iter_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct row /*[2]nint*/;

/*[2]*/ partial struct table /*map[@string, array<nint>]*/;

partial struct holder {
    internal @string name;
    internal array<nint> cells = new(2);
    internal ж<holder> next;
}

partial struct deep {
    internal holder h;
    internal array<array<nint>> grid = new(2, () => new(2));
}

partial struct cache<K, V> {
    internal map<K, V> items;
}

internal static (V, bool) get<K, V>(this ref cache<K, V> c, K k) {
    var (v, ok) = c.items[k, builtin.GoZero<V>, ꟷ].ΔCopy();
    return (v, ok);
}

internal static (/*[2]*/ array<nint> v, bool ok) lookup(map<@string, array<nint>> m, @string k) {
    array<nint> v = new(2);
    bool ok = default;

    (var vᴛ1, ok) = m[k, () => new array<nint>(2), ꟷ];
    v.Assign(vᴛ1);
    return (v, ok);
}

internal static (V v, bool ok) find<V, Vᴀ>(map<@string, V> m, @string k)
    where Vᴀ : IGoArrayDims
{
    V v = GoArrayZero.Of<V, Vᴀ>();
    bool ok = default;

    (v, ok) = m[k, () => GoArrayZero.Of<V, Vᴀ>(), ꟷ].ΔCopy();
    return (v, ok);
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal static V core<M, V>(M m, @string k)
    where M : /* ~map[string]V */ IMap<@string, V>, ISupportMake<M>, new()
{
    var (v, ok) = m[k, builtin.GoZero<V>, ꟷ].ΔCopy();
    if (!ok) {
        throw panic("missing");
    }
    return v;
}

internal static void bump(ref array<nint> a) { a[0] += 100; }

internal static map<@string, array<nint>> global = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["g"] = array<nint>([1, 2])}, 2);
internal static (array<nint>, bool) tupleᴛ1ʗ = global["g", () => new array<nint>(2), ꟷ].ΔCopy();
internal static array<nint> fromGlobal = tupleᴛ1ʗ.Item1;
internal static bool globalOk = tupleᴛ1ʗ.Item2;

internal static map<@string, array<nint>> fresh() { return GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2]), ["b"] = array<nint>([3, 4])}, 2); }

internal static partial void forms() {
    var m = fresh();
    var (v, ok) = m["a", () => new array<nint>(2), ꟷ].ΔCopy();
    v[0] = 9;
    fmt.Println("define:", m.OrTypedNil(2L), v, ok);

    var (w, found) = m["a", () => new array<nint>(2), ꟷ].ΔCopy();
    w[1] = 8;
    fmt.Println("var:", m.OrTypedNil(2L), w, found);

    {
        var (x, okΔ1) = m["b", () => new array<nint>(2), ꟷ].ΔCopy(); if (okΔ1) {
            x[0] = 7;
            fmt.Println("if:", m.OrTypedNil(2L), x);
        }
    }

    {
        var (x, okΔ2) = m["b", () => new array<nint>(2), ꟷ].ΔCopy();
        switch (ᐧ) {
        case {} when okΔ2: {
            x[1] = 6;
            fmt.Println("switch:", m.OrTypedNil(2L), x);
            break;
        }}
    }

    for (var (x, okΔ3) = m["a", () => new array<nint>(2), ꟷ].ΔCopy(); okΔ3; ) {
        x[0]++;
        fmt.Println("for:", m.OrTypedNil(2L), x);
        array<nint> xᴛ1;
        (xᴛ1, okΔ3) = m["none", () => new array<nint>(2), ꟷ]; x.Assign(xᴛ1);
    }

    array<nint> y = new(2);
    var view = y[..];
    (var yᴛ1, ok) = m["a", () => new array<nint>(2), ꟷ];
    y.Assign(yᴛ1);
    y[0] = 5;
    fmt.Println("assign:", m.OrTypedNil(2L), y, view, ok);

    var s = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)), 2);
    ref var sᴛ1 = ref s[1];
    (var sᴛ2, ok) = m["b", () => new array<nint>(2), ꟷ];
    sᴛ1.Assign(sᴛ2);
    s[1][0] = 4;
    fmt.Println("element:", m.OrTypedNil(2L), s.OrTypedNil(2L), ok);

    holder h = new();
    ref var hᴛ1 = ref h.cells;
    (var hᴛ2, ok) = m["b", () => new array<nint>(2), ꟷ];
    hᴛ1.Assign(hᴛ2);
    h.cells[1] = 3;
    fmt.Println("field:", m.OrTypedNil(2L), h.cells, ok);

    var (p, _) = m["a", () => new array<nint>(2), ꟷ].ΔCopy();
    bump(ref p);
    fmt.Println("pointer:", m.OrTypedNil(2L), p);

    ref var z = ref heap<array<nint>>(out var Ꮡz);
    (z, _) = m["a", () => new array<nint>(2), ꟷ].ΔCopy();
    [GoFunc("forms.func1")] void add() {
        Ꮡz.Value[1] += 50;
    }
    add();
    fmt.Println("closure:", m.OrTypedNil(2L), z);

    (var old, ok) = m["a", () => new array<nint>(2), ꟷ].ΔCopy();
    m["a"] = array<nint>([70, 71]);
    fmt.Println("kept:", m.OrTypedNil(2L), old, ok);

    (var k, ok) = m["b", () => new array<nint>(2), ꟷ].ΔCopy();
    var n = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["copy"] = k.Clone()}, 2);
    k[0] = 60;
    fmt.Println("stored:", m.OrTypedNil(2L), n.OrTypedNil(2L), k, ok);

    (_, ok) = m["b", () => new array<nint>(2), ꟷ];
    fmt.Println("presence:", ok);

    fromGlobal[0] = 11;
    fmt.Println("package:", global.OrTypedNil(2L), fromGlobal, globalOk);
}

internal static void chain() {
    var next = new map<@string, @string>{["a"] = "b", ["b"] = "c"};
    var m = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2]), ["b"] = array<nint>([3, 4]), ["c"] = array<nint>([5, 6])}, 2);
    nint sum = 0;
    @string k = "a";
    for (var (v, ok) = m[k, () => new array<nint>(2), ꟷ].ΔCopy(); ok; ) {
        v[0] *= 10;
        sum += v[0] + v[1];
        k = next[k];
        array<nint> vᴛ1;
        (vᴛ1, ok) = m[k, () => new array<nint>(2), ꟷ]; v.Assign(vᴛ1);
    }
    fmt.Println("chain:", m.OrTypedNil(2L), sum);

    var hs = new map<@string, holder>{["a"] = new(cells: array<nint>([1, 2])), ["b"] = new(cells: array<nint>([3, 4]))};
    k = "a";
    for (var (h, ok) = hs[k, ꟷ].ΔCopy(); ok; ) {
        h.cells[1] = 0;
        k = next[k];
        holder hᴛ1;
        (hᴛ1, ok) = hs[k, ꟷ]; h.AssignFrom(hᴛ1);
    }
    fmt.Println("chain of structs:", hs["a"].cells, hs["b"].cells);
}

internal static partial void literals() {
    var m = fresh();
    var mʗ1 = m;
    [GoFunc("literals.func1")] [return: GoSigDims("func()([2],)")] (array<nint>, bool) read(@string k) {
        var (v, okΔ1) = mʗ1[k, () => new array<nint>(2), ꟷ].ΔCopy();
        v[0]++;
        return (v.Clone(), okΔ1);
    }
    var (a, _) = read("a");
    var (b, ok) = read("a");
    fmt.Println("literal:", m.OrTypedNil(2L), a, b, ok);

    var done = new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 2 }));
    var doneʗ1 = done;
    var mʗ2 = m;
    goǃ([GoFunc("literals.func2")] () => {
        ref var v = ref heap<array<nint>>(out var Ꮡv);
        (v, var okΔ2) = mʗ2["b", () => new array<nint>(2), ꟷ].ΔCopy();
        if (okΔ2) {
            v[1] = 40;
        }
        doneʗ1.ᐸꟷ(v.Clone());
    });
    fmt.Println("goroutine:", ᐸꟷ(done), m.OrTypedNil(2L));

    var mʗ3 = m;
    func([GoFunc("literals.func3")] () => { GoFrame ᒐ = default; try {
        var mʗ4 = mʗ3;
        defer([GoFunc("literals.func3.1")] () => {
            ref var v = ref heap<array<nint>>(out var Ꮡv);
            (v, var okΔ3) = mʗ4["b", () => new array<nint>(2), ꟷ].ΔCopy(); if (okΔ3) {
                v[0] = 30;
            }
        }, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("deferred:", m.OrTypedNil(2L));

    ref var each = ref heap<Funcꓸꓸꓸ<@string, nint>>(out var Ꮡeach);
    var mʗ5 = m;
    each = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literals.func4")] (params ꓸꓸꓸstring ksʗp) => {
        var ks = ksʗp.slice();
        if (len(ks) == 0) {
            return 0;
        }
        var (v, _) = mʗ5[ks[0], () => new array<nint>(2), ꟷ].ΔCopy();
        v[0] += 1000;
        return v[0] + Ꮡeach.ValueSlot(ks[1..].ꓸꓸꓸ);
    };
    fmt.Println("recursive:", each("a", "b", "a"), m.OrTypedNil(2L));
}

internal static void received() {
    var c = new channel<array<nint>>(4, ChanCargo.Of(null, new nint[] { 2 }));
    var x = array<nint>([1, 2]);
    c.ᐸꟷ(x.Clone());
    c.ᐸꟷ(x.Clone());
    x[0] = 7;
    var (a, ok) = ᐸꟷ(c, ꟷ);
    a[1] = 8;
    var (b, _) = ᐸꟷ(c, ꟷ);
    fmt.Println("receive:", x, a, b, ok);

    c.ᐸꟷ(b.Clone());
    c.ᐸꟷ(b.Clone());
    var (v, okΔ1) = ᐸꟷ(c, ꟷ); if (okΔ1) {
        v[0] = 9;
    }
    (var bᴛ1, ok) = ᐸꟷ(c, ꟷ);
    b.Assign(bᴛ1);
    fmt.Println("receive into a variable:", b, ok);

    var m = fresh();
    c.ᐸꟷ(m["a", () => new array<nint>(2)].Clone());
    var (d, _) = ᐸꟷ(c, ꟷ);
    d[0] = 6;
    close(c);
    (var e, ok) = ᐸꟷ(c, ꟷ);
    e[1] = 5;
    var (g, _) = ᐸꟷ(c, ꟷ);
    fmt.Println("receive from a map, then closed:", m.OrTypedNil(2L), d, e, g, ok);

    var hc = new channel<holder>(2);
    var h = new holder(cells: array<nint>([1, 2]));
    hc.ᐸꟷ(h.ΔClone());
    hc.ᐸꟷ(h.ΔClone());
    var (h1, _) = ᐸꟷ(hc, ꟷ);
    h1.cells[0] = 4;
    var (h2, _) = ᐸꟷ(hc, ꟷ);
    fmt.Println("receive a struct:", h.cells, h1.cells, h2.cells);
}

internal static void asserted() {
    any i = array<nint>([1, 2]);
    var (a, ok) = i._<array<nint>>(ᐧ, 2);
    a[0] = 9;

    var (b, _) = i._<array<nint>>(ᐧ, 2);
    b[1] = 8;
    fmt.Println("assert:", i, a.Clone(), b.Clone(), ok);

    {
        var (v, okΔ1) = i._<array<nint>>(ᐧ, 2); if (okΔ1) {
            v[0] = 7;
        }
    }
    for (var (v, okΔ2) = i._<array<nint>>(ᐧ, 2); okΔ2; ) {
        v[0] = 6;
        array<nint> vᴛ1;
        (vᴛ1, okΔ2) = ((any)default)._<array<nint>>(ᐧ, 2); v.Assign(vᴛ1);
    }
    array<nint> c = new(2);
    (var cᴛ1, ok) = i._<array<nint>>(ᐧ, 2);
    c.Assign(cᴛ1);
    c[0] = 5;
    fmt.Println("assert in if, for and assign:", i, c.Clone(), ok);

    i = new holder(cells: array<nint>([1, 2]));
    var (h, _) = i._<holder>(ᐧ);
    h.cells[0] = 4;
    var (again, _) = i._<holder>(ᐧ);
    fmt.Println("assert a struct:", again.cells, h.cells);

    var m = new map<@string, any>{["k"] = array<nint>([1, 2])};
    var (d, _) = m["k"]._<array<nint>>(ᐧ, 2);
    d[0] = 3;
    switch (m["k"].type()) {
    case array<nint> v when v.Length == 2: {
        v = v.Clone();
        v[1] = 2000;
        break;
    }}
    fmt.Println("assert out of a map:", m, d.Clone());
}

internal static void values() {
    var r = GoReflect.WithMapElemDims(new map<nint, row>{[1] = new nint[]{1, 2}.array()}, 2);
    var (a, ok) = r[1, ꟷ].ΔCopy();
    a[0] = 9;
    fmt.Println("named array:", r, a, ok);

    var t = new table(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])});
    (var b, ok) = t["a", () => new array<nint>(2), ꟷ].ΔCopy();
    b[0] = 9;
    fmt.Println("named map:", t, b, ok);

    var g = GoReflect.WithMapElemDims(new map<nint, array<array<nint>>>{[1] = new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array()}, 2, 2);
    (var c, ok) = g[1, () => new array<array<nint>>(2, () => new(2)), ꟷ].ΔCopy();
    c[1][0] = 9;
    var inner = c[0].Clone();
    inner[0] = 8;
    fmt.Println("nested array:", g.OrTypedNil(2L, 2L), c, inner, ok);

    var tail = Ꮡ(new holder(name: "tail"));
    var hs = new map<nint, holder>{[1] = new("h", array<nint>([1, 2]), tail)};
    (var d, ok) = hs[1, ꟷ].ΔCopy();
    d.cells[0] = 9;
    d.name = "changed";
    d.next.name = "shared";
    fmt.Println("struct:", hs[1].cells, hs[1].name, hs[1].next.name, d.cells, d.name, d.next == tail, ok);

    var ds = new map<nint, deep>{[1] = new(new holder(cells: array<nint>([1, 2])), new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array())};
    var (e, okΔ1) = ds[1, ꟷ].ΔCopy(); if (okΔ1) {
        e.h.cells[0] = 9;
        e.grid[1][1] = 9;
        fmt.Println("struct in struct:", ds[1].h.cells, ds[1].grid, e.h.cells, e.grid);
    }

    var mm = GoReflect.WithMapElemDims(new map<@string, map<@string, array<nint>>>{["x"] = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2)}, 2);
    (var f, ok) = mm["x"]["a", () => new array<nint>(2), ꟷ].ΔCopy();
    f[0] = 9;
    fmt.Println("map of maps:", mm.OrTypedNil(2L), f, ok);

    var (inΔ1, okΔ2) = mm["x", ꟷ]; if (okΔ2) {
        inΔ1["b"] = array<nint>([5, 6]);
        var (i, okΔ3) = inΔ1["a", () => new array<nint>(2), ꟷ].ΔCopy();
        i[1] = 9;
        fmt.Println("inner map is shared:", mm.OrTypedNil(2L), i, okΔ3);
    }

    var sl = new map<@string, slice<nint>>{["s"] = [1, 2]};
    (var j, ok) = sl["s", ꟷ];
    j[0] = 9;
    fmt.Println("slice is shared:", sl, ok);

    var pa = GoReflect.WithMapElemDims(new map<@string, ж<array<nint>>>{["p"] = Ꮡ(array<nint>([1, 2]))}, 2);
    (var q, ok) = pa["p", ꟷ];
    q.Value[0] = 9;
    fmt.Println("array pointer is shared:", pa["p"].Value, ok);

    var @in = new map<@string, any>{["i"] = array<nint>([1, 2])};
    (var u, ok) = @in["i"]._<array<nint>>(ᐧ, 2);
    u[0] = 9;
    fmt.Println("in an interface:", @in, u.Clone(), ok);
}

internal static void misses() {
    var m = fresh();
    var (v, ok) = m["none", () => new array<nint>(2), ꟷ].ΔCopy();
    v[0] = 9;
    var (w, _) = m["none", () => new array<nint>(2), ꟷ].ΔCopy();
    fmt.Println("miss:", v, w, ok, len(m));

    var hs = new map<nint, holder>{};
    (var h, ok) = hs[1, ꟷ].ΔCopy();
    h.cells[1] = 9;
    var (again, _) = hs[1, ꟷ].ΔCopy();
    fmt.Println("miss struct:", h.cells, again.cells, ok, len(hs));

    map<@string, array<array<nint>>> none = default;
    (var n, ok) = none["x", () => new array<array<nint>>(2, () => new(2)), ꟷ].ΔCopy();
    n[1][1] = 9;
    var (o, _) = none["x", () => new array<array<nint>>(2, () => new(2)), ꟷ].ΔCopy();
    fmt.Println("nil map:", n, o, ok);
}

internal static void functions() {
    var m = fresh();
    var (a, ok) = lookup(m, "a");
    a[0] = 9;
    fmt.Println("named results:", m.OrTypedNil(2L), a, ok);

    (var b, ok) = find<array<nint>, ᴀ2>(m, "a");
    b[0] = 8;
    fmt.Println("generic named results:", m.OrTypedNil(2L), b, ok);

    var c = core<table, array<nint>>(new table(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}), "a");
    c[0] = 7;
    var t = new table(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])});
    var d = core<table, array<nint>>(t, "a");
    d[1] = 6;
    fmt.Println("generic over the map:", t, c, d);

    var cc = Ꮡ(new cache<@string, array<nint>>(m));
    (var e, ok) = cc.get((@string)"b");
    e[0] = 5;
    fmt.Println("generic type:", m.OrTypedNil(2L), e, ok);

    var hc = Ꮡ(new cache<@string, holder>(new map<@string, holder>{["h"] = new(cells: array<nint>([1, 2]))}));
    (var f, ok) = hc.get((@string)"h");
    f.cells[0] = 4;
    fmt.Println("generic type over a struct:", hc.items["h"].cells, f.cells, ok);
}

internal static partial void others() {
    ref var s = ref heap(new Δsync.Map(), out var Ꮡs);
    Ꮡs.Store("a", array<nint>([1, 2]));
    var (v, ok) = Ꮡs.Load("a");
    var a = v._<array<nint>>(2);
    a[0] = 9;
    var (again, _) = Ꮡs.Load("a");
    fmt.Println("sync.Map:", again, a.Clone(), ok);

    var (first, loaded) = Ꮡs.LoadOrStore("a", array<nint>([5, 5]));
    var b = first._<array<nint>>(2);
    b[1] = 9;
    (again, _) = Ꮡs.Load("a");
    fmt.Println("sync.Map LoadOrStore:", again, b.Clone(), loaded);

    var m = fresh();
    foreach (var (_, vᴛ1) in m) {
        var xΔ1 = vᴛ1.Clone();

        xΔ1[0] = 99;
    }
    @string k = default;
    array<nint> x = new(2);
    foreach (var (kᴛ1, vᴛ2) in m) {
        k = kᴛ1;
        x.Assign(vᴛ2);

        x[1] = len(k) + 50;
    }
    // for _, x := range maps.All(m)
    var seqᴛ1 = maps.All<map<@string, array<nint>>, @string, array<nint>>(m);
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("others-range1")] (@string _Δp0, [GoArrayDims(2)] array<nint> xΔ2) => {
        xΔ2 = xΔ2.Clone();
        rangeᴛ1.Enter();
        xΔ2[0] = 98;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    // for x := range maps.Values(m)
    var seqᴛ2 = maps.Values<map<@string, array<nint>>, @string, array<nint>>(m);
    var rangeᴛ2 = new golib.RangeFuncState();
    seqᴛ2([GoFunc("others-range2")] ([GoArrayDims(2)] array<nint> xΔ3) => {
        xΔ3 = xΔ3.Clone();
        rangeᴛ2.Enter();
        xΔ3[0] = 97;
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();
    fmt.Println("range:", m.OrTypedNil(2L), x[1]);

    var c = maps.Clone<map<@string, array<nint>>, @string, array<nint>>(m);
    var (y, _) = c["a", () => new array<nint>(2), ꟷ].ΔCopy();
    y[0] = 96;
    c["b"] = array<nint>([0, 0]);
    slice<@string> keys = default;
    foreach (var (kΔ1, _) in c) {
        keys = append(keys, kΔ1);
    }
    sort.Strings(keys);
    fmt.Println("maps.Clone:", m.OrTypedNil(2L), c.OrTypedNil(2L), y, keys);

    var rv = reflect.ValueOf(m.OrTypedNil(2L));
    var i = rv.MapIndex(reflect.ValueOf("a")).Interface()._<array<nint>>(2);
    i[0] = 95;
    fmt.Println("reflect:", m.OrTypedNil(2L), i);

    var it = rv.MapRange();
    while (it.Next()) {
        var z = it.Value().Interface()._<array<nint>>(2);
        z[0] = 94;
    }
    fmt.Println("reflect range:", m.OrTypedNil(2L));

    var before = m["a", () => new array<nint>(2)].Clone();
    delete(m, "a"u8);
    before[0] = 93;
    (var gone, ok) = m["a", () => new array<nint>(2), ꟷ].ΔCopy();
    fmt.Println("deleted:", m.OrTypedNil(2L), before, gone, ok);
}

internal static void main() {
    forms();
    chain();
    literals();
    received();
    asserted();
    values();
    misses();
    functions();
    others();
}

} // end main_package
