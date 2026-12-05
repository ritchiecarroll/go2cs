namespace go;

using fmt = fmt_package;
using Δio = io_package;
using fsx = PointerEmbedQualified.io.fsx_package;
using wrap = PointerEmbedQualified.wrap_package;
using PointerEmbedQualified;
using PointerEmbedQualified.io;
using go.io;

partial class main_package {

internal static void main() {
    var a = fsx.New("read");
    var b = wrap.New("write");
    fmt.Println(a.Op, a.Path, a.N);
    fmt.Println(b.Op, b.Path, AreEqual(b.Err, Δio.EOF), b.N);
    fmt.Println(a.PathError.Value.Error());
    fmt.Println(b.PathError.Value.Error());
}

} // end main_package
