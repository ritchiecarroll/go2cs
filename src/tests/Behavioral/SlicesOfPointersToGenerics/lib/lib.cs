namespace go.SlicesOfPointersToGenerics;

partial class lib_package {

partial interface Namer {
    @string Name();
}

public static partial @string Apply<T, TΔNamer>(slice<T> xs, Action f)
    where TΔNamer : struct, NamerΔshape<T>
{
    f();
    return TΔNamer.Name(xs[0]);
}

public static partial @string ApplyV<T, TΔNamer>(Action f, params variadic<T> xsʗp)
    where TΔNamer : struct, NamerΔshape<T>
{
    var xs = xsʗp.sslice();

    f();
    return TΔNamer.Name(xs[0]);
}

public static partial @string /*r*/ Each<T, TΔNamer>(slice<T> xs, Action<Namer> f)
    where TΔNamer : struct, NamerΔshape<T>
{
    @string r = default;

    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        f(((any)(x).OrTypedNilOf())?._<Namer>());
    }
    foreach (var (_, x) in range(xs)) {
        r += TΔNamer.Name(x);
    }
    return r;
}
public static partial nint Len<T, TΔNamer>(slice<T> xs)
    where TΔNamer : struct, NamerΔshape<T>
{
    nint n = 0;
    foreach (var (_, x) in range(xs)) {
        n += len(TΔNamer.Name(x));
    }
    return n;
}
public static partial void Rev<T, TΔNamer>(params variadic<T> xsʗp)
    where TΔNamer : struct, NamerΔshape<T>
{
    var xs = xsʗp.slice();

    for ((nint i, nint j) = (0, len(xs) - 1); i < j; (i, j) = (i + 1, j - 1)) {
        swap(ref xs[i], ref xs[j]);
    }
    _ = TΔNamer.Name(xs[0]);
}

} // end lib_package
