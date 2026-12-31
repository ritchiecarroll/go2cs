namespace go.SameNamedPackageAliases;

using mk = go.SameNamedPackageAliases.mk_package;
using go.SameNamedPackageAliases;
using util = go.SameNamedPackageAliases.a.util_package;

partial class indirect_package {

partial struct first /*num:uint64*/;

public static nint First() { return (nint)((first)(uint64)mk.NewFirst()); }

} // end indirect_package
