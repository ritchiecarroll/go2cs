namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedInt bias => 1023;

internal static UntypedInt bits => 0x7FF8000000000000;

internal static void main() {
    var s = slice<nint>([52, 40, 33]);

    fmt.Println((uint64)(((uint64)(bias - 1)).Lsh((int64)(s[0]))));
    fmt.Println((uint64)(((uint64)(bias - 1)).Lsh((int64)(s[1]))));

    fmt.Println((uint64)(((uint64)(bits - 1)).Rsh((int64)(s[0]))));
    fmt.Println((uint64)(((uint64)(bits - 1)).Rsh((int64)(s[2]))));
}

} // end main_package
