namespace go.ForeignPromotionAtRunTime.whose;

using ꓸꓸꓸnint = variadic<nint>;

partial class b_package {

internal static @string v⁔(/*this*/ T _, params ꓸꓸꓸnint xʗp) {
    var x = xʗp.slice();

    return "b.T.v"u8 + tail(x);
}

partial interface W {
    @string v(params ꓸꓸꓸnint ʗp);
}

partial interface G<X> {
    @string v(params variadic<X> ʗp);
}

internal static @string tail<X>(slice<X> x) {
    @string r = "";
    foreach (var _ᴛ1 in range(len(x))) {
        r += "."u8;
    }
    return r;
}

internal partial interface Variadic_type /*dyn*/ {
    @string v(params ꓸꓸꓸnint ʗp);
}

public static partial @string Variadic(any v) {
    @string r = "";
    {
        var (x, ok) = v._<W>(ᐧ); if (ok) {
            r += "W "u8 + x.v(1);
        }
    }
    {
        var (x, ok) = v._<Variadic_type>(ᐧ); if (ok) {
            r += " literal "u8 + x.v();
        }
    }
    {
        var (x, ok) = v._<G<nint>>(ᐧ); if (ok) {
            r += " G "u8 + x.v(1, 2);
        }
    }
    if (v._<G<@string>>(out _)) {
        r += " G[string]"u8;
    }
    return r;
}

internal static @string v⁔(/*this*/ ref P _, params ꓸꓸꓸnint xʗp) {
    var x = xʗp.slice();

    return "b.P.v"u8 + tail(x);
}

internal static @string m⁔(/*this*/ ref P _) { return "b.P.m"; }

partial struct P {
    public nint N;
}

} // end b_package
