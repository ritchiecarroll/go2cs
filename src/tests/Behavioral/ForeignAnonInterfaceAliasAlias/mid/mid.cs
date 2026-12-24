global using Messager = go.ForeignAnonInterfaceAliasAlias.inner_package.Messagerᴛ1;
global using Pair = go.ForeignAnonInterfaceAliasAlias.inner_package.Pairᴛ1;
global using None = object;

namespace go.ForeignAnonInterfaceAliasAlias;

using inner = go.ForeignAnonInterfaceAliasAlias.inner_package;
using go.ForeignAnonInterfaceAliasAlias;

partial class mid_package {

partial struct Text /*@string*/;

internal static @string Message⁔(/*this*/ Text t) { return "text "u8 + ((@string)t); }

public static partial @string Describe(Messager m) {
    if (m == nil) {
        return "nothing";
    }
    return "<"u8 + m.Message() + ">"u8;
}

} // end mid_package
