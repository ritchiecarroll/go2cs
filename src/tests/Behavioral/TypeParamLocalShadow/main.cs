namespace go;

using fmt = fmt_package;

partial class main_package {

public static @string F<T>(T v) {
    @string s = fmt.Sprintf("%T"u8, (v).OrTypedNilOf());
    {
        nint T = 3;
        s += fmt.Sprint(" ", T + 1);
    }
    T x = builtin.GoZero<T>();
    return s + fmt.Sprintf(" %v"u8, (x).OrTypedNilOf());
}

partial struct Box<V> {
    internal V v;
}

public static @string Show<V>(this Box<V> b) {
    @string s = "";
    {
        @string V = "local";
        s = fmt.Sprint((b.v).OrTypedNilOf(), V);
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
        UntypedInt E = 10;
        total += builtin.ConvertToType<E>(E);
    }
    return total;
}

public static @string Apply<K>(K k) {
    [GoFunc("Apply[...].func1")] @string f() {
        @string K = fmt.Sprint((k).OrTypedNilOf(), "!");
        return K;
    }
    return f();
}

internal static void main() {
    fmt.Println(F(2.5D), F((@string)"s"));
    fmt.Println(new Box<nint>(4).Show());
    fmt.Println(Sum(slice<nint>([1, 2, 3])), Sum(slice<float64>([0.5D])));
    fmt.Println(Apply<nint>(7), Apply((@string)"k"));
}

} // end main_package
