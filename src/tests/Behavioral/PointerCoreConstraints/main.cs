namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct thing {
    internal nint n;
    internal @string s;
}

internal static ж<T> clone<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

internal static T getThrough<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    return p.ΔCopy();
}

internal static void setThrough<T>(ж<T> Ꮡp, T v)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    p = v.ΔCopy();
}

internal static ж<T> cloneRev<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

internal static ж<T> pick<T>(ж<T> a, ж<T> b, bool useA)
    /* where P : *T (erased: P renders as ж<T>) */
{
    if (useA) {
        return a;
    }
    return b;
}

internal static ж<T> cloneChain<T>(ж<T> Ꮡp, nint depth)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    if (depth > 0) {
        return cloneChain<T>(clone<T>(Ꮡp), depth - 1);
    }
    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

internal static void aliasWrite<T>(ж<T> p, T v)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var q = p;
    q.ValueSlot = v.ΔCopy();
}

internal static T orZero<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        T z = builtin.GoZero<T>();
        return z;
    }
    return p.ΔCopy();
}

partial interface PtrOf<T> {
    //  Type constraints: *T
    // Derived operators: none
}

internal static ж<T> cloneNamed<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

internal static ж<T> cloneEmbedded<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

internal static void main() {
    ref var t1 = ref heap<thing>(new thing(n: 1, s: "one"), out var Ꮡt1);
    var p1 = clone<thing>(Ꮡt1);
    t1.n = 42;
    fmt.Println(p1.n, p1.s, t1.n);

    ref var n = ref heap<nint>(7, out var Ꮡn);
    var pn = clone<nint>(Ꮡn);
    n = 100;
    fmt.Println(pn.Value, n);

    var g = getThrough<thing>(Ꮡt1);
    fmt.Println(g.n, g.s);

    setThrough(Ꮡn, 55);
    fmt.Println(n);

    var pr = cloneRev<thing>(Ꮡt1);
    pr.n = 9;
    fmt.Println(pr.n, t1.n);

    var pa = pick<thing>(Ꮡt1, p1, true);
    fmt.Println(pa == Ꮡt1, pick<thing>(Ꮡt1, p1, false) == p1);

    var pc = cloneChain<nint>(Ꮡn, 3);
    n = 1000;
    fmt.Println(pc.Value, n);

    aliasWrite(Ꮡn, 77);
    fmt.Println(n);

    fmt.Println(orZero<nint>(nil), orZero<nint>(Ꮡn));

    setThrough<nint>(Ꮡn, 8);
    fmt.Println(n);
    var pf = clone<thing>(Ꮡt1);
    fmt.Println(pf.s);

    var fv = clone<thing>;
    var pv = fv(Ꮡt1);
    t1.s = "changed";
    fmt.Println(pv.s, t1.s);

    var pn1 = cloneNamed<thing>(Ꮡt1);
    var pn2 = cloneEmbedded<thing>(Ꮡt1);
    fmt.Println(pn1.s, pn2.s);

    erasedValues();
}

} // end main_package
