namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void declared() {
    uint64 a = 123456789000UL;
    uint32 b = unchecked((uint32)(4294901760UL));
    uint64 c = 1000000000000UL;
    nuint d = unchecked((nuint)(123456789000UL));
    uintptr e = (nuint)(/* 2e9 + 2e9 */ 4000000000UL);

    fmt.Println(a, b, c, d, e);
}

internal static void converted() {
    var a = (uint64)(123456789000UL);
    var b = (uint32)(unchecked((uint32)(4294901760UL)));
    var c = (uint64)(1000000000000UL) + 1;

    fmt.Println(a, b, c);
    fmt.Printf("%T %T %T\n"u8, a, b, c);
}

internal static @string argument(uint64 v, uint32 w) {
    return fmt.Sprint(v, w);
}

internal static void signed() {
    int64 a = 123456789000L;
    nint b = unchecked((nint)(123456789000L));
    int64 c = -123456789000L;

    fmt.Println(a, b, c);
}

internal static void inRange() {
    uint64 a = 3 + 4;
    uint32 b = 1000 * 1000;
    float64 c = 123456789.0D * 1000D;
    uint8 d = 2 * 100;

    fmt.Println(a, b, c, d);
}

internal static void main() {
    declared();
    converted();
    fmt.Println(argument(123456789000UL, unchecked((uint32)(4294901760UL))));
    signed();
    inRange();
}

} // end main_package
