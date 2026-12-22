namespace go.GenericDefinedForeignShapes;

using fmt = fmt_package;
using strconv = strconv_package;

partial class gdlib_package {

partial struct ID<T> /*num:nint*/;

internal static ID<T> Next⁔<T>(/*this*/ ID<T> id) { return id + 1; }

partial struct Key<K, V> /*@string*/;

internal static @string String⁔<K, V>(/*this*/ Key<K, V> k) { return "key:"u8 + ((@string)k); }

partial struct Small<T> /*num:uint8*/
    where T : /* ~int | ~int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new();

public static Small<T> Grow<T>(Small<T> s, T by)
    where T : /* ~int | ~int8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (Small<T>)(s + builtin.ConvertNumeric<Small<T>, T>(by)); }

partial struct Code<T> /*num:int64*/;

internal static void Bump⁔<T>(/*this*/ ref Code<T> c) { c += 10; }

internal static @string String⁔<T>(/*this*/ Code<T> c) { return "code"u8 + strconv.Itoa((nint)(int64)c); }

public static ID<T> First<T>() { return 1; }

partial interface Namer {
    @string Name();
}

partial struct Inner {
    public @string S;
}

internal static @string Name⁔(/*this*/ ref Inner i) { return "inner:"u8 + i.S; }

partial struct ViaPtr<T> {
    /*embed*/ public ж<Inner> Inner;
    public T V;
}

partial struct embeddedNamer {
}

internal static @string Name⁔(/*this*/ embeddedNamer _) { return "embedded"; }

partial struct W<T> {
    /*embed*/ public Namer Namer;
    public T V;
}

internal static @string Name⁔<T>(/*this*/ W<T> w) {
    w = w.ΔClone();

    return "own:"u8 + fmt.Sprint((w.V.ΔCopy()).OrTypedNilOf());
}

public static W<T> NewW<T>(T v) { return new W<T>(Namer: new embeddedNamer(), V: v.ΔCopy()); }

partial struct UID<T> /*num:nint*/;

internal static nint Int⁔<T>(/*this*/ UID<T> u) { return (nint)u; }

partial struct UKey<K, V> /*@string*/;

partial struct IntID /*num:nint*/;

} // end gdlib_package
