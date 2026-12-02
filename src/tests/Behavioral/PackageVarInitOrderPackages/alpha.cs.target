namespace go;

using fmt = fmt_package;
using mid = PackageVarInitOrderPackages.mid_package;
using PackageVarInitOrderPackages;

partial class main_package {

public static nint Y1;
internal static void initᴛY1() { Y1 = mid.Sum * 2; }

public static nint Z1;
internal static void initᴛZ1() { Z1 = func([GoFunc("init.func1")] nint () => {
    fmt.Println("init var main.Z1");
    return 0;
})(); }

internal static void initΔ1() { fmt.Println("init alpha.go", Z1); }

} // end main_package
