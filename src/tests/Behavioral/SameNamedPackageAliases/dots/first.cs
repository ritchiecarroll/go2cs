namespace go.SameNamedPackageAliases;

using static go.SameNamedPackageAliases.a.util_package;
using go.SameNamedPackageAliases.a;
using util = go.SameNamedPackageAliases.a.util_package;

partial class dots_package {

partial struct First {
}

internal static util.Kind Take⁔(/*this*/ First _, util.Kind k) { return k.Twice(); }

} // end dots_package
