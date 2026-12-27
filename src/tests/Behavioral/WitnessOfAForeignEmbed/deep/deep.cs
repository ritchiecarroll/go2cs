namespace go.WitnessOfAForeignEmbed;

using fmt = fmt_package;

partial class deep_package {

partial interface Shower {
    @string Show();
}

public static @string /*r*/ Show<S>(slice<S> xs)
    where S : Shower
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += x.Show() + ";"u8;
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
