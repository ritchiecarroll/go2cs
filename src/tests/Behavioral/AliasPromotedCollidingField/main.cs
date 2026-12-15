global using Buffer = go.AliasPromotedCollidingField.lib_package.Buffer;

namespace go;

using fmt = fmt_package;
using lib = AliasPromotedCollidingField.lib_package;
using AliasPromotedCollidingField;

partial class main_package {

internal static void main() {
    var buf = Ꮡ(new Buffer());
    buf.of(Buffer.ᏑBuffer).WriteString("foo\n");
    buf.of(Buffer.ᏑBuffer).WriteString("bar\n");
    fmt.Println(buf.Lines(), buf.of(Buffer.ᏑBuffer).Len());
}

} // end main_package
