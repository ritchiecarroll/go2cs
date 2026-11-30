namespace go.PackageVarBlankImportInit;

using fmt = fmt_package;
using registry = go.PackageVarBlankImportInit.registry_package;
using go.PackageVarBlankImportInit;

partial class plugin_package {

internal static bool _ᴛ1ʗ = announce("plugin-var");

internal static bool announce(@string name) {
    fmt.Println("plugin var initializer");
    return registry.Register(name);
}

[GoInit] internal static void init() {
    fmt.Println("plugin init");
    registry.Register("plugin-init");
}

} // end plugin_package
