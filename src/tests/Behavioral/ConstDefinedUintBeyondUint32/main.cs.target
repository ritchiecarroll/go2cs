namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Word /*num:nuint*/;

partial struct Wide /*num:uint64*/;

partial struct Addr /*num:uintptr*/;

internal static Word word => 3;

internal static Wide wide => 3;

internal static Addr addr => 3;

internal static Word product => /* word * 5000000000 */ unchecked((Word)15000000000UL);

internal static Word sum => /* word + 5000000000 */ unchecked((Word)5000000003UL);

internal static Word shifted => /* word << 33 */ unchecked((Word)25769803776UL);

internal static Word converted => /* Word(1 << 40) */ unchecked((Word)1099511627776UL);

internal static Word small => /* word * 5 */ 15;

internal static Word top => /* ^Word(0) */ unchecked((Word)18446744073709551615);

internal static Word half => /* ^Word(0) >> 1 */ unchecked((Word)9223372036854775807UL);

internal static Wide wideProduct => /* wide * 5000000000 */ unchecked((Wide)15000000000);

internal static Addr addrProduct => /* addr * 5000000000 */ unchecked((Addr)15000000000UL);

internal static void main() {
    fmt.Println(product, sum, shifted, converted, small, top, half);
    fmt.Printf("%T %T %T %T\n"u8, product, shifted, converted, top);
    fmt.Println(wideProduct, addrProduct);
    fmt.Printf("%T %T\n"u8, wideProduct, addrProduct);

    Word a = word * unchecked((nuint)5000000000UL);
    Word b = word * unchecked((nuint)5000000000UL);

    fmt.Println(a, b, a == product, b + 1);
}

} // end main_package
