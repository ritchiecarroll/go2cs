namespace go.WitnessTypeOwnConstraint;

using fmt = fmt_package;

partial class api_package {

partial interface Handler {
    error Handle(@string s);
}

partial interface Outputter {
    void Output(nint n);
}

partial interface HandlerOutputter :
    Handler,
    Outputter
{
}

partial interface Wide {
    error Handle(@string s);
    void Output(nint n);
    @string Extra();
}

partial struct Text {
    public nint N;
}

internal static error Handle⁔(/*this*/ ref Text t, @string s) {
    fmt.Println(s, t.N);
    return default;
}

internal static void Output⁔(/*this*/ ref Text t, nint n) { t.N = n; }
internal static @string Extra⁔(/*this*/ ref Text t) { return "extra"; }

} // end api_package
