namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface NodeC<Edge> {
    slice<Edge> Edges();
}
partial interface EdgeC<Node> {
    (Node from, Node to) Nodes();
}

partial struct Graph<Node, Edge, NodeΔNodeC, EdgeΔEdgeC>
    where NodeΔNodeC : struct, NodeCΔshape<Node, Edge>
    where EdgeΔEdgeC : struct, EdgeCΔshape<Edge, Node>
{
    internal slice<Node> nodes;
}

public static ж<Graph<Node, Edge, NodeΔNodeC, EdgeΔEdgeC>> New<Node, Edge, NodeΔNodeC, EdgeΔEdgeC>(slice<Node> nodes)
    where NodeΔNodeC : struct, NodeCΔshape<Node, Edge>
    where EdgeΔEdgeC : struct, EdgeCΔshape<Edge, Node>
{
    return Ꮡ(new Graph<Node, Edge, NodeΔNodeC, EdgeΔEdgeC>(nodes: nodes));
}

public static partial slice<Node> /*out*/ Reach<Node, Edge, NodeΔNodeC, EdgeΔEdgeC>(this ref Graph<Node, Edge, NodeΔNodeC, EdgeΔEdgeC> g, Node from)
    where NodeΔNodeC : struct, NodeCΔshape<Node, Edge>
    where EdgeΔEdgeC : struct, EdgeCΔshape<Edge, Node>
{
    slice<Node> @out = default;

    foreach (var (_, e) in range(NodeΔNodeC.Edges(from))) {
        var (_, to) = EdgeΔEdgeC.Nodes(e);
        @out = append(@out, to.ΔCopy());
    }
    return @out;
}

partial struct Vertex {
    internal @string name;
    internal slice<ж<FromTo>> @out;
}

public static slice<ж<FromTo>> Edges(this ref Vertex v) { return v.@out; }

partial struct FromTo {
    internal ж<Vertex> a, b;
}

public static (ж<Vertex> from, ж<Vertex> to) Nodes(this ref FromTo ft) { return (ft.a, ft.b); }

internal static void graph() {
    var (x, y) = (Ꮡ(new Vertex(name: "x")), Ꮡ(new Vertex(name: "y")));
    x.@out = [Ꮡ(new FromTo(x, y)), Ꮡ(new FromTo(x, x))];
    var g = New<ж<Vertex>, ж<FromTo>, VertexжNodeCΔshape, FromToжEdgeCΔshape>(slice<ж<Vertex>>([x, y]));
    foreach (var (_, v) in range(g.Reach(x))) {
        fmt.Print(v.name, " ");
    }
    fmt.Println(len(g.nodes));
}

} // end main_package
