namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedInt m => 0xc6a4a7935bd1e995;

internal static UntypedInt half => /* 1 << 62 */ 4611686018427387904;

internal static UntypedInt bias => 1023;

internal static T mulShift<T>(T x)
    where T : /* ~int64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x * builtin.ConvertToType<T>(m >> 62); }

internal static T addMod<T>(T x)
    where T : /* ~int64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x + builtin.ConvertToType<T>(m % 1000); }

internal static T addDiv<T>(T x)
    where T : /* ~int64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x + builtin.ConvertToType<T>(m / (4611686018427387904L)); }

internal static UntypedInt top => 0xff00000000000000;

internal static T addOrMod<T>(T x)
    where T : /* ~int64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x + builtin.ConvertToType<T>(((UntypedInt)(m | 1)) % 1000); }

internal static T addAndNot<T>(T x)
    where T : /* ~int64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return x + builtin.ConvertToType<T>(((UntypedInt)(m & ~0xff)) >> 56); }

internal static void main() {
    fmt.Println(mulShift<int64>(1), addMod<int64>(0), addDiv<int64>(0));
    fmt.Println(mulShift<float64>(2D), addMod<float64>(0.5D), addDiv<float64>(1D));
    fmt.Println(m >> 60 == 12, m % 2 == 1, m - 1 > 0);
    fmt.Println(half + half > half, half * 2 > half, half << 1 > half, -(half + half) < 0);
    uint64 u = /* m >> 33 */ 1666339785UL;
    uint64 h = half + half;
    fmt.Println(u, h);

    nint s = 53;
    int64 x = 5;
    uint64 w = 7;
    fmt.Println(((nint)(bias + 1)).Lsh((int64)(s)) < 0, x < ((int64)(bias + 1)).Lsh((int64)(s)), w < ((uint64)(bias + 1)).Lsh((int64)(s)), ((nint)(bias + 1)).Lsh((int64)(s + 11)), (nint)(bias + 1) << (int)(s & 31));
    any i = ((nint)(bias + 1)).Lsh((int64)(s));
    var (_, isInt) = i._<nint>(ᐧ);
    fmt.Println(isInt);
    any j = ((nint)(2 * bias) << (int)(s & 63));
    (_, isInt) = j._<nint>(ᐧ);
    fmt.Println((nint)(2 * bias) << (int)(s & 63) < 0, (nint)(2 * bias) << (int)(s & 63), isInt);
    nint wide = 70;
    UntypedInt bigc = /* 1 << 40 */ 1099511627776;
    nint plus = +bigc;
    fmt.Println(((nint)(4 - 1)).Lsh((int64)(s)), (nint)((1 << 4) - 1) << (int)(s & 63), ((uint64)bias).Lsh((int64)(wide)), plus);
    nint t = 54;
    any k = ((nint)(-bias)).Lsh((int64)(t));
    (_, isInt) = k._<nint>(ᐧ);
    fmt.Println(((nint)(+bias)).Lsh((int64)(t)), ((nint)(+bias)).Lsh((int64)(t)) < 0, ((nint)(-bias)).Lsh((int64)(t)), isInt);

    fmt.Println((UntypedInt)(m | 1) > half, (UntypedInt)(m & top) > 0, ((UntypedInt)(m | 1)) % 1000 == 493, addOrMod<int64>(0), addAndNot<int64>(0));

    bitConstants();
}

} // end main_package
