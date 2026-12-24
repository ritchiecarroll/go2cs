global using word = ushort;

namespace go;

using fmt = fmt_package;

partial class main_package {

internal static readonly GoBigConst big = /* 1 << 70 */
    GoBigConst.Parse("1180591620717411303424");
internal static readonly GoBigConst mask = /* 1<<80 - 1 */
    GoBigConst.Parse("1208925819614629174706175");
internal static readonly GoBigConst neg = /* -big */
    GoBigConst.Parse("-1180591620717411303424");

internal static void counts() {
    var x = (uint64)1;
    fmt.Println(x << (int)(0L));
    fmt.Println(x << (int)(32L));
    nint n = 5;
    fmt.Println(n << (int)(7L));
    fmt.Println(n >> (int)(big >> 70));
    n <<= (int)(3L);
    fmt.Println(n);
}

partial struct octet /*num:uint8*/;

partial struct mode /*num:uint32*/;

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static readonly GoBigConst localᶜ = GoBigConst.Parse("1237940039285380274899198789");

internal static void unsigned() {
    GoBigConst local = /* 1<<90 | 0x12345 */
            localᶜ;
    uint8 a = (uint8)(200UL);
    uint16 b = (uint16)(65535UL);
    uint32 c = (uint32)(4294967295UL);
    octet d = (octet)(7UL);
    word e = (uint16)(300UL);
    mode f = (mode)(4294967295UL);
    uint8 g = (uint8)(1UL);
    uint8 h = (uint8)(69UL);
    uint32 i = (uint32)(1073741823UL);
    uint16 j = (uint16)(1022UL);
    uint8 k = (uint8)(127UL);
    fmt.Println(a, b, c, d, e, f, g, h, i, j, k);
    a += (uint8)(3UL);
    a |= (uint8)((uint8)(1UL));
    d ^= (octet)((octet)(5UL));
    fmt.Println(a, d, a == (uint8)(203UL), slice<uint8>([(uint8)(9UL), 1]), new map<octet, word>{[(octet)(1UL)] = (uint16)(2UL)});
    fmt.Printf("%T %T\n"u8, (octet)(3UL), (uint16)((uint16)(3UL)));
    fmt.Println(small((uint8)(200UL)), (uint8)((uint8)(200UL)), (octet)(201UL), (uint8)(a + (uint8)(63UL)));
}

internal static uint8 small(uint8 v) { return (uint8)(v + 100); }

internal static void main() {
    counts();
    unsigned();
    var (x, s) = ((uint64)3, slice<nint>([1, 2, 3, 4]));
    uint8 u8 = 1;
    fmt.Println(x << (int)(2L), x << (int)(3L), x >> (int)(1L), (uint8)(u8 << (int)(3L)));
    fmt.Println(s[(nint)(1L)], s[..(int)((nint)(3L))], (nint)(32L), x << (int)((nuint)((nuint)(2UL))));
    x <<= (int)(3L);
    nint n = 100;
    n >>= (int)(1L);
    fmt.Println(x, n, (nint)(0L), (nint)(255L), (nint)(-4L), unchecked((nint)(1099511627775L)));
    nint i = (nint)(15L);
    int8 i8 = (int8)(7L);
    nuint u = (nuint)(31UL);
    float64 f = /* mask & 3 */ 3D;
    i += (nint)(1L);
    fmt.Println(i, i8, u, f, i == (nint)(31L), (float64)(float64)big);
    any a = (nint)(9L);
    fmt.Printf("%T %v\n"u8, a, a);
    nint k = (nint)(7L);
    fmt.Println(k, new slice<nint>((nint)(3L)));
    switch (n) {
    case var ᴛ when ᴛ == (nint)(63L): {
        fmt.Println("63");
        break;
    }
    case var ᴛ when ᴛ == (nint)(3L): {
        fmt.Println("3");
        break;
    }}

}

} // end main_package
