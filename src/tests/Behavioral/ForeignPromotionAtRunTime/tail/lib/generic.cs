namespace go.ForeignPromotionAtRunTime.tail;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class lib_package {

partial struct V {
    public nint N;
}

internal static @string arg⁔(/*this*/ V s, params ꓸꓸꓸnint cʗp) {
    var c = cʗp.slice();

    return fmt.Sprint("V.arg ", s.N, c);
}

internal static @string one⁔(/*this*/ V s, nint c) { return fmt.Sprint("V.one ", s.N, c); }

partial interface args<T> {
    @string arg(params variadic<T> ʗp);
}

partial interface ones<T> {
    @string one(T _);
}

internal partial interface Try_type<T> /*dyn*/ {
    @string arg(params variadic<T> ʗp);
}

public static partial @string /*r*/ Try<T>(any v, T t) { @string r = default; GoFrame ᒐ = default; try {
    t = t.ΔCopy();

    defer([GoFunc("Try[...].func1")] () => {
        var e = recover(); if (e != nil) {
            var evalᴛ1 = fmt.Sprint(" panic ", e);
            r += evalᴛ1;
        }
    }, ref ᒐ);
    var (xΔ1, okΔ1) = v._<ones<T>>(ᐧ); if (okΔ1) {
        var evalᴛ2 = xΔ1.one(t);
        r += evalᴛ2;
    }
    var (x, ok) = v._<args<T>>(ᐧ);
    var evalᴛ3 = fmt.Sprint(" ", ok, " ");
    r += evalᴛ3;
    if (ok) {
        var evalᴛ4 = x.arg(t.ΔCopy(), t.ΔCopy());
        r += evalᴛ4;
    }
    var (xΔ2, okΔ2) = v._<Try_type<T>>(ᐧ); if (okΔ2) {
        var evalᴛ5 = xΔ2.arg(t);
        r += " lit "u8 + evalᴛ5;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

} // end lib_package
