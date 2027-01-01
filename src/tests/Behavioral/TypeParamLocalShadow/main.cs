namespace go;

using fmt = fmt_package;

partial class main_package {

public static @string F<T>(T v) {
    v = v.ΔCopy();

    @string s = fmt.Sprintf("%T"u8, (v).OrTypedNilOf());
    {
        nint TΔ1 = 3;
        s += fmt.Sprint(" ", TΔ1 + 1);
    }
    T x = builtin.GoZero<T>();
    return s + fmt.Sprintf(" %v"u8, (x).OrTypedNilOf());
}

partial struct Box<V> {
    internal V v;
}

public static @string Show<V>(this Box<V> b) {
    b = b.ΔClone();

    @string s = "";
    {
        @string VΔ1 = "local";
        s = fmt.Sprint((b.v.ΔCopy()).OrTypedNilOf(), VΔ1);
    }
    V z = builtin.GoZero<V>();
    return s + fmt.Sprint((z).OrTypedNilOf());
}

public static E Sum<E>(slice<E> xs)
    where E : /* int | float64 */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
{
    E total = builtin.GoZero<E>();
    foreach (var (_, x) in range(xs)) {
        total += x;
    }
    {
        UntypedInt EΔ1 = 10;
        total += builtin.ConvertToType<E>(EΔ1);
    }
    return total;
}

public static partial @string Apply<K>(K k) {
    k = k.ΔCopy();

    [GoFunc("Apply[...].func1")] @string f() {
        @string KΔ1 = fmt.Sprint((k.ΔCopy()).OrTypedNilOf(), "!");
        return KΔ1;
    }
    return f();
}

public static @string Kind<T>(any x, T v) {
    v = v.ΔCopy();

    switch (x.type()) {
    case nint TΔ1: {
        return fmt.Sprint("int ", TΔ1 + 1);
    }
    case @string _:
    case bool _: {
        var TΔ1 = x;
        return fmt.Sprint("string or bool ", TΔ1);
    }
    case null: {
        return "nil";
    }
    default: {
        var TΔ1 = x;
        return fmt.Sprint("other ", TΔ1, (v).OrTypedNilOf());
    }}
}

public static partial @string Forms<K, V>(map<K, V> m, K k) {
    k = k.ΔCopy();

    @string s = "";
    foreach (var (kᴛ1, vᴛ1) in m) {
        var KΔ1 = kᴛ1.ΔCopy();
        var VΔ1 = vᴛ1.ΔCopy();

        s += fmt.Sprint((KΔ1).OrTypedNilOf(), (VΔ1).OrTypedNilOf());
    }
    for (nint VΔ2 = 0; VΔ2 < 2; VΔ2++) {
        s += fmt.Sprint(VΔ2);
    }
    var (VΔ3, ok) = m[k, ꟷ].ΔCopy(); if (ok) {
        s += fmt.Sprint(" ", (VΔ3).OrTypedNilOf());
    }
    [GoFunc("Forms[...].func1")] @string /*V*/ g(nint KΔ2) {
        @string VΔ4 = default;
        VΔ4 = fmt.Sprint(KΔ2 * 2);
        return VΔ4;
    }
    s += " "u8 + g(4);
    {
        ref var KΔ3 = ref heap<nint>(5, out var ᏑKΔ3);
        var p = ᏑKΔ3;
        p.Value++;
        s += fmt.Sprint(" ", KΔ3);
    }
    return s;
}

internal static void main() {
    fmt.Println(F(2.5D), F((@string)"s"));
    fmt.Println(new Box<nint>(4).Show());
    fmt.Println(Sum(slice<nint>([1, 2, 3])), Sum(slice<float64>([0.5D])));
    fmt.Println(Apply<nint>(7), Apply((@string)"k"));
    fmt.Println(Kind<nint>((nint)2, 0), Kind<nint>((@string)"s", 0), Kind(true, (@string)""), Kind<nint>(default, 1), Kind(2.5D, (@string)"d"));
    fmt.Println(Forms(new map<@string, nint>{["a"] = 1}, (@string)"a"));
}

} // end main_package
