namespace go;

partial class main_package {

partial struct Ord<T, TΔMin_T>
    where TΔMin_T : struct, Min_TΔshape<T, T>
{
    internal T v;
}

public static partial bool Below<T, TΔMin_T>(this Ord<T, TΔMin_T> o, T t)
    where TΔMin_T : struct, Min_TΔshape<T, T>
{ return TΔMin_T.Less(o.v, t); }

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
