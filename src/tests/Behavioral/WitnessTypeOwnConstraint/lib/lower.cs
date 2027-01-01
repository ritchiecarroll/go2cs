global using IDPredicate = go.WitnessTypeOwnConstraint.lib_package.Named<go.WitnessTypeOwnConstraint.lib_package.HasID, go.WitnessTypeOwnConstraint.lib_package.HasIDΔshapeOf<go.WitnessTypeOwnConstraint.lib_package.HasID>>;

namespace go.WitnessTypeOwnConstraint;

partial class lib_package {

partial struct Event<Δobject> {
    public Δobject Obj;
}

partial struct Funcs<Δobject> {
    public Func<Event<Δobject>, bool> CreateFunc;
    public slice<Δobject> Seen;
}

internal static partial bool Create⁔<Δobject>(/*this*/ Funcs<Δobject> f, Event<Δobject> e) {
    return f.CreateFunc == nil || f.CreateFunc(e);
}

internal static bool Update⁔<Δobject>(/*this*/ Funcs<Δobject> f, Event<Δobject> e) { return true; }

internal static (Δobject, bool) Last⁔<Δobject>(/*this*/ Funcs<Δobject> f, Δobject none) {
    none = none.ΔCopy();

    if (len(f.Seen) == 0) {
        return (none, false);
    }
    return (f.Seen[len(f.Seen) - 1].ΔCopy(), true);
}

internal static ж<Funcs<Δobject>> Record⁔<Δobject>(/*this*/ ж<Funcs<Δobject>> Ꮡf, params variadic<Δobject> itemsʗp) {
    var items = itemsʗp.sslice();
    ref var f = ref Ꮡf.DerefOrNull();

    f.Seen = appendꓸꓸꓸ(f.Seen, items);
    return Ꮡf;
}

partial struct Any<Δobject> {
    /*embed*/ public Funcs<Δobject> Funcs;
}

internal static bool Update⁔<Δobject>(/*this*/ Any<Δobject> _, Event<Δobject> e) { return false; }

partial struct Named<Δobject, ΔobjectΔHasID>
    where ΔobjectΔHasID : struct, HasIDΔshape<Δobject>
{
    /*embed*/ public Funcs<Δobject> Funcs;
}

internal static partial bool Update⁔<Δobject, ΔobjectΔHasID>(/*this*/ Named<Δobject, ΔobjectΔHasID> _, Event<Δobject> e)
    where ΔobjectΔHasID : struct, HasIDΔshape<Δobject>
{ return ΔobjectΔHasID.ID(e.Obj) != ""u8; }

partial struct Lists<item> {
    /*embed*/ public Funcs<slice<item>> Funcs;
}

partial struct Held<key, item> {
    /*embed*/ public ж<Any<map<key, ж<item>>>> Any;
}

partial struct Concealed<item> {
    /*embed*/ public Funcs<secret> Funcs;
    public item It;
}

internal static nint Count⁔<item>(/*this*/ Concealed<item> c) {
    c = c.ΔClone();

    var (last, ok) = c.Last(new secret("none"));
    if (ok || last.n != "none"u8) {
        return -1;
    }
    return len(c.Seen);
}

} // end lib_package
