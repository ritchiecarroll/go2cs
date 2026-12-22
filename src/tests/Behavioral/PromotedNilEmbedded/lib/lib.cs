namespace go.PromotedNilEmbedded;

using ꓸꓸꓸany = variadic<any>;

partial class lib_package {

partial struct Logger {
    internal @string prefix;
}

internal static bool Enabled⁔(/*this*/ ref Logger l) { return false; }

internal static nint Log⁔(/*this*/ ref Logger l, @string msg, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    return len(msg) + len(args);
}

internal static @string Prefix⁔(/*this*/ ж<Logger> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    if (Ꮡl == nil) {
        return "none";
    }
    return l.prefix;
}
internal static @string MustPrefix⁔(/*this*/ ref Logger l) { return l.prefix; }
internal static @string Copy⁔(/*this*/ Logger l) { return "copy"; }

partial struct Base {
    /*embed*/ public Logger Logger;
}
partial struct Wrap {
    /*embed*/ public ж<Logger> Logger;
}

} // end lib_package
