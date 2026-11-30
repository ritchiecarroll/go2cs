namespace go;

using fmt = fmt_package;
using b = PackageVarInitOrderSubtrees.b_package;
using c = PackageVarInitOrderSubtrees.c_package;
using PackageVarInitOrderSubtrees;

partial class main_package {

internal static @string top = trace(b.V + c.V);

internal static @string trace(@string s) {
    fmt.Println("main var, after", s);
    return s;
}

[GoInit] internal static void init() { fmt.Println("init main"); }

internal static void main() {
    fmt.Println("main", top);
}

} // end main_package
