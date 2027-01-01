global using blank = object;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct pair /*[2]nint*/;

internal static nint Show(this pair p) {
    p = p.Clone();

    return p[0];
}

partial struct cell {
    public nint N;
    public array<nint> A = new(2);
}

internal static nint Show(this cell c) {
    c = c.ΔClone();

    return c.A[0];
}

partial struct outer {
    /*embed*/ internal cell cell;
}

partial struct box<E> {
    public array<E> A = new(2);
}

partial interface Shower {
    nint Show();
}

internal static any Snap(this ref cell c) { return (any)(c.ΔClone()); }

internal static void put(this ref cell c, nint x) { c.A[0] = x; }

internal static partial Shower named<T>(T xʗp, Action<ж<T>> change)
    where T : Shower
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    var r = ((Shower)x.ΔCopy());
    change(Ꮡx);
    return r;
}

internal partial interface literal_type /*dyn*/ :
    Shower
{
    new nint Show();
}

internal static partial any literal<T>(T xʗp, Action<ж<T>> change)
    where T : Shower
{
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    var r = (literal_type)(((any)(x.ΔCopy()).OrTypedNilOf())?._<literal_type>());
    change(Ꮡx);
    return r;
}

internal static partial any empty<T>(T xʗp, Action<ж<T>> change) {
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    var r = (any)((x.ΔCopy()).OrTypedNilOf());
    change(Ꮡx);
    return r;
}

internal static any element<T>(slice<T> xs, T x)
    where T : Shower
{
    var r = ((Shower)xs[0].ΔCopy());
    assign(ref xs[0], x);
    return r;
}

internal static partial any pointee<T>(ж<T> Ꮡp, Action<ж<T>> change)
    where T : Shower
{
    ref var p = ref Ꮡp.DerefOrNull();

    var r = ((Shower)p.ΔCopy());
    change(Ꮡp);
    return r;
}

internal static any arrayOf<T>(/*[2]*/ array<T> x, T y) {
    x = x.Clone();

    var r = (any)(x.Clone());
    x[0] = y.ΔCopy();
    return r;
}

internal static any boxed<T>(box<T> b, T y) {
    b = b.ΔClone();

    var r = (any)(b.ΔClone());
    b.A[0] = y.ΔCopy();
    return r;
}

internal static any moved<T>(T x) {
    x = x.ΔCopy();

    var y = x;
    return (any)((y).OrTypedNilOf());
}

internal partial interface shared_P<T> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    void put(nint _);
}

internal partial interface shared_R0 /*dyn*/ {
    void put(nint _);
}

internal static shared_R0 shared<T, PΔshared_P>(ж<T> p)
    /* where P : shared_P<T> (erased: P renders as ж<T>) */
    where PΔshared_P : struct, shared_PΔshape<ж<T>, T>
{
    return (shared_R0)(((any)(p).OrTypedNilOf())?._<shared_R0>());
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string textˢ = "text"u8;

internal partial struct main_u /*dyn*/ {
    /*embed*/ internal cell cell;
}

internal static void main() {
    ref var p = ref heap<pair>(out var Ꮡp);
    p = new pair(new nint[]{1, 2}.array());
    ref var c = ref heap<cell>(out var Ꮡc);
    c = new cell(1, array<nint>([2, 3]));
    var plain = array<nint>([5, 6]);
    var a = (any)(p.Clone());
    var b = (any)(c.ΔClone());
    var d = (literal_type)(p.Clone());
    var e = (literal_type)(c.ΔClone());
    var f = (literal_type)((new outer(c.ΔClone())).cell.ΔClone());
    var g = (any)((any)(plain.Clone()));
    var h = slice<any>([(any)(plain.Clone()), (any)(c.A.Clone())]);
    var m = new map<any, @string>{[(any)(plain.Clone())] = "plain"};
    var (i, j) = ((any)p.Clone(), (blank)c.ΔClone());
    (p[0], c.A[0], plain[0]) = (100, 200, 300);
    fmt.Println(a, b, d, e, f, g, h, m, i, j);
    fmt.Println(AreEqual(a, (any)(new pair(new nint[]{1, 2}.array()))), d.Show(), e.Show(), m[array<nint>([5, 6])]);

    var s = Ꮡ(new cell(1, array<nint>([2, 3])));
    var old = s.Snap();
    (s.N, s.A[0]) = (9, 100);
    fmt.Println(old, s.Value.ΔClone());

    var rows = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    slice<any> @out = default;
    foreach (var k in range(len(rows))) {
        @out = append(@out, (any)(rows[k].Clone()));
    }
    rows[0][0] = 100;
    var ch = new channel<any>(1);
    ch.ᐸꟷ((any)(rows[1].Clone()));
    rows[1][1] = 100;
    fmt.Println(@out, ᐸꟷ(ch), rows.OrTypedNil(2L));

    var o = new outer(new cell(1, array<nint>([2, 3])));
    var q = (literal_type)(o.ΔClone());
    var u = new main_u(o.cell.ΔClone());
    var v = (literal_type)(u.ΔClone());
    var w = (any)(u.ΔClone());
    (o.A[0], u.A[0]) = (50, 51);
    fmt.Println(q, v, w, q.Show(), v.Show());

    (var pᴛ1, var cᴛ1) = (new pair(new nint[]{1, 2}.array()), new cell(1, array<nint>([2, 3])));
    p.Assign(pᴛ1);
    c.AssignFrom(cᴛ1);
    var setP = [GoFunc("main.func1")] (ж<pair> pΔ1) => {
        pΔ1.Value[0] = 100;
    };
    var setC = [GoFunc("main.func2")] (ж<cell> cΔ1) => {
        cΔ1.A[0] = 100;
    };
    fmt.Println(named(p, setP), named(c, setC));
    fmt.Println(literal(p, setP), literal(c, setC));
    fmt.Println(empty(p, setP), empty(c, setC), empty(3, [GoFunc("main.func3")] (ж<nint> n) => {
        n.Value = 4;
    }));
    fmt.Println(element(GoReflect.WithElemDims(new pair[]{p.Clone()}.slice(), 2), new pair(new nint[]{7, 7}.array())), element(slice<cell>([c.ΔClone()]), new cell()));
    ref var p2 = ref heap<pair>(out var Ꮡp2);
    p2 = p.Clone();
    ref var c2 = ref heap<cell>(out var Ꮡc2);
    c2 = c.ΔClone();
    fmt.Println(pointee(Ꮡp2, setP), pointee(Ꮡc2, setC), p2.Clone(), c2.ΔClone());
    fmt.Println(arrayOf(array<nint>([1, 2]), 100), arrayOf(new pair[]{p.Clone(), p.Clone()}.array(), new pair(new nint[]{100}.array(2))));
    fmt.Println(boxed(new box<nint>(array<nint>([1, 2])), 100), boxed(new box<pair>(new pair[]{p.Clone(), p.Clone()}.array()), new pair(new nint[]{100}.array(2))));
    fmt.Println(moved(p), moved(c), moved(textˢ));

    var sl = slice<nint>([1, 2]);
    var ps = Ꮡp;
    var (x, y) = ((any)(sl), (any)(ps.OrTypedNil(2L)));
    (sl[0], p[1]) = (10, 20);
    fmt.Println(x, y._<ж<pair>>().Value.Clone(), y._<ж<pair>>() == ps);
    shared<cell, cellжshared_PΔshape>(Ꮡc).put(77);
    fmt.Println(c);
}

} // end main_package
