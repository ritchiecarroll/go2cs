// HAND-WRITTEN PROBE (DESIGN-shape-witness-scout section 11.3), the REJECTED arm: w names x's Dyn witness for its open T
// always. It builds, and splits one Go type into two C# types where x places the pair.
namespace go.WitnessCrossModule;

using x = x_package;

partial class w_package {

partial struct Cache<T>
{
    internal x.Store<T, x.ObjectΔshapeDyn<T>> s;
}

internal static void Put⁔<T>(/*this*/ ref Cache<T> c, T t)
{
    c.s.Add(t);
}

internal static slice<@string> Names⁔<T>(/*this*/ ref Cache<T> c)
{
    return c.s.Names();
}

// Store hands out the carrier itself, so a caller can assert its Go type.
internal static any Store⁔<T>(/*this*/ ref Cache<T> c)
{
    return c.s;
}

} // end w_package
