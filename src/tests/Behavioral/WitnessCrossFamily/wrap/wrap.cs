namespace go.WitnessCrossFamily;

using api = go.WitnessCrossFamily.api_package;
using lib = go.WitnessCrossFamily.lib_package;
using go.WitnessCrossFamily;

partial class wrap_package {

partial struct Holder<T, TΔObject>
    where TΔObject : struct, apiꓸObjectΔshape<T>
{
    public lib.Client<T, lib.apiꓸObjectΔshapeDyn<T>> C;
}

internal static void Put⁔<T, TΔObject>(/*this*/ ref Holder<T, TΔObject> h, T x)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{ h.C.Put(x); }

internal static lib.Client<T, lib.apiꓸObjectΔshapeDyn<T>> Client⁔<T, TΔObject>(/*this*/ Holder<T, TΔObject> h)
    where TΔObject : struct, apiꓸObjectΔshape<T>
{ return h.C; }

} // end wrap_package
