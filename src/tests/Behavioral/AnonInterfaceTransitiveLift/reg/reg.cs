namespace go.AnonInterfaceTransitiveLift;

using rf = go.AnonInterfaceTransitiveLift.rf_package;
using go.AnonInterfaceTransitiveLift;

partial class reg_package {

partial struct Types {
    internal nint @base;
}

internal static (nint, error) FindByName⁔(/*this*/ ref Types t, rf.FullName name) { return (t.@base + len(name), default); }

public static ж<Types> Global = Ꮡ(new Types(@base: 40));

} // end reg_package
