namespace go;

using fmt = fmt_package;
using iface = AnonInterfaceTransitiveLift.iface_package;
using reg = AnonInterfaceTransitiveLift.reg_package;
using AnonInterfaceTransitiveLift;
using rf = AnonInterfaceTransitiveLift.rf_package;

partial class main_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string abcdˢ = "abcd"u8;

internal static void main() {
    var @in = new ifaceꓸInput(Resolver: new reg_Typesжinterface{FindByName(name AnonInterfaceTransitiveLift/rf.FullName) (int, error)}(reg.Global), Depth: 1);
    var (v, err) = @in.Resolver.FindByName((@string)"ab");
    fmt.Println(v + @in.Depth, err == nil);

    var other = new ifaceꓸInput(Resolver: new reg_Typesжinterface{FindByName(name AnonInterfaceTransitiveLift/rf.FullName) (int, error)}(Ꮡ(new reg.Types())), Depth: 2);
    var (w, _) = other.Resolver.FindByName(abcdˢ);
    fmt.Println(w + other.Depth);

    ifaceꓸInput none = default;
    fmt.Println(none.Resolver == nil, none.Depth);
}

} // end main_package
