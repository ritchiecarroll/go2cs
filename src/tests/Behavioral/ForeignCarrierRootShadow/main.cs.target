namespace go;

using fmt = fmt_package;
using carriershadow = global::go.go.carriershadow_package;
using hooklib = ForeignCarrierRootShadow.hooklib_package;
using ForeignCarrierRootShadow;
using global::go.go;

partial class main_package {

partial struct Config {
    internal hooklibꓸHook hook;
    internal @string name;
}

internal static void main() {
    var c = new Config(hook: hooklib.Default(), name: "cfg");
    fmt.Println(c.name, c.hook, carriershadow.Two());

    c.hook = (nint)42;
    fmt.Println(c.hook);
}

} // end main_package
