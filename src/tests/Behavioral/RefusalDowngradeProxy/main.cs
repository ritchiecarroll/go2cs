namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Tree<N> 
    where N : Tree<N>{
    @string Name();
    slice<N> Children();
    ж<Forest<N>> Forest();
}

partial struct Forest<N>
    where N : Tree<N>
{
    internal nint size;
}

partial struct Node {
    internal @string name;
    internal slice<ж<Node>> kids;
}

internal static @string Name⁔(/*this*/ ref Node n) { return n.name; }
internal static slice<ж<Node>> Children⁔(/*this*/ ref Node n) { return n.kids; }
internal static ж<Forest<NodeжTree>> Forest⁔(/*this*/ ref Node n) { return default; }

public static partial void Walk<N>(N n)
    where N : Tree<N>
{
    n = n.ΔCopy();

    fmt.Println("visit", n.Name());
    foreach (var (_, kid) in range(n.Children())) {
        Walk(kid);
    }
}

internal static void main() {
    var root = Ꮡ(new Node(name: "root", kids: [Ꮡ(new Node(name: "a")), Ꮡ(new Node(name: "b"))]));
    fmt.Println("before the walk");
    Walk<NodeжTree>(root);
    fmt.Println("after the walk");
}

} // end main_package
