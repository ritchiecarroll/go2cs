global using Any = object;
global using Fn = System.Func<nint, nint>;
global using M = go.map<go.@string, go.KeywordPackageTypeAlias.in_package.Aᴛ1>;
global using Err = go.ж<go.KeywordPackageTypeAlias.in_package.E>;
global using I = go.KeywordPackageTypeAlias.in_package.Iᴛ1;

namespace go.KeywordPackageTypeAlias;

using fmt = fmt_package;

partial class in_package {

partial struct E {
    public nint N;
}

internal static @string Kind⁔(/*this*/ E e) { return "e"; }

partial struct Kind /*num:nint*/;

public partial interface Iᴛ1 /*dyn*/ {
    @string Kind();
}

internal static @string String⁔(/*this*/ Kind k) { return fmt.Sprint("k", (nint)k); }

public static Kind Lo => 1;

} // end in_package
