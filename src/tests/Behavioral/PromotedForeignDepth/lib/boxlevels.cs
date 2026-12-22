namespace go.PromotedForeignDepth;

partial class lib_package {

partial struct Meter {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ ж<Meter> Ꮡm) {
    last = Ꮡm.Ꮡs;
    return "meter"u8 + last.Value;
}

internal static @string String⁔(/*this*/ ж<Meter> Ꮡm) {
    last = Ꮡm.Ꮡs;
    return "<meter"u8 + last.Value + ">"u8;
}

internal static void Set⁔(/*this*/ ж<Meter> Ꮡm, @string s) {
    last = Ꮡm.Ꮡs;
    last.Value = s;
}

partial struct Held {
    /*embed*/ public Meter Meter;
}

} // end lib_package
