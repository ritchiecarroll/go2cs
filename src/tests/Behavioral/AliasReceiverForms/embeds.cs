global using overAlias = go.main_package.over;
global using overChain = go.main_package.over;
global using directAlias = go.main_package.direct;
global using intBox = go.main_package.box<nint>;
global using innAlias = go.main_package.inn;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface namer {
    @string Name();
}
partial interface labeler {
    @string Label();
}
partial interface named :
    namer,
    labeler
{
}

partial struct said /*@string*/;

internal static @string Name(this said s) { return "said "u8 + ((@string)s); }
internal static @string Label(this said s) { return "label "u8 + ((@string)s); }

partial struct over {
    /*embed*/ internal named named;
}

internal static @string Name(this overAlias o) { return "over's Name"; }
internal static @string Label(this ref over o) { return "over's Label"; }

partial struct direct {
    /*embed*/ internal named named;
    internal nint n;
}

// Go method set entry for the promoted 'named.Label()' - provided ONLY by the embedded
// interface field in *direct's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static @string Label(this direct recvᴛ) => recvᴛ.named.Label();

internal static @string Name(this ж<directAlias> Ꮡd) {
    ref var d = ref Ꮡd.DerefOrNull();

    var p = Ꮡd.Ꮡn;
    p.Value++;
    return fmt.Sprint("direct's Name ", d.n);
}

partial struct box<T> {
    internal T v;
}

internal static @string Name<T>(this ref box<T> b) { return fmt.Sprintf("box of %T"u8, (b.v.ΔCopy()).OrTypedNilOf()); }
internal static @string Label<T>(this box<T> b) { return "box's Label"; }
// type boxOf[T any] = box[T]

partial struct byAlias {
    /*embed*/ internal overAlias overAlias;
}

partial struct byChain {
    /*embed*/ internal overChain overChain;
}

partial struct byName {
    /*embed*/ internal over over;
}

partial struct byPointer {
    /*embed*/ internal ж<overAlias> overAlias;
}

partial struct byDirect {
    /*embed*/ internal directAlias directAlias;
}

// Go method set entry for the promoted 'named.Label()' - selected through an interface embedded
// below a struct embed of byDirect; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Label(this byDirect recvᴛ) => recvᴛ.named.Label();

partial struct byDirectPtr {
    /*embed*/ internal ж<directAlias> directAlias;
}

// Go method set entry for the promoted 'named.Label()' - selected through an interface embedded
// below a struct embed of byDirectPtr; the struct or a shallower embed supplies its other methods.
[global::go.GoPromoted(Depth = 2)] internal static @string Label(this byDirectPtr recvᴛ) => recvᴛ.named.Label();

partial struct byBox {
    /*embed*/ internal intBox intBox;
}

partial struct byBoxPtr {
    /*embed*/ internal ж<intBox> intBox;
}

partial struct byBoxOf {
    /*embed*/ internal box<@string> boxOf;
}

partial struct generic<T> {
    /*embed*/ internal ж<box<T>> boxOf;
}

partial struct deep {
    /*embed*/ internal said said;
}
partial struct empty {
}

partial struct beside {
    /*embed*/ internal deep deep;
    /*embed*/ internal ж<empty> empty;
    /*embed*/ internal ж<intBox> intBox;
}
partial struct besideOver {
    /*embed*/ internal deep deep;
    /*embed*/ internal ж<empty> empty;
    /*embed*/ internal ж<overAlias> overAlias;
}

