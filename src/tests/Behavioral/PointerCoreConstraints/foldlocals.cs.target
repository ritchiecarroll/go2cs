namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct ctr {
    internal nint n;
}

internal static void Inc(this ref ctr c) { c.n++; }

partial interface incr {
    void Inc();
}

internal static nint keyedInnerElems(ж<ctr> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    var g = slice<slice<incr>>([new golib.SparseArray<incr>{[1] = new ctrжincr(p)}.slice()]);
    g[0][1].Inc();
    var m = new map<@string, slice<incr>>{["k"] = new golib.SparseArray<incr>{[0] = new ctrжincr(p)}.slice()};
    m["k"][0].Inc();
    var a = new array<incr>[]{new golib.SparseArray<incr>{[1] = new ctrжincr(p)}.array(2)}.array();
    a[0][1].Inc();
    return p.n;
}

internal static nint addrErased(ж<cell> Ꮡp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();
    ref var p = ref heap(pʗp, out var Ꮡp);

    var q = Ꮡp;
    ((q.ValueSlot).Value).v = 3;
    return (p).v;
}

internal static (nint, bool) repointErased(ж<cell> Ꮡp, ж<cell> Ꮡother)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();
    ref var other = ref Ꮡother.DerefOrNull();
    ref var p = ref heap(pʗp, out var Ꮡp);

    var q = Ꮡp;
    q.ValueSlot = Ꮡother;
    (p).v = 9;
    return ((other).v, AreEqual(Ꮡp, Ꮡother));
}

internal static nint passErased(ж<cell> Ꮡp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    return (p).v;
}

internal static nint addrThenPass(ж<cell> p)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    var q = p;
    return passErased(q.ValueSlot) + passErased(p);
}

internal partial class namedPtrPtr_pp /*ж<ж<cell>>*/;

internal static nint namedPtrPtr(ж<cell> Ꮡp)
    /* where P : *cell (erased: P renders as ж<cell>) */
{
    ref var p = ref Ꮡp.DerefOrNull();
    ref var p = ref heap(pʗp, out var Ꮡp);

    var q = new namedPtrPtr_pp(Ꮡp);
    ((q.ValueSlot).Value).v = 4;
    return (p).v;
}

internal static void foldLocals() {
    var c = Ꮡ(new ctr());
    nint k = keyedInnerElems(c);
    var (x, y) = (Ꮡ(new cell()), Ꮡ(new cell()));
    nint a = addrErased(x);
    var (b, same) = repointErased(x, y);
    nint xv = x.v;
    nint yv = y.v;
    nint t = addrThenPass(y);
    nint n = namedPtrPtr(x);
    fmt.Println("fold locals", k, c.n, a, b, same, xv, yv, t, n, x.v);
}

} // end main_package
