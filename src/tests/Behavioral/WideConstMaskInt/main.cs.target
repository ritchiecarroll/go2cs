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
    fmt.Println(x << (int)(/* big & 63 */ 0UL));
    fmt.Println(x << (int)(/* big >> 65 & 63 */ 32UL));
    nint n = 5;
    fmt.Println(n << (int)((nuint)(7UL)));
    fmt.Println(n >> (int)(/* big >> 70 */ 1UL));
    n <<= (int)((nuint)(3UL));
    fmt.Println(n);
}

partial struct octet /*num:uint8*/;

partial struct mode /*num:uint32*/;

// Hoisted Go big-integer constant (single parse; Go folds constants at compile time)
private static readonly GoBigConst localᶜ = GoBigConst.Parse("1237940039285380274899198789");

internal static void unsigned() {
    GoBigConst local = /* 1<<90 | 0x12345 */
            localᶜ;
    uint8 a = (uint8)(/* mask & 200 */ 200UL);
    uint16 b = (uint16)(/* mask & 0xffff */ 65535UL);
    uint32 c = (uint32)(/* mask & 0xffff_ffff */ 4294967295UL);
    octet d = (octet)(/* mask & 7 */ 7UL);
    word e = (uint16)(/* mask & 300 */ 300UL);
    mode f = (mode)(/* mask>>40&0xffff_ffff | 1 */ 4294967295UL);
    uint8 g = (uint8)(/* local >> 90 */ 1UL);
    uint8 h = (uint8)(/* local % 256 */ 69UL);
    uint32 i = (uint32)(/* (big - 1) >> 40 */ 1073741823UL);
    uint16 j = (uint16)(/* mask/(1<<70) - 1 */ 1022UL);
    uint8 k = (uint8)(/* ^neg & 0x7f */ 127UL);
    fmt.Println(a, b, c, d, e, f, g, h, i, j, k);
    a += (uint8)(/* mask & 3 */ 3UL);
    a |= (uint8)((uint8)(/* mask & 1 */ 1UL));
    d ^= (octet)((octet)(/* mask & 5 */ 5UL));
    fmt.Println(a, d, a == (uint8)(/* mask & 203 */ 203UL), slice<uint8>([(uint8)(/* mask & 9 */ 9UL), 1]), new map<octet, word>{[(octet)(/* mask & 1 */ 1UL)] = (uint16)(/* mask & 2 */ 2UL)});
    fmt.Printf("%T %T\n"u8, (octet)(/* mask & 3 */ 3UL), (uint16)((uint16)(/* mask & 3 */ 3UL)));
    fmt.Println(small((uint8)(/* mask & 200 */ 200UL)), (uint8)((uint8)(/* mask & 200 */ 200UL)), (octet)(201UL), (uint8)(a + (uint8)(/* mask & 63 */ 63UL)));
}

internal static uint8 small(uint8 v) { return (uint8)(v + 100); }

internal static void main() {
    counts();
    unsigned();
    var (x, s) = ((uint64)3, slice<nint>([1, 2, 3, 4]));
    uint8 u8 = 1;
    fmt.Println(x << (int)(/* big&63 | 2 */ 2UL), x << (int)(/* mask &^ (mask - 3) & 7 */ 3UL), x >> (int)(/* mask & 1 */ 1UL), (uint8)(u8 << (int)(/* mask & 3 */ 3UL)));
    fmt.Println(s[(nint)(/* mask & 1 */ 1L)], s[..(int)((nint)(/* mask & 3 */ 3L))], (nint)(/* 1 << (mask & 5) */ 32L), x << (int)((nuint)((nuint)(/* mask & 2 */ 2UL))));
    x <<= (int)(/* mask & 3 */ 3UL);
    nint n = 100;
    n >>= (int)(/* (mask ^ (mask - 1)) & 7 */ 1UL);
    fmt.Println(x, n, (nint)(/* big & 0xff */ 0L), (nint)(/* mask & 0xff */ 255L), (nint)(/* neg >> 68 */ -4L), unchecked((nint)(/* mask & 0xffff_ffff_ff */ 1099511627775L)));
    nint i = (nint)(/* mask & 15 */ 15L);
    int8 i8 = (int8)(/* mask & 7 */ 7L);
    nuint u = (nuint)(/* mask & 31 */ 31UL);
    float64 f = /* mask & 3 */ 3D;
    i += (nint)(/* mask & 1 */ 1L);
    fmt.Println(i, i8, u, f, i == (nint)(/* mask & 31 */ 31L), (float64)(float64)big);
    any a = (nint)(/* mask & 9 */ 9L);
    fmt.Printf("%T %v\n"u8, a, a);
    nint k = (nint)(/* mask&6 | 1 */ 7L);
    fmt.Println(k, new slice<nint>((nint)(/* mask & 3 */ 3L)));
    switch (n) {
    case var ᴛ when ᴛ == (nint)(/* mask & 63 */ 63L): {
        fmt.Println("63");
        break;
    }
    case var ᴛ when ᴛ == (nint)(/* mask & 3 */ 3L): {
        fmt.Println("3");
        break;
    }}

}

} // end main_package
