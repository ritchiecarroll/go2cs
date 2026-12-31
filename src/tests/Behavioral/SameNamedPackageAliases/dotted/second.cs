namespace go.SameNamedPackageAliases;

using util = go.SameNamedPackageAliases.a.util_package;
using go.SameNamedPackageAliases.a;

partial class dotted_package {

partial struct Picker {
}

internal static util.Kind Pick⁔(/*this*/ Picker _, util.Kind k) { return k.Twice(); }

} // end dotted_package
