namespace go.SameNamedPackageAliases;

using util = go.SameNamedPackageAliases.a.util_package;
using go.SameNamedPackageAliases.a;

partial class tags_package {

partial struct Tagger {
    internal util.Kind k;
}

internal static (util.Kind, bool) With⁔(/*this*/ Tagger t, util.Kind k) { return (k.Twice() + t.k, t.k == 0); }

} // end tags_package
