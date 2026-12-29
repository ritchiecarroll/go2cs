namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

internal static readonly GoBigConst huge = /* 1 << 100 */
    GoBigConst.Parse("1267650600228229401496703205376");
internal static UntypedInt one => 1;
internal static UntypedInt minus => -1;
internal static UntypedInt small => /* 1<<8 - 1 */ 255;
internal static UntypedInt big => /* 1<<63 - 1 */ 9223372036854775807;
internal static UntypedInt all => /* math.MaxUint */ 18446744073709551615;

internal static bool ok(bool b) { return b; }

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static readonly GoBigConst hᶜ = GoBigConst.Parse("323250903058198497381659317370881");

internal static void hugeOperands() {
    fmt.Println(ok(huge + minus + 1 == huge), ok(one + huge > huge), ok(huge - one < huge), ok(huge + minus * 2 != huge));
    fmt.Println((nint)(/* (huge + one) >> 99 */ 2L), (nint)(/* (huge - minus) & 1 */ 1L), (nint)(/* huge / (huge - one) */ 1L), (nint)(/* huge % (one + 6) */ 2L), (nint)(/* (one+huge)>>98 | one */ 5L));
    GoBigConst h = /* huge*small + one */
            hᶜ;
    fmt.Println(ok(h > huge), (nint)(/* h >> 100 */ 255L), (nint)(/* h % 255 */ 1L));
}

internal static void masks() {
    int64 i8 = 1, i16 = 2, i32 = 3, i64 = 4;
    fmt.Println(i8 == (int64)(/* small & (1<<64 - 1) */ 255L), i16 == (int64)(/* small & 0xffff_ffff_ffff_ffff */ 255L), i32, i64);
    fmt.Println((int64)(/* small & 0xffffffffffffffff */ 255L), (int64)(9223372036854775807L), (uint64)((uint64)((uint64)all & 0xffffffffffffffffUL)));
    uint64 u = (uint64)((uint64)small & 0xffffffffffffffffUL);
    int64 s = 9223372036854775806L;
    fmt.Println(u, s, (int8)((int8)(-1L)));
}

internal static void shifts() {
    nint x = 3;
    fmt.Println(x << (int)1D, x << (int)(1), x << (int)0, x >> (int)(1), x << (int)(2));
    fmt.Println(x.Lsh((int64)(1 << (int)(x))), x.Lsh((((nuint)1).Lsh((int64)(x)))), x.Lsh((((nuint)(1)).Lsh((int64)(x)))), x.Lsh((((nuint)0).Lsh((int64)(x)))));
    fmt.Println(x.Lsh((uint64)(all + 0)), x.Lsh((uint64)(all + 0D)), x.Lsh((uint64)(unchecked((nuint)(/* all + 0. + 0i */ 18446744073709551615UL)))), x.Rsh((uint64)(unchecked((nuint)(/* all + 0i */ 18446744073709551615UL)))), (-x).Rsh((uint64)(unchecked((nuint)(/* all + 0i */ 18446744073709551615UL)))));
    uint8 u8 = 200;
    fmt.Println((uint8)(u8 << (int)(1)), (uint8)((u8 >> (int)(3))), u8.Lsh((uint64)(unchecked((nuint)(/* all + 0i */ 18446744073709551615UL)))));
    x <<= 2;
    fmt.Println(x);
}

internal static void iotaNames() {
    const nint a = /* iota */ 0;
    UntypedInt iota = /* iota */ 1;
    const nint b = 1;
    const nint c = 1;
    const nint d = /* iota + 5 */ 6;
    const nint e = 6;
    fmt.Println((nint)(a), (nint)(b), (nint)(c), (nint)(d), (nint)(e), (nint)(iota));
}

internal static void shadowed() {
    UntypedInt one = /* one + 1 */ 2;
    UntypedInt big = /* big - one */ 9223372036854775805;
    const nint small = /* small + big>>62 */ 256;
    fmt.Println((nint)(one), (nint)(big), (nint)(small));
}

partial interface cnum<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~complex64 | ~complex128
    // Derived operators: +, -, *, /, ==, !=
}

partial struct wave /*num:complex64*/;

internal static (T, T, T) toC<T>(float64 re, float64 im, complex64 c)
    where T : /* cnum */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    return (builtin.ConvertToType<T>((complex128)complex(re, im)), builtin.ConvertToType<T>((complex128)c), builtin.ConvertToType<T>((complex128)complex((float32)re, 1F)) * builtin.ConvertToType<T>((complex128)c));
}

internal static void complexParams() {
    var (ᴛ1, ᴛ2, ᴛ3) = toC<complex128>(0.1D, 2D, 0.1F + 3F.i());
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5, ᴛ6) = toC<complex64>(0.1D, 2D, 0.1F + 3F.i());
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8, ᴛ9) = toC<wave>(0.1D, 2D, 0.1F + 3F.i());
    fmt.Println(ᴛ7, ᴛ8, ᴛ9);
}

internal static void manyDeferred() { GoFrame ᒐ = default; try {
    defer(() => println((nint)1, (nint)2, (nint)3, (nint)4, (nint)5, (nint)6, (nint)7, (nint)8, (nint)9, (nint)10, (nint)11, (nint)12, (nint)13, (nint)14, (nint)15, (nint)16, unchecked((nint)(1099511627776L)), (@string)"end", 1.5D, true), ref ᒐ);
    fmt.Println("body");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    hugeOperands();
    masks();
    shifts();
    iotaNames();
    shadowed();
    complexParams();
    manyDeferred();
}

} // end main_package
