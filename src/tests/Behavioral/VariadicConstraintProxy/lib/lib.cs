namespace go.VariadicConstraintProxy;

partial class lib_package {

partial interface Namer {
    @string Name();
}

partial struct Own {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Own o) { return o.N; }

public static @string Names<T>(params variadic<T> xsʗp)
    where T : Namer
{
    var xs = xsʗp.sslice();

    @string s = "";
    foreach (var (_, x) in range(xs)) {
        s += x.Name() + ";"u8;
    }
    return s;
}

public static @string Tagged<T>(@string tag, params variadic<T> xsʗp)
    where T : Namer
{
    var xs = xsʗp;

    return tag + ":"u8 + Names(xs.ꓸꓸꓸ);
}

public static @string Mix<T>(T first, params variadic<T> restʗp)
    where T : Namer
{
    var rest = restʗp.sslice();

    @string s = first.Name() + "+"u8;
    foreach (var (_, x) in range(rest)) {
        s += x.Name();
    }
    return s;
}

public static bool IsNil<T>(params variadic<T> xsʗp)
    where T : Namer
{
    var xs = xsʗp.slice();

    if (len(xs) > 0) {
        _ = xs[0].Name();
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
    return Names<OwnжNamerᴾ>(a, b) + "|"u8 + Names<OwnжNamerᴾ>(builtin.widen<ж<Own>, OwnжNamerᴾ>(s, elemᴛ0 => new OwnжNamerᴾ(elemᴛ0)).ꓸꓸꓸ) + "|"u8 + Tagged<OwnжNamerᴾ>("t", a, b);
}

} // end lib_package
