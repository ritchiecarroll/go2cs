namespace go.PromotedForwarderDepth;

partial class lib_package {

partial interface Plain {
    @string Decode();
    nint Take();
}

partial struct V {
    public @string Name;
}

internal static @string Decode⁔(/*this*/ V v) { return "V.Decode "u8 + v.Name; }
internal static nint Take⁔(/*this*/ V v) { return len(v.Name); }

partial struct Wrap {
    /*embed*/ public Plain Plain;
}

internal static nint Take⁔(/*this*/ Wrap _) { return 90; }

partial struct Middle {
    /*embed*/ public Wrap Wrap;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of Middle; the struct or a shallower embed supplies its other methods.
internal static @string Decode⁔(/*this*/ Middle recvᴛ) => recvᴛ.Plain.Decode();

partial struct hidden {
    /*embed*/ public Wrap Wrap;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of hidden; the struct or a shallower embed supplies its other methods.
internal static @string Decode⁔(/*this*/ hidden recvᴛ) => recvᴛ.Plain.Decode();
partial struct Hidden {
    /*embed*/ internal hidden hidden;
}

// Go method set entry for the promoted 'Plain.Decode()' - selected through an interface embedded
// below a struct embed of Hidden; the struct or a shallower embed supplies its other methods.
internal static @string Decode⁔(/*this*/ Hidden recvᴛ) => recvᴛ.Plain.Decode();

public static Hidden NewHidden(Plain p) { return new Hidden(new hidden(new Wrap(p))); }

} // end lib_package
