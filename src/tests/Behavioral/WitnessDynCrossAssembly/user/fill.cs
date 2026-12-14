namespace go.WitnessDynCrossAssembly;

using fmt = fmt_package;
using decl = go.WitnessDynCrossAssembly.decl_package;
using go.WitnessDynCrossAssembly;

partial class user_package {

partial struct U {
    public @string S;
}

internal static void Set⁔(/*this*/ ref U u, @string s) { u.S = "u:"u8 + s; }

public static @string Fill() {
    return fmt.Sprint(decl.Fill<U, decl.SetterΔshapeDyn<ж<U>, U>>("y", "z"), " ", decl.Fill<decl.L, decl.LжSetterΔshape>("w"), " ", decl.Own);
}

} // end user_package
