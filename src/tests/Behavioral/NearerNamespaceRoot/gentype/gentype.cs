namespace go.NearerNamespaceRoot;

using meta = go.NearerNamespaceRoot.meta_package;
using go.NearerNamespaceRoot;

partial class gentype_package {

public partial interface objectWithMeta :
    meta.Object
{
}

partial struct Client<T, TΔobjectWithMeta>
    where TΔobjectWithMeta : struct, objectWithMetaΔshape<T>
{
    internal @string name;
    internal Func<T> make;
}

partial struct ClientWithList<T, L, TΔobjectWithMeta, LΔObject>
    where TΔobjectWithMeta : struct, objectWithMetaΔshape<T>
    where LΔObject : struct, metaꓸObjectΔshape<L>
{
    /*embed*/ public ж<Client<T, TΔobjectWithMeta>> Client;
    internal Func<L> list;
}

public static ж<ClientWithList<T, L, TΔobjectWithMeta, LΔObject>> NewClientWithList<T, L, TΔobjectWithMeta, LΔObject>(@string name, Func<T> make, Func<L> list)
    where TΔobjectWithMeta : struct, objectWithMetaΔshape<T>
    where LΔObject : struct, metaꓸObjectΔshape<L>
{
    return Ꮡ(new ClientWithList<T, L, TΔobjectWithMeta, LΔObject>(Ꮡ(new Client<T, TΔobjectWithMeta>(name, make)), list));
}

internal static partial (T, @string) Get⁔<T, TΔobjectWithMeta>(/*this*/ ref Client<T, TΔobjectWithMeta> c)
    where TΔobjectWithMeta : struct, objectWithMetaΔshape<T>
{
    var v = c.make();
    var evalᴛ1 = TΔobjectWithMeta.GetName(v);
    return (v.ΔCopy(), c.name + evalᴛ1);
}

internal static partial (L, @string) List⁔<T, L, TΔobjectWithMeta, LΔObject>(/*this*/ ref ClientWithList<T, L, TΔobjectWithMeta, LΔObject> c)
    where TΔobjectWithMeta : struct, objectWithMetaΔshape<T>
    where LΔObject : struct, metaꓸObjectΔshape<L>
{
    var v = c.list();
    var evalᴛ1 = LΔObject.GetName(v);
    return (v.ΔCopy(), c.name + evalᴛ1);
}

partial struct Pair<A, B> {
    public A First;
    public B Second;
}

} // end gentype_package
