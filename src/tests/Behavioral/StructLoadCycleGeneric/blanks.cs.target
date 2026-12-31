namespace go;

using fmt = fmt_package;
using runtime = runtime_package;

partial class main_package {

partial struct BWrap<T> {
    internal slice<T> items;
    internal nint n;
}
partial struct BNode {
    internal BKids k;
    internal nint v;
}
partial struct BKids {
    [global::go.golib.GoTwinField(typeof(slice<BNode>), "_")] internal global::go.golib.GoSliceCell ᵂ_;
    internal slice<BNode> _ { readonly get => global::go.golib.GoTwin.Slice<BNode>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂ_)); set => global::go.golib.GoTwin.Slice<BNode>(ref ᵂ_) = value; }
    internal nint n;
    [global::go.golib.GoTwinField(typeof(BWrap<BNode>), "_")] internal BWrap<EmptyStruct> ᵂ__;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] internal readonly ref BWrap<BNode> __ => ref global::go.golib.GoTwin.Shape<BWrap<EmptyStruct>, BWrap<BNode>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂ__));
}

internal static void blanks() {
    var k = new BNode(k: new BKids(n: 4), v: 1);
    fmt.Println(k.k.n, k.v);
    fmt.Printf("%v\n"u8, k);
}

partial struct Doc {
    internal Block b;
    internal @string name;
}
partial struct Block {
    [global::go.golib.GoTwinField(typeof(Wrap<Doc>), "kids")] internal Wrap<EmptyStruct> ᵂkids;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] internal readonly ref Wrap<Doc> kids => ref global::go.golib.GoTwin.Shape<Wrap<EmptyStruct>, Wrap<Doc>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂkids));
}

internal static void kept() {
    var docs = new slice<Doc>(50);
    foreach (var i in range(len(docs))) {
        docs[i].b.kids.items = new slice<Doc>(3);
        var evalᴛ1 = fmt.Sprint("kept ", i);
        docs[i].b.kids.items[2].name = evalᴛ1;
        docs[i].b.kids.last = Ꮡ(new Doc(name: fmt.Sprint("last ", i)));
    }
    foreach (var _ᴛ1 in range(5)) {
        runtime.GC();
        sink = new slice<byte>((1 << 20));
    }
    nint n = 0;
    foreach (var i in range(len(docs))) {
        var evalᴛ2 = fmt.Sprint("kept ", i);
        if (docs[i].b.kids.items[2].name == evalᴛ2 && ((fmt.Sprint("last ", i)) is var evalᴛ3 && docs[i].b.kids.last.name == evalᴛ3)) {
            n++;
        }
    }
    fmt.Println(n);
}

internal static slice<byte> sink;

} // end main_package
