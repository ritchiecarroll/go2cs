global using Messager = go.TypeSwitchInterfaceAliasCase.lib_package.Messagerᴛ1;
global using Temporary = go.TypeSwitchInterfaceAliasCase.lib_package.Temporaryᴛ1;

namespace go.TypeSwitchInterfaceAliasCase;

partial class lib_package {

public partial interface Messagerᴛ1 /*dyn*/ {
    @string Message();
}

public partial interface Temporaryᴛ1 /*dyn*/ :
    error
{
    bool Temporary();
}

public static @string Kind(any v) {
    switch (v.type()) {
    case {} ΔvΔ1 when ΔvΔ1._<Temporary>(out var vΔ1): {
        return "temporary "u8 + vΔ1.Error();
    }
    case {} ΔvΔ1 when ΔvΔ1._<Messager>(out var vΔ1): {
        return "messager "u8 + vΔ1.Message();
    }}
    return "other";
}

} // end lib_package
