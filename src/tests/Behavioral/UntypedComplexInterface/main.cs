namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedComplex d => /* 2 + 3i */ 2D + 3D.i();

internal static UntypedComplex e => /* 1i */ 1D.i();

internal static UntypedComplex half => /* d / 2 */ 1D + 1.5D.i();

internal static complex64 typed => /* 1 + 1i */ 1F + 1F.i();

internal static any boxed() { return e; }

internal static void main() {
    fmt.Println(d, e, half);
    fmt.Printf("%T %v %T %v\n"u8, d, d, half, half);
    fmt.Println(fmt.Sprint(d), fmt.Sprintf("%v|%.1f"u8, /* d + 1 */ 3D + 3D.i(), d));

    any x = d;
    fmt.Printf("var: %T %v\n"u8, x, x);

    var xs = slice<any>([d, e]);
    fmt.Printf("slice: %T %v\n"u8, xs[0], xs);

    var m = new map<@string, any>{["d"] = d};
    fmt.Printf("map: %T %v\n"u8, m["d"], m["d"]);

    var r = boxed();
    fmt.Printf("return: %T %v\n"u8, r, r);

    var ch = new channel<any>(1);
    ch.ᐸꟷ(d);
    fmt.Printf("chan: %T %v\n"u8, ᐸꟷ(ch), AreEqual(x, ((any)(complex128)d)));

    complex128 c = d;
    fmt.Printf("near: %T %v %T %v %v %v\n"u8, c, c, typed, typed, real(d), imag(d));
}

} // end main_package
