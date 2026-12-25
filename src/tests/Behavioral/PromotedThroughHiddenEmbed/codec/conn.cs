namespace go.PromotedThroughHiddenEmbed;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class codec_package {

partial struct Conn {
    /*embed*/ internal @base @base;
}

partial struct @base {
    public nint N;
}

internal static void Close⁔(/*this*/ ref @base b) {
    b.N++;
    fmt.Println("close", b.N);
}

internal static void Log⁔(/*this*/ ref @base b, @string s) {
    b.N++;
    fmt.Println("log", s, b.N);
}

internal static error Flush⁔(/*this*/ ref @base b) {
    b.N++;
    fmt.Println("flush", b.N);
    return default;
}

internal static nint Add⁔(/*this*/ ref @base b, nint n) {
    b.N += n;
    fmt.Println("add", b.N);
    return b.N;
}

internal static void Many⁔(/*this*/ ref @base b, params ꓸꓸꓸnint nʗp) {
    var n = nʗp.slice();

    b.N += len(n);
    fmt.Println("many", n, b.N);
}

internal static void Run⁔(/*this*/ ref @base b, channel<bool> done) {
    b.N++;
    fmt.Println("run", b.N);
    done.ᐸꟷ(true);
}

internal static error Send⁔(/*this*/ ref @base b, @string s, channel<bool> done) {
    b.N++;
    fmt.Println("send", s, b.N);
    done.ᐸꟷ(true);
    return default;
}

partial struct Pool<T> {
    public array<T> Items = new(2);
    /*embed*/ internal @base @base;
}

} // end codec_package
