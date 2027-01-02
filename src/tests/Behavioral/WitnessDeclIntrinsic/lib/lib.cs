namespace go.WitnessDeclIntrinsic;

using api = go.WitnessDeclIntrinsic.api_package;
using go.WitnessDeclIntrinsic;

partial class lib_package {

public partial interface named {
    ж<@string> GetName();
}

partial struct Client<T, TΔnamed>
    where TΔnamed : struct, namedΔshape<T>
{
    internal slice<T> items;
}

internal static void Add⁔<T, TΔnamed>(/*this*/ ref Client<T, TΔnamed> c, T t)
    where TΔnamed : struct, namedΔshape<T>
{ c.items = append(c.items, t.ΔCopy()); }

internal static bool Has⁔<T, TΔnamed>(/*this*/ ref Client<T, TΔnamed> c, T t)
    where TΔnamed : struct, namedΔshape<T>
{
    foreach (var (_, x) in range(c.items)) {
        if (AreEqual(x, t)) {
            return true;
        }
    }
    return false;
}

internal static partial slice<@string> Names⁔<T, TΔnamed>(/*this*/ ref Client<T, TΔnamed> c)
    where TΔnamed : struct, namedΔshape<T>
{
    slice<@string> @out = default;
    foreach (var (_, t) in range(c.items)) {
        @out = append(@out, TΔnamed.GetName(t).Value);
    }
    return @out;
}

public static ж<Client<T, TΔnamed>> NewClient<T, TΔnamed>()
    where TΔnamed : struct, namedΔshape<T>
{ return Ꮡ(new Client<T, TΔnamed>()); }

partial struct Lister<T, TΔObject>
    where TΔObject : struct, apiꓸObjectΔshape<T>
{
    internal slice<T> items;
}

internal static partial @string First⁔<T, TΔObject>(/*this*/ ref Lister<T, TΔObject> l)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{ return TΔObject.GetName(l.items[0]).Value; }

public static ж<Lister<T, TΔObject>> New<T, TΔObject>(params variadic<T> itemsʗp)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{
    var items = itemsʗp.slice();

    return Ꮡ(new Lister<T, TΔObject>(items: items));
}

} // end lib_package
