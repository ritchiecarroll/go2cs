namespace go.WitnessTypeOwnConstraint;

using fmt = fmt_package;

partial class lib_package {

partial interface Labeler {
    @string Label();
}

partial interface Both :
    Labeler
{
    nint Size();
}

partial struct Holder<S, SΔLabeler>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    internal slice<S> s;
}

internal static partial @string All⁔<S, SΔLabeler>(/*this*/ ref Holder<S, SΔLabeler> h)
    where SΔLabeler : struct, LabelerΔshape<S>
{
    @string r = "";
    foreach (var (_, x) in range(h.s)) {
        r += SΔLabeler.Label(x) + ";"u8;
    }
    return r;
}

public static partial ж<Holder<S, SΔLabeler>> Hold<S, SΔBoth, SΔLabeler>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    var s = sʗp.sslice();

    var h = Ꮡ(new Holder<S, SΔLabeler>());
    foreach (var (_, vᴛ1) in range(s)) {
        var x = vᴛ1.ΔCopy();

        if (SΔBoth.Size(x) > 0) {
            h.s = append(h.s, x.ΔCopy());
        }
    }
    return h;
}

public static partial ж<Holder<S, SΔLabeler>> Rehold<S, SΔBoth, SΔLabeler>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    var s = sʗp;

    return Hold<S, SΔBoth, SΔLabeler>(s.ꓸꓸꓸ);
}

public static partial any Boxed<S, SΔBoth, SΔLabeler>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    var s = sʗp;

    return Rehold<S, SΔBoth, SΔLabeler>(s.ꓸꓸꓸ).OrTypedNil();
}

partial struct Wide<S, SΔBoth, SΔLabeler>
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    internal slice<S> s;
}

public static ж<Wide<S, SΔBoth, SΔLabeler>> NewWide<S, SΔBoth, SΔLabeler>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    var s = sʗp.slice();

    return Ꮡ(new Wide<S, SΔBoth, SΔLabeler>(s));
}

internal static partial ж<Holder<S, SΔLabeler>> Narrow⁔<S, SΔBoth, SΔLabeler>(/*this*/ ref Wide<S, SΔBoth, SΔLabeler> w)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{ return Hold<S, SΔBoth, SΔLabeler>(w.s.ꓸꓸꓸ); }

internal static partial nint /*n*/ Sum⁔<S, SΔBoth, SΔLabeler>(/*this*/ ref Wide<S, SΔBoth, SΔLabeler> w)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    nint n = default;

    foreach (var (_, x) in range(w.s)) {
        n += SΔBoth.Size(x);
    }
    return n;
}

partial struct Shelf<S, SΔBoth, SΔLabeler>
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    public Holder<S, SΔLabeler> H;
    public map<@string, ж<Holder<S, SΔLabeler>>> Named;
}

public static Shelf<S, SΔBoth, SΔLabeler> NewShelf<S, SΔBoth, SΔLabeler>(params variadic<S> sʗp)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    var s = sʗp;

    var h = Hold<S, SΔBoth, SΔLabeler>(s.ꓸꓸꓸ);
    return new Shelf<S, SΔBoth, SΔLabeler>(H: h.Value, Named: new map<@string, ж<Holder<S, SΔLabeler>>>{["first"] = h});
}

internal static ж<Holder<S, SΔLabeler>> Get⁔<S, SΔBoth, SΔLabeler>(/*this*/ Shelf<S, SΔBoth, SΔLabeler> s, @string k)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{ return s.Named[k]; }

partial struct Item {
    public nint N;
}

internal static @string Label⁔(/*this*/ ref Item i) { return fmt.Sprint("item", i.N); }
internal static nint Size⁔(/*this*/ ref Item i) { return i.N; }

public static partial any Items() { return Hold<ж<Item>, ItemжBothΔshape, ItemжLabelerΔshape>(Ꮡ(new Item(1)), Ꮡ(new Item(2))).OrTypedNil(); }

public static ж<Holder<ж<Item>, ItemжLabelerΔshape>> Direct() { return Ꮡ(new Holder<ж<Item>, ItemжLabelerΔshape>(s: [Ꮡ(new Item(7))])); }
// type Alias[S Labeler] = Holder[S]
// type Index[S Labeler] = map[string]*Holder[S]

public static any ViaAlias<S, SΔBoth, SΔLabeler>(S x)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{ return Ꮡ(new Holder<S, SΔLabeler>(s: [x])); }

public static bool IsAlias<S, SΔBoth, SΔLabeler>(any v)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    var (_, ok) = v._<ж<Holder<S, SΔLabeler>>>(ᐧ);
    return ok;
}

public static @string Kind<S, SΔBoth, SΔLabeler>(any v)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{
    switch (v.type()) {
    case ж<Holder<S, SΔLabeler>>: {
        return "holder";
    }}

    return "other";
}

public static any ViaIndex<S, SΔBoth, SΔLabeler>(S x)
    where SΔBoth : struct, BothΔshape<S>
    where SΔLabeler : struct, LabelerΔshape<S>
{ return new map<@string, ж<Holder<S, SΔLabeler>>>{["k"] = Ꮡ(new Holder<S, SΔLabeler>(s: slice<S>([x])))}; }

} // end lib_package
