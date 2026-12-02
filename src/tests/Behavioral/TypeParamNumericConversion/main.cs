namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr | ~float32 | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial struct Celsius /*num:float64*/;
partial struct Small /*num:int8*/;
partial struct ID /*num:uint16*/;

public static U From<U>(nint x)
    where U : /* Num */ IAdditionOperators<U, U, U>, ISubtractionOperators<U, U, U>, IMultiplyOperators<U, U, U>, IDivisionOperators<U, U, U>, IIncrementOperators<U>, IDecrementOperators<U>, IUnaryNegationOperators<U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
{ return builtin.ConvertToType<U>((long)x); }
public static U FromNamed<U>(Celsius c)
    where U : /* Num */ IAdditionOperators<U, U, U>, ISubtractionOperators<U, U, U>, IMultiplyOperators<U, U, U>, IDivisionOperators<U, U, U>, IIncrementOperators<U>, IDecrementOperators<U>, IUnaryNegationOperators<U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
{ return builtin.ConvertToType<U>((double)c); }
public static U FromSmall<U>(Small s)
    where U : /* Num */ IAdditionOperators<U, U, U>, ISubtractionOperators<U, U, U>, IMultiplyOperators<U, U, U>, IDivisionOperators<U, U, U>, IIncrementOperators<U>, IDecrementOperators<U>, IUnaryNegationOperators<U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
{ return builtin.ConvertToType<U>((long)s); }
public static U FromPtr<U>(uintptr p)
    where U : /* Num */ IAdditionOperators<U, U, U>, ISubtractionOperators<U, U, U>, IMultiplyOperators<U, U, U>, IDivisionOperators<U, U, U>, IIncrementOperators<U>, IDecrementOperators<U>, IUnaryNegationOperators<U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
{ return builtin.ConvertToType<U>((ulong)p); }
public static U FromF32<U>(float32 f)
    where U : /* Num */ IAdditionOperators<U, U, U>, ISubtractionOperators<U, U, U>, IMultiplyOperators<U, U, U>, IDivisionOperators<U, U, U>, IIncrementOperators<U>, IDecrementOperators<U>, IUnaryNegationOperators<U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
{ return builtin.ConvertToType<U>((double)f); }
public static U FromU64<U>(uint64 u)
    where U : /* Num */ IAdditionOperators<U, U, U>, ISubtractionOperators<U, U, U>, IMultiplyOperators<U, U, U>, IDivisionOperators<U, U, U>, IIncrementOperators<U>, IDecrementOperators<U>, IUnaryNegationOperators<U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
{ return builtin.ConvertToType<U>((ulong)u); }
public static U Conv<U, T>(T x)
    where U : /* Num */ IAdditionOperators<U, U, U>, ISubtractionOperators<U, U, U>, IMultiplyOperators<U, U, U>, IDivisionOperators<U, U, U>, IIncrementOperators<U>, IDecrementOperators<U>, IUnaryNegationOperators<U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
    where T : /* Num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<U, T>(x); }
public static U ConvInt<U, T>(T x)
    where U : /* ~int | ~int64 */ IAdditionOperators<U, U, U>, ISubtractionOperators<U, U, U>, IMultiplyOperators<U, U, U>, IDivisionOperators<U, U, U>, IIncrementOperators<U>, IDecrementOperators<U>, IUnaryNegationOperators<U, U>, IModulusOperators<U, U, U>, IBitwiseOperators<U, U, U>, IShiftOperators<U, int, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
    where T : /* Num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<U, T>(x); }

public static nint ToInt<T>(T x)
    where T : /* Num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<nint, T>(x); }
public static uint8 ToU8<T>(T x)
    where T : /* Num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<uint8, T>(x); }
public static float32 ToF32<T>(T x)
    where T : /* ~int | ~int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToFloat32<T>(x); }
public static float64 ToF64<T>(T x)
    where T : /* ~uint8 | ~int16 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToFloat64<T>(x); }

public static T Avg<T>(slice<T> xs)
    where T : /* Num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    T s = builtin.GoZero<T>();
    foreach (var (_, x) in range(xs)) {
        s += x;
    }
    return quo(s, builtin.ConvertToType<T>((long)len(xs)));
}

public static T Half<T>(T x)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x * builtin.ConvertToType<T>(0.5D); }

public static T Scale<T>(T x, float64 f)
    where T : /* ~int | ~int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(builtin.ConvertToFloat64<T>(x) * f); }

public static float64 Mean<T>(params variadic<T> xsʗp)
    where T : /* ~int | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var xs = xsʗp.sslice();

    T s = builtin.GoZero<T>();
    foreach (var (_, x) in range(xs)) {
        s += x;
    }
    return builtin.ConvertToFloat64<T>(s) / (float64)len(xs);
}

internal static void main() {
    fmt.Println(From<float64>(3), From<int8>(300), From<Celsius>(-2), From<uint8>(-1));
    fmt.Println(FromNamed<nint>(-7.9D), FromNamed<float32>(2.5D), FromNamed<Small>(100.2D));
    fmt.Println(FromSmall<float64>((Small)(-3)), FromSmall<uint16>((Small)(-1)), FromSmall<Celsius>(5));
    fmt.Println(FromPtr<float64>(12), FromPtr<int32>(40), FromF32<nint>(-2.75F), FromF32<float64>(0.25F));
    fmt.Println(FromU64<float64>((uint64)1 << 63), FromU64<int8>(300));
    fmt.Println(Conv<nint, float64>(2.9D), Conv<uint8, int64>((int64)511), Conv<Small, int64>((int64)(-129)), Conv<float32, int64>((int64)(1099511627776L)));
    fmt.Println(Conv<nint, float32>((float32)(-1.5F)), Conv<float64, Small>((Small)(-8)), Conv<Celsius, ID>((ID)65535), Conv<ID, Celsius>((Celsius)3.7D));
    fmt.Println(Conv<uint32, int8>((int8)(-1)), Conv<float32, uint64>((uint64)(18446744073709551615UL)), Conv<int64, float32>((float32)(-1e9F)));
    fmt.Println(ConvInt<nint, float64>(-6.5D), ConvInt<int64, Small>((Small)(-2)), ConvInt<nint, uint8>((uint8)9));
    fmt.Println(ToInt(-3.99D), ToInt((Celsius)8.5D), ToInt((uint8)200), ToInt((Small)(-4)));
    fmt.Println(ToU8(7.9D), ToU8((Small)(-1)), ToU8((ID)513));
    fmt.Println(ToF32<nint>(-5), ToF32((int64)(9007199254740993L)), ToF64((uint8)250), ToF64((int16)(-2)));
    fmt.Println(Avg(slice<nint>([1, 2, 4])), Avg(slice<float64>([1D, 2D, 4D])), Avg(slice<Celsius>([3D, 4D])));
    fmt.Println(Half(3.0D), Half<float32>(1F), Scale<nint>(10, 0.25D), Scale<int64>(7, 1.5D));
    fmt.Println(Mean<nint>(1, 2), Mean(1.5D, 2.5D, 3.5D));
}

} // end main_package
