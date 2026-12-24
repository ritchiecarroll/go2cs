namespace go.PromotedShallowestSelection;

partial class lib_package {

partial interface Decoder {
    @string Decode();
}

partial struct Direct {
}

internal static @string Decode⁔(/*this*/ Direct _) { return "Direct.Decode"; }

partial struct Wrap {
    /*embed*/ public Direct Direct;
}

partial interface decoderI {
    @string Decode();
}

partial struct dec {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ dec d) { return "decoded "u8 + d.s; }

partial struct Gen<T> {
    /*embed*/ internal decoderI decoderI;
}

public static Gen<T> NewGen<T>(@string s) { return new Gen<T>(new dec(s)); }

partial struct Box {
    public nint V;
    public nint N;
}

internal static @string Name⁔(/*this*/ Box b) { return "lib.Box"; }

internal static void Bump⁔(/*this*/ ref Box b) { b.N++; }

partial struct EInner {
    public nint Elem;
}

partial struct EDeep {
    /*embed*/ public EInner EInner;
}

partial struct ET {
}

internal static @string Elem⁔(/*this*/ ET _) { return "lib.ET.Elem"; }

partial struct EWrap {
    /*embed*/ public ET ET;
}

partial struct vhidden {
    public nint Elem;
    internal nint elem;
}

partial struct VHold {
    /*embed*/ internal vhidden vhidden;
}

partial struct vdeeper {
    /*embed*/ internal vhidden vhidden;
}

partial struct VHold2 {
    /*embed*/ internal vdeeper vdeeper;
}

partial struct Meta {
    public @string Label;
}

partial struct GArgs {
    public @string Label;
    public nint Count;
}

partial struct Args {
    /*embed*/ public GArgs GArgs;
}

partial struct Far {
    /*embed*/ public Args Args;
}

partial struct hargs {
    public @string Label;
}

partial struct Hidden {
    /*embed*/ internal hargs hargs;
}

partial struct OverArgs /*Args*/;

partial struct Over2 /*OverArgs*/;

public partial struct overFar /*Far*/;

partial struct Over2Far /*overFar*/;

public static Args NewArgs(@string s) { return new Args(new GArgs(s, 1)); }

public static Hidden NewHidden(@string s) { return new Hidden(new hargs(s)); }

public static Over2 NewOver2(@string s) { return new Over2(new Args(new GArgs(s, 1))); }

public static Over2Far NewOver2Far(@string s) { return new Over2Far(new Far(NewArgs(s))); }

} // end lib_package
