namespace go.TwoConstraintsOfOneName.a;

partial class api_package {

partial interface Object {
    @string Namea();
}
public delegate slice<T> ListFunc<T>();
partial struct Node {
    public nint N;
}

internal static @string Namea⁔(/*this*/ ref Node n) { return "node a"; }
internal static @string Nameb⁔(/*this*/ ref Node n) { return "node ab"; }

partial struct Val {
    public nint N;
}

internal static @string Namea⁔(/*this*/ Val v) { return "val a"; }
internal static @string Nameb⁔(/*this*/ Val v) { return "val ab"; }

} // end api_package
