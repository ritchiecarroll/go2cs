namespace go;

using fmt = fmt_package;

partial class main_package {

internal static readonly GoBigConst big = /* 1 << 100 */
    GoBigConst.Parse("1267650600228229401496703205376");
internal static readonly GoBigConst k64 = /* 1 << 64 */
    GoBigConst.Parse("18446744073709551616");

internal static void show(@string tag, any v) { fmt.Printf("%s %T %v\n"u8, tag, v, v); }

internal static void main() {
    uint8 x8 = 4;
    fmt.Println("b1", (nint)(4L), (nint)(16L), (nint)(616L), (nint)(255L));
    fmt.Println("b2", (nint)(/* big >> 98 */ 4L), (nint)(/* k64 >> 60 */ 16L), (nint)(/* k64 % 1000 */ 616L), (nint)(/* (k64*2 - 1) & 0xff */ 255L));
    fmt.Println("b3", (nint)(4L), (nint)(5L), (nint)(1L), (nint)(4096L));
    fmt.Println("b4", (uint64)(18446744073709551615UL), (uint64)(9223372036854775808UL), (int64)(4611686018427387904L), (uint8)(unchecked((uint8)(4UL))));
    uint64 u = 18446744073709551615UL;
    uint64 v2 = /* uint64(1<<63) + (1<<64)>>2 */ 13835058055282163712UL;
    fmt.Println("b5", u, v2);
    const nint local = /* (1 << 64) >> 62 */ 4;
    fmt.Println("b7", (nint)(local), (nint)(-16L), (nint)(-17L));
    fmt.Println("b8", (nint)(5L), (nint)(3L), (nint)(5L));
    fmt.Println("b10", (nint)(2L), unchecked((nint)(4611686018427387904L)));
    array<nint> buf = new(4); /* 4L */
    var xs = slice<nint>([1, 2, 3, 4, 5]);
    fmt.Println("g2", len(buf), xs[(nint)(2L)], (nint)(16L), (uint8)(x8 & (unchecked((uint8)(15UL)))));
    uint32 v32 = 0xff;
    nint vi = 7;
    fmt.Println("g3", (uint32)(v32 & (unchecked((uint32)(16777215UL)))), vi + (nint)(4L), vi == (nint)(4L), (float64)vi + 4D);
    show("g4", (nint)(4L));
    show("g5", (int8)((int8)(4L)));
    show("g6", (nint)(/* big >> 98 */ 4L));
    nuint sh = 3;
    nint ish = ((nint)1).Lsh(sh);
    fmt.Println("g9", ish, ((uint8)1).Lsh(sh));
    switch (vi) {
    case var ᴛ when ᴛ == (nint)(4L): {
        fmt.Println("g10 hit");
        break;
    }
    case 7: {
        fmt.Println("g10 seven");
        break;
    }}

}

} // end main_package
