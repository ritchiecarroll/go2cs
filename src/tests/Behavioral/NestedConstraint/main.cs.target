namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial interface Signed<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int8 | ~int16 | ~int32 | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial interface Unsigned<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial interface Integer<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: Signed | Unsigned
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial interface Float<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~float32 | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial interface Ordered<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: Integer | Float | ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
}

partial interface Number<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: Integer | Float
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial struct Celsius /*num:float64*/;

partial struct Count /*num:nint*/;

internal static bool isZero<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(v, builtin.ConvertToType<T>(0)); }

internal static bool nonZero<T>(T v)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return !AreEqual(v, builtin.ConvertToType<T>(0)); }

internal static T scale<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v * builtin.ConvertToType<T>(2) + builtin.ConvertToType<T>(1); }

internal static bool big<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v > builtin.ConvertToType<T>(100); }

internal static T hundred<T>()
    where T : /* Float */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(100); }

internal static float64 toFloat<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToFloat64<T>(v); }

internal static T fromInt<T>(nint n)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>((long)n); }

internal static nint toInt<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<nint, T>(v); }

internal static int8 toInt8<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<int8, T>(v); }

internal static U convert<U, T>(T v)
    where U : /* Number */ IAdditionOperators<U, U, U>, ISubtractionOperators<U, U, U>, IMultiplyOperators<U, U, U>, IDivisionOperators<U, U, U>, IIncrementOperators<U>, IDecrementOperators<U>, IUnaryNegationOperators<U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new()
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<U, T>(v); }

internal static time.Duration toDuration<T>(T v)
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<time.Duration, T>(v); }

internal static Count toCount<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<Count, T>(v); }

internal static Celsius toCelsius<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertNumeric<Celsius, T>(v); }

internal static slice<T> firstThree<T>()
    where T : /* Integer */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return [builtin.ConvertToType<T>(1), builtin.ConvertToType<T>(2), builtin.ConvertToType<T>(3)]; }

internal static T least<T>(T a, T b)
    where T : /* Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    if (a < b) {
        return a;
    }
    return b;
}

partial interface Ints<ΔT> {
    //  Type constraints: ~[]int
    // Derived operators: none
}

partial interface Ints2<ΔT> {
    //  Type constraints: Ints
    // Derived operators: none
}

internal static nint head<S>(S s)
    where S : /* Ints2 */ ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{ return s[0]; }

partial interface Maps<ΔT> {
    //  Type constraints: ~map[string]int
    // Derived operators: none
}

partial interface Maps2<ΔT> {
    //  Type constraints: Maps
    // Derived operators: none
}

internal static nint lookup<M>(M m)
    where M : /* Maps2 */ IMap<@string, nint>, ISupportMake<M>, new()
{ return m["a"u8]; }

partial interface Str<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
}

partial interface Bytes<ΔT> {
    //  Type constraints: ~[]byte
    // Derived operators: none
}

partial interface Seq<ΔT> {
    //  Type constraints: Str | Bytes
    // Derived operators: none
}

internal static byte firstByte<T>(T t)
    where T : /* Seq */ IByteSeq<T, byte>, new()
{ return t[0]; }

internal static nint size<T>(T t)
    where T : /* Seq */ IByteSeq<T, byte>, new()
{ return len(t.ToSlice()); }

partial interface Cplx<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~complex64 | ~complex128
    // Derived operators: +, -, *, /, ==, !=
}

partial struct MyC /*num:complex128*/;

internal static bool sameC<T>(T a, T b)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return AreEqual(a, b); }

internal static nint pickC<T>(T v, T w)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, w): {
        return 1;
    }}

    return 0;
}

internal static bool isOne<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(v, builtin.ConvertToType<T>(1)); }

internal static bool one128(complex128 v) { return v == 1D; }

internal static bool declNum<T>(T v)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    T o = builtin.ConvertToType<T>(1);
    return AreEqual(v, o);
}

