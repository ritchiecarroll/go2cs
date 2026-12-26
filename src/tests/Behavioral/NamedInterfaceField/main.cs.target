namespace go;

using fmt = fmt_package;
using @base = NamedInterfaceField.base_package;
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

partial struct Deeper {
    /*embed*/ public Below Below;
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

partial struct List<T> {
    internal slice<T> items;
}

public static nint Position<T>(this List<T> l) { return 22 + len(l.items); }

partial struct GenericList<T> {
    /*embed*/ public List<T> List;
    public Node Node;
}

partial struct Foreign {
    /*embed*/ public NamedInterfaceField.lib_package.Pos Pos;
    public lib.Node Node;
}

partial struct ForeignStruct {
    /*embed*/ public NamedInterfaceField.lib_package.Leaf Leaf;
    public lib.Node Node;
}

partial struct ForeignPointer {
    /*embed*/ public ж<NamedInterfaceField.lib_package.Leaf> Leaf;
    public lib.Node Node;
}

partial struct ForeignBox {
    /*embed*/ public NamedInterfaceField.lib_package.Box<nint> Box;
    public lib.Node Node;
}

partial struct ForeignPlace {
    /*embed*/ public ж<NamedInterfaceField.base_package.Place> Place;
    public lib.Node Node;
}

partial struct ForeignChain {
    /*embed*/ public NamedInterfaceField.lib_package.Chain Chain;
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

    both("two embeds, pointer", new TwoжBoth(Ꮡ(new Two(22, 33, new LeafжBoth(leaf)))));
    show("one level more, pointer", new BelowжNode(Ꮡ(new Below(chain))));
    show("two levels more, pointer", new DeeperжNode(Ꮡ(new Deeper(new Below(chain)))));
    show("at both levels, pointer", new UnderжNode(Ꮡ(new Under(chain, new LeafжNode(leaf)))));
    show("generic, pointer", new GenericжNode<nint>(Ꮡ(new Generic<nint>(22, new LeafжNode(leaf), 1))));
    show("generic embed", new GenericList<nint>(new List<nint>(), new LeafжNode(leaf)));
    show("generic embed, pointer", new GenericListжNode<nint>(Ꮡ(new GenericList<nint>(new List<nint>(), new LeafжNode(leaf)))));
    both("embedded, pointer", new EmbedsжBoth(Ꮡ(new Embeds(33, new LeafжNode(leaf)))));

    ref var inner = ref heap<lib.Leaf>(new lib.Leaf(Pos: 22), out var Ꮡinner);
    show("another package's type, pointer", new ForeignжNode(Ꮡ(new Foreign(22, new Leafжlib_Node(leaf)))));
    show("another package's struct embedded", new ForeignStruct(inner, new Leafжlib_Node(leaf)));
    show("another package's struct embedded, pointer", new ForeignStructжNode(Ꮡ(new ForeignStruct(inner, new Leafжlib_Node(leaf)))));
    show("a pointer embedded", new ForeignPointer(Ꮡinner, new Leafжlib_Node(leaf)));
    show("a pointer embedded, pointer", new ForeignPointerжNode(Ꮡ(new ForeignPointer(Ꮡinner, new Leafжlib_Node(leaf)))));
    show("another package's generic", new ForeignBox(new lib.Box<nint>(), new Leafжlib_Node(leaf)));
    show("another package's generic, pointer", new ForeignBoxжNode(Ꮡ(new ForeignBox(new lib.Box<nint>(), new Leafжlib_Node(leaf)))));
    show("a pointer method", new ForeignPlace(Ꮡ(new @base.Place(At: 22)), new Leafжlib_Node(leaf)));
    show("a pointer method, pointer", new ForeignPlaceжNode(Ꮡ(new ForeignPlace(Ꮡ(new @base.Place(At: 22)), new Leafжlib_Node(leaf)))));
    show("another package's shape embedded", new ForeignChain(new lib.Chain(Pos: 22, Node: new Leafжlib_Node(leaf)), new Leafжlib_Node(leaf)));
    show("another package's shape embedded, pointer", new ForeignChainжNode(Ꮡ(new ForeignChain(new lib.Chain(Pos: 22, Node: new Leafжlib_Node(leaf)), new Leafжlib_Node(leaf)))));

    show("another package's struct, pointer", new lib_ChainжNode(Ꮡ(new lib.Chain(Pos: 22, Node: new Leafжlib_Node(leaf)))));
    show("over a third package", new lib_OverᴠNode(new lib.Over(Pos: 22, Node: new Leafжlib_Node(leaf))));
    show("over a third package, pointer", new lib_OverжNode(Ꮡ(new lib.Over(Pos: 22, Node: new Leafжlib_Node(leaf)))));
    show("over a third package's pointer", new lib_OverPointerᴠNode(new lib.OverPointer(Place: Ꮡ(new @base.Place(At: 22)), Node: new Leafжlib_Node(leaf))));
    show("over a third package's pointer, pointer", new lib_OverPointerжNode(Ꮡ(new lib.OverPointer(Place: Ꮡ(new @base.Place(At: 22)), Node: new Leafжlib_Node(leaf)))));
}

} // end main_package
