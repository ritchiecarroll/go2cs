namespace go;

using fmt = fmt_package;
using @base = PackageVarInitOrderPackages.base_package;
using PackageVarInitOrderPackages;

partial class main_package {

public static nint X1 = @base.Trace("main.X1", 5);

[GoInit] internal static void init() { fmt.Println("init Zeta.go"); }

} // end main_package
