namespace go;

using fmt = fmt_package;
using lib = NamedInterfaceField.lib_package;
using NamedInterfaceField;

partial class main_package {

partial struct Pos /*num:nint*/;

public static nint Position(this Pos p) { return (nint)p; }

partial struct Mark /*num:nint*/;

public static nint Marked(this Mark m) { return (nint)m; }

partial interface Node {
    nint Position();
}

partial interface Both :
    lib.Node
{
    nint Marked();
}

partial struct Leaf {
    /*embed*/ public Pos Pos;
    /*embed*/ public Mark Mark;
}

partial struct Chain {
    /*embed*/ public Pos Pos;
    public Node Node;
}

partial struct Front {
    public Node Node;
    /*embed*/ public Pos Pos;
}

partial struct Other {
    /*embed*/ public Pos Pos;
    public Node Inner;
}

partial struct Two {
    /*embed*/ public Pos Pos;
    /*embed*/ public Mark Mark;
    public Both Both;
}

partial struct Below {
    /*embed*/ public Chain Chain;
}

partial struct Under {
    /*embed*/ public Chain Chain;
    public Node Node;
}

partial struct Generic<T> {
    /*embed*/ public Pos Pos;
    public Node Node;
    public T Value;
}

partial struct Foreign {
    /*embed*/ public NamedInterfaceField.lib_package.Pos Pos;
    public lib.Node Node;
}

partial struct Embeds {
    /*embed*/ public Mark Mark;
    /*embed*/ public Node Node;
}

internal static partial void show(@string what, Node n) { fmt.Println(what, n.Position()); }

internal static partial void both(@string what, Both b) { fmt.Println(what, b.Position(), b.Marked()); }

internal static partial void main() {
    var leaf = Ꮡ(new Leaf(18, 81));
    ref var chain = ref heap<Chain>(new Chain(22, new LeafжNode(leaf)), out var Ꮡchain);

    show("value", chain);
    show("pointer", new ChainжNode(Ꮡchain));
    fmt.Println("called", chain.Position(), chain.Node.Position());
    show("field first", new Front(new LeafжNode(leaf), 22));
    show("another name", new Other(22, new LeafжNode(leaf)));
    both("two embeds", new Two(22, 33, new LeafжBoth(leaf)));
    show("one level more", new Below(chain));
    show("at both levels", new Under(chain, new LeafжNode(leaf)));
    show("generic", new Generic<nint>(22, new LeafжNode(leaf), 1));
    show("another package's type", new Foreign(22, new Leafжlib_Node(leaf)));
    show("another package's struct", new lib_ChainᴠNode(new lib.Chain(Pos: 22, Node: new Leafжlib_Node(leaf))));
    both("embedded", new Embeds(33, new LeafжNode(leaf)));

    any held = new Generic<@string>(22, new LeafжNode(leaf), "");
    show("asserted", held._<Node>());
}

} // end main_package
