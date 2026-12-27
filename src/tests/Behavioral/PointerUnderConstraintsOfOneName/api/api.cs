namespace go.PointerUnderConstraintsOfOneName;

partial class api_package {

partial interface Object {
    @string Name();
}
partial interface Closed<T> {
    T Get();
}
partial struct Node {
    public nint N;
}

internal static @string Name⁔(/*this*/ ref Node n) {
    n.N++;
    return "api node";
}

internal static @string Kind⁔(/*this*/ ref Node n) { return "api kind"; }
internal static nint Get⁔(/*this*/ ref Node n) { return n.N; }
public static partial @string Own<T>(T x)
    where T : Object
{ return "own api "u8 + x.Name(); }

} // end api_package
