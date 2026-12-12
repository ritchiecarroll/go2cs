namespace go.WitnessCrossFamily;

using api = go.WitnessCrossFamily.api_package;
using check = go.WitnessCrossFamily.check_package;
using go.WitnessCrossFamily;

partial class lib_package {

partial struct Client<T, TΔObject, TΔcheckꓸObject>
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
{
    public check.Store<T, TΔcheckꓸObject> S;
}

internal static void Put⁔<T, TΔObject, TΔcheckꓸObject>(/*this*/ ref Client<T, TΔObject, TΔcheckꓸObject> c, T x)
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
{ c.S.Add(x); }

internal static check.Store<T, TΔcheckꓸObject> Store⁔<T, TΔObject, TΔcheckꓸObject>(/*this*/ Client<T, TΔObject, TΔcheckꓸObject> c)
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
{ return c.S; }

internal static any Boxed⁔<T, TΔObject, TΔcheckꓸObject>(/*this*/ Client<T, TΔObject, TΔcheckꓸObject> c)
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
{ return c.S; }

public static any Make<T, TΔObject, TΔcheckꓸObject>(T x)
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
{ return check.Wrap<T, TΔcheckꓸObject>(x); }

} // end lib_package
