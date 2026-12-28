namespace go.StructLoadCycleGeneric;

partial class lib_package {

partial struct Wrap<T> {
    public slice<T> Items;
    internal nint n;
}

internal static void Add⁔<T>(/*this*/ ref Wrap<T> w, T t) {
    w.Items = append(w.Items, t.ΔCopy());
    w.n++;
}

internal static nint N⁔<T>(/*this*/ Wrap<T> w) { return w.n; }

partial struct Pub {
    public PubIn In;
    public nint ID;
}
partial struct PubIn {
    [global::go.golib.GoTwinField(typeof(Wrap<Pub>), "Kids")] internal Wrap<EmptyStruct> ᵂKids;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref Wrap<Pub> Kids => ref global::go.golib.GoTwin.Shape<Wrap<EmptyStruct>, Wrap<Pub>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂKids));
    [global::go.golib.GoTwinField(typeof(Wrap<Pub>), "small")] internal Wrap<EmptyStruct> ᵂsmall;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] internal readonly ref Wrap<Pub> small => ref global::go.golib.GoTwin.Shape<Wrap<EmptyStruct>, Wrap<Pub>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂsmall));
}

internal static ж<Wrap<Pub>> Small⁔(/*this*/ ж<PubIn> Ꮡp) { return Ꮡp.Ꮡsmall; }

partial struct Holder {
    /*embed*/ public PubIn PubIn;
}

partial struct List {
    public ListIn In;
    public nint ID;
}
partial struct ListIn {
    [global::go.golib.GoTwinField(typeof(slice<List>), "Lists")] internal global::go.golib.GoSliceCell ᵂLists;
    public slice<List> Lists { readonly get => global::go.golib.GoTwin.Slice<List>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂLists)); set => global::go.golib.GoTwin.Slice<List>(ref ᵂLists) = value; }
}

} // end lib_package
