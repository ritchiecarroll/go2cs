namespace go;

using fmt = fmt_package;
using @base = PackageVarInitOrderPackages.base_package;
using mid = PackageVarInitOrderPackages.mid_package;
using PackageVarInitOrderPackages;

partial class main_package {

public static nint M1;
internal static void initᴛM1() { M1 = @base.Trace("main.M1", Y1 + 1); }

[GoInit] internal static void initΔ2() { fmt.Println("init main.go"); }

internal static void main() {
    fmt.Println("main", M1, X1, Y1, mid.Sum);
}

} // end main_package
