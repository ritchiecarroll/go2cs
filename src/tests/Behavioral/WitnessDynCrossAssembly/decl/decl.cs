namespace go.WitnessDynCrossAssembly;

partial class decl_package {

public partial interface named {
    ж<@string> GetName();
}

partial struct Applier<C, CΔnamed>
    where CΔnamed : struct, namedΔshape<C>
{
    internal C last;
}

internal static partial @string Apply⁔<C, CΔnamed>(/*this*/ ref Applier<C, CΔnamed> a, C c)
    where CΔnamed : struct, namedΔshape<C>
{
    c = c.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref a.last, c);
    if (AreEqual(c, @new<C>().ValueSlot)) {
        return "<nil>";
    }
    return CΔnamed.GetName(c).Value;
}

internal static bool Same⁔<C, CΔnamed>(/*this*/ ref Applier<C, CΔnamed> a, C c)
    where CΔnamed : struct, namedΔshape<C>
{ return AreEqual(a.last, c); }

partial interface Object {
    ж<@string> GetName();
}

partial struct Store<T, TΔObject>
    where TΔObject : struct, ObjectΔshape<T>
{
    internal slice<T> items;
}

internal static void Add⁔<T, TΔObject>(/*this*/ ref Store<T, TΔObject> s, T t)
    where TΔObject : struct, ObjectΔshape<T>
{ s.items = append(s.items, t.ΔCopy()); }

internal static slice<@string> Names⁔<T, TΔObject>(/*this*/ ref Store<T, TΔObject> s)
    where TΔObject : struct, ObjectΔshape<T>
{
    slice<@string> @out = default;
    foreach (var (_, t) in range(s.items)) {
        @out = append(@out, TΔObject.GetName(t).Value);
    }
    return @out;
}

partial struct local {
    internal @string n;
}

internal static ж<@string> GetName⁔(/*this*/ ж<local> Ꮡl) { return Ꮡl.Ꮡn; }

partial struct L {
    public @string N;
}

internal static ж<@string> GetName⁔(/*this*/ ж<L> Ꮡl) { return Ꮡl.ᏑN; }

public static slice<@string> Local() {
    Store<ж<L>, LжObjectΔshape> ls = default;
    ls.Add(Ꮡ(new L(N: "L")));
    _ = ls.Names();
    Store<ж<local>, localжObjectΔshape> s = default;
    Applier<ж<local>, localжnamedΔshape> ap = default;
    var l = Ꮡ(new local(n: "l"));
    s.Add(l);
    if (!ap.Same(l) && ap.Apply(l) == "l"u8 && ap.Same(l)) {
        return s.Names();
    }
    return default;
}

} // end decl_package
