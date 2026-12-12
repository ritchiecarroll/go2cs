namespace go.WitnessCrossFamily;

using api = go.WitnessCrossFamily.api_package;
using check = go.WitnessCrossFamily.check_package;
using go.WitnessCrossFamily;

partial class lib_package {

partial struct Client<T, TΔObject>
    where TΔObject : struct, apiꓸObjectΔshape<T>
{
    public check.Store<T, check.apiꓸObjectΔshapeDyn<T>> S;
}

internal static void Put⁔<T, TΔObject>(/*this*/ ref Client<T, TΔObject> c, T x)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{ c.S.Add(x); }

internal static check.Store<T, check.apiꓸObjectΔshapeDyn<T>> Store⁔<T, TΔObject>(/*this*/ Client<T, TΔObject> c)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{ return c.S; }

internal static any Boxed⁔<T, TΔObject>(/*this*/ Client<T, TΔObject> c)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{ return c.S; }

public static any Make<T, TΔObject>(T x)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{ return check.Wrap<T, check.apiꓸObjectΔshapeDyn<T>>(x); }

} // end lib_package
