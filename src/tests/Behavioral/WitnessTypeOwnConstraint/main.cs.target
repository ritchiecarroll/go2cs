namespace go;

using fmt = fmt_package;
using lib = WitnessTypeOwnConstraint.lib_package;
using WitnessTypeOwnConstraint;

partial class main_package {

partial struct tag {
    internal nint n;
}

internal static @string Label(this tag t) { return fmt.Sprint("tag", t.n); }
internal static nint Size(this tag t) { return t.n; }

partial struct ptag {
    internal nint n;
}

internal static @string Label(this ref ptag t) { return fmt.Sprint("ptag", t.n); }
internal static nint Size(this ref ptag t) { return t.n; }

internal static void check<S, SΔBoth, SΔlibꓸLabeler, SΔlibꓸheap_S, SΔlibꓸnarrow, SΔlibꓸstack_S>(@string name, params variadic<S> sʗp)
    where SΔBoth : struct, lib.BothΔshape<S>
    where SΔlibꓸLabeler : struct, lib.LabelerΔshape<S>
    where SΔlibꓸheap_S : struct, lib.heap_SΔshape<S>
    where SΔlibꓸnarrow : struct, lib.narrowΔshape<S>
    where SΔlibꓸstack_S : struct, lib.stack_SΔshape<S>
{
    var s = sʗp.slice();

    fmt.Println("==", name);
    var b = lib.Boxed<S, SΔBoth, SΔlibꓸLabeler>(s.ꓸꓸꓸ);
    var (h, ok) = b._<ж<lib.Holder<S, SΔlibꓸLabeler>>>(ᐧ);
    fmt.Println("boxed", ok, ok && h.All() != ""u8);

    var w = lib.NewWide<S, SΔBoth, SΔlibꓸLabeler>(s.ꓸꓸꓸ);
    var n = w.Narrow();
    fmt.Println("method", w.Sum(), n.All());

    var shelf = lib.NewShelf<S, SΔBoth, SΔlibꓸLabeler>(s.ꓸꓸꓸ);
    fmt.Println("field", shelf.H.All(), shelf.Get("first").All());
    shelf.H = n.Value;

    any a = shelf.Get("first").OrTypedNil();
    (_, ok) = a._<ж<lib.Holder<S, SΔlibꓸLabeler>>>(ᐧ);
    fmt.Println("from a map", ok);

    var (p, q) = (lib.Pile<S, SΔBoth, SΔlibꓸnarrow>(s.ꓸꓸꓸ), lib.Stack<S, SΔBoth, SΔlibꓸstack_S>(s.ꓸꓸꓸ));
    fmt.Println("unexported types", p.Total(), len(p.ΔS), q.Total(), lib.NewYard<S, SΔBoth, SΔlibꓸnarrow>(s.ꓸꓸꓸ).Total());
    var (text, heap) = lib.Heap<S, SΔBoth, SΔlibꓸheap_S>(s.ꓸꓸꓸ);
    fmt.Println("in a body", text, lib.IsHeap<S, SΔBoth, SΔlibꓸheap_S>(heap));
}

internal static @string name(any x) {
    switch (x.type()) {
    case ж<lib.Holder<tag, lib.LabelerΔshapeDyn<tag>>>: {
        return "holder of tag";
    }
    case ж<lib.Holder<ж<ptag>, lib.LabelerΔshapeDyn<ж<ptag>>>>: {
        return "holder of *ptag";
    }
    case ж<lib.Holder<lib.Both, lib.LabelerΔshapeOf<lib.Both>>>: {
        return "holder of Both";
    }
    case ж<lib.Holder<ж<lib.Item>, lib.ItemжLabelerΔshape>>: {
        return "holder of *Item";
    }}

    return fmt.Sprintf("unknown %T"u8, x);
}
// type own[S lib.Labeler] = lib.Holder[S]

internal static any viaOwn<S, SΔLabeler>(S x)
    where SΔLabeler : struct, lib.LabelerΔshape<S>
{ return Ꮡ(new lib.Holder<S, SΔLabeler>()); }

internal static partial void main() {
    promotedLists();
    promotedLower();

    any a = lib.Hold<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>>(new tag(1), new tag(0), new tag(3)).OrTypedNil();
    var (h, same) = a._<ж<lib.Holder<tag, lib.LabelerΔshapeDyn<tag>>>>(ᐧ);
    fmt.Println(same, h != nil, name(a));

    check<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>, lib.heap_SΔshapeDyn<tag>, lib.narrowΔshapeDyn<tag>, lib.stack_SΔshapeDyn<tag>>("value", new tag(1), new tag(0), new tag(3));
    check<ж<ptag>, lib.BothΔshapeDyn<ж<ptag>>, lib.LabelerΔshapeDyn<ж<ptag>>, lib.heap_SΔshapeDyn<ж<ptag>>, lib.narrowΔshapeDyn<ж<ptag>>, lib.stack_SΔshapeDyn<ж<ptag>>>("pointer", Ꮡ(new ptag(1)), Ꮡ(new ptag(0)), Ꮡ(new ptag(3)));
    check<lib.Both, lib.BothΔshapeOf<lib.Both>, lib.LabelerΔshapeOf<lib.Both>, lib.heap_SΔshapeDyn<lib.Both>, lib.narrowΔshapeDyn<lib.Both>, lib.stack_SΔshapeDyn<lib.Both>>("interface", new tag(1), new ptagжBoth(Ꮡ(new ptag(0))), new ptagжBoth(Ꮡ(new ptag(3))));
    check<ж<lib.Item>, lib.ItemжBothΔshape, lib.ItemжLabelerΔshape, lib.heap_SΔshapeDyn<ж<lib.Item>>, lib.narrowΔshapeDyn<ж<lib.Item>>, lib.stack_SΔshapeDyn<ж<lib.Item>>>("library pointer", Ꮡ(new lib.Item(4)), Ꮡ(new lib.Item(0)));

    fmt.Println(name(lib.Hold<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>>(new tag(1)).OrTypedNil()), name(lib.Rehold<ж<ptag>, lib.BothΔshapeDyn<ж<ptag>>, lib.LabelerΔshapeDyn<ж<ptag>>>(Ꮡ(new ptag(1))).OrTypedNil()), name(lib.Boxed<lib.Both, lib.BothΔshapeOf<lib.Both>, lib.LabelerΔshapeOf<lib.Both>>(new tag(1))));
    fmt.Println(name(lib.Items()), name(lib.Hold<ж<lib.Item>, lib.ItemжBothΔshape, lib.ItemжLabelerΔshape>(Ꮡ(new lib.Item(1))).OrTypedNil()), name(lib.Direct().OrTypedNil()));

    ж<lib.Holder<ж<lib.Item>, lib.ItemжLabelerΔshape>> d = lib.Direct();
    fmt.Println(d.All());
    d = lib.Hold<ж<lib.Item>, lib.ItemжBothΔshape, lib.ItemжLabelerΔshape>(Ꮡ(new lib.Item(9)));
    fmt.Println(d.All());
    Funcꓸꓸꓸ<tag, ж<lib.Holder<tag, lib.LabelerΔshapeDyn<tag>>>> f = lib.Hold<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>>;
    fmt.Println(name(f(new tag(5)).OrTypedNil()));

    fmt.Println(name(lib.ViaAlias<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>>(new tag(6))));
    var (index, ok) = lib.ViaIndex<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>>(new tag(7))._<map<@string, ж<lib.Holder<tag, lib.LabelerΔshapeDyn<tag>>>>>(ᐧ);
    fmt.Println(ok, len(index));
    (_, ok) = viaOwn<tag, lib.LabelerΔshapeDyn<tag>>(new tag(8))._<ж<lib.Holder<tag, lib.LabelerΔshapeDyn<tag>>>>(ᐧ);
    fmt.Println(ok, lib.IsAlias<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>>(a), lib.IsAlias<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>>((nint)8), lib.Kind<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>>(viaOwn<tag, lib.LabelerΔshapeDyn<tag>>(new tag(9))), lib.Kind<tag, lib.BothΔshapeDyn<tag>, lib.LabelerΔshapeDyn<tag>>(default));

    inPlace();
    forwards();
    twice();
    twiceForms();
}

} // end main_package
