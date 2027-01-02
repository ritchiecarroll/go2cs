namespace go.SelfArgumentConstraint;

partial class lib_package {

partial interface Named<T> {
    @string Name();
}

public static Named<T> Wrap<T, TΔNamed>(T x)
    where TΔNamed : struct, NamedΔshape<T, T>
{
    x = x.ΔCopy();

    return ((Named<T>)((any)(x).OrTypedNilOf())?._<Named<T>>());
}

public static partial (slice<T> @out, slice<@string> names) All<T, TΔNamed>(params variadic<T> xsʗp)
    where TΔNamed : struct, NamedΔshape<T, T>
{
    slice<T> @out = default;
    slice<@string> names = default;
    var xs = xsʗp.sslice();

    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        @out = append(@out, x.ΔCopy());
        names = append(names, TΔNamed.Name(x));
    }
    return (@out, names);
}

} // end lib_package
