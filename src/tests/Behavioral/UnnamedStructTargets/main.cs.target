namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct pair {
    internal nint k, v;
}

internal partial struct make1_R0 /*dyn*/ {
    internal nint k, v;
}

internal static ж<make1_R0> make1() { return Ꮡ(new make1_R0()); }

internal partial struct main_w /*dyn*/ {
    internal ж<outer_in> @in;
}

internal static void main() {
    var xs = slice<nint>([4, 5, 6]);
    var h = Ꮡ(new make1_R0());
    foreach (var (iᴛ1, vᴛ1) in range(xs)) {
        h.Value.k = iᴛ1;
        h.Value.v = vᴛ1;

    }
    fmt.Println((~h).k, (~h).v);
    foreach (var iᴛ2 in range(len(xs))) {
        h.Value.k = iᴛ2;
    }
    foreach (var (_, vᴛ2) in range(xs)) {
        h.Value.v = vᴛ2;

        fmt.Println(h.Value);
    }
    var n = Ꮡ(new pair());
    foreach (var (iᴛ3, vᴛ3) in range(xs)) {
        n.k = iᴛ3;
        n.v = vᴛ3;

    }
    fmt.Println(n.Value);
    var g = make1();
    foreach (var (kᴛ1, vᴛ4) in new map<nint, nint>{[7] = 8}) {
        g.Value.k = kᴛ1;
        g.Value.v = vᴛ4;

    }
    fmt.Println(g.Value);
    (h.Value.k, h.Value.v) = (1, 2);
    h.Value.k = 5;
    h.Value.k++;
    h.Value.v += 3;
    fmt.Println(h.Value);
    var ch = new channel<nint>(2);
    ch.ᐸꟷ(3);
    ch.ᐸꟷ(4);
    close(ch);
    bool ok = default;
    foreach (var iᴛ4 in ch) {
        h.Value.k = iᴛ4;
        fmt.Println((~h).k);
    }
    (h.Value.v, ok) = ᐸꟷ(ch, ꟷ);
    fmt.Println(h.Value, ok);
    foreach (var iᴛ5 in range(4)) {
        h.Value.k = iᴛ5;
    }
    fmt.Println((~h).k);
    var chᴛ1 = ch;
    switch (builtin.trySelect(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out h.Value.k): {
        break;
    }
    default: {
        break;
    }}
    fmt.Println((~h).k);
    main_w w = default;
    w.@in = Ꮡ(new outer_in());
    foreach (var (iᴛ6, vᴛ5) in range(xs)) {
        w.@in.Value.a = iᴛ6;
        w.@in.Value.b = vᴛ5;

    }
    fmt.Println(w.@in.Value);
    var arr = array<ж<outer_in>>([Ꮡ(new outer_in()), Ꮡ(new outer_in())]);
    foreach (var (iᴛ7, vᴛ6) in range(xs)) {
        arr[1].Value.a = iᴛ7;
        arr[1].Value.b = vᴛ6;

    }
    fmt.Println(arr[1].Value);
    (h.Value.k, h.Value.v) = two();
    fmt.Println(h.Value);

    nested();
    untouchedIndex();
}

internal static (nint, nint) two() { return (11, 12); }

partial struct outer_in /*dyn*/ {
    internal nint a, b;
}

partial struct outer {
    internal ж<outer_in> @in;
    internal array<nint> arr = new(3);
    internal map<@string, nint> m;
    internal error err;
}

internal partial struct nested_o_pair /*dyn*/ {
    internal array<nint> x = new(2);
    internal array<nint> y = new(2);
}

internal partial struct nested_o /*dyn*/ {
    internal ж<outer_in> @in;
    internal array<nint> arr = new(3);
    internal slice<nint> s;
    internal map<@string, nint> m;
    internal any e;
    internal nested_o_pair pair;
}

internal partial struct nested_ok /*dyn*/ {
    internal bool v;
}

internal partial struct nested_r /*dyn*/ {
    internal bool ok;
}

