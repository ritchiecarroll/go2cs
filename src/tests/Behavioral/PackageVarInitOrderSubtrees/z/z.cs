namespace go.PackageVarInitOrderSubtrees;

using fmt = fmt_package;

partial class z_package {

public static readonly ж<@string> ᏑV = new StaticBox<@string>(trace("z"));
public static ref @string V => ref ((StaticBox<@string>)ᏑV).ValueSlot;

internal static @string trace(@string s) {
    fmt.Println(s, "var");
    return s;
}

[GoInit] internal static void init() { fmt.Println("init z"); }

} // end z_package
