namespace go.WitnessCrossFamily;

using api = go.WitnessCrossFamily.api_package;
using go.WitnessCrossFamily;

partial class check_package {

partial struct Store<T, TΔObject>
    where TΔObject : struct, apiꓸObjectΔshape<T>
{
    internal slice<T> items;
}

internal static void Add⁔<T, TΔObject>(/*this*/ ref Store<T, TΔObject> s, T x)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{ s.items = append(s.items, x.ΔCopy()); }

internal static partial slice<@string> Names⁔<T, TΔObject>(/*this*/ Store<T, TΔObject> s)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{
    slice<@string> @out = default;
    foreach (var (_, x) in range(s.items)) {
        @out = append(@out, TΔObject.GetName(x));
    }
    return @out;
}

public static Store<ж<api.Node>, apiꓸNodeжapiꓸObjectΔshape> Default() {
    Store<ж<api.Node>, apiꓸNodeжapiꓸObjectΔshape> s = default;
    s.Add(Ꮡ(new api.Node(Name: "d")));
    return s;
}

public static any Wrap<T, TΔObject>(T x)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{
    Store<T, TΔObject> s = default;
    s.Add(x);
    return s;
}

} // end check_package