internal static bool declVal<T>(T v, T w)
    where T : /* Cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    T o = w;
    return AreEqual(v, o);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string hLloˢ = "héllo"u8;

internal static void main() {
    fmt.Println(isZero<nint>(0), isZero((int8)0), isZero((uint64)3), isZero((float32)0F), isZero(0.5D), isZero((Count)0), isZero((Celsius)0D));
    fmt.Println(nonZero<nint>(0), nonZero((int8)(-1)), nonZero((uint64)0), nonZero((Count)7));
    fmt.Println(scale<nint>(3), scale((int8)4), scale((uint64)5), scale((float32)1.5F), scale(2.25D), scale((Count)6), scale((Celsius)0.5D));
    fmt.Println(big<nint>(101), big((int8)100), big((uint64)200), big((float32)100.5F), big(99.0D), big((Count)1000), big((Celsius)37D));
    fmt.Println(hundred<float32>(), hundred<float64>(), hundred<Celsius>());
    fmt.Println(toFloat<nint>(7), toFloat((int8)(-2)), toFloat((uint64)9), toFloat((float32)0.25F), toFloat((Count)3), toFloat((Celsius)1.5D));
    fmt.Println(fromInt<nint>(4), fromInt<int8>(5), fromInt<uint64>(6), fromInt<float32>(7), fromInt<float64>(8), fromInt<Count>(9), fromInt<Celsius>(10));
    fmt.Println(firstThree<nint>(), firstThree<int8>(), firstThree<uint64>(), firstThree<Count>());
    fmt.Println(least<nint>(3, 2), least((int8)(-1), (int8)1), least((uint64)7, (uint64)9), least((float32)2.5F, (float32)1.5F), least((Celsius)5D, (Celsius)6D), least((@string)"b", (@string)"a"));
    fmt.Println(head(slice<nint>([4, 5])), lookup(new map<@string, nint>{["a"] = 7}));
    fmt.Println(firstByte((@string)"go"), firstByte(slice<byte>("x"u8)), size(hLloˢ), size(slice<byte>([1, 2])));
    fmt.Println(toInt<nint>(7), toInt((int8)(-2)), toInt((uint64)9), toInt((float32)(-2.5F)), toInt(-3.7D), toInt((Count)4), toInt((Celsius)2.9D));
    fmt.Println(toInt8<nint>(100), toInt8(-1.5D), toInt8((Celsius)(-7.9D)), toInt8((uint64)12));
    fmt.Println(convert<nint, float64>(-3.7D), convert<float32, nint>(5), convert<Count, Celsius>((Celsius)2.5D), convert<Celsius, Count>((Count)(-4)), convert<uint64, float32>((float32)8.75F));
    fmt.Println(convert<float64, uint64>((uint64)((uint64)1 << 63)), convert<int64, int64>((int64)(-4611686018427387905L)), convert<float64, int8>((int8)(-128)));
    fmt.Println(toDuration<nint>(1500), toDuration((int8)(-2)), toDuration((uint64)7), toDuration((Count)3));
    fmt.Println(toCount<nint>(7), toCount((int8)(-2)), toCount((uint64)9), toCount((float32)2.9F), toCount(-3.7D), toCount((Celsius)4.5D));
    fmt.Println(toCelsius<nint>(7), toCelsius((int8)(-2)), toCelsius((uint64)9), toCelsius((float32)2.5F), toCelsius(-3.75D), toCelsius((Count)6));
    fmt.Println(sameC(complex(1D, 2D), complex(1D, 2D)), sameC((complex64)1F.i(), (complex64)2F.i()), sameC((MyC)3D, (MyC)3D));
    fmt.Println(pickC(complex(1D, 0D), complex(1D, 0D)), pickC((complex64)1F, (complex64)2F), pickC((MyC)1D.i(), (MyC)1D.i()));
    fmt.Println(isOne<nint>(1), isOne((int8)1), isOne(1.5D), isOne((Celsius)1D), one128(complex(1D, 0D)), one128(1D.i()));
    fmt.Println(declNum<nint>(1), declNum((int8)2), declNum(1.0D), declNum((Celsius)1D));
    fmt.Println(declVal(complex(1D, 2D), complex(1D, 2D)), declVal((complex64)1F.i(), (complex64)2F.i()), declVal((MyC)3D, (MyC)3D));
}

} // end main_package
