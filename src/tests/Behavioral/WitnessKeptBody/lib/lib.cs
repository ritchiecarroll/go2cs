namespace go.WitnessKeptBody;

using api = go.WitnessKeptBody.api_package;
using check = go.WitnessKeptBody.check_package;
using go.WitnessKeptBody;

partial class lib_package {

public partial interface named :
    api.Object
{
}

partial struct lister<T, L, TΔnamed, LΔObject>
    where TΔnamed : struct, namedΔshape<T>
    where LΔObject : struct, apiꓸObjectΔshape<L>
{
    internal L list;
}

internal static partial @string ListName⁔<T, L, TΔnamed, LΔObject>(/*this*/ ref lister<T, L, TΔnamed, LΔObject> l)
    where TΔnamed : struct, namedΔshape<T>
    where LΔObject : struct, apiꓸObjectΔshape<L>
{ return LΔObject.GetName(l.list); }

partial struct Client<T, L, TΔnamed, LΔObject>
    where TΔnamed : struct, namedΔshape<T>
    where LΔObject : struct, apiꓸObjectΔshape<L>
{
    /*embed*/ internal lister<T, L, TΔnamed, LΔObject> lister;
    internal slice<T> items;
}

public static ж<Client<T, L, TΔnamed, LΔObject>> NewClient<T, L, TΔnamed, LΔObject>(L list, params variadic<T> itemsʗp)
    where TΔnamed : struct, namedΔshape<T>
    where LΔObject : struct, apiꓸObjectΔshape<L>
{
    var items = itemsʗp.slice();

    return Ꮡ(new Client<T, L, TΔnamed, LΔObject>(lister: new lister<T, L, TΔnamed, LΔObject>(list: list.ΔCopy()), items: items));
}

internal static slice<api.Object> Objects⁔<T, L, TΔnamed, LΔObject>(/*this*/ ref Client<T, L, TΔnamed, LΔObject> c)
    where TΔnamed : struct, namedΔshape<T>
    where LΔObject : struct, apiꓸObjectΔshape<L>
{
    slice<api.Object> @out = default;
    foreach (var (_, t) in range(c.items)) {
        @out = append(@out, (api.Object)(((any)(t.ΔCopy()).OrTypedNilOf())?._<api.Object>()));
    }
    return @out;
}

internal static api.Object First⁔<T, L, TΔnamed, LΔObject>(/*this*/ ref Client<T, L, TΔnamed, LΔObject> c)
    where TΔnamed : struct, namedΔshape<T>
    where LΔObject : struct, apiꓸObjectΔshape<L>
{ return ((any)(c.items[0].ΔCopy()).OrTypedNilOf())?._<api.Object>(); }

internal static partial slice<@string> Views⁔<T, L, TΔnamed, LΔObject>(/*this*/ ref Client<T, L, TΔnamed, LΔObject> c)
    where TΔnamed : struct, namedΔshape<T>
    where LΔObject : struct, apiꓸObjectΔshape<L>
{
    var t = c.items[1].ΔCopy();
    api.Object a = ((any)(t.ΔCopy()).OrTypedNilOf())?._<api.Object>();
    api.Object b = default;
    b = ((any)(t.ΔCopy()).OrTypedNilOf())?._<api.Object>();
    var @explicit = ((api.Object)((any)(t.ΔCopy()).OrTypedNilOf())?._<api.Object>());
    var lit = slice<api.Object>([((any)(t.ΔCopy()).OrTypedNilOf())?._<api.Object>()]);
    var m = new map<@string, api.Object>{["k"] = ((any)(t.ΔCopy()).OrTypedNilOf())?._<api.Object>()};
    var ch = new channel<api.Object>(1);
    ch.ᐸꟷ(((any)(t.ΔCopy()).OrTypedNilOf())?._<api.Object>());
    return slice<@string>([a.GetName(), b.GetName(), @explicit.GetName(), lit[0].GetName(), m["k"].GetName(), (ᐸꟷ(ch)).GetName(), nameOf(((any)(t).OrTypedNilOf())?._<api.Object>())]);
}

internal static partial @string nameOf(api.Object o) { return o.GetName(); }

internal static partial slice<@string> names<T, TΔObject, TΔcheckꓸObject>(check.ListFunc<T> list)
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
{ return check.Names<T, TΔcheckꓸObject>(list); }

public static partial slice<@string> ObjectNames(slice<api.Object> objs) {
    var objsʗ1 = objs;
    return names<api.Object, apiꓸObjectΔshapeOf<api.Object>, check.apiꓸObjectΔshapeOf<api.Object>>([GoFunc("ObjectNames.func1")] () => objsʗ1);
}

public static partial slice<@string> PodNames(slice<ж<api.Pod>> pods) {
    var podsʗ1 = pods;
    return names<ж<api.Pod>, apiꓸPodжapiꓸObjectΔshape, check.apiꓸObjectΔshapeDyn<ж<api.Pod>>>([GoFunc("PodNames.func1")] () => podsʗ1);
}

} // end lib_package
