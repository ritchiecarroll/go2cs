namespace go;

using fmt = fmt_package;
using compiler = MainGoLibraryName.compiler_package;
using MainGoLibraryName;

partial class main_package {

internal static void main() {
    var ctx = compiler.NewContext("root", nil);
    var child = compiler.NewContext("items", ctx);
    fmt.Println(child.Description());
    fmt.Println(compiler.Version, compiler.Kind(ctx));
}

} // end main_package
