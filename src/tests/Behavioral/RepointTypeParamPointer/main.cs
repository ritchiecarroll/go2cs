namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct pair {
    internal nint x, y;
}

partial interface intPtr<ΔT> {
    //  Type constraints: *int
    // Derived operators: none
}

partial struct counter {
    internal nint n;
}

internal static void set(this ref counter c, nint v) { c.n = v; }

partial interface setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void set(nint _);
}

internal static partial void plain(ж<nint> p, ж<nint> other) {
    [GoFunc("plain.func1")] void f() {
        p = other;
    }
    f();
    p.DerefOrNull() = 2;
}

internal static partial void generic(ж<nint> p, ж<nint> other)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    [GoFunc("generic[...].func1")] void f() {
        p = other;
    }
    f();
    p.DerefOrNull() = 2;
}

internal static partial void named(ж<nint> p, ж<nint> other)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    [GoFunc("named[...].func1")] void f() {
        p = other;
    }
    f();
    p.DerefOrNull() = 2;
}

internal static partial nint readAfter(ж<nint> p, ж<nint> other)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    [GoFunc("readAfter[...].func1")] void f() {
        p = other;
    }
    f();
    return p.DerefOrNull();
}

internal static partial nint field(ж<pair> p, ж<pair> other)
    /* where P : *pair (erased: P renders as ж<pair>) */
{
    [GoFunc("field[...].func1")] void f() {
        p = other;
    }
    f();
    return (p.DerefOrNull()).x;
}

internal static partial void idiom<T, PTΔsetter>(ж<T> p, ж<T> other)
    /* where PT : setter[T] (erased: PT renders as ж<T>) */
    where PTΔsetter : struct, setterΔshape<ж<T>, T>
{
    [GoFunc("idiom[...].func1")] void f() {
        p = other;
    }
    f();
    PTΔsetter.set(p, 2);
}

internal static void bodyMoved(ж<nint> Ꮡp, ж<nint> other)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    Ꮡp = other; p = ref Ꮡp.DerefOrNull();
    p = 2;
}

internal static nint fromParam(ж<nint> Ꮡq, ж<nint> p)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    ref var q = ref Ꮡq.DerefOrNull();

    Ꮡq = p; q = ref Ꮡq.DerefOrNull();
    q = 3;
    return q;
}

internal static bool toNil(ж<nint> Ꮡp)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    Ꮡp = default; p = ref Ꮡp.DerefOrNull();
    return Ꮡp == nil;
}

internal static void swap(ж<nint> Ꮡp, ж<nint> Ꮡq)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    ref var p = ref Ꮡp.DerefOrNull();
    ref var q = ref Ꮡq.DerefOrNull();

    (Ꮡp, Ꮡq) = (Ꮡq, Ꮡp); p = ref Ꮡp.DerefOrNull(); q = ref Ꮡq.DerefOrNull();
    p = 5;
}

internal static partial void shadowed(ж<nint> Ꮡp, ж<nint> other)
    /* where P : *int (erased: P renders as ж<nint>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    [GoFunc("shadowed[...].func1")] void f() {
        var pΔ1 = other;
        _ = pΔ1;
    }
    f();
    p = 2;
}

internal static void main() {
    ref var a = ref heap<nint>(out var Ꮡa);
    a = 1;
    ref var b = ref heap<nint>(out var Ꮡb);
    b = 1;
    plain(Ꮡa, Ꮡb);
    fmt.Println("plain:", a, b);

    (a, b) = (1, 1);
    generic(Ꮡa, Ꮡb);
    fmt.Println("generic:", a, b);

    (a, b) = (1, 1);
    named(Ꮡa, Ꮡb);
    fmt.Println("named:", a, b);

    ref var c = ref heap<nint>(out var Ꮡc);
    c = 3;
    ref var d = ref heap<nint>(out var Ꮡd);
    d = 7;
    fmt.Println("readAfter:", readAfter(Ꮡc, Ꮡd));

    fmt.Println("field:", field(Ꮡ(new pair(10, 20)), Ꮡ(new pair(30, 40))));

    var (x, y) = (Ꮡ(new counter(1)), Ꮡ(new counter(1)));
    idiom<counter, counterжsetterΔshape>(x, y);
    fmt.Println("idiom:", x.n, y.n);

    (a, b) = (1, 1);
    bodyMoved(Ꮡa, Ꮡb);
    fmt.Println("bodyMoved:", a, b);

    (a, b) = (1, 1);
    fmt.Println("fromParam:", fromParam(Ꮡa, Ꮡb), a, b);

    a = 1;
    fmt.Println("toNil:", toNil(Ꮡa), a);

    (a, b) = (1, 1);
    swap(Ꮡa, Ꮡb);
    fmt.Println("swap:", a, b);

    (a, b) = (1, 1);
    shadowed(Ꮡa, Ꮡb);
    fmt.Println("shadowed:", a, b);
}

} // end main_package
