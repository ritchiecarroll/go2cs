namespace go.SameNamedPackageAliases;

using util = go.SameNamedPackageAliases.a.util_package;
using cutil = go.SameNamedPackageAliases.c.util_package;
using go.SameNamedPackageAliases.a;
using go.SameNamedPackageAliases.c;

partial class flags_package {

internal static (util.Kind, cutil.Mode) Third⁔(/*this*/ Bools b, util.Kind k, cutil.Mode m) {
    return (k.Twice() - ((util.Kind)(uint64)b), (cutil.Mode)(m.Flip() + ((cutil.Mode)(int8)b)));
}

} // end flags_package
