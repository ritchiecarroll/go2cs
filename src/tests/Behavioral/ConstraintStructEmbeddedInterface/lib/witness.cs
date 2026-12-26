namespace go.ConstraintStructEmbeddedInterface;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class lib_package {

partial interface Logger :
    Namer
{
    @string Logf(@string f, params ꓸꓸꓸany aʗp);
    (nint n, error err) Move(nint dx, nint dy, ж<slice<nint>> into);
    void Reset();
}

partial struct Log {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Log i) { return i.N; }

internal static @string Logf⁔(/*this*/ ref Log i, @string f, params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    var evalᴛ1 = fmt.Sprintf(f, a.ꓸꓸꓸ);
    return i.N + evalᴛ1;
}

internal static void Reset⁔(/*this*/ ref Log i) { i.N = "reset"; }
internal static (nint, error) Move⁔(/*this*/ ref Log i, nint dx, nint dy, ж<slice<nint>> Ꮡinto) {
    ref var into = ref Ꮡinto.DerefOrNull();

    into = append(into, dx, dy);
    return (len(into), fmt.Errorf("%s moved"u8, i.N));
}

partial struct Logged {
    /*embed*/ public Logger Logger;
    public nint Extra;
}

public partial interface hidden {
    @string Name();
}

partial struct Hid {
    /*embed*/ internal hidden hidden;
    public nint K;
}

public static Hid NewHid(hidden n) { return new Hid(n, 1); }

partial struct Low {
    public nint N;
}

internal static @string Name⁔(/*this*/ Low l) { return fmt.Sprint("low ", l.N); }

partial interface Pair<A> {
    A Key();
    A Put(A _);
}

} // end lib_package
