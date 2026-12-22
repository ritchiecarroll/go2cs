namespace go;

partial class main_package {

public partial interface Ord_T<T> /*dyn*/ {
    bool Less(T _);
}

partial struct Ord<T, TΔOrd_T>
    where TΔOrd_T : struct, Ord_TΔshape<T, T>
{
    internal T v;
}

public static partial bool Below<T, TΔOrd_T>(this Ord<T, TΔOrd_T> o, T t)
    where TΔOrd_T : struct, Ord_TΔshape<T, T>
{ return TΔOrd_T.Less(o.v, t); }

partial interface Lesser<T> {
    bool Less(T _);
}

partial struct age /*num:nint*/;

internal static bool Less(this age a, age b) { return a < b; }

partial struct node {
    internal nint k;
}

internal static bool Less(this ref node n, ж<node> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return n.k < o.k;
}

partial struct wrap<E> {
    internal nint n;
}

internal static bool Less<E>(this wrap<E> w, wrap<E> o) { return w.n < o.n; }

} // end main_package
