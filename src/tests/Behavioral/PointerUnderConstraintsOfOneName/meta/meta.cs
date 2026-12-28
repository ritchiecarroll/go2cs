namespace go.PointerUnderConstraintsOfOneName;

partial class meta_package {

partial interface Object {
    @string Kind();
}
partial interface Closed<T> {
    T Get();
}
partial struct Node {
    public @string S;
}

internal static @string Name⁔(/*this*/ ref Node n) { return "meta node"u8 + n.S; }
internal static @string Kind⁔(/*this*/ ref Node n) { return "meta kind"; }
internal static @string Get⁔(/*this*/ ref Node n) { return n.S; }
public static partial @string Own<T>(T x)
    where T : Object
{ return "own meta "u8 + x.Kind(); }

} // end meta_package
