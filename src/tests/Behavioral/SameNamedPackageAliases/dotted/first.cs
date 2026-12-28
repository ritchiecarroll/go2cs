namespace go.SameNamedPackageAliases;

using static go.SameNamedPackageAliases.b.util_package;
using util = go.SameNamedPackageAliases.b.util_package;

partial class dotted_package {

partial struct Taker {
    internal nint n;
}

public static ж<Taker> NewTaker(nint n) { return Ꮡ(new Taker(n)); }

internal static util.Kind Take⁔(/*this*/ ref Taker t, util.Kind k) { return k + ((util.Kind)(int32)t.n); }

} // end dotted_package
