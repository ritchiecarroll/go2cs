namespace go.ForeignSelfConstraintValue;

partial class elem_package {

partial struct Node {
    public nint N;
}

internal static ж<Node> Double⁔(/*this*/ ref Node n) { return Ꮡ(new Node(n.N * 2)); }
internal static nint Value⁔(/*this*/ ref Node n) { return n.N; }
internal static @string Key⁔(/*this*/ ref Node n) { return "node"; }

} // end elem_package
