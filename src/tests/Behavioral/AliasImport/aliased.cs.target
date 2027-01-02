namespace go;

using fmt = fmt_package;
using al = AliasImportLib_package;

partial class main_package {

internal static partial void aliased() {
    var b = new AliasImportLibꓸB2(V: 7);
    var c = (AliasImportLibꓸB2)new al.Box(V: 8);
    AliasImportLibꓸIntFn f = [GoFunc("aliased.func1")] (nint x) => x * 3;
    fmt.Println("aliased:", b, b.V, c.V, f(2));
}

} // end main_package
