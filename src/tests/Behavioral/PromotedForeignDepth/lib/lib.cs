namespace go.PromotedForeignDepth;

partial class lib_package {

partial interface Decoder {
    @string Decode();
}

partial struct far0 {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ far0 _) { return "far"; }

partial struct far1 {
    /*embed*/ internal far0 far0;
}
partial struct far2 {
    /*embed*/ internal far1 far1;
}
partial struct far3 {
    /*embed*/ internal far2 far2;
}

partial struct Far {
    /*embed*/ internal far3 far3;
}

partial struct near0 {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ near0 _) { return "near"; }

partial struct near1 {
    /*embed*/ internal near0 near0;
}

partial struct Near {
    /*embed*/ internal near1 near1;
}

partial struct Direct {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ Direct _) { return "direct"; }

partial struct pfar0 {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ ref pfar0 p) { return "pfar"u8 + p.s; }

partial struct pfar1 {
    /*embed*/ internal pfar0 pfar0;
}
partial struct pfar2 {
    /*embed*/ internal pfar1 pfar1;
}
partial struct pfar3 {
    /*embed*/ internal pfar2 pfar2;
}

partial struct PFar {
    /*embed*/ internal pfar3 pfar3;
}

partial struct pnear0 {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ ref pnear0 p) { return "pnear"u8 + p.s; }

partial struct pnear1 {
    /*embed*/ internal pnear0 pnear0;
}

partial struct PNear {
    /*embed*/ internal pnear1 pnear1;
}

internal static ж<@string> last;

partial struct bfar0 {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ ж<bfar0> Ꮡb) {
    last = Ꮡb.Ꮡs;
    return "bfar"u8 + last.Value;
}

partial struct bfar1 {
    /*embed*/ internal bfar0 bfar0;
}
partial struct bfar2 {
    /*embed*/ internal bfar1 bfar1;
}
partial struct bfar3 {
    /*embed*/ internal bfar2 bfar2;
}

partial struct BFar {
    /*embed*/ internal bfar3 bfar3;
}

partial struct bnear0 {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ ж<bnear0> Ꮡb) {
    last = Ꮡb.Ꮡs;
    return "bnear"u8 + last.Value;
}

partial struct bnear1 {
    /*embed*/ internal bnear0 bnear0;
}

partial struct BNear {
    /*embed*/ internal bnear1 bnear1;
}

partial struct tied {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ tied _) { return "tied"; }

partial struct ptied {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ ref ptied p) { return "ptied"u8 + p.s; }

partial struct Tie {
    /*embed*/ public Direct Direct;
    /*embed*/ internal tied tied;
}

partial struct HiddenTie {
    /*embed*/ internal tied tied;
    /*embed*/ internal ptied ptied;
}

partial struct below {
    /*embed*/ public HiddenTie HiddenTie;
}

partial struct DeepTie {
    /*embed*/ internal below below;
}

partial interface Decoder2 {
    @string Decode();
}

partial struct IfaceTie {
    /*embed*/ public Decoder Decoder;
    /*embed*/ public Decoder2 Decoder2;
}

partial struct TieOver {
    /*embed*/ public Direct Direct;
    /*embed*/ internal tied tied;
}

internal static @string Decode⁔(/*this*/ TieOver _) { return "tieover"; }

} // end lib_package
