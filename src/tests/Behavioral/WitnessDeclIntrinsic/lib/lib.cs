namespace go.WitnessDeclIntrinsic;

using api = go.WitnessDeclIntrinsic.api_package;
using go.WitnessDeclIntrinsic;

partial class lib_package {

public partial interface named {
    ж<@string> GetName();
}

partial struct Client<T>
    where T : named
{
    internal slice<T> items;
}

internal static void Add⁔<T>(/*this*/ ref Client<T> c, T t)
    where T : named
{ c.items = append(c.items, t.ΔCopy()); }

internal static bool Has⁔<T>(/*this*/ ref Client<T> c, T t)
    where T : named
{
    foreach (var (_, x) in range(c.items)) {
        if (AreEqual(x, t)) {
            return true;
        }
    }
    return false;
}

internal static slice<@string> Names⁔<T>(/*this*/ ref Client<T> c)
    where T : named
{
    slice<@string> @out = default;
    foreach (var (_, t) in range(c.items)) {
        @out = append(@out, t.GetName().Value);
    }
    return @out;
}

public static ж<Client<T>> NewClient<T>()
    where T : named
{ return Ꮡ(new Client<T>()); }

partial struct Lister<T>
    where T : api.Object
{
    internal slice<T> items;
}

internal static @string First⁔<T>(/*this*/ ref Lister<T> l)
    where T : api.Object
{ return l.items[0].GetName().Value; }

public static ж<Lister<T>> New<T>(params variadic<T> itemsʗp)
    where T : api.Object
{
    var items = itemsʗp.slice();

    return Ꮡ(new Lister<T>(items: items));
}

} // end lib_package
