namespace go.SameNamedPackageAliases;

using mk = go.SameNamedPackageAliases.mk_package;
using go.SameNamedPackageAliases;
using util = go.SameNamedPackageAliases.a.util_package;

partial class aliased_package {

partial struct local /*num:uint64*/;

public static nint Count() { return (nint)((local)(uint64)mk.NewFirst()); }

} // end aliased_package
