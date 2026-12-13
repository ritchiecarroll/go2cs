namespace go.ForeignAliasFieldAccess;

using aliaslib = go.ForeignAliasFieldAccess.aliaslib_package;
using go.ForeignAliasFieldAccess;
using unicode = unicode_package;

partial class apilib_package {

public static ж<unicode.Range16> New(uint16 lo, uint16 hi) {
    return Ꮡ(new aliaslibꓸR16(Lo: lo, Hi: hi, Stride: 1));
}

public static ж<aliaslibꓸSelf> NewSelf(nint n) {
    return Ꮡ(new aliaslibꓸSelf(N: n));
}

} // end apilib_package
