namespace go;

using fmt = fmt_package;
using lib = PackageVarPanicImportInit.lib_package;
using PackageVarPanicImportInit;

partial class main_package {

internal static nint size = measure(len(lib.Table));

internal static nint measure(nint n) {
    fmt.Println("main var must not run");
    return n;
}

[GoInit] internal static void init() { fmt.Println("init main must not run"); }

internal static void main() {
    fmt.Println("main must not run", size);
}

} // end main_package
