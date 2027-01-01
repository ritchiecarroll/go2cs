namespace go.PointerMethodForeignConstraint;

using low = go.PointerMethodForeignConstraint.low_package;
using go.PointerMethodForeignConstraint;
using ꓸꓸꓸstring = variadic<@string>;

partial class base_package {

partial struct Proxy {
    public @string S;
}

internal static error Build⁔(/*this*/ ref Proxy p, @string s) {
    if (s == ""u8) {
        return low.ErrEmpty;
    }
    p.S = "proxy "u8 + s;
    return default;
}

internal static @string Name⁔(/*this*/ ж<Proxy> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "nil proxy";
    }
    return p.S;
}

public static partial (slice<ж<N>> @out, error err) All<N, TΔBuildable>(params ꓸꓸꓸstring keysʗp)
    /* where T : low.Buildable[N] (erased: T renders as ж<N>) */
    where TΔBuildable : struct, low.BuildableΔshape<ж<N>, N>
{
    slice<ж<N>> @out = default;
    var keys = keysʗp.sslice();

    foreach (var (_, k) in range(keys)) {
        ж<N> n = @new<N>();
        var errΔ1 = TΔBuildable.Build(n, k); if (errΔ1 != nil) {
            return (@out, errΔ1);
        }
        @out = append(@out, n);
    }
    return (@out, default);
}

} // end base_package
