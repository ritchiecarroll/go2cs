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

public static @string Mix<T>(T first, params variadic<T> restʗp)
    where T : Namer
{
    var rest = restʗp.sslice();

    @string s = first.Name();
    foreach (var (_, x) in range(rest)) {
        s += "+"u8 + x.Name();
    }
    return s;
}

public static @string Walk<N>(slice<N> ns)
    where N : Namer
{
    @string s = "";
    foreach (var (_, n) in range(ns)) {
        s += n.Name();
    }
    return s;
}

public static partial @string Make<H, HΔNamer>(Func<H> mk)
    where HΔNamer : struct, NamerΔshape<H>
{ return HΔNamer.Name(mk()); }

public static @string Mk() { return "mk"; }

} // end lib_package
