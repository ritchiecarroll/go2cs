namespace go.SealedInterfaceThroughEmbed;

using strconv = strconv_package;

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

public static @string Kind(any value) {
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

} // end lib_package
