namespace go.WitnessTypeOwnConstraint;

using strings = strings_package;
using models = go.WitnessTypeOwnConstraint.models_package;
using go.WitnessTypeOwnConstraint;
using ꓸꓸꓸstring = variadic<@string>;

partial class lib_package {

partial interface HasID {
    @string ID();
}

partial struct FilteredList<T, TΔHasID>
    where TΔHasID : struct, HasIDΔshape<T>
{
    public slice<T> All;
    public @string Filter;
}

internal static bool IsFiltering⁔<T, TΔHasID>(/*this*/ ref FilteredList<T, TΔHasID> l)
    where TΔHasID : struct, HasIDΔshape<T>
{ return l.Filter != ""u8; }

internal static partial slice<T> Items⁔<T, TΔHasID>(/*this*/ ref FilteredList<T, TΔHasID> l)
    where TΔHasID : struct, HasIDΔshape<T>
{
    slice<T> kept = default;
    foreach (var (_, vᴛ1) in range(l.All)) {
        var item = vᴛ1.ΔCopy();

        if (strings.Contains(TΔHasID.ID(item), l.Filter)) {
            kept = append(kept, item.ΔCopy());
        }
    }
    return kept;
}

partial struct Cursor<T, TΔHasID>
    where TΔHasID : struct, HasIDΔshape<T>
{
    internal ж<FilteredList<T, TΔHasID>> list;
    public nint At;
}

internal static (T, nint) Selected⁔<T, TΔHasID>(/*this*/ ref Cursor<T, TΔHasID> c)
    where TΔHasID : struct, HasIDΔshape<T>
{ return (c.list.Items()[c.At].ΔCopy(), c.At); }

internal static partial @string SelectedID⁔<T, TΔHasID>(/*this*/ ref Cursor<T, TΔHasID> c)
    where TΔHasID : struct, HasIDΔshape<T>
{
    var (item, _) = c.Selected();
    return TΔHasID.ID(item);
}

internal static partial (nint index, bool found) Find⁔<T, TΔHasID>(/*this*/ ref Cursor<T, TΔHasID> c, Func<T, bool> want)
    where TΔHasID : struct, HasIDΔshape<T>
{
    foreach (var (i, item) in range(c.list.Items())) {
        if (want(item)) {
            return (i, true);
        }
    }
    return (-1, false);
}

partial struct View<T, TΔHasID>
    where TΔHasID : struct, HasIDΔshape<T>
{
    /*embed*/ public ж<FilteredList<T, TΔHasID>> FilteredList;
    /*embed*/ public ж<Cursor<T, TΔHasID>> Cursor;
}

public static ж<View<T, TΔHasID>> NewView<T, TΔHasID>(params variadic<T> itemsʗp)
    where TΔHasID : struct, HasIDΔshape<T>
{
    var items = itemsʗp.slice();

    var list = Ꮡ(new FilteredList<T, TΔHasID>(All: items));
    return Ꮡ(new View<T, TΔHasID>(list, Ꮡ(new Cursor<T, TΔHasID>(list: list))));
}

partial struct Branches {
    /*embed*/ public ж<View<ж<WitnessTypeOwnConstraint.models_package.Branch>, modelsꓸBranchжHasIDΔshape>> View;
}

partial struct Tags {
    /*embed*/ public ж<View<WitnessTypeOwnConstraint.models_package.Tag, HasIDΔshapeDyn<WitnessTypeOwnConstraint.models_package.Tag>>> View;
}

public static ж<Branches> NewBranches(params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.sslice();

    slice<ж<models.Branch>> all = default;
    foreach (var (_, vᴛ1) in range(names)) {
        ref var name = ref heap(new @string(), out var Ꮡname);
        name = vᴛ1;

        all = append(all, Ꮡ(new models.Branch(Name: name)));
    }
    return Ꮡ(new Branches(NewView<ж<models.Branch>, modelsꓸBranchжHasIDΔshape>(all.ꓸꓸꓸ)));
}

public static ж<Tags> NewTags(params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.sslice();

    slice<models.Tag> all = default;
    foreach (var (_, name) in range(names)) {
        all = append(all, new models.Tag(Name: name));
    }
    return Ꮡ(new Tags(NewView<models.Tag, HasIDΔshapeDyn<models.Tag>>(all.ꓸꓸꓸ)));
}

partial struct Hidden {
    /*embed*/ public ж<View<ж<secret>, secretжHasIDΔshape>> View;
}

public partial struct secret {
    internal @string n;
}

internal static @string ID⁔(/*this*/ ref secret s) { return "secret "u8 + s.n; }

public static ж<Hidden> NewHidden(params ꓸꓸꓸstring namesʗp) {
    var names = namesʗp.sslice();

    slice<ж<secret>> all = default;
    foreach (var (_, vᴛ1) in range(names)) {
        ref var name = ref heap(new @string(), out var Ꮡname);
        name = vᴛ1;

        all = append(all, Ꮡ(new secret(name)));
    }
    return Ꮡ(new Hidden(NewView<ж<secret>, secretжHasIDΔshape>(all.ꓸꓸꓸ)));
}

internal static nint Count⁔(/*this*/ ref Hidden h) { return len(h.Items()); }

partial struct Box<T> {
    public T V;
}

internal static (T, bool) Get⁔<T>(/*this*/ ref Box<T> b) { return (b.V.ΔCopy(), true); }

partial struct Texts {
    /*embed*/ public Box<@string> Box;
}

} // end lib_package
