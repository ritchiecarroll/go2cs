namespace go.SameNamedPackageAliases;

using butil = go.SameNamedPackageAliases.b.util_package;
using go.SameNamedPackageAliases.b;
using util = go.SameNamedPackageAliases.b.util_package;

partial class tags_package {

public static butil.Kind Third() { return ((butil.Kind)3).Negate(); }

} // end tags_package
