namespace go.PromotedForeignDepth;

partial class lib_package {

partial struct MixedTie {
    /*embed*/ public Direct Direct;
    /*embed*/ public Decoder Decoder;
}

partial struct MixedNear {
    /*embed*/ public Mid Mid;
    /*embed*/ public Decoder Decoder;
}

partial struct Mid {
    /*embed*/ public Direct Direct;
}

partial struct Coded {
    /*embed*/ public Decoder Decoder;
}

} // end lib_package