internal static void nested() {
    var xs = slice<nint>([4, 5, 6]);
    var o = Ꮡ(new nested_o(@in: Ꮡ(new outer_in()), s: new slice<nint>(3), m: new map<@string, nint>{}));
    foreach (var (iᴛ1, vᴛ1) in range(xs)) {
        o.Value.@in.Value.a = iᴛ1;
        o.Value.@in.Value.b = vᴛ1;

    }
    foreach (var (iᴛ2, vᴛ2) in range(xs)) {
        o.Value.arr[1] = iᴛ2;
        o.Value.arr[2] = vᴛ2;

    }
    foreach (var (iᴛ3, vᴛ3) in range(xs)) {
        o.Value.s[0] = iᴛ3;
        o.Value.s[1] = vᴛ3;

    }
    foreach (var iᴛ4 in range(9)) {
        o.Value.@in.Value.a = iᴛ4;
    }
    foreach (var (iᴛ5, vᴛ4) in range(xs)) {
        o.Value.m["a"] = iᴛ5;
        o.Value.m["b"] = vᴛ4;

    }
    foreach (var (_, vᴛ5) in range(xs)) {
        o.Value.e = vᴛ5;

    }
    fmt.Println((~o).@in.Value, (~o).arr.Clone(), (~o).s, (~o).m, (~o).e);
    foreach (var (_, vᴛ6) in range(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2))) {
        o.Value.pair.y.Assign(vᴛ6);

    }
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var (iᴛ6, vᴛ7) in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("nested.func1")] (Func<nint, nint, bool> y) => {
        _ = y(1, 2) && y(3, 4);
    }, loopᴛ1)) {
        o.Value.pair.x[0] = iᴛ6;
        o.Value.pair.x[1] = vᴛ7;
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    fmt.Println((~o).pair);
    var ch = new channel<nint>(8);
    foreach (var i in range(8)) {
        ch.ᐸꟷ(i);
    }
    ref var ok = ref heap(new nested_ok(), out var Ꮡok);
    var q = Ꮡok;
    var r = Ꮡ(new nested_r());
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out o.Value.@in.Value.a, out q.Value.v): {
        break;
    }}
    var chᴛ2 = ch;
    switch (select(ᐸꟷ(chᴛ2, ꓸꓸꓸ))) {
    case 0 when chᴛ2.ꟷᐳ(out o.Value.arr[0], out r.Value.ok): {
        break;
    }}
    var chᴛ3 = ch;
    switch (select(ᐸꟷ(chᴛ3, ꓸꓸꓸ))) {
    case 0 when chᴛ3.ꟷᐳ(out o.Value.s[2], out r.Value.ok): {
        break;
    }}
    var chᴛ4 = ch;
    switch (select(ᐸꟷ(chᴛ4, ꓸꓸꓸ))) {
    case 0 when chᴛ4.ꟷᐳ(out var oᴛ1, out r.Value.ok): {
        o.Value.m["z"] = oᴛ1;
        break;
    }}
    var chᴛ5 = ch;
    switch (select(ᐸꟷ(chᴛ5, ꓸꓸꓸ))) {
    case 0 when chᴛ5.ꟷᐳ(out var oᴛ2): {
        o.Value.e = oᴛ2;
        break;
    }}
    var chᴛ6 = ch;
    switch (select(ᐸꟷ(chᴛ6, ꓸꓸꓸ))) {
    case 0 when chᴛ6.ꟷᐳ(out o.Value.pair.x[1]): {
        break;
    }}
    fmt.Println((~o).@in.Value, (~o).arr.Clone(), (~o).s, (~o).m, (~o).e, (~o).pair.ΔClone(), ok, r.Value);
    var arrs = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 2 }));
    arrs.ᐸꟷ(array<nint>([8, 9]));
    var arrsᴛ1 = arrs;
    switch (select(ᐸꟷ(arrsᴛ1, ꓸꓸꓸ))) {
    case 0 when arrsᴛ1.ꟷᐳ(out var oᴛ3): {
        o.Value.pair.y.Assign(oᴛ3);
        break;
    }}
    var n = Ꮡ(new outer(@in: (~o).@in));
    foreach (var (iᴛ7, vᴛ8) in range(xs)) {
        n.@in.Value.a = iᴛ7;
        n.arr[2] = vᴛ8;

    }
    var chᴛ7 = ch;
    switch (select(ᐸꟷ(chᴛ7, ꓸꓸꓸ))) {
    case 0 when chᴛ7.ꟷᐳ(out n.@in.Value.b): {
        break;
    }}
    fmt.Println((~o).pair, n.@in.Value, n.arr);
}

internal static void untouchedIndex() {
    var s = new slice<nint>(2);
    nint n = 0;
    var (ᴛ1, ᴛ2) = two();
    (s[@new<nint>().Value], n) = (ᴛ1, ᴛ2);
    fmt.Println(s, n);
}

} // end main_package
