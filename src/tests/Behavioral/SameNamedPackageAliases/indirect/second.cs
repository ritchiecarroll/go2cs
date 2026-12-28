namespace go.SameNamedPackageAliases;

using mk = go.SameNamedPackageAliases.mk_package;
using go.SameNamedPackageAliases;
using util = go.SameNamedPackageAliases.b.util_package;

partial class indirect_package {

partial struct second /*num:int32*/;

public static nint Second() { return (nint)((second)(int32)mk.NewKind()); }

} // end indirect_package
