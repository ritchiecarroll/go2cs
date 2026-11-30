namespace go.PackageVarInitOrderSubtrees;

using fmt = fmt_package;
using z = go.PackageVarInitOrderSubtrees.z_package;
using go.PackageVarInitOrderSubtrees;

partial class b_package {

public static readonly ж<@string> ᏑV = new StaticBox<@string>(trace("b", z.V));
public static ref @string V => ref ((StaticBox<@string>)ᏑV).ValueSlot;

internal static @string trace(@string s, @string dep) {
    fmt.Println(s, "var, after", dep);
    return s;
}

[GoInit] internal static void init() { fmt.Println("init b"); }

} // end b_package
