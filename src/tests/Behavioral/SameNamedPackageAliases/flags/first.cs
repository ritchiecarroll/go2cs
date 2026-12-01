namespace go.SameNamedPackageAliases;

using util = go.SameNamedPackageAliases.a.util_package;
using go.SameNamedPackageAliases.a;

partial class flags_package {

partial struct Bools /*num:uint64*/;

internal static util.Kind First⁔(/*this*/ Bools b, util.Kind k) { return k.Twice() + ((util.Kind)(uint64)b); }

} // end flags_package
