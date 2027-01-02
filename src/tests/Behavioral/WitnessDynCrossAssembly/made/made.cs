namespace go.WitnessDynCrossAssembly;

using elem = go.WitnessDynCrossAssembly.elem_package;
using go.WitnessDynCrossAssembly;

partial class made_package {

partial interface Named {
    @string Label();
}

partial struct Shelf<T, TΔNamed>
    where TΔNamed : struct, NamedΔshape<T>
{
    internal slice<T> items;
}

internal static void Add⁔<T, TΔNamed>(/*this*/ ref Shelf<T, TΔNamed> s, T t)
    where TΔNamed : struct, NamedΔshape<T>
{ s.items = append(s.items, t.ΔCopy()); }

internal static partial slice<@string> Labels⁔<T, TΔNamed>(/*this*/ ref Shelf<T, TΔNamed> s)
    where TΔNamed : struct, NamedΔshape<T>
{
    slice<@string> @out = default;
    foreach (var (_, t) in range(s.items)) {
        @out = append(@out, TΔNamed.Label(t));
    }
    return @out;
}

partial struct own {
    internal @string s;
}

internal static @string Label⁔(/*this*/ ref own o) { return "*"u8 + o.s; }

public static (ж<Shelf<elem.Val, NamedΔshapeDyn<elem.Val>>>, slice<@string>) Make() {
    Shelf<ж<own>, ownжNamedΔshape> p = default;
    p.Add(Ꮡ(new own("own")));
    var s = Ꮡ(new Shelf<elem.Val, NamedΔshapeDyn<elem.Val>>());
    s.Add(new elem.Val(N: "made"));
    return (s, p.Labels());
}

} // end made_package
