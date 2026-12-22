namespace go.GenericConstraintProxy;

partial class lib_package {

partial interface Mover<T> {
    T Move(T _);
}

public static partial T Walk<T, M>(M m, T v)
    where M : Mover<T>
{ return m.Move(v); }

partial interface Lener {
    nint Len();
}

public static partial nint Size<T>(T v)
    where T : Lener
{ return v.Len(); }

public partial interface Inner_T /*dyn*/ {
    nint Len();
}

public static partial nint Inner<T>(T v)
    where T : Inner_T
{ return v.Len(); }

partial interface Sealed<T> {
    T seal(T _);
    T Open();
}

partial struct Base {
    public nint Sum;
}

internal static nint seal⁔(/*this*/ ref Base b, nint v) {
    b.Sum += v;
    return b.Sum;
}

internal static nint Open⁔(/*this*/ ref Base b) { return b.Sum; }

partial interface Marked {
    void mark(@string note);
    nint Open();
}

internal static void mark⁔(/*this*/ ref Base b, @string note) { b.Sum += len(note); }

public static partial nint Mark<T>(T v)
    where T : Marked
{
    v = v.ΔCopy();

    v.mark("note");
    return v.Open();
}

public static partial (T, T) Use<T, S>(S s, T v)
    where S : Sealed<T>
{
    s = s.ΔCopy();

    return (s.seal(v), s.Open());
}

public static partial T Last<T, S>(S s, T v)
    where S : Sealed<T>
{
    s = s.ΔCopy();

    s.seal(v);
    return s.Open();
}

public static partial (nint, bool) Zeroed<T, TΔMarked>(T v)
    where TΔMarked : struct, MarkedΔshape<T>
{
    v = v.ΔCopy();

    T z = builtin.GoZero<T>();
    TΔMarked.mark(v, "zero");
    return (TΔMarked.Open(v), ((any)(z).OrTypedNilOf()) == nil);
}

public static partial (E, bool) ZeroedOf<E, T, TΔSealed>(T v, E e)
    where TΔSealed : struct, SealedΔshape<T, E>
{
    T z = builtin.GoZero<T>();
    return (TΔSealed.seal(v, e), ((any)(z).OrTypedNilOf()) == nil);
}

partial interface Ordered<T> {
    void mark(@string note);
    bool Before(T _);
}

public static partial T First<T, TΔOrdered>(T a, T b)
    where TΔOrdered : struct, OrderedΔshape<T, T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    TΔOrdered.mark(a, "a");
    TΔOrdered.mark(b, "bb");
    if (TΔOrdered.Before(b, a)) {
        return b;
    }
    return a;
}

} // end lib_package
