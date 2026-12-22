namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedInt k => -8;

partial struct D /*num:nint*/;

partial struct D16 /*num:int16*/;

internal static void show(@string tag, any v) { fmt.Printf("%s %T %v\n"u8, tag, v, v); }

internal static void main() {
    nint n = 5;
    nint x = (nint)((nint)(-8) & 0xff);
    fmt.Println("n1", x, (nint)((nint)(-7) ^ 3), slice<nint>([(nint)((nint)(-1) & 7)]));
    fmt.Println("n2", (nint)((nint)(-7) & 3), (nint)((nint)(-(7)) & 3), n & (nint)((nint)((nint)(-8) | 3)), (nint)(-7) & n);
    fmt.Println("n3", n & (nint)(-8), -n & 3, (nint)((nint)k & 0xff), (int32)((int32)(-8) & 0xff), (int64)((int64)(-8) & 0xff));
    int32 i32 = (int32)(-8 & 0xff);
    int64 i64 = (int64)(-8 & 0xff);
    nint u = (nint)((nint)(-8) | 1);
    D d = (D)(-8 & 0xff);
    fmt.Println("n4", i32, i64, u, d);
    fmt.Println("n5", (nint)(unchecked((nint)(-9223372036854775808L)) >> 63), unchecked((nint)(-9223372036854775808L)), unchecked((nint)(-4611686018427387904L)), unchecked((nint)(-4611686018427387904L)));
    fmt.Println("n6", -8 + n, -8 * n, (nint)(-8 << 1), (nint)(-8 >> 1), (nint)(-8 % 3), (nint)(-8 / 3), (nint)((nint)(-8) & ~(nint)3), (nint)(-8) | n, n | (nint)(-8), -8 - n, (nint)((nint)~7 & n), (nint)(+7) & n);
    fmt.Println("n7", -1.5D + (float64)n, -8 == n, -8 < n, n > -8, (nint)((nint)(-8) & 0xff) == n);
    uint8 u8 = 0xf0;
    int8 i8 = -8;
    fmt.Println("n8", (int8)(i8 & -4), (int8)(-4 & i8), (uint8)(u8 & ~3), (nint)(-1) & (nint)u8, (nuint)n & ~(nuint)7);
    show("n9", (nint)((nint)(-8) & 0xff));
    show("n10", (nint)((nint)(-7) ^ 3));
    var arr = array<nint>([(nint)((nint)(-1) & 7), (nint)((nint)(-2) | 1), (nint)((nint)(-3) ^ 1)]);
    fmt.Println("n11", arr, len(arr), arr[(nint)((nint)(-1) & 1)]);
    nint y = n + ((nint)((nint)(-8) & 0xff));
    y += (nint)((nint)(-8) & 0xff);
    fmt.Println("n12", y, func([GoFunc("main.func1")] nint () => {
        return (nint)((nint)(-8) & 0xff);
    })(), ((nint)(-7) & n) + 1, 2 * ((nint)(-7) & n), (nint)(-7) & n | 1);
    int64 i64v = 3;
    int16 i16 = 3;
    fmt.Println("n13", (int64)(-8 & i64v), (int16)(-8 & i16), (nint)(-8) & (nint)i16, (uintptr)((uintptr)n & ~(uintptr)(uintptr)3));
    UntypedInt big = /* -0x8000000000000000 */ -9223372036854775808;
    fmt.Println("n14", (nint)(big >> 63), (int64)(-9223372036854775808L) >> 63, (nint)(-unchecked((nint)0x7fffffffffffffffL) >> 62), (nint)(unchecked((nint)(-9223372036854775808L)) >> 63));
    fmt.Println("m1", (nint)(unchecked((nint)(-9223372036854775808L)) >> 63), (nint)(unchecked((nint)(-9223372036854775808L)) >> 63), (nint)(unchecked((nint)(-9223372036854775808L)) >> 62), (nint)(unchecked((nint)(-9223372036854775808L)) % 3));
    fmt.Println("m2", (nint)((nint)unchecked((nint)(-9223372036854775808L)) & 0xff), (nint)(unchecked((nint)(-9223372036854775808L)) + unchecked((nint)0x7fffffffffffffffL)), (nint)(unchecked((nint)(-9223372036854775808L)) / unchecked((nint)0x4000000000000000L)));
    fmt.Println("m3", unchecked((nint)(-9223372036854775808L)) < 0, unchecked((nint)(-9223372036854775808L)) == unchecked((nint)(-9223372036854775808L)), 0 > -4611686018427387904L);
    int32 j32 = (int32)((unchecked((nint)(-9223372036854775808L))).Rsh((uint64)40));
    int64 j64 = ((int64)unchecked((nint)(-9223372036854775808L)) >> 63);
    int8 s8 = (int8)((unchecked((nint)(-9223372036854775808L))).Rsh((uint64)60));
    uint8 b8 = unchecked((uint8)(8UL));
    float64 f = (unchecked((nint)(-9223372036854775808L)) >> 62);
    D16 d16 = (D16)(int16)(unchecked((nint)(-9223372036854775808L)) >> 50);
    const nint c = /* -0x8000000000000000 >> 63 */ -1;
    fmt.Println("m4", j32, j64, s8, b8, f, d16, (nint)(c));
    show("m5", (nint)(unchecked((nint)(-9223372036854775808L)) >> 63));
    var buf = new nint[]{}.array(2);
    fmt.Println("m6", len(buf), n + (unchecked((nint)(-9223372036854775808L)) >> 63), n << (int)(-(unchecked((nint)(-9223372036854775808L)) >> 63)));
    fmt.Println("m7", unchecked((nint)(-9223372036854775808L)), (int64)(-9223372036854775808L) >> 63, (nint)(big >> 63), (int64)(-9223372036854775808L));
    int32 m32 = -2147483648;
    int64 m64 = -9223372036854775808L;
    fmt.Println("m8", m32, m64, (nint)(-(unchecked((nint)2147483648L)) >> 31), (nint)(-unchecked((nint)2147483648L) >> 31));
}

} // end main_package
