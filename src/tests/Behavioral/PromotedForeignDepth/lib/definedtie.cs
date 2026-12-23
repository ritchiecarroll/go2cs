namespace go.PromotedForeignDepth;

partial class lib_package {

partial struct Other {
    internal nint n;
}

internal static @string Decode⁔(/*this*/ Other _) { return "other"; }
internal static @string Only⁔(/*this*/ Other _) { return "only"; }

partial struct Twin {
    /*embed*/ public Direct Direct;
    /*embed*/ public Other Other;
}

partial struct DefinedTie /*Twin*/;

// Go method set entry for 'DefinedTie.Only()', which Twin promotes from an embedded field; DefinedTie is defined over it.
internal static @string Only⁔(/*this*/ DefinedTie recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DefinedTie, Twin>(ref recvᴛ).Other.Only();

partial struct DefinedTieAgain /*DefinedTie*/;

// Go method set entry for 'DefinedTieAgain.Only()', which DefinedTie promotes from an embedded field; DefinedTieAgain is defined over it.
internal static @string Only⁔(/*this*/ DefinedTieAgain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DefinedTieAgain, DefinedTie>(ref recvᴛ).Other.Only();

partial struct DefinedMethod /*Twin*/;

// Go method set entry for 'DefinedMethod.Only()', which Twin promotes from an embedded field; DefinedMethod is defined over it.
internal static @string Only⁔(/*this*/ DefinedMethod recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DefinedMethod, Twin>(ref recvᴛ).Other.Only();

internal static @string Decode⁔(/*this*/ DefinedMethod _) { return "defined"; }

public partial struct ifaceTie {
    /*embed*/ public Direct Direct;
    /*embed*/ public Decoder Decoder;
}

partial struct DefinedIfaceTie /*ifaceTie*/;

partial struct DefinedOne /*Mid*/;

// Go method set entry for 'DefinedOne.Decode()', which Mid promotes from an embedded field; DefinedOne is defined over it.
internal static @string Decode⁔(/*this*/ DefinedOne recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DefinedOne, Mid>(ref recvᴛ).Direct.Decode();

public partial struct pointers {
    /*embed*/ public ж<Direct> Direct;
    /*embed*/ public ж<Other> Other;
}
partial struct DefinedPointers /*pointers*/;

// Go method set entry for 'DefinedPointers.Only()', which pointers promotes from an embedded field; DefinedPointers is defined over it.
internal static @string Only⁔(/*this*/ DefinedPointers recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DefinedPointers, pointers>(ref recvᴛ).Other.Value.Only();

partial struct Holder {
    /*embed*/ public Other Other;
}

public partial struct twinOf<T> {
    /*embed*/ public Direct Direct;
    /*embed*/ public Other Other;
    public T V;
}

partial struct DefinedGeneric /*twinOf<nint>*/;

// Go method set entry for 'DefinedGeneric.Only()', which twinOf promotes from an embedded field; DefinedGeneric is defined over it.
internal static @string Only⁔(/*this*/ DefinedGeneric recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<DefinedGeneric, twinOf<nint>>(ref recvᴛ).Other.Only();

partial struct Named {
    public nint Decode;
}
partial struct DefinedFields /*Named*/;
public partial struct named {
    public nint Decode;
}
partial struct DefinedHidden /*named*/;
public partial struct overNamed {
    /*embed*/ public Named Named;
}

partial struct DefinedBelow /*overNamed*/;

} // end lib_package
