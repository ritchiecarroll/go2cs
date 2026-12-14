namespace go;

using fmt = fmt_package;
using vlib2 = go.vlib.v2.vlib_package;
using Δvlib = go.vlib.v3.vlib_package;
using ylib2 = go.ylib.v2.ylib_package;
using Δylib = go.ylib.v3.ylib_package;
using go.vlib.v2;
using go.vlib.v3;
using go.ylib.v3;

partial class main_package {

internal static void main() {
    var a = vlib2.New(5);
    var b = Δvlib.New(5);
    fmt.Println(a.Major(), a.N());
    fmt.Println(b.Major(), b.N());

    ylib2.Node x = ylib2.Parse("x");
    Δylib.Node y = Δylib.Parse("y");
    fmt.Println(x.Tag, y.Tag);

    fmt.Println(vlib2.Loaded, Δvlib.Loaded, ylib2.Loaded, Δylib.Loaded);
}

} // end main_package
