namespace go;

using fmt = fmt_package;
using lib = PackageVarConstImportInit.lib_package;
using PackageVarConstImportInit;

partial class main_package {

internal static @string started = stamp();

internal static @string stamp() { return "started"; }

internal static void main() {
    var evalᴛ1 = lib.Agent();
    fmt.Println(started, lib.UserAgent, evalᴛ1);
}

} // end main_package
