namespace go;

using fmt = fmt_package;
using lib = SealedInterfaceThroughEmbed.lib_package;
using SealedInterfaceThroughEmbed;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct Sealed {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Sealed ΔSealed;
}
partial struct Doc {
    /*embed*/ public Sealed Sealed;
}

// Go method set entry for the promoted 'Sealed.Decode()' - selected through an interface embedded
// below a struct embed of Doc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Decode(this Doc recvᴛ) => recvᴛ.Sealed.Decode();

// Go method set entry for the promoted 'Sealed.ΔSealed.seal()' - selected through an interface embedded
// below a struct embed of Doc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this Doc recvᴛ) => recvᴛ.Sealed.ΔSealed.seal();
partial struct PointerDoc {
    /*embed*/ public ж<Sealed> Sealed;
}

// Go method set entry for the promoted 'Sealed.Value.Decode()' - selected through an interface embedded
// below a struct embed of PointerDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] public static @string Decode(this PointerDoc recvᴛ) => recvᴛ.Sealed.Value.Decode();

// Go method set entry for the promoted 'Sealed.Value.ΔSealed.seal()' - selected through an interface embedded
// below a struct embed of PointerDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this PointerDoc recvᴛ) => recvᴛ.Sealed.Value.ΔSealed.seal();
partial struct DeepDoc {
    /*embed*/ public Doc Doc;
}

// Go method set entry for the promoted 'Doc.Decode()' - selected through an interface embedded
// below a struct embed of DeepDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] public static @string Decode(this DeepDoc recvᴛ) => recvᴛ.Doc.Decode();

// Go method set entry for the promoted 'Doc.Sealed.ΔSealed.seal()' - selected through an interface embedded
// below a struct embed of DeepDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this DeepDoc recvᴛ) => recvᴛ.Doc.Sealed.ΔSealed.seal();

partial struct holder {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Sealed Sealed;
}
partial struct hiddenByField {
    /*embed*/ internal holder holder;
    public @string Sealed;
}

// Go method set entry for the promoted 'holder.Decode()' - selected through an interface embedded
// below a struct embed of hiddenByField; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this hiddenByField recvᴛ) => recvᴛ.holder.Decode();

// Go method set entry for the promoted 'holder.Sealed.seal()' - selected through an interface embedded
// below a struct embed of hiddenByField; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this hiddenByField recvᴛ) => recvᴛ.holder.Sealed.seal();
partial struct throughBox {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.Box> Box;
    public @string Sealed;
}

// Go method set entry for the promoted 'Box.Value.Decode()' - selected through an interface embedded
// below a struct embed of throughBox; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this throughBox recvᴛ) => recvᴛ.Box.Value.Decode();

// Go method set entry for the promoted 'Box.Value.Sealed.seal()' - selected through an interface embedded
// below a struct embed of throughBox; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this throughBox recvᴛ) => recvᴛ.Box.Value.Sealed.seal();
partial struct throughHiddenBox {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.HiddenBox HiddenBox;
    public @string Sealed;
}

// Go method set entry for the promoted 'HiddenBox.Decode()' - selected through an interface embedded
// below a struct embed of throughHiddenBox; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] internal static @string Decode(this throughHiddenBox recvᴛ) => recvᴛ.HiddenBox.Decode();

// Go method set entry for the promoted 'HiddenBox.Sealed.seal()' - selected through an interface embedded
// below a struct embed of throughHiddenBox; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 3)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this throughHiddenBox recvᴛ) => recvᴛ.HiddenBox.Sealed.seal();

partial struct ownSeal {
    /*embed*/ internal holder holder;
    public @string Sealed;
}

// Go method set entry for the promoted 'holder.Decode()' - selected through an interface embedded
// below a struct embed of ownSeal; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this ownSeal recvᴛ) => recvᴛ.holder.Decode();

internal static @string seal(this ownSeal _) { return "own seal"; }

partial struct ownDecode {
    /*embed*/ public Sealed Sealed;
}

// Go method set entry for the promoted 'Sealed.ΔSealed.seal()' - selected through an interface embedded
// below a struct embed of ownDecode; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this ownDecode recvᴛ) => recvᴛ.Sealed.ΔSealed.seal();

internal static @string Decode(this ownDecode _) { return "own decode"; }

partial struct docBox<T> {
    /*embed*/ public Sealed Sealed;
    internal T value;
}

// Go method set entry for the promoted 'Sealed.Decode()' - selected through an interface embedded
// below a struct embed of docBox; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode<T>(this docBox<T> recvᴛ) => recvᴛ.Sealed.Decode();

// Go method set entry for the promoted 'Sealed.ΔSealed.seal()' - selected through an interface embedded
// below a struct embed of docBox; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal<T>(this docBox<T> recvᴛ) => recvᴛ.Sealed.ΔSealed.seal();

