namespace go.WitnessForeignPointerHome.nest.WitnessForeignPointerHome;

using meta = go.WitnessForeignPointerHome.meta_package;
using go.WitnessForeignPointerHome;

partial class deep_package {

partial interface Named {
    @string GetName();
}

partial struct Box<T, TΔNamed>
    where TΔNamed : struct, NamedΔshape<T>
{
    internal slice<T> items;
}

internal static void Add⁔<T, TΔNamed>(/*this*/ ref Box<T, TΔNamed> b, T t)
    where TΔNamed : struct, NamedΔshape<T>
{ b.items = append(b.items, t.ΔCopy()); }

internal static partial @string Names⁔<T, TΔNamed>(/*this*/ ref Box<T, TΔNamed> b)
    where TΔNamed : struct, NamedΔshape<T>
{
    @string @out = "";
    foreach (var (_, t) in range(b.items)) {
        @out += TΔNamed.GetName(t) + ";"u8;
    }
    return @out;
}

public static @string Run() {
    Box<ж<meta.ObjectMeta>, metaꓸObjectMetaжNamedΔshape> b = default;
    b.Add(Ꮡ(new meta.ObjectMeta(Name: "deep")));
    b.Add(Ꮡ(new meta.ObjectMeta(Name: "nest")));
    return b.Names();
}

} // end deep_package
