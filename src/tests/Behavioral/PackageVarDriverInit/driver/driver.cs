namespace go.PackageVarDriverInit;

using registry = go.PackageVarDriverInit.registry_package;
using go.PackageVarDriverInit;

partial class driver_package {

[GoInit] internal static void init() { registry.Register("d", "ok"); }

} // end driver_package
