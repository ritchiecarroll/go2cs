namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Node {
    public slice<Node> Nodes;
    public ж<Node> ΔNode;
    internal nint value;
}

internal partial struct localCollision_u /*dyn*/ {
    internal nint u;
}

internal static nint localCollision() {
    var a = new localCollision_u(u: 9);
    var b = new localCollision_u(4);
    return a.u + b.u;
}

internal static slice<ж<Node>> buildList() {
    return [
        Ꮡ(new Node(value: 10, ΔNode: nil)),
        Ꮡ(new Node(value: 20, Nodes: default))
    ];
}

partial struct Bark {
    public bool Leaf;
    public nint Rings;
}

partial struct Leaf {
    /*embed*/ public Bark Bark;
    public @string Name;
    public @string ΔLeaf;
}

internal static void rename(this ref Leaf l, @string to) { l.ΔLeaf = to; }

internal static void main() {
    var root = new Node(value: 1);
    ref var a = ref heap<Node>(new Node(value: 2), out var Ꮡa);
    ref var b = ref heap<Node>(new Node(value: 3), out var Ꮡb);

    root.ΔNode = Ꮡa;
    root.Nodes = [a, b];
    a.ΔNode = Ꮡb;

    fmt.Println(root.value);
    fmt.Println(root.ΔNode.value);
    fmt.Println(root.ΔNode.ΔNode.value);
    fmt.Println(len(root.Nodes));
    fmt.Println(root.Nodes[1].value);
    fmt.Println(localCollision());

    var list = buildList();
    fmt.Println(len(list), list[0].value, list[1].value);

    ref var leaf = ref heap<Leaf>(new Leaf(Bark: new Bark(Leaf: true, Rings: 3), Name: "oak", ΔLeaf: "own"), out var Ꮡleaf);
    var p = Ꮡleaf.ᏑΔLeaf;
    p.Value += "!"u8;
    leaf.rename(leaf.ΔLeaf + "?"u8);
    fmt.Println(leaf.ΔLeaf, leaf.Bark.Leaf, leaf.Rings);
    fmt.Printf("%+v\n"u8, leaf);

    definedOver();
}

} // end main_package
