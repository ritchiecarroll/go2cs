namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Kind /*num:uint8*/;

partial struct Port /*num:uint16*/;

partial struct Mode /*num:uint32*/;

internal static void declared() {
    Kind a = (Kind)(4UL);
    Kind b = (Kind)(4UL);
    Port c = (Port)(1024UL);
    Mode d = (Mode)(1073741824UL);
    Kind e = (Kind)(240UL);

    fmt.Println(a, b, c, d, e);
    fmt.Printf("%T %T %T %T %T\n"u8, a, b, c, d, e);
}

internal static void converted() {
    var a = (Kind)(4UL);
    var b = (Port)(16384UL);

    fmt.Println(a, b);
    fmt.Printf("%T %T\n"u8, a, b);
}

internal static @string show(Kind k, Port p) {
    return fmt.Sprint(k, p);
}

internal static void plain() {
    uint8 a = unchecked((uint8)(4UL));
    uint16 b = unchecked((uint16)(1024UL));
    int8 c = (int8)((1099511627776L).Rsh((uint64)38));
    uint64 d = (uint64)(((1099511627776L) >> 38));

    fmt.Println(a, b, c, d);
}

internal static void small() {
    Kind a = ((1 << 4) >> 2);
    Port b = (1 << 10) + 3;
    Mode c = (Mode)(420 | 1 << 9);

    fmt.Println(a, b, c);
}

internal static void main() {
    declared();
    converted();
    fmt.Println(show((Kind)(4UL), (Port)(1024UL)));
    plain();
    small();
}

} // end main_package
