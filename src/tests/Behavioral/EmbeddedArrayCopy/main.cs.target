namespace go;

using fmt = fmt_package;
using lib = EmbeddedArrayCopy.lib_package;
using other = EmbeddedArrayCopy.other_package;
using EmbeddedArrayCopy;

partial class main_package {

partial struct emb {
    /*embed*/ public EmbeddedArrayCopy.lib_package.Inner Inner;
    public nint N;
}

partial struct emb2 {
    /*embed*/ public EmbeddedArrayCopy.lib_package.Inner Inner;
    public nint N;
}

partial struct pair /*[2]nint*/;

partial struct tagged {
    /*embed*/ internal pair pair;
    public @string Tag;
}

partial struct outer {
    /*embed*/ public EmbeddedArrayCopy.lib_package.Emb Emb;
}

internal static lib.Emb fresh() {
    return new lib.Emb(Inner: new lib.Inner(V: array<nint>([1, 2])), N: 1);
}

internal static nint bump(emb e) {
    e = e.ΔClone();

    e.V[0] = 100;
    return e.V[0];
}

internal static emb keep(emb e) {
    e = e.ΔClone();

    return e.ΔClone();
}

internal static void main() {
    var le = fresh();

    var c = le.ΔClone();
    (c.V[0], c.N) = (9, 9);
    fmt.Println("assign:", le.V.Clone(), le.N, c.V.Clone(), c.N);

    var e = ((emb)le).ΔClone();
    (e.V[0], e.N) = (8, 8);
    fmt.Println("local from foreign:", le.V.Clone(), le.N, e.V.Clone(), e.N);

    var eb = ((lib.Emb)e).ΔClone();
    (eb.V[1], eb.N) = (7, 7);
    fmt.Println("foreign from local:", e.V.Clone(), e.N, eb.V.Clone(), eb.N);

    var e2 = ((emb2)e).ΔClone();
    (e2.Inner.V[0], e2.N) = (6, 6);
    fmt.Println("local from local:", e.V.Clone(), e.N, e2.V.Clone(), e2.N);

    var oe = otherꓸEmb(le).ΔClone();
    (oe.V[1], oe.N) = (5, 5);
    fmt.Println("foreign from foreign:", le.V.Clone(), le.N, oe.V.Clone(), oe.N);

    nint got = bump(e);
    fmt.Println("parameter:", e.V.Clone(), got);

    var k = keep(e);
    k.V[1] = 44;
    fmt.Println("return:", e.V.Clone(), k.V.Clone());

    var list = slice<lib.Emb>([le.ΔClone(), le.ΔClone()]);
    foreach (var (_, vᴛ1) in range(list)) {
        var x = vᴛ1.ΔClone();

        x.V[0] = 33;
    }
    var first = list[0].ΔClone();
    first.V[1] = 22;
    fmt.Println("range and element:", list[0].V.Clone(), list[1].V.Clone(), first.V.Clone());

    var t = new tagged(pair: new pair(new nint[]{1, 2}.array()), Tag: "t");
    var t2 = t.ΔClone();
    t2.pair[0] = 11;
    fmt.Println("embedded array:", t.pair.Clone(), t2.pair.Clone());

    var o = new outer(Emb: le.ΔClone());
    var o2 = o.ΔClone();
    o2.V[0] = 77;
    fmt.Println("two levels:", o.V.Clone(), o2.V.Clone(), le.V.Clone());
}

} // end main_package
