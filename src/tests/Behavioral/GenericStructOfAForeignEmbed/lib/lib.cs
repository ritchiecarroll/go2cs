namespace go.GenericStructOfAForeignEmbed;

using fmt = fmt_package;

partial class lib_package {

partial interface Named {
    @string Name();
}

partial struct Base {
    public nint N;
}

internal static @string Name⁔(/*this*/ Base b) { return fmt.Sprint("b", b.N); }

partial struct Counter {
    public nint N;
}

internal static @string Name⁔(/*this*/ ref Counter c) {
    c.N++;
    return fmt.Sprint("c", c.N);
}

partial struct Holder<T> {
    public T V;
}

internal static @string Name⁔<T>(/*this*/ Holder<T> h) {
    h = h.ΔClone();

    return fmt.Sprint("h", (h.V.ΔCopy()).OrTypedNilOf());
}

partial struct Mid {
    /*embed*/ public Base Base;
    public nint M;
}

partial struct Deep {
    /*embed*/ internal inner inner;
}
partial struct inner {
    /*embed*/ internal hidden hidden;
}
partial interface hidden {
    @string Name();
}

public static Deep NewDeep(nint n) { return new Deep(new inner(new Base(n))); }

partial struct Linked {
    /*embed*/ public ж<Counter> Counter;
}

public static partial @string /*r*/ Show<N, NΔNamed>(slice<N> ns)
    where NΔNamed : struct, NamedΔshape<N>
{
    @string r = default;

    foreach (var (_, n) in range(ns)) {
        r += NΔNamed.Name(n) + " "u8;
    }
    return r;
}

public static partial @string Many<N, NΔNamed>(params variadic<N> nsʗp)
    where NΔNamed : struct, NamedΔshape<N>
{
    var ns = nsʗp.slice();

    return Show<N, NΔNamed>(ns);
}

public static partial @string /*r*/ Loop<N, NΔNamed>(slice<N> ns, Action<nint> f)
    where NΔNamed : struct, NamedΔshape<N>
{
    @string r = default;

    foreach (var i in range(len(ns))) {
        f(i);
        r += NΔNamed.Name(ns[i]) + " "u8;
    }
    return r;
}

partial struct Shelf<N, NΔNamed>
    where NΔNamed : struct, NamedΔshape<N>
{
    internal slice<N> all;
}

internal static void Put⁔<N, NΔNamed>(/*this*/ ref Shelf<N, NΔNamed> s, N n)
    where NΔNamed : struct, NamedΔshape<N>
{ s.all = append(s.all, n.ΔCopy()); }
internal static partial @string Text⁔<N, NΔNamed>(/*this*/ ref Shelf<N, NΔNamed> s)
    where NΔNamed : struct, NamedΔshape<N>
{ return Many<N, NΔNamed>(s.all.ꓸꓸꓸ); }

} // end lib_package
