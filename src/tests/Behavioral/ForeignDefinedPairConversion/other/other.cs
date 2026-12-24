namespace go.ForeignDefinedPairConversion;

partial class other_package {

partial struct Key {
    public nint Code;
    public @string Text;
}

partial struct Event /*Key*/;

internal static @string String⁔(/*this*/ Event e) { return "event "u8 + e.Text; }

} // end other_package