partial struct Step {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Step ΔStep;
}
partial struct stepDoc {
    /*embed*/ public Step Step;
}

// Go method set entry for the promoted 'Step.Decode()' - selected through an interface embedded
// below a struct embed of stepDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this stepDoc recvᴛ) => recvᴛ.Step.Decode();

// Go method set entry for the promoted 'Step.ΔStep.seal()' - selected through an interface embedded
// below a struct embed of stepDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this stepDoc recvᴛ) => recvᴛ.Step.ΔStep.seal();

// Go method set entry for the promoted 'Step.ΔStep.step()' - selected through an interface embedded
// below a struct embed of stepDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Step))] internal static ж<lib.step> step(this stepDoc recvᴛ, lib.step s, params ꓸꓸꓸnint moreʗp) => recvᴛ.Step.ΔStep.step(s, moreʗp);
partial struct mineBox {
    /*embed*/ public Mine Mine;
}
partial struct mineDoc {
    /*embed*/ internal mineBox mineBox;
    public nint Mine;
}

// Go method set entry for the promoted 'mineBox.Decode()' - selected through an interface embedded
// below a struct embed of mineDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this mineDoc recvᴛ) => recvᴛ.mineBox.Decode();

// Go method set entry for the promoted 'mineBox.Extra()' - selected through an interface embedded
// below a struct embed of mineDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static nint Extra(this mineDoc recvᴛ) => recvᴛ.mineBox.Extra();

// Go method set entry for the promoted 'mineBox.Mine.seal()' - selected through an interface embedded
// below a struct embed of mineDoc; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this mineDoc recvᴛ) => recvᴛ.mineBox.Mine.seal();

partial struct besideMarker {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.M M;
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Sealed Sealed;
}
partial struct besideCounted {
    /*embed*/ public ж<SealedInterfaceThroughEmbed.lib_package.Counted> Counted;
    /*embed*/ internal holder holder;
}
partial struct besideBox<T> {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Counted Counted;
    /*embed*/ internal holder holder;
    internal T value;
}

partial struct ownMark {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Marked Marked;
}

internal static void mark(this ownMark _) { fmt.Println("own mark"); }

partial struct ownKept<E> {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Keeps<E> Keeps;
}

// Go method set entry for the promoted 'Keeps.keep()' - provided ONLY by the embedded
// interface field in *ownKept's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Keeps<>))] internal static @string keep<E>(this ownKept<E> recvᴛ, E value) => recvᴛ.Keeps.keep(value);

internal static E /*kept*/ Kept<E>(this ownKept<E> _) {
    E kept = builtin.GoZero<E>();

    return kept;
}

partial struct keepsBelow<E> {
    /*embed*/ internal keepsHolder<E> keepsHolder;
    public nint Keeps;
}

// Go method set entry for the promoted 'keepsHolder.Kept()' - selected through an interface embedded
// below a struct embed of keepsBelow; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static E Kept<E>(this keepsBelow<E> recvᴛ) => recvᴛ.keepsHolder.Kept();

// Go method set entry for the promoted 'keepsHolder.Keeps.keep()' - selected through an interface embedded
// below a struct embed of keepsBelow; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Keeps<>))] internal static @string keep<E>(this keepsBelow<E> recvᴛ, E value) => recvᴛ.keepsHolder.Keeps.keep(value);
partial struct keepsHolder<E> {
    /*embed*/ public SealedInterfaceThroughEmbed.lib_package.Keeps<E> Keeps;
}

// Go method set entry for the promoted 'Keeps.Kept()' - provided ONLY by the embedded
// interface field in *keepsHolder's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static E Kept<E>(this keepsHolder<E> recvᴛ) => recvᴛ.Keeps.Kept();

// Go method set entry for the promoted 'Keeps.keep()' - provided ONLY by the embedded
// interface field in *keepsHolder's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Keeps<>))] internal static @string keep<E>(this keepsHolder<E> recvᴛ, E value) => recvᴛ.Keeps.keep(value);

partial struct both {
    /*embed*/ public Sealed Sealed;
    /*embed*/ internal holder holder;
}

internal static partial @string use<S>(S s) {
    s = s.ΔCopy();

    return lib.IsSealed((s).OrTypedNilOf());
}

internal partial struct behindField_local /*dyn*/ {
    /*embed*/ public Sealed Sealed;
}

// Go method set entry for the promoted 'Sealed.Decode()' - selected through an interface embedded
// below a struct embed of behindField_local; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Decode(this behindField_local recvᴛ) => recvᴛ.Sealed.Decode();

