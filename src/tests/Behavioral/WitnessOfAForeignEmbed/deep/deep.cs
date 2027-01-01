namespace go.WitnessOfAForeignEmbed;

using fmt = fmt_package;

partial class deep_package {

partial interface Shower {
    @string Show();
}

public static partial @string /*r*/ Show<S, SΔShower>(slice<S> xs)
    where SΔShower : struct, ShowerΔshape<S>
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += SΔShower.Show(x) + ";"u8;
    }
    return r;
}

partial interface Titled :
    fmt.Stringer
{
    @string Title();
}

partial interface Holder<V> {
    V Held();
}

} // end deep_package
