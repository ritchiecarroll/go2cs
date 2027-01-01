namespace go.SealedInterfaceThroughEmbed;

using fmt = fmt_package;
using strconv = strconv_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class lib_package {

partial interface Sealed {
    @string Decode();
    @string seal();
}

partial interface Marker {
    void mark();
}

partial interface Other {
    void other();
}

partial struct V {
    public @string Name;
}

internal static @string Decode⁔(/*this*/ V v) { return "decode "u8 + v.Name; }
internal static @string seal⁔(/*this*/ V v) { return "seal "u8 + v.Name; }

partial struct M {
}

internal static void mark⁔(/*this*/ M _) { }

partial struct Counter {
    public nint Count;
}

internal static @string Decode⁔(/*this*/ ref Counter c) {
    c.Count++;
    return "count "u8 + strconv.Itoa(c.Count);
}

internal static @string seal⁔(/*this*/ ref Counter c) {
    c.Count += 10;
    return "sealed at "u8 + strconv.Itoa(c.Count);
}

partial struct inner {
    /*embed*/ public V V;
}
partial struct Holder {
    /*embed*/ internal inner inner;
}

public static Holder NewHolder(@string name) { return new Holder(new inner(new V(name))); }

public static partial @string IsSealed(any value) {
    var (@sealed, ok) = value._<Sealed>(ᐧ);

    if (!ok) {
        return "no";
    }

    return @sealed.Decode() + ", "u8 + @sealed.seal();
}

public static partial @string Kind(any value) {
    switch (value.type()) {
    case null: {
        return "nil";
    }
    case {} Δv when Δv._<Other>(out var v): {
        return "other";
    }
    case {} Δv when Δv._<Sealed>(out var v): {
        return "sealed: "u8 + v.seal();
    }
    case {} Δv when Δv._<Marker>(out var v): {
        v.mark();
        return "marker";
    }}

    return "neither";
}

partial interface Decoder {
    @string Decode();
}
partial struct Decodes {
    /*embed*/ public Decoder Decoder;
}
partial struct DecodesBelow {
    /*embed*/ public Decodes Decodes;
}

partial struct Box {
    /*embed*/ public Sealed Sealed;
}
partial struct hidden {
    /*embed*/ public Sealed Sealed;
}
partial struct HiddenBox {
    /*embed*/ internal hidden hidden;
}

public static HiddenBox NewHiddenBox(Sealed @sealed) { return new HiddenBox(new hidden(@sealed)); }

partial struct GenericBox<T> {
    /*embed*/ internal hidden hidden;
    public T Value;
}
partial struct FieldBox {
    /*embed*/ internal hidden hidden;
    public nint Sealed;
}

// Go method set entry for the promoted 'hidden.Decode()' - selected through an interface embedded
// below a struct embed of FieldBox; the struct or a shallower embed supplies its other methods.
internal static @string Decode⁔(/*this*/ FieldBox recvᴛ) => recvᴛ.hidden.Decode();

// Go method set entry for the promoted 'hidden.seal()' - selected through an interface embedded
// below a struct embed of FieldBox; the struct or a shallower embed supplies its other methods.
internal static @string seal⁔(/*this*/ FieldBox recvᴛ) => recvᴛ.hidden.seal();
partial interface unnamed {
    @string Decode();
    @string seal();
}
partial struct holdsUnnamed {
    /*embed*/ internal unnamed unnamed;
}
partial struct UnnamedBox {
    /*embed*/ internal holdsUnnamed holdsUnnamed;
}

public static GenericBox<T> NewGenericBox<T>(Sealed @sealed, T value) {
    return new GenericBox<T>(new hidden(@sealed), value.ΔCopy());
}
public static FieldBox NewFieldBox(Sealed @sealed) { return new FieldBox(new hidden(@sealed), 1); }
public static UnnamedBox NewUnnamedBox(Sealed @sealed) { return new UnnamedBox(new holdsUnnamed(Sealedᴠunnamed.ᐧFrom(@sealed))); }

public partial struct step {
    internal nint count;
}
partial interface Step :
    Sealed
{
    ж<step> step(step s, params ꓸꓸꓸnint moreʗp);
}

partial struct Stepper {
    /*embed*/ public V V;
}

internal static ж<step> step⁔(/*this*/ Stepper v, step s, params ꓸꓸꓸnint moreʗp) {
    var more = moreʗp.sslice();

    return Ꮡ(new step(s.count + len(more)));
}

public static partial @string Steps(any value) {
    var (s, ok) = value._<Step>(ᐧ); if (ok) {
        return strconv.Itoa(s.step(new step(40), 1, 2).count) + " "u8 + s.seal();
    }

    return "no steps";
}

partial interface Marked :
    Sealed
{
    void mark();
}

partial struct Counted {
    public nint Marks;
}

internal static void mark⁔(/*this*/ ref Counted c) { c.Marks++; }

partial struct Both {
    /*embed*/ public V V;
    /*embed*/ public ж<Counted> Counted;
}

public static partial @string IsMarked(any value) {
    var (marked, ok) = value._<Marked>(ᐧ);

    if (!ok) {
        return "not marked";
    }

    marked.mark();

    return "marked "u8 + marked.seal();
}

partial interface Keeps<T> {
    T Kept();
    @string keep(T value);
}
partial struct keeper<T> {
    internal T value;
}

internal static T Kept⁔<T>(/*this*/ keeper<T> k) { return k.value.ΔCopy(); }

internal static @string keep⁔<T>(/*this*/ keeper<T> k, T value) {
    k = k.ΔClone();
    value = value.ΔCopy();

    return fmt.Sprint("keeps ", (value).OrTypedNilOf(), " after ", (k.value.ΔCopy()).OrTypedNilOf());
}

public static Keeps<T> NewKeeper<T>(T value) { return new keeper<T>(value.ΔCopy()); }

public static partial @string Keep<T>(any keeps, T value) {
    value = value.ΔCopy();

    var (k, ok) = keeps._<Keeps<T>>(ᐧ); if (ok) {
        return fmt.Sprint((k.Kept()).OrTypedNilOf(), " ", k.keep(value));
    }

    return "keeps nothing";
}

partial interface Gate {
    @string Name();
    @string @lock();
}
partial struct Door {
    public @string Label;
}

internal static @string Name⁔(/*this*/ Door d) { return d.Label; }
internal static @string lock⁔(/*this*/ Door d) { return d.Label + " locked"u8; }

partial struct Hall {
    /*embed*/ public Gate Gate;
}

public static partial @string Lock(Gate gate) { return gate.Name() + ": "u8 + gate.@lock(); }

} // end lib_package
