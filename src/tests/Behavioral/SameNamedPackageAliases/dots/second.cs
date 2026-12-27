namespace go.SameNamedPackageAliases;

using static go.SameNamedPackageAliases.b.util_package;
using go.SameNamedPackageAliases.b;
using util = go.SameNamedPackageAliases.b.util_package;

partial class dots_package {

partial struct Second {
}

internal static util.Kind Take⁔(/*this*/ Second _, util.Kind k) { return k.Negate(); }

} // end dots_package
