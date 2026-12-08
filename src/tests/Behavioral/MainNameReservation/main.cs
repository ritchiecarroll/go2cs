namespace go;

using fmt = fmt_package;
using mnrlib = global::go.go.mnrlib_package;
using mnrvar = global::go.go.mnrvar_package;
using global::go.go;

partial class main_package {

public static UntypedInt ΔMain => 5;

internal static void main() {
    fmt.Println(mnrlib.Main, mnrlib.Body, mnrlib.Lookup["main"] == mnrlib.Main);

    var a = (mnrlib.Atom)1;
    switch (a) {
    case var ᴛ when ᴛ == mnrlib.Main: {
        fmt.Println("main atom");
        break;
    }
    default: {
        fmt.Println("other atom");
        break;
    }}

    fmt.Println(mnrvar.Main);
    mnrvar.Main = "w";
    fmt.Println(mnrvar.Main);
    mnrvar.Set("x");
    fmt.Println(mnrvar.Main);

    fmt.Println((nint)(ΔMain), (nint)(ΔMain + 1));

    var t = new mnrlib.T(Main: 3);
    fmt.Println(t.Main, new mnrlib.U().ΔMain());
}

} // end main_package
