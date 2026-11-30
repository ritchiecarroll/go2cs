namespace go;

using fmt = fmt_package;
// import _ "PackageVarBlankImportInit/plugin" (init forced in ImportInitializers)
using registry = PackageVarBlankImportInit.registry_package;
using PackageVarBlankImportInit;

partial class main_package {

internal static void main() {
    fmt.Println("main start");
    fmt.Println("registered:", registry.Names());
}

} // end main_package
