namespace go.WitnessDynCrossAssembly;

using decl = go.WitnessDynCrossAssembly.decl_package;
using go.WitnessDynCrossAssembly;

partial class holder_package {

partial struct Cache<T, TΔObject>
    where TΔObject : struct, decl.ObjectΔshape<T>
{
    internal decl.Store<T, TΔObject> s;
}

internal static void Put⁔<T, TΔObject>(/*this*/ ref Cache<T, TΔObject> c, T t)
    where TΔObject : struct, decl.ObjectΔshape<T>
{ c.s.Add(t); }

internal static partial slice<@string> Names⁔<T, TΔObject>(/*this*/ ref Cache<T, TΔObject> c)
    where TΔObject : struct, decl.ObjectΔshape<T>
{ return c.s.Names(); }

internal static any Store⁔<T, TΔObject>(/*this*/ ref Cache<T, TΔObject> c)
    where TΔObject : struct, decl.ObjectΔshape<T>
{ return c.s; }

} // end holder_package
