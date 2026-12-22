namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct D /*num:int16*/;

partial struct N /*num:int64*/;

partial struct M /*num:uint32*/;

partial struct F /*num:float64*/;

internal static void show(@string tag, any v) { fmt.Printf("%s %T %v\n"u8, tag, v, v); }

internal static void main() {
    int32 i32 = (int32)((unchecked((nint)0x4000000000000000L)).Rsh((uint64)40));
    int8 s8 = (int8)((unchecked((nint)0x4000000000000000L)).Rsh((uint64)60));
    int16 s16 = (int16)((unchecked((nint)0x4000000000000000L)).Rsh((uint64)50));
    int32 r32 = (int32)((unchecked((nint)0x123456789L)).Rsh((uint64)32));
    fmt.Println("w1", i32, s8, s16, r32);
    int32 j32 = (int32)((-unchecked((nint)0x4000000000000000L)).Rsh((uint64)40));
    int8 t8 = (int8)((-unchecked((nint)0x4000000000000000L)).Rsh((uint64)60));
    int8 e2 = (int8)((unchecked((nint)0x4000000000000000L)).Rsh((uint64)70));
    int8 e3 = (int8)((-unchecked((nint)0x4000000000000000L)).Rsh((uint64)70));
    fmt.Println("w2", j32, t8, e2, e3);
    UntypedInt big = /* 1 << 62 */ 4611686018427387904;
    UntypedInt neg = /* -(1 << 62) */ -4611686018427387904;
    int8 c1 = (int8)(((int64)(big)).Rsh((uint64)60));
    int16 c2 = (int16)(((int64)(neg)).Rsh((uint64)50));
    uint8 c3 = (uint8)(((int64)(big)).Rsh((uint64)60));
    fmt.Println("w3", c1, c2, c3);
    show("w4", (int8)((int8)((unchecked((nint)0x4000000000000000L)).Rsh((uint64)60))));
    nint a = ((300).Rsh((uint64)40));
    float64 f = ((300).Rsh((uint64)40));
    D h = (D)(int16)((0x7F00).Rsh((uint64)40));
    M j = (M)(uint32)((300).Rsh((uint64)40));
    N k = (N)(int64)((300).Rsh((uint64)70));
    F l = ((300).Rsh((uint64)33));
    D m = (D)(int16)((unchecked((nint)0x7FFFFFFFFFFFFFFFL)).Rsh((uint64)70));
    fmt.Println("w5", a, f, h, j, k, l, m);
    fmt.Println("w6", (nint)((300).Rsh((uint64)40)), (nint)((-300).Rsh((uint64)40)), (nint)((300).Rsh((uint64)32)), (nint)((1).Rsh((uint64)32)), (nint)((0x7fffffff).Rsh((uint64)33)), (nint)((unchecked((nint)0xF0000000L)).Rsh((uint64)36)));
    nint x = (300).Rsh((uint64)40);
    nint n = 3;
    var xs = slice<nint>([7, 8]);
    fmt.Println("w7", x, xs[((300).Rsh((uint64)40))], n + ((300).Rsh((uint64)40)), (nint)(((300).Rsh((uint64)40)) + 5), (300).Rsh((uint64)40) == 0);
    show("w8", (nint)((300).Rsh((uint64)40)));
    show("w9", (nint)(((300).Rsh((uint64)40)) + 5));
    show("w10", (N)((int64)300 >> 40));
    fmt.Println("w11", (nint)(((nint)unchecked((nint)0x4000000000000000L)).Rsh((uint64)64)), (nint)(((nint)(-unchecked((nint)0x4000000000000000L))).Rsh((uint64)64)), (nint)(((uint64)(unchecked((nuint)0xFFFFFFFFFFFFFFFFUL))).Rsh((uint64)64)));
    int64 b = ((int64)300 >> 40);
    nuint c = ((nuint)300 >> 40);
    uint64 d = ((uint64)300 >> 40);
    uintptr e = ((uintptr)300 >> 40);
    int32 g = ((int32)300).Rsh((uint64)40);
    int64 n64 = 3;
    fmt.Println("k1", b, c, d, e, g, n64 + ((int64)300 >> 40));
    fmt.Println("k2", (nint)(300 >> 31), (nint)(300 >> 8), (nint)(-300 >> 31), (nint)(0x7fffffff >> 31), (nint)(unchecked((nint)0x100000000L) >> 32), (nint)(unchecked((nint)0x100000000L) >> 40), (nint)(unchecked((nint)0x4000000000000000L) >> 62), (nint)(-unchecked((nint)0x4000000000000000L) >> 63));
    UntypedInt sm = 300;
    fmt.Println("k3", (nint)(/* big >> 70 */ 0L), (nint)(sm >> 40), (nint)(-sm >> 40), (nint)(big >> 62), (nint)(unchecked((nuint)0xFFFFFFFFFFFFFFFFUL) >> 60), ((rune)(rune)'a').Rsh((uint64)40));
    int32 q1 = (int32)((2147483648L >> 2));
    int16 q2 = ((1 << 20) >> 10);
    int8 q3 = (int8)((-(1099511627776L)).Rsh((uint64)36));
    int8 q4 = (int8)(0x100 >> 2);
    D q5 = (D)(int16)(0x12345678 >> 16);
    uint32 q6 = unchecked((uint32)(2147483648UL));
    uint16 q7 = unchecked((uint16)(1024UL));
    fmt.Println("k4", q1, q2, q3, q4, q5, q6, q7);
}

} // end main_package
