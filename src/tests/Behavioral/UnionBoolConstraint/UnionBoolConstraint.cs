namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface sliceElem<ΔT> /*operators = Comparable*/ {
    //  Type constraints: bool | int64 | float64 | string
    // Derived operators: ==, !=
}

partial struct B /*bool*/;

partial struct Flag /*bool*/;

public static any SliceValue<T>(slice<T> v)
    where T : /* sliceElem */ IEqualityOperators<T, T, bool>, new()
{
    switch (len(v)) {
    case 0: {
        return new T[]{}.array();
    }
    case 1: {
        return array<T>([v[0]]);
    }
    case 2: {
        return array<T>([v[0], v[1]]);
    }}

    return default;
}

public static bool Eq<T>(T a, T b)
    where T : /* sliceElem */ IEqualityOperators<T, T, bool>, new()
{ return AreEqual(a, b); }

public static bool Ne<T>(T a, T b)
    where T : /* bool | int64 */ IEqualityOperators<T, T, bool>, new()
{ return !AreEqual(a, b); }

public static nint Index<T>(slice<T> s, T x)
    where T : /* bool | ~string */ IEqualityOperators<T, T, bool>, new()
{
    foreach (var (i, v) in range(s)) {
        if (AreEqual(v, x)) {
            return i;
        }
    }
    return -1;
}

public static bool Same<T>(T a, T b)
    where T : /* ~bool */ IEqualityOperators<T, T, bool>, new()
{ return AreEqual(a, b); }

public static bool Less<T>(T a, T b)
    where T : /* int64 | float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a < b; }

internal static void main() {
    var v = SliceValue(slice<bool>([true, false]));
    fmt.Printf("%T %v\n"u8, v, v);
    var w = SliceValue(slice<@string>(["x"]));
    fmt.Printf("%T %v\n"u8, w, w);
    fmt.Printf("%T\n"u8, SliceValue(slice<float64>([])));

    fmt.Println(Eq(true, true), Eq(true, false), Eq((int64)3, (int64)3), Eq(1.5D, 2.5D), Eq((@string)"a", (@string)"a"));
    fmt.Println(Ne(true, false), Ne((int64)7, (int64)7));
    fmt.Println(Index(slice<bool>([false, true]), true), Index(slice<@string>(["a", "b"]), (@string)"c"));
    fmt.Println(Same((B)true, (B)true), Same((Flag)false, (Flag)true), Same(true, true));
    fmt.Println(Less((int64)1, (int64)2), Less(2.5D, 1.5D));
}

} // end main_package
