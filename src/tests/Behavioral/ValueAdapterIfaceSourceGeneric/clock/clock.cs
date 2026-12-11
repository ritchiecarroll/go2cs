namespace go.ValueAdapterIfaceSourceGeneric;

partial class clock_package {

partial struct ID /*num:nint*/;

partial struct Real {
    public nint V;
}

internal static nint Get⁔(/*this*/ Real r) { return r.V; }
internal static @string Name⁔(/*this*/ Real r) { return "real"; }

partial struct Text {
    public @string S;
}

internal static @string Get⁔(/*this*/ Text t) { return t.S; }
internal static @string Name⁔(/*this*/ Text t) { return "text"; }

partial struct Stamp {
    public nint V;
}

internal static ID Get⁔(/*this*/ Stamp s) { return (ID)s.V; }
internal static @string Name⁔(/*this*/ Stamp s) { return "stamp"; }

} // end clock_package
