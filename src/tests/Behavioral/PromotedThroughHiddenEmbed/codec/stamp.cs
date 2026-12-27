namespace go.PromotedThroughHiddenEmbed;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class codec_package {

partial struct Stamp {
    public nint N;
}

internal static void Show⁔(/*this*/ Stamp s) { fmt.Println("show", s.N); }

internal static void Many⁔(/*this*/ Stamp s, params ꓸꓸꓸnint nʗp) {
    var n = nʗp.slice();

    fmt.Println("stamps", n, s.N);
}

internal static nint Next⁔(/*this*/ Stamp s, nint n) {
    fmt.Println("next", s.N + n);
    return s.N + n;
}

internal static void Send⁔(/*this*/ Stamp s, channel<@string> c) { c.ᐸꟷ(fmt.Sprint("sent ", s.N)); }

} // end codec_package
