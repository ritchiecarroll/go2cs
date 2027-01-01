namespace go.PromotedThroughExportedForeignEmbed;

partial class lib_package {

partial interface decoderI {
    @string Decode();
}

partial struct dec {
    internal @string s;
}

internal static @string Decode⁔(/*this*/ dec d) { return "decoded "u8 + d.s; }

partial struct holder {
    /*embed*/ internal decoderI decoderI;
}

internal static partial nint N⁔(/*this*/ holder h) { return len(h.decoderI.Decode()); }

internal static nint Bump⁔(/*this*/ ж<holder> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    h.decoderI = new dec("bumped");
    return Ꮡh.N();
}

partial struct Handle {
    /*embed*/ internal holder holder;
}

public static Handle NewHandle(@string s) { return new Handle(new holder(new dec(s))); }

partial interface Namer {
    @string Name();
}

partial struct named /*@string*/;

internal static @string Name⁔(/*this*/ named n) { return "name "u8 + ((@string)n); }

partial struct mid {
    /*embed*/ public Namer Namer;
}

partial struct Box {
    /*embed*/ internal mid mid;
}

public static Box NewBox(@string s) { return new Box(new mid((named)s)); }

partial interface Decoder {
    @string Decode();
}

partial interface namer {
    @string Name();
}

partial struct Hidden {
    /*embed*/ internal namer namer;
}

public static Hidden NewHidden(@string s) { return new Hidden((named)s); }

partial struct Gen<T> {
    /*embed*/ internal decoderI decoderI;
}

public static Gen<T> NewGen<T>(@string s) { return new Gen<T>(new dec(s)); }

partial struct Direct {
}

internal static @string Decode⁔(/*this*/ Direct _) { return "Direct.Decode"; }

partial struct NBox {
    public @string S;
}

internal static @string Name⁔(/*this*/ NBox b) { return "NBox.Name "u8 + b.S; }

internal static nint Bump⁔(/*this*/ ref NBox b) {
    b.S += "+"u8;
    return len(b.S);
}

} // end lib_package
