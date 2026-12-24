global using Messager = go.ForeignAnonInterfaceAliasAlias.inner_package.Messagerᴛ1;
global using Pair = go.ForeignAnonInterfaceAliasAlias.inner_package.Pairᴛ1;
global using None = object;

namespace go.ForeignAnonInterfaceAliasAlias;

partial class inner_package {

partial interface Messagerᴛ1 /*dyn*/ {
    @string Message();
}

partial interface Pairᴛ1 /*dyn*/ :
    Messager
{
    @string /*old*/ Set(@string s);
}

} // end inner_package
