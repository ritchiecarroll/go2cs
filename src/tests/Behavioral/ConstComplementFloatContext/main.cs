namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void declared() {
    float32 a = ~0;
    float64 b = ~0;
    float64 c = ~5 + 1D;
    float32 d = -(~0);
    float64 e = /* ^0 * 2.5 */ -2.5D;
    complex128 f = ~0;

    fmt.Println(a, b, c, d, e, f);
}

internal static void converted() {
    var a = (float64)(~0);
    var b = (float32)(~7);
    var c = (float64)(~(2 + 3));

    fmt.Println(a, b, c);
    fmt.Printf("%T %T %T\n"u8, a, b, c);
}

internal static void wide() {
    float64 a = ~0x7FFFFFFF;
    float64 b = ~unchecked((nint)0xFFFFFFFFL);
    float64 c = ~(1099511627776L);

    fmt.Println(a, b, c);
}

internal static @string argument(float64 v, float32 w) {
    return fmt.Sprint(v, w);
}

internal static void integers() {
    nint a = ~0;
    int64 b = ~5;
    uint8 c = (uint8)(~0 & 0xF);

    fmt.Println(a, b, c);
}

internal static void main() {
    declared();
    converted();
    wide();
    fmt.Println(argument(~0, ~1));
    integers();
}

} // end main_package
