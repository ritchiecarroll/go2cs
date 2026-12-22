namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Name /*@string*/;

partial struct M /*num:uint32*/;

partial struct D /*num:int64*/;

partial struct S8 /*num:int8*/;

internal static readonly Name nm = "nm"u8;

partial interface stringer {
    @string String();
}

public static @string String(this Name n) { return "N:"u8 + ((@string)n); }

internal static int64 min = -9223372036854775808L;
internal static uint64 h = 18446744065119617025UL;
internal static uint64 sum = 8000000000UL;
internal static uint32 x = unchecked((uint32)(16777216UL));
internal static nint fl = (1 << 3);
internal static int64 m2 = -9223372036854775808L;
internal static uint64 top = 18446744073709551615UL;
internal static nuint topu = unchecked((nuint)(18446744073709551615UL));
internal static int64 i64max = 9223372036854775807L;
internal static int64 prod = 9000000000L;
internal static uint32 u32 = unchecked((uint32)(4294967295UL));
internal static uint64 mixed = 13835058055282163712UL;
internal static int32 negs = (int32)(-(2147483648L));
internal static uint64 d = 1152921504606846976UL;
internal static float64 fbig = 1267650600228229401496703205376D;
internal static uint16 u16 = ((1 << 20) >> 5);
internal static uint8 sh8 = (uint8)(1 << 3);

internal static partial void main() {
    fmt.Println("c1", min, h, sum, x, fl);
    fmt.Println("c2", m2, top, topu, i64max, prod, u32, mixed, negs, d, fbig, u16, sh8);
    fmt.Println("b6", (nint)(1 << 3), (nint)(1 << (int)3.0D), (float64)(4D));
    fmt.Println("b9", unchecked((nint)(4294967294L)), unchecked((nint)(4000000000L)));
    fmt.Println("b10", (nint)(4L));
    M m = (M)(16777216UL);
    D dn = (D)(-9223372036854775808L);
    float32 f32 = 4F;
    rune r32 = (rune)(4L);
    int8 s8 = (int8)(4L);
    uint16 q16 = unchecked((uint16)(1024UL));
    S8 sn = (S8)(4L);
    fmt.Println("g1", m, dn, f32, r32, s8, q16, sn);
    uint32 w32 = unchecked((uint32)(4000000000UL));
    uint32 u32b = unchecked((uint32)(4294967295UL));
    int64 i64 = 2147483648L - 1;
    uint8 u8v = 200 + 100 - 250;
    fmt.Println("g7", w32, u32b, i64, u8v, (nint)(2147483648L - 1), unchecked((nint)(4294967294L)), (uint64)(18446744065119617025UL));
    uint64 w64 = 5 - 10 + 20;
    uint64 keep = 0xffffffffU - 1;
    uint64 keep2 = (uint64)(4294967296L - 1);
    int64 neg = -(1099511627776L);
    fmt.Println("g8", w64, keep, keep2, neg, unchecked((nint)(-(4611686018427387904L))), unchecked((nint)(-9223372036854775808L)), (nint)(1 << 3), (nint)(-2 << 2), (nint)(2000 << 1), (nint)(1 << (int)3.0D));
    const int64 lc = /* (1 << 64) >> 62 */ 4;
    array<int64> tb = array<int64>([4L, -9223372036854775808L, lc]);
    fmt.Println("g11", tb.Clone(), complex((float64)(4D), 0D));
    int16 hi = (int16)((0x12345678).Rsh((uint64)16));
    uint16 hu = (uint16)((0x12345678).Rsh((uint64)16));
    int8 h8 = (int8)((0x7F00).Rsh((uint64)8));
    int8 hn = (int8)((-0x7F00).Rsh((uint64)8));
    fmt.Println("g12", hi, hu, h8, hn, (int16)((int16)((0x12345678).Rsh((uint64)16))), (uint16)((uint16)((0x12345678).Rsh((uint64)16))), (int8)((int8)(((int64)((rune)'\u4e16')).Rsh((uint64)9))), (int8)((int8)((300).Rsh((uint64)40))));
    uint8 ub = unchecked((uint8)(4UL));
    const uint8 u8c = 3;
    uint8 mn = max((uint8)(u8c + 1), (uint8)2);
    fmt.Println("g13", ub, mn, (nint)((nint)unchecked((nint)0x4000000000000000L) & 0xff), (nint)((nint)(-unchecked((nint)0x4000000000000000L)) & 0xff));
    stringer st = ((Name)nm + "s"u8);
    fmt.Println("e10", st.String());
}

} // end main_package