internal static partial void tell(@string name, any v, namer l) {
    var (n, ok) = v._<namer>(ᐧ);
    fmt.Print(name, ": ", l.Name(), ", ", ok);
    if (ok) {
        fmt.Print(", ", n.Name());
    }
    var (lΔ1, okΔ1) = v._<labeler>(ᐧ); if (okΔ1) {
        fmt.Print(", ", lΔ1.Label());
    }
    fmt.Println();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string innerˢ = "inner"u8;
private static readonly @string deepˢ = "deep"u8;

internal static void embeds() {
    ref var o = ref heap<over>(new over((said)(@string)innerˢ), out var Ꮡo);
    ref var a = ref heap<byAlias>(out var Ꮡa);
    a = new byAlias(o);
    ref var c = ref heap<byChain>(out var Ꮡc);
    c = new byChain(o);
    ref var n = ref heap<byName>(out var Ꮡn);
    n = new byName(o);
    ref var p = ref heap<byPointer>(out var Ꮡp);
    p = new byPointer(Ꮡo);
    tell("alias", a, a);
    tell("alias pointer", Ꮡa, new byAliasжnamer(Ꮡa));
    tell("chain", c, c);
    tell("chain pointer", Ꮡc, new byChainжnamer(Ꮡc));
    tell("name", n, n);
    tell("name pointer", Ꮡn, new byNameжnamer(Ꮡn));
    tell("pointer", p, p);
    tell("pointer pointer", Ꮡp, new byPointerжnamer(Ꮡp));

    ref var d = ref heap<byDirect>(new byDirect(new direct(named: ((said)(@string)innerˢ))), out var Ꮡd);
    ref var dp = ref heap<byDirectPtr>(new byDirectPtr(Ꮡ(new directAlias(named: ((said)(@string)innerˢ)))), out var Ꮡdp);
    tell("direct pointer", Ꮡd, new byDirectжnamer(Ꮡd));
    tell("direct by pointer", dp, dp);
    tell("direct by pointer, pointer", Ꮡdp, new byDirectPtrжnamer(Ꮡdp));

    ref var b = ref heap<byBox>(out var Ꮡb);
    b = new byBox();
    ref var bp = ref heap<byBoxPtr>(out var Ꮡbp);
    bp = new byBoxPtr(Ꮡ(new intBox()));
    ref var bo = ref heap<byBoxOf>(out var Ꮡbo);
    bo = new byBoxOf();
    ref var g = ref heap<generic<bool>>(out var Ꮡg);
    g = new generic<bool>(Ꮡ(new box<bool>()));
    tell("box pointer", Ꮡb, new byBoxжnamer(Ꮡb));
    tell("box by pointer", bp, bp);
    tell("box by pointer, pointer", Ꮡbp, new byBoxPtrжnamer(Ꮡbp));
    tell("generic alias pointer", Ꮡbo, new byBoxOfжnamer(Ꮡbo));
    tell("in a generic struct", g, g);
    tell("in a generic struct, pointer", Ꮡg, new genericжnamer<bool>(Ꮡg));

    ref var s = ref heap<beside>(new beside(deep: new deep((said)(@string)deepˢ), intBox: Ꮡ(new intBox())), out var Ꮡs);
    ref var t = ref heap<besideOver>(new besideOver(deep: new deep((said)(@string)deepˢ), overAlias: Ꮡo), out var Ꮡt);
    tell("beside a deeper one", s, s);
    tell("beside a deeper one, pointer", Ꮡs, new besideжnamer(Ꮡs));
    tell("over beside a deeper one", t, t);
    tell("over beside a deeper one, pointer", Ꮡt, new besideOverжnamer(Ꮡt));

    keeps();
}

partial struct inn {
    internal nint n;
}

internal static ж<inn> kept;

internal static nint Keep(this ж<inn> Ꮡi) {
    ref var i = ref Ꮡi.DerefOrNull();

    i.n++;
    kept = Ꮡi;
    return kept.n;
}

partial struct keepByAlias {
    /*embed*/ internal ж<innAlias> innAlias;
}
partial struct keepByName {
    /*embed*/ internal ж<inn> inn;
}
partial struct keepByValue {
    /*embed*/ internal innAlias innAlias;
}
partial interface keeper {
    nint Keep();
}

internal static partial void keeps() {
    keeper k = new keepByAlias(Ꮡ(new inn(40)));
    fmt.Println("kept:", k.Keep(), k.Keep(), kept.n);
    ref var a = ref heap<keepByAlias>(new keepByAlias(Ꮡ(new inn(1))), out var Ꮡa);
    k = new keepByAliasжkeeper(Ꮡa);
    fmt.Println("kept pointer:", k.Keep(), a.n, kept == a.innAlias);
    k = new keepByName(Ꮡ(new inn(5)));
    fmt.Println("kept by name:", k.Keep(), kept.n);
    ref var v = ref heap<keepByValue>(new keepByValue(new inn(7)), out var Ꮡv);
    k = new keepByValueжkeeper(Ꮡv);
    fmt.Println("kept by value:", k.Keep(), v.n, kept == Ꮡv.ᏑinnAlias);
    var (b, ok) = ((any)a)._<keeper>(ᐧ);
    fmt.Println("kept asserted:", ok, b.Keep(), a.n);
}

} // end main_package
