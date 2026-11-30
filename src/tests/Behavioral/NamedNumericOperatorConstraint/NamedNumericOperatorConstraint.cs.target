namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

partial struct stringID /*num:uint64*/;
partial struct offset /*num:int32*/;
partial struct small /*num:uint8*/;
partial struct handle /*num:uintptr*/;
partial struct celsius /*num:float64*/;
partial struct ticks /*num:int64*/;

internal static K mix<K>(K id, K step)
    where K : /* ~uint64 | ~int32 */ IAdditionOperators<K, K, K>, ISubtractionOperators<K, K, K>, IMultiplyOperators<K, K, K>, IDivisionOperators<K, K, K>, IIncrementOperators<K>, IDecrementOperators<K>, IUnaryNegationOperators<K, K>, IModulusOperators<K, K, K>, IBitwiseOperators<K, K, K>, IShiftOperators<K, int, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{
    var h = id;
    h = (K)(h ^ (h >> 2));
    h = (K)(h | (step << 1));
    h = (K)(h & step);
    h = rem(h, (step + builtin.ConvertToType<K>(7)));
    return h;
}

internal static T conv<T>(uint64 x)
    where T : /* ~uint8 | ~uintptr | ~int32 | ~uint64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(x); }

internal static T convSigned<T>(int64 x)
    where T : /* ~uint8 | ~int32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(x); }

internal static uint64 widen<T>(T v)
    where T : /* ~uint8 | ~uintptr | ~int32 | ~uint64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToUInt64<T>(v); }

internal static float64 asFloat64<T>(T v)
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToFloat64<T>(v); }

internal static float32 asFloat32<T>(T v)
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToFloat32<T>(v); }

internal static T fromFloat<T>(float64 f)
    where T : /* ~int32 | ~uint8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(f); }

internal static T scaled<T>(T v)
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v * builtin.ConvertToType<T>(3); }

internal static T negated<T>(T v)
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(0) - v; }

internal static T one<T>()
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(1); }

internal static bool positive<T>(T v)
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v > builtin.ConvertToType<T>(0); }

internal static T stepped<T>(T v)
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    T step = builtin.ConvertToType<T>(2);
    return add(v, step) + add(v, builtin.ConvertToType<T>(5));
}

internal static T add<T>(T a, T b)
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a + b; }

internal static T half<T>(T v)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v * builtin.ConvertToType<T>(0.5D); }

internal static bool nonzero<T>(T v)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return !AreEqual(v, builtin.ConvertToType<T>(0)); }

internal static T shifted<T>(T v)
    where T : /* ~int64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v + builtin.ConvertToType<T>(1099511627776L); }

internal static T signBit<T>()
    where T : /* ~int64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(2147483648L); }

internal static T narrowed<T>()
    where T : /* ~int64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(1099511627776L >> 20); }

internal static T nine<T>()
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.ConvertToType<T>(9); }

internal static bool isZero<T>(T v)
    where T : /* ~int32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(v, builtin.ConvertToType<T>(0)); }

internal static T halved<T>(T v)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v * builtin.ConvertToType<T>(0.5D); }

internal static T unit<T>(T v)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v / builtin.ConvertToType<T>(18446744073709551616D); }

internal static T scaledUp<T>(T v)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v * builtin.ConvertToType<T>(1180591620717411303424D); }

internal static bool below<T>(T v)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v < builtin.ConvertToType<T>(18446744073709551616D); }

internal static T tripled<T>(T v)
    where T : /* ~float32 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v * builtin.ConvertToType<T>(3); }

internal static void main() {
    stringID a = 12345;
    stringID b = 11;
    fmt.Println(mix(a, b));

    offset x = -8;
    offset y = 5;
    fmt.Println(mix(x, y));

    fmt.Println(mix((stringID)255, (stringID)3), mix((offset)100, (offset)9));

    fmt.Println(conv<small>(300), conv<offset>((uint64)(4294967296L + 5)), conv<stringID>(Δmath.MaxUint64), conv<handle>((uint64)1 << 40));
    fmt.Println(convSigned<small>(-1), convSigned<offset>(-7), convSigned<small>(-256));

    fmt.Println(widen((small)200), widen((offset)(-1)), widen((stringID)Δmath.MaxUint64), widen((handle)7));

    fmt.Println(asFloat64((celsius)21.5D), asFloat64((offset)(-3)), asFloat32((celsius)0.1D), asFloat32((offset)16777217));
    fmt.Println(fromFloat<offset>(-7.9D), fromFloat<small>(200.7D), fromFloat<offset>(2147483647.4D));

    fmt.Println(scaled((offset)7), scaled((celsius)1.5D), negated((offset)4), negated((celsius)2.25D));
    fmt.Println(one<offset>(), one<celsius>(), positive((offset)(-1)), positive((celsius)0.5D));
    fmt.Println(stepped((offset)10), stepped((celsius)0.25D), half((celsius)3D), half((float32)5F));
    fmt.Println(nonzero((celsius)Δmath.Copysign(0D, -1D)), nonzero((float32)0F), nonzero((celsius)0.5D));

    fmt.Println(shifted((ticks)1), shifted((celsius)0.5D), signBit<ticks>(), signBit<celsius>(), narrowed<ticks>(), narrowed<celsius>());
    fmt.Println(nine<offset>(), nine<celsius>(), isZero((offset)0), isZero((celsius)0.5D), halved((celsius)3D), halved((float32)5F));
    fmt.Println(unit((celsius)1D), unit((float32)1F), scaledUp((celsius)1D), scaledUp((float32)1F), below((celsius)2D), below((celsius)(36893488147419103232D)));
    fmt.Println(tripled((celsius)1D) == 3D, tripled((float32)1F) == 3F);
}

} // end main_package
