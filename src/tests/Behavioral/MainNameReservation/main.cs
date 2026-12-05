namespace go;

using fmt = fmt_package;
using mnrlib = global::go.go.mnrlib_package;
using mnrvar = global::go.go.mnrvar_package;
using global::go.go;

partial class main_package {

public static UntypedInt Main => 5;

internal static void main() {
    fmt.Println(mnrlib.ΔMain, mnrlib.Body, mnrlib.Lookup["main"] == mnrlib.ΔMain);

    var a = (mnrlib.Atom)1;
    switch (a) {
    case var ᴛ when ᴛ == mnrlib.ΔMain: {
        fmt.Println("main atom");
        break;
    }
    default: {
        fmt.Println("other atom");
        break;
    }}

    fmt.Println(mnrvar.ΔMain);
    mnrvar.ΔMain = "w";
    fmt.Println(mnrvar.ΔMain);
    mnrvar.Set("x");
    fmt.Println(mnrvar.ΔMain);

    fmt.Println((nint)(Main), (nint)(Main + 1));

    var t = new mnrlib.T(Main: 3);
    fmt.Println(t.Main, new mnrlib.U().ΔMain());
}

} // end main_package
