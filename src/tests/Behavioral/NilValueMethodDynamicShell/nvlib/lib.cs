namespace go.go;

using fmt = fmt_package;

partial class nilvaluelib_package {

partial struct T {
    internal nint n;
}

internal static @string Show⁔(/*this*/ T t) { return fmt.Sprint("T ", t.n); }

public static ж<T> NewT(nint n) { return Ꮡ(new T(n)); }

partial struct D {
    /*embed*/ public T T;
}

public static ж<D> NewD(nint n) { return Ꮡ(new D(new T(n))); }

partial struct FG<E> {
    internal E v;
}

internal static @string Show⁔<E>(/*this*/ FG<E> f) {
    f = f.ΔClone();

    return fmt.Sprint("FG ", (f.v.ΔCopy()).OrTypedNilOf());
}

public static ж<FG<E>> NewFG<E>(E v) { return Ꮡ(new FG<E>(v.ΔCopy())); }

partial struct P {
    internal nint n;
}

internal static @string Show⁔(/*this*/ ж<P> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "P nil";
    }
    return fmt.Sprint("P ", p.n);
}

partial interface Shower {
    @string Show();
}

public static partial @string ShowAny<S>(S s)
    where S : Shower
{ return s.Show(); }

} // end nilvaluelib_package
