namespace go.EmbeddedIfaceSecondAssert;

partial class shapes_package {

partial interface Shape {
    nint Area();
    @string Name();
    void seal();
}

partial struct Square {
    public nint Side;
}

internal static nint Area⁔(/*this*/ Square s) { return s.Side * s.Side; }
internal static @string Name⁔(/*this*/ Square s) { return "square"; }
internal static void seal⁔(/*this*/ Square s) { }

} // end shapes_package