// Go method set entry for the promoted 'Sealed.ΔSealed.seal()' - selected through an interface embedded
// below a struct embed of behindField_local; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] [global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this behindField_local recvᴛ) => recvᴛ.Sealed.ΔSealed.seal();

internal partial struct behindField_value /*dyn*/ {
    /*embed*/ internal holder holder;
    public nint Sealed;
}

// Go method set entry for the promoted 'holder.Decode()' - selected through an interface embedded
// below a struct embed of behindField_value; the struct or a shallower embed supplies its other methods.
internal static @string Decode(this behindField_value recvᴛ) => recvᴛ.holder.Decode();

// Go method set entry for the promoted 'holder.Sealed.seal()' - selected through an interface embedded
// below a struct embed of behindField_value; the struct or a shallower embed supplies its other methods.
[global::go.golib.GoPromotedFrom(typeof(global::go.SealedInterfaceThroughEmbed.lib_package.Sealed))] internal static @string seal(this behindField_value recvᴛ) => recvᴛ.holder.Sealed.seal();

internal static void behindField(lib.V v) {
    ref var s = ref heap<Sealed>(new Sealed(v), out var Ꮡs);
    ref var doc = ref heap<Doc>(new Doc(s), out var Ꮡdoc);

    show("Doc", doc);
    show("*Doc", Ꮡdoc);
    show("PointerDoc", new PointerDoc(Ꮡs));
    show("*PointerDoc", Ꮡ(new PointerDoc(Ꮡs)));
    show("DeepDoc", new DeepDoc(doc));
    show("*DeepDoc", Ꮡ(new DeepDoc(doc)));
    show("hiddenByField", new hiddenByField(new holder(v), "f"));
    show("*hiddenByField", Ꮡ(new hiddenByField(new holder(v), "f")));
    show("throughBox", new throughBox(Ꮡ(new lib.Box(Sealed: v)), "f"));
    show("throughHiddenBox", new throughHiddenBox(lib.NewHiddenBox(v), "f"));
    show("ownSeal", new ownSeal(new holder(v), "f"));
    fmt.Println(new ownSeal().seal());
    show("ownDecode", new ownDecode(s));
    show("docBox", new docBox<nint>(s, 1));
    show("*docBox", Ꮡ(new docBox<@string>(s, "s")));
    show("stepDoc", new stepDoc(new Step(new lib.Stepper(V: v))));
    fmt.Println(lib.Steps(new stepDoc(new Step(new lib.Stepper(V: v)))), lib.Steps(doc));
    show("mineDoc", new mineDoc(new mineBox(new extraжMine(Ꮡ(new extra(v)))), 1));
    show("both", new both(s, new holder(v)));
    show("local doc", new behindField_local(s));
    show("literal", new behindField_value(new holder(v), 1));

    show("besideMarker", new besideMarker(Sealed: v));
    show("*besideMarker", Ꮡ(new besideMarker(Sealed: v)));
    fmt.Println(lib.IsMarked(new besideMarker(Sealed: v)), lib.IsMarked(Ꮡ(new besideMarker(Sealed: v))), lib.IsMarked(doc));

    var counted = Ꮡ(new lib.Counted());
    ref var box = ref heap<besideBox<nint>>(new besideBox<nint>(holder: new holder(v)), out var Ꮡbox);
    show("besideCounted", new besideCounted(counted, new holder(v)));
    fmt.Println(lib.IsMarked(new besideCounted(counted, new holder(v))), lib.IsMarked(Ꮡ(new besideCounted(counted, new holder(v)))), counted.Marks);
    fmt.Println(lib.IsMarked(box), lib.IsMarked(Ꮡbox), box.Marks);

    ref var marked = ref heap<lib.Both>(new lib.Both(V: v, Counted: counted), out var Ꮡmarked);
    new ownMark(marked).mark();
    fmt.Println(lib.IsMarked(new ownMark(marked)), lib.IsMarked(Ꮡ(new ownMark(marked))), counted.Marks);

    var keeper = lib.NewKeeper<nint>(3);
    fmt.Println(lib.Keep<nint>(new ownKept<nint>(keeper), 4), lib.Keep<nint>(Ꮡ(new ownKept<nint>(keeper)), 5), lib.Keep(new ownKept<nint>(keeper), (@string)"s"));
    fmt.Println(lib.Keep<nint>(new keepsBelow<nint>(new keepsHolder<nint>(keeper), 1), 4), lib.Keep<nint>(Ꮡ(new keepsBelow<nint>(new keepsHolder<nint>(keeper), 1)), 5));

    fmt.Println(use(doc), use(Ꮡdoc), use(new PointerDoc(Ꮡs)), use(new docBox<nint>(s, 1)));

    besideHidden(v);
}

} // end main_package
