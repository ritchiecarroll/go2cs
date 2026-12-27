namespace go.TwoConstraintsOfOneName.b;

partial class api_package {

partial interface Object {
    @string Nameb();
}
public delegate slice<T> ListFunc<T>();
partial struct Node {
    public nint N;
}

internal static @string Nameb⁔(/*this*/ ref Node n) { return "node b"; }

partial struct Val {
    public nint N;
}

internal static @string Nameb⁔(/*this*/ Val v) { return "val b"; }

internal static @string Namea⁔(/*this*/ ref Node n) { return "node ba"; }
internal static @string Namea⁔(/*this*/ Val v) { return "val ba"; }

} // end api_package
