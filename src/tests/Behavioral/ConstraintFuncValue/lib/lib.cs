namespace go.ConstraintFuncValue;

partial class lib_package {

partial interface Namer {
    @string Name();
}

public static partial @string One<T>(T x)
    where T : Namer
{ return x.Name(); }

public static partial T Pick<T>(T a, T b)
    where T : Namer
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (a.Name() < b.Name()) {
        return a;
    }
    return b;
}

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

public static partial @string Mix<T, TΔNamer>(T first, params variadic<T> restʗp)
    where TΔNamer : struct, NamerΔshape<T>
{
    var rest = restʗp.sslice();

    @string s = TΔNamer.Name(first);
    foreach (var (_, x) in range(rest)) {
        s += "+"u8 + TΔNamer.Name(x);
    }
    return s;
}

public static partial @string Walk<N, NΔNamer>(slice<N> ns)
    where NΔNamer : struct, NamerΔshape<N>
{
    @string s = "";
    foreach (var (_, n) in range(ns)) {
        s += NΔNamer.Name(n);
    }
    return s;
}

public static partial @string Make<H, HΔNamer>(Func<H> mk)
    where HΔNamer : struct, NamerΔshape<H>
{ return HΔNamer.Name(mk()); }

public static @string Mk() { return "mk"; }

} // end lib_package
