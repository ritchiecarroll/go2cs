namespace go.PackageVarInitOrderSubtrees;

using fmt = fmt_package;
using a = go.PackageVarInitOrderSubtrees.a_package;
using go.PackageVarInitOrderSubtrees;

partial class c_package {

public static readonly ж<@string> ᏑV = new StaticBox<@string>(trace("c", a.V));
public static ref @string V => ref ((StaticBox<@string>)ᏑV).ValueSlot;

internal static @string trace(@string s, @string dep) {
    fmt.Println(s, "var, after", dep);
    return s;
}

[GoInit] internal static void init() { fmt.Println("init c"); }

} // end c_package
