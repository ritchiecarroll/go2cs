namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct cell {
    internal nint v;
}

internal static ж<T> conv<T>(ж<T> v)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var q = v;
    return q;
}

internal static void setVia<T>(ж<T> Ꮡp, T v)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    global::go.golib.GoValueAssign.CopyInto(ref p, v);
}

internal static (bool, bool, bool, bool) sameAndBox<T>(ж<T> v, ж<T> w)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var q = v;
    var r = v;
    var other = w;
    any x = q.OrTypedNil();
    var back = x._<ж<T>>();
    return (AreEqual(q, r), AreEqual(q, other), x != nil, AreEqual(back, q));
}

internal static void viaLocal<T>(ж<T> v, T n)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var p = v;
    setVia(p, n);
}

internal static ж<T> countDown<T>(nint n, ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    if (n == 0) {
        return p;
    }
    [GoFunc("countDown[...].func1")] ж<T> f() => countDown<T>(n - 1, p);
    return f();
}
// type ptrTo[T any] = *T

internal static void storeVia<T>(ж<T> Ꮡp, T v)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    global::go.golib.GoValueAssign.CopyInto(ref p, v);
}

internal static void erasedValues() {
    ref var c = ref heap<cell>(new cell(v: 1), out var Ꮡc);
    var q = conv<cell>(Ꮡc);
    q.v = 2;
    fmt.Println(c.v, q == Ꮡc);

    ref var d = ref heap<cell>(new cell(v: 3), out var Ꮡd);
    var (ᴛ1, ᴛ2, ᴛ3, ᴛ4) = sameAndBox<cell>(Ꮡc, Ꮡd);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3, ᴛ4);

    viaLocal<cell>(Ꮡc, new cell(v: 7));
    fmt.Println(c);

    fmt.Println(countDown<cell>(3, Ꮡd) == Ꮡd, countDown<cell>(0, Ꮡd).Value);
    storeVia(Ꮡd, new cell(v: 11));
    fmt.Println(d);
}

} // end main_package
