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

} // end nilvaluelib_package
