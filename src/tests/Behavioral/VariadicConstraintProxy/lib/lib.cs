namespace go.VariadicConstraintProxy;

partial class lib_package {

partial interface Namer {
    @string Name();
}

partial struct Own {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Own o) { return o.N; }

public static partial @string Names<T, TΔNamer>(params variadic<T> xsʗp)
    where TΔNamer : struct, NamerΔshape<T>
{
    var xs = xsʗp.sslice();

    @string s = "";
    foreach (var (_, x) in range(xs)) {
        s += TΔNamer.Name(x) + ";"u8;
    }
    return s;
}

public static @string Tagged<T, TΔNamer>(@string tag, params variadic<T> xsʗp)
    where TΔNamer : struct, NamerΔshape<T>
{
    var xs = xsʗp;

    return tag + ":"u8 + Names<T, TΔNamer>(xs.ꓸꓸꓸ);
}

public static partial @string Mix<T, TΔNamer>(T first, params variadic<T> restʗp)
    where TΔNamer : struct, NamerΔshape<T>
{
    var rest = restʗp.sslice();

    @string s = TΔNamer.Name(first) + "+"u8;
    foreach (var (_, x) in range(rest)) {
        s += TΔNamer.Name(x);
    }
    return s;
}

public static partial bool IsNil<T, TΔNamer>(params variadic<T> xsʗp)
    where TΔNamer : struct, NamerΔshape<T>
{
    var xs = xsʗp.slice();

    if (len(xs) > 0) {
        _ = TΔNamer.Name(xs[0]);
    }
    return xs == nil;
}

public static nint Count<T>(params variadic<T> xsʗp) {
    var xs = xsʗp.sslice();

    return len(xs);
}

public static @string Local() {
    var (a, b) = (Ꮡ(new Own("a")), Ꮡ(new Own("b")));
    var s = slice<ж<Own>>([a, b]);
    return Names<ж<Own>, OwnжNamerΔshape>(a, b) + "|"u8 + Names<ж<Own>, OwnжNamerΔshape>(s.ꓸꓸꓸ) + "|"u8 + Tagged<ж<Own>, OwnжNamerΔshape>("t", a, b);
}

} // end lib_package
