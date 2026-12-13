// HAND-WRITTEN PROBE (DESIGN-shape-witness-scout section 11.3): w.go as the converter would emit it under the open-T
// rule. w holds x's carrier over its OWN T and cannot know the element, so it takes the witness as a parameter of its
// own and passes it through; each closing site chooses the pair or Dyn.
namespace go.WitnessCrossModule;

using x = x_package;

partial class w_package {

partial struct Cache<T, TΔObject>
    where TΔObject : struct, x.ObjectΔshape<T>
{
    internal x.Store<T, TΔObject> s;
}

internal static void Put⁔<T, TΔObject>(/*this*/ ref Cache<T, TΔObject> c, T t)
    where TΔObject : struct, x.ObjectΔshape<T>
{
    c.s.Add(t);
}

internal static slice<@string> Names⁔<T, TΔObject>(/*this*/ ref Cache<T, TΔObject> c)
    where TΔObject : struct, x.ObjectΔshape<T>
{
    return c.s.Names();
}

// Store hands out the carrier itself, so a caller can assert its Go type.
internal static any Store⁔<T, TΔObject>(/*this*/ ref Cache<T, TΔObject> c)
    where TΔObject : struct, x.ObjectΔshape<T>
{
    return c.s;
}

} // end w_package
