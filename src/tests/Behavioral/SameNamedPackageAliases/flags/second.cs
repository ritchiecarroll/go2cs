global using A2 = go.SameNamedPackageAliases.b.util_package.Kind;

namespace go.SameNamedPackageAliases;

using util = go.SameNamedPackageAliases.b.util_package;
using go.SameNamedPackageAliases.b;

partial class flags_package {

internal static util.Kind Second⁔(/*this*/ Bools b, util.Kind k) { return k.Negate() + ((util.Kind)(int32)b); }

} // end flags_package
