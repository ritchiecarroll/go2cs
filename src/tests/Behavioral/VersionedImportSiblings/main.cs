namespace go;

using fmt = fmt_package;
using vslib2 = go.vslib.v2.vslib_package;
using Δvslib = go.vslib.v3.vslib_package;
using ylib2 = go.ylib.v2.ylib_package;
using Δylib = go.ylib.v3.ylib_package;
using go.vslib.v2;
using go.vslib.v3;
using go.ylib.v3;

partial class main_package {

internal static void main() {
    var a = vslib2.New(5);
    var b = Δvslib.New(5);
    fmt.Println(a.Major(), a.N());
    fmt.Println(b.Major(), b.N());

    ylib2.Node x = ylib2.Parse("x");
    Δylib.Node y = Δylib.Parse("y");
    fmt.Println(x.Tag, y.Tag);

    fmt.Println(vslib2.Loaded, Δvslib.Loaded, ylib2.Loaded, Δylib.Loaded);
}

} // end main_package
