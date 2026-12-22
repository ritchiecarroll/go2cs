namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Level /*num:nint*/;
partial struct Flags /*num:nuint*/;

internal static UntypedInt one => 1;
internal static UntypedInt three => 3;

internal static slice<nint> counts = [0, 1, 7, 30, 31, 32, 40, 62, 63];

internal static nint shortVar(nint n) {
    nint x = (nint)1 << (int)(n & 63);
    return x;
}

internal static nint declared(nint n) {
    nint y = ((nint)1 << (int)(n & 63));
    return y;
}

internal static nint maskOf(nint n) {
    nint mask = ((nint)1 << (int)(n & 63)) - 1;
    return mask;
}

internal static nint element(nint n) {
    var s = new slice<nint>(1);
    s[0] = (nint)1 << (int)(n & 63);
    return s[0];
}

internal static any boxed(nint n) {
    return (any)((nint)1 << (int)(n & 63));
}

internal static bool compared(nint n, nint x) {
    if ((nint)1 << (int)(n & 63) == x) {
        return true;
    }

    return false;
}

internal static nint opAssign(nint n) {
    nint x = 0;
    x |= (nint)(((nint)1 << (int)(n & 63)));
    x += ((nint)1 << (int)(n & 63));
    return x;
}

internal static nint take(nint v) { return v; }

internal static nint argument(nint n) {
    return take((nint)1 << (int)(n & 63));
}

internal static nint returned(nint n) {
    return (nint)1 << (int)(n & 63);
}

internal static T id<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static any generic(nint n) {
    return id((nint)1 << (int)(n & 63));
}

internal static nint indexed(nint n) {
    var table = array<nint>([0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150]);
    return table[(1 << (int)(n & 3))];
}

internal static nuint asUint(nint n) {
    nuint u = ((nuint)1 << (int)(n & 63));
    return u;
}

internal static uintptr asUintptr(nint n) {
    uintptr p = ((uintptr)1 << (int)(n & 63));
    return p;
}

internal static Level asLevel(nint n) {
    Level l = (Level)((nint)1 << (int)(n & 63));
    return l;
}

internal static Flags asFlags(nint n) {
    Flags f = (Flags)((nuint)1 << (int)(n & 63));
    return f;
}

internal static int64 asInt64(nint n) {
    int64 z = ((int64)1 << (int)(n & 63));
    return z;
}

internal static int32 asInt32(nint n) {
    int32 z = (int32)(1 << (int)(n & 31));
    return z;
}

internal static (nint, nint) namedConstant(nint n) {
    nint a = (nint)one << (int)(n & 63);
    nint b = (nint)three << (int)(n & 62);
    return (a, b);
}

internal static (nint, nint) negative(nint n) {
    nint a = (nint)(-1) << (int)(n & 63);
    nint b = (nint)(-3) << (int)(n & 62);
    return (a, b);
}

internal static (nint, nint, nint) otherLiterals(nint n) {
    nint a = (nint)3 << (int)(n & 62);
    nint b = (nint)0x7fffffff << (int)(n & 31);
    var c = (rune)('a' << (int)(n & 31));
    return (a, b, (nint)c);
}

internal static nint maskOnTheLeft(nint n) {
    return (nint)1 << (int)(63 & n);
}

internal static nint modulo(nuint u) {
    return (nint)1 << (int)(u % 64);
}

internal static (nint, nint, nint) smallMask(nint n) {
    nint a = 1 << (int)(n & 7);
    nint b = 1 << (int)(n & 30);
    nint c = (nint)1 << (int)(n & 31);
    return (a, b, c);
}

internal static (nint, nint, nint) rightShift(nint n) {
    nint a = (nint)1000 >> (int)(n & 63);
    nint b = (nint)(-1000) >> (int)(n & 63);
    nint c = 1000 >> (int)(n & 31);
    return (a, b, c);
}

internal static nint literalArithmetic(nint n) {
    return (nint)(4 - 1) << (int)(n & 62);
}

internal static uint64 typedReceiver(nint n) {
    return (uint64)1 << (int)(n & 63);
}

internal static nint unmasked(nint n) {
    return ((nint)1).Lsh((int64)(n));
}

partial struct pair {
    internal nint low;
    internal nint high;
}

internal static (slice<nint>, pair) inLiteral(nint n) {
    return (slice<nint>([(nint)1 << (int)(n & 63), 1 << (int)(n & 3)]), new pair(low: (1 << (int)(n & 7)), high: ((nint)1 << (int)(n & 63))));
}

internal static nint besideTyped(nint n, nint @base) {
    return @base + ((nint)1 << (int)(n & 63));
}

internal static nint genericCount<N>(N n)
    where N : /* int | uint */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IModulusOperators<N, N, N>, IBitwiseOperators<N, N, N>, IShiftOperators<N, int, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    return (nint)1 << (int)(builtin.ConvertToUInt64<N>(((N)(n & builtin.ConvertToType<N>(63)))));
}

internal static T genericResult<T>(nint n)
    where T : /* int | int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    return builtin.ConvertToType<T>(1) << (int)(n & 63);
}

internal static void main() {
    foreach (var (_, n) in range(counts)) {
        fmt.Println("count", n);
        fmt.Println(shortVar(n), declared(n), maskOf(n), element(n));
        var b = boxed(n);
        fmt.Printf("%v %T\n"u8, b, b);
        fmt.Println(compared(n, unchecked((nint)(2147483648L))), compared(n, unchecked((nint)(1099511627776L))), compared(n, 1));
        fmt.Println(opAssign(n), argument(n), returned(n));
        var g = generic(n);
        fmt.Printf("%v %T\n"u8, g, g);
        fmt.Println(indexed(n));
        fmt.Println(asUint(n), asUintptr(n), asLevel(n), asFlags(n), asInt64(n), asInt32(n));
        var (ᴛ1, ᴛ2) = namedConstant(n);
        fmt.Println(ᴛ1, ᴛ2);
        var (ᴛ3, ᴛ4) = negative(n);
        fmt.Println(ᴛ3, ᴛ4);
        var (ᴛ5, ᴛ6, ᴛ7) = otherLiterals(n);
        fmt.Println(ᴛ5, ᴛ6, ᴛ7);
        fmt.Println(maskOnTheLeft(n), modulo((nuint)n), modulo((nuint)n + 64));
        var (ᴛ8, ᴛ9, ᴛ10) = smallMask(n);
        fmt.Println(ᴛ8, ᴛ9, ᴛ10);
        var (ᴛ11, ᴛ12, ᴛ13) = rightShift(n);
        fmt.Println(ᴛ11, ᴛ12, ᴛ13);
        fmt.Println(literalArithmetic(n), typedReceiver(n), unmasked(n));
        var (ᴛ14, ᴛ15) = inLiteral(n);
        fmt.Println(ᴛ14, ᴛ15);
        fmt.Println(besideTyped(n, 5), genericCount(n), genericCount((nuint)n), genericResult<nint>(n), genericResult<int64>(n));
    }
}

} // end main_package
