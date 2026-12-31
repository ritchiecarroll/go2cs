namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct idx /*num:nuint*/;

partial struct cnt /*num:nint*/;

internal static void main() {
    var a = slice<nint>([10, 20, 30, 40, 50]);

    idx lo = 1;
    idx hi = 4;
    fmt.Println(a.slice((uint64)(lo), (uint64)(hi)));

    cnt sh = 3;
    fmt.Println(((uint64)1).Lsh((int64)(sh)));

    fmt.Println(a.slice((uint64)(lo + 1), (uint64)(hi)));
}

} // end main_package
