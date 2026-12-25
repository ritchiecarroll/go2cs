namespace go.ForeignTwinNameConversion;

partial class other_package {

partial struct Key {
    public @string Text;
    public rune Code;
}

internal static @string Name⁔(/*this*/ Key k) { return "other "u8 + k.Text; }

} // end other_package
