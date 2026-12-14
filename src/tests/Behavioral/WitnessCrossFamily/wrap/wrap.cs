namespace go.WitnessCrossFamily;

using api = go.WitnessCrossFamily.api_package;
using lib = go.WitnessCrossFamily.lib_package;
using check = go.WitnessCrossFamily.check_package;
using go.WitnessCrossFamily;

partial class wrap_package {

partial struct Holder<T, TΔObject, TΔcheckꓸObject, TΔlibꓸObject>
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
    where TΔlibꓸObject : struct, lib.apiꓸObjectΔshape<T>
{
    public lib.Client<T, TΔlibꓸObject, TΔcheckꓸObject> C;
}

internal static void Put⁔<T, TΔObject, TΔcheckꓸObject, TΔlibꓸObject>(/*this*/ ref Holder<T, TΔObject, TΔcheckꓸObject, TΔlibꓸObject> h, T x)
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
    where TΔlibꓸObject : struct, lib.apiꓸObjectΔshape<T>
{ h.C.Put(x); }

internal static lib.Client<T, TΔlibꓸObject, TΔcheckꓸObject> Client⁔<T, TΔObject, TΔcheckꓸObject, TΔlibꓸObject>(/*this*/ Holder<T, TΔObject, TΔcheckꓸObject, TΔlibꓸObject> h)
    where TΔObject : struct, apiꓸObjectΔshape<T>
    where TΔcheckꓸObject : struct, check.apiꓸObjectΔshape<T>
    where TΔlibꓸObject : struct, lib.apiꓸObjectΔshape<T>
{ return h.C; }

} // end wrap_package
