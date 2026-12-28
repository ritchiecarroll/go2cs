namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface mOne {
    error Close();
    nint One();
}
partial interface mTwo {
    error Close();
    nint Two();
}

partial interface fresh<T> :
    mOne,
    mTwo
{
    //  Type constraints: *T
    // Derived operators: none
    new error Close();
}
partial struct conn {
    internal nint n;
}

internal static error Close(this ref conn c) {
    c.n = -1;
    return default;
}

internal static nint One(this ref conn c) { return c.n; }
internal static nint Two(this ref conn c) { return c.n * 2; }

internal static partial (ж<T>, nint) build<T, PΔfresh>()
    /* where P : fresh[T] (erased: P renders as ж<T>) */
    where PΔfresh : struct, freshΔshape<ж<T>, T>
{
    var p = @new<T>();
    nint n = PΔfresh.One(p) + PΔfresh.Two(p);
    PΔfresh.Close(p);
    return (p, n + PΔfresh.One(p));
}

partial interface mBoth :
    mOne,
    mTwo
{
    new error Close();
}
partial struct mVal /*num:nint*/;

internal static error Close(this mVal v) { return default; }
internal static nint One(this mVal v) { return (nint)v; }
internal static nint Two(this mVal v) { return (nint)v * 2; }

internal static partial (bool, nint) mUse<T>(T a, T b)
    where T : mBoth
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    var err = a.Close();
    return (AreEqual(a, b) && err == nil, a.One() + b.Two());
}

internal static void merged() {
    var (p, n) = build<conn, connжfreshΔshape>();
    fmt.Println(p.n, n);
    var (ᴛ1, ᴛ2) = mUse((mVal)3, (mVal)3);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4, ᴛ5) = sumBoth((mVal)1, (mVal)2);
    fmt.Println(ᴛ3, ᴛ4, ᴛ5);
    var (ᴛ6, ᴛ7) = handOn((mVal)5);
    fmt.Println(ᴛ6, ᴛ7);
}

partial interface mTyped<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ :
    mOne,
    mTwo,
    closeIt_T
{
    //  Type constraints: ~int | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    new error Close();
}

internal static partial (T, nint, error) sumBoth<T>(T a, T b)
    where T : mTyped<T>, new()
{ return (a + b, (a + b).Two(), a.Close()); }
internal partial interface closeIt_T /*dyn*/ {
    error Close();
}

internal static partial error closeIt<T>(T t)
    where T : closeIt_T
{ return t.Close(); }
internal static partial (nint, error) handOn<T>(T t)
    where T : mTyped<T>, new()
{ return (t.One(), closeIt(t)); }

} // end main_package
