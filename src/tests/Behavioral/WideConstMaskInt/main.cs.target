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

internal static void main() {
    counts();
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
