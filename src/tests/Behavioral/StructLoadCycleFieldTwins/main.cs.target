namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using twinlib = global::go.go.twinlib_package;
using encoding;
using global::go.go;

partial class main_package {

partial struct Message {
    public @string Name;
    public MessageL1 L1;
}

partial struct MessageL1 {
    public Messages Messages;
}

partial struct Messages {
    [global::go.golib.GoTwinField(typeof(slice<Message>), "List")] internal global::go.golib.GoSliceCell ᵂList;
    public slice<Message> List { readonly get => global::go.golib.GoTwin.Slice<Message>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂList)); set => global::go.golib.GoTwin.Slice<Message>(ref ᵂList) = value; }
}

partial struct SchemaProps {
    public @string Type; /*`json:"type,omitempty"`*/
    [global::go.golib.GoTwinField(typeof(slice<Schema>), "AllOf")] internal global::go.golib.GoSliceCell ᵂAllOf; /*`json:"allOf,omitempty"`*/
    public slice<Schema> AllOf { readonly get => global::go.golib.GoTwin.Slice<Schema>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂAllOf)); set => global::go.golib.GoTwin.Slice<Schema>(ref ᵂAllOf) = value; }
    [global::go.golib.GoTwinField(typeof(map<@string, Schema>), "Properties")] internal global::go.golib.GoMapCell ᵂProperties; /*`json:"properties,omitempty"`*/
    public map<@string, Schema> Properties { readonly get => global::go.golib.GoTwin.Map<@string, Schema>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂProperties)); set => global::go.golib.GoTwin.Map<@string, Schema>(ref ᵂProperties) = value; }
}

partial struct Schema {
    /*embed*/ public SchemaProps SchemaProps;
    public @string Title; /*`json:"title,omitempty"`*/
}

partial struct ArrA {
    internal nint tag;
    internal ArrB b;
}

partial struct ArrB {
    [global::go.golib.GoTwinField(typeof(array<slice<ArrA>>), "arr")] internal global::go.golib.GoArrayCell ᵂarr = global::go.golib.GoTwin.ArrayCell<slice<ArrA>>(new(2));
    internal array<slice<ArrA>> arr { readonly get => global::go.golib.GoTwin.Array<slice<ArrA>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂarr)); set => global::go.golib.GoTwin.Array<slice<ArrA>>(ref ᵂarr) = value; }
}

partial struct ChanA {
    internal ChanB b;
}

partial struct ChanB {
    [global::go.golib.GoTwinField(typeof(channel<ChanA>), "c")] internal global::go.golib.GoChanCell ᵂc;
    internal channel<ChanA> c { readonly get => global::go.golib.GoTwin.Chan<ChanA>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂc)); set => global::go.golib.GoTwin.Chan<ChanA>(ref ᵂc) = value; }
}

partial struct RNode {
    internal RKids k;
}

partial struct RKids {
    [global::go.golib.GoTwinField(typeof(slice<RNode>), "RKids")] internal global::go.golib.GoSliceCell ᵂΔRKids;
    public slice<RNode> ΔRKids { readonly get => global::go.golib.GoTwin.Slice<RNode>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂΔRKids)); set => global::go.golib.GoTwin.Slice<RNode>(ref ᵂΔRKids) = value; }
    internal nint n;
}

partial struct GNode<T> {
    internal GKids<T> g;
}

partial struct GKids<T> {
    [global::go.golib.GoTwinField(typeof(slice<>), "GKids")] internal global::go.golib.GoSliceCell ᵂΔGKids;
    public slice<GNode<T>> ΔGKids { readonly get => global::go.golib.GoTwin.Slice<GNode<T>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂΔGKids)); set => global::go.golib.GoTwin.Slice<GNode<T>>(ref ᵂΔGKids) = value; }
    internal T v;
}

partial struct Outer {
    /*embed*/ public Inner Inner;
    internal nint n;
}

partial struct Inner {
    [global::go.golib.GoTwinField(typeof(slice<ONode>), "Outer")] internal global::go.golib.GoSliceCell ᵂOuter;
    public slice<ONode> Outer { readonly get => global::go.golib.GoTwin.Slice<ONode>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂOuter)); set => global::go.golib.GoTwin.Slice<ONode>(ref ᵂOuter) = value; }
}

partial struct ONode {
    internal Outer o;
}

partial struct DNode {
    internal DHolder h;
}

partial struct DHolder {
    [global::go.golib.GoTwinField(typeof(map<@string, array<DNode>>), "M")] internal /*[2]*/ global::go.golib.GoMapCell ᵂM;
    public map<@string, array<DNode>> M { readonly get => global::go.golib.GoTwin.Map<@string, array<DNode>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂM)); set => global::go.golib.GoTwin.Map<@string, array<DNode>>(ref ᵂM) = value; }
    [global::go.golib.GoTwinField(typeof(map</*[2]*/ array<nint>, DNode>), "P")] internal global::go.golib.GoMapCell ᵂP;
    public map</*[2]*/ array<nint>, DNode> P { readonly get => global::go.golib.GoTwin.Map</*[2]*/ array<nint>, DNode>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂP)); set => global::go.golib.GoTwin.Map</*[2]*/ array<nint>, DNode>(ref ᵂP) = value; }
}

partial struct SNode {
    internal SHolder h;
}

partial struct SHolder {
    [global::go.golib.GoTwinField(typeof(slice<SNode>), "Equals")] internal global::go.golib.GoSliceCell ᵂΔEquals;
    public slice<SNode> ΔEquals { readonly get => global::go.golib.GoTwin.Slice<SNode>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂΔEquals)); set => global::go.golib.GoTwin.Slice<SNode>(ref ᵂΔEquals) = value; }
    [global::go.golib.GoTwinField(typeof(slice<SNode>), "slice")] internal global::go.golib.GoSliceCell ᵂΔslice;
    internal slice<SNode> Δslice { readonly get => global::go.golib.GoTwin.Slice<SNode>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂΔslice)); set => global::go.golib.GoTwin.Slice<SNode>(ref ᵂΔslice) = value; }
}

partial struct E {
    /*embed*/ public global::go.go.twinlib_package.Kids Kids;
    internal nint n;
}

internal static Message tree() {
    var leaf = new Message(Name: "leaf");
    var mid = new Message(Name: "mid", L1: new MessageL1(Messages: new Messages(List: [leaf, leaf])));
    return new Message(Name: "root", L1: new MessageL1(Messages: new Messages(List: [mid])));
}

internal static nint count(Message m) {
    nint n = 1;
    foreach (var (_, c) in range(m.L1.Messages.List)) {
        n += count(c);
    }
    return n;
}

internal static Messages getMessages(ref Message m) { return m.L1.Messages; }

internal static void writes() {
    ref var root = ref heap<Message>(tree(), out var Ꮡroot);
    var p = Ꮡroot;
    p.L1.Messages.List = append(p.L1.Messages.List, new Message(Name: "added"));
    (p.Value).L1.Messages.List[0].Name = "mid2";
    var ms = p.ᏑL1.ᏑMessages;
    ms.List = append(ms.List, new Message(Name: "viaPtr"));
    var list = p.ᏑL1.ᏑMessages.ᏑList;
    list.ValueSlot = append(list.ValueSlot, new Message(Name: "viaFieldPtr"));
    getMessages(ref (p).DerefOrNull()).List[0].Name = "mid3";
    fmt.Println("writes:", count(root), len(root.L1.Messages.List), root.L1.Messages.List[0].Name,
        root.L1.Messages.List[1].Name, root.L1.Messages.List[2].Name, root.L1.Messages.List[3].Name);

    var cp = root;
    cp.L1.Messages.List = cp.L1.Messages.List[..1];
    cp.L1.Messages.List[0].Name = "shared";
    fmt.Println("copy:", len(root.L1.Messages.List), len(cp.L1.Messages.List), root.L1.Messages.List[0].Name);
}

internal static partial void reflection() {
    var t = reflect.TypeOf(new Messages());
    var f = t.Field(0);
    fmt.Println("reflect field:", t.NumField(), f.Name, f.Type, f.Type.Kind(), f.Type.Elem().Name());
    var v = reflect.ValueOf(tree());
    var l = v.FieldByName("L1").FieldByName("Messages").FieldByName("List");
    fmt.Println("reflect value:", l.Kind(), l.Len(), l.Index(0).FieldByName("Name"));
    fmt.Println("comparable:", reflect.TypeOf(new Message()).Comparable(), reflect.TypeOf(new Messages()).Comparable(),
        reflect.TypeOf(new ArrB()).Comparable());
    ref var a = ref heap<Message>(out var Ꮡa);
    a = tree();
    var b = tree();
    fmt.Println("deepequal same:", reflect.DeepEqual(a, b));
    b.L1.Messages.List[0].L1.Messages.List[1].Name = "other";
    fmt.Println("deepequal differ:", reflect.DeepEqual(a, b));
    var x = new Messages(List: [new(Name: "x")]);
    var y = new Messages(List: [new(Name: "y")]);
    fmt.Println("deepequal lists:", reflect.DeepEqual(x, y), reflect.DeepEqual(x, x));
    var settable = reflect.ValueOf(Ꮡa).Elem().FieldByName("L1").FieldByName("Messages").FieldByName("List");
    settable.Set(reflect.Append(settable, reflect.ValueOf(new Message(Name: "reflected"))));
    fmt.Println("reflect set:", len(a.L1.Messages.List), a.L1.Messages.List[len(a.L1.Messages.List) - 1].Name);
}

internal static void printing() {
    var m = new Message(Name: "p", L1: new MessageL1(Messages: new Messages(List: [new(Name: "c")])));
    fmt.Printf("print: %v\n"u8, m);
    fmt.Printf("print+: %+v\n"u8, m);
}

internal static void schemas() {
    ref var s = ref heap<Schema>(new Schema(SchemaProps: new SchemaProps(Type: "object", Properties: new map<@string, Schema>{}), Title: "root"), out var Ꮡs);
    s.Properties["name"] = new Schema(SchemaProps: new SchemaProps(Type: "string"));
    s.AllOf = append(s.AllOf, new Schema(Title: "base", SchemaProps: new SchemaProps(Type: "object")));
    var ps = Ꮡs.ᏑSchemaProps;
    ps.AllOf[0].Title = "base2";
    var keys = new slice<@string>(0, len(s.Properties));
    foreach (var (k, _) in s.Properties) {
        keys = append(keys, k);
    }
    sort.Strings(keys);
    fmt.Println("schema:", s.Type, len(s.AllOf), s.AllOf[0].Title, keys, s.Properties["name"].Type);

    var (data, err) = json.Marshal(s);
    fmt.Println("json:", (@string)data, err);
    ref var back = ref heap(new Schema(), out var Ꮡback);
    err = json.Unmarshal(data, Ꮡback);
    var evalᴛ1 = len(back.AllOf);
    var evalᴛ2 = reflect.DeepEqual(s, back);
    fmt.Println("json back:", back.Title, back.Type, evalᴛ1, back.AllOf[0].Title, back.Properties["name"].Type, err,
        evalᴛ2);
}

internal static void arraysAndChans() {
    ref var a = ref heap<ArrA>(new ArrA(tag: 1), out var Ꮡa);
    a.b.arr[1] = append(a.b.arr[1], new ArrA(tag: 2), new ArrA(tag: 3));
    var pa = Ꮡa;
    pa.b.arr[1][0].tag = 20;
    fmt.Println("array:", len(a.b.arr[0]), len(a.b.arr[1]), a.b.arr[1][0].tag, a.b.arr[1][1].tag);

    var c = new ChanA(b: new ChanB(c: new channel<ChanA>(2)));
    c.b.c.ᐸꟷ(new ChanA());
    c.b.c.ᐸꟷ(c);
    var got = ᐸꟷ(c.b.c);
    fmt.Println("chan:", len(c.b.c), cap(c.b.c), got.b.c == nil, (ᐸꟷ(c.b.c)).b.c == c.b.c);
}

internal static partial void renamed() {
    ref var k = ref heap(new RKids(), out var Ꮡk);
    k.ΔRKids = append(k.ΔRKids, new RNode());
    var pk = Ꮡk;
    pk.ΔRKids = append(pk.ΔRKids, new RNode(k: new RKids(n: 7)));
    var @ref = pk.ᏑΔRKids;
    @ref.ValueSlot = append(@ref.ValueSlot, new RNode());
    var f = reflect.TypeOf(k).Field(0);
    fmt.Println("renamed:", len(k.ΔRKids), k.ΔRKids[1].k.n, f.Name, f.Type);
    fmt.Printf("renamed print: %v %+v\n"u8, new RKids(n: 1), new RKids(ΔRKids: [new()], n: 2));

    ref var g = ref heap<GKids<nint>>(new GKids<nint>(v: 3), out var Ꮡg);
    g.ΔGKids = append(g.ΔGKids, new GNode<nint>());
    var pg = Ꮡg;
    pg.ΔGKids = append(pg.ΔGKids, new GNode<nint>(g: new GKids<nint>(v: 4)));
    var gf = reflect.TypeOf(g).Field(0);
    fmt.Println("generic renamed:", len(g.ΔGKids), g.ΔGKids[1].g.v, gf.Name, gf.Type);
    fmt.Printf("generic renamed print: %v\n"u8, new GKids<nint>(v: 5));
    fmt.Println("generic renamed deepequal:", reflect.DeepEqual(new GKids<nint>(v: 5), new GKids<nint>(v: 5)),
        reflect.DeepEqual(g, new GKids<nint>(v: 3)));

    ref var o = ref heap(new Outer(), out var Ꮡo);
    o.ΔOuter = append(o.ΔOuter, new ONode());
    var po = Ꮡo;
    po.ΔOuter = append(po.ΔOuter, new ONode(o: new Outer(n: 9)));
    var evalᴛ1 = len(o.ΔOuter);
    var evalᴛ2 = reflect.TypeOf(o);
    var evalᴛ3 = evalᴛ2.Field(0);
    var evalᴛ4 = evalᴛ3.Type.Field(0);
    fmt.Println("promoted renamed:", evalᴛ1, o.ΔOuter[1].o.n, evalᴛ4.Name);
}

internal static partial void dims() {
    var t = reflect.TypeOf(new DHolder());
    fmt.Println("dims:", t.Field(0).Type, t.Field(1).Type);
    var h = new DHolder(M: GoReflect.WithMapElemDims(new map<@string, array<DNode>>{["a"] = new DNode[]{}.array(2)}, 2), P: GoReflect.WithMapKeyDims(new map<array<nint>, DNode>{[array<nint>([1, 2])] = new()}, 2));
    foreach (var (kᴛ1, _) in h.P) {
        var k = kᴛ1.Clone();

        fmt.Println("dims key:", k.Clone(), reflect.TypeOf(k.Clone()));
    }
    fmt.Println("dims value:", len(h.M["a", () => new array<DNode>(2)]), reflect.ValueOf(h).Field(0).MapIndex(reflect.ValueOf("a")).Type());
}

partial struct PHolder {
    public /*[2]*/ map<@string, array<nint>> M;
    public map</*[3]*/ array<nint>, nint> K;
}

internal static void mapdims() {
    var p = new PHolder(M: GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2), K: GoReflect.WithMapKeyDims(new map<array<nint>, nint>{[array<nint>([1, 2, 3])] = 4}, 3));
    var v = reflect.ValueOf(p);
    fmt.Println("plain index:", v.Field(0).MapIndex(reflect.ValueOf("a")).Type(), v.Field(0).MapIndex(reflect.ValueOf("a")).Len());
    fmt.Println("plain keys:", v.Field(1).MapKeys()[0].Type(), v.Field(1).MapKeys()[0].Len());
    var it = v.Field(0).MapRange();
    while (it.Next()) {
        fmt.Println("plain range:", it.Key().Type(), it.Value().Type(), it.Value().Index(1));
    }
    var m = reflect.ValueOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<@string>, array<array<nint>>>{[array<@string>(["x", "y"])] = new array<nint>[]{}.array(2, () => new(3))}, 2, 3), 2));
    fmt.Println("plain nested:", m.MapKeys()[0].Type(), m.MapIndex(m.MapKeys()[0]).Type());
}

internal static partial void reserved() {
    ref var s = ref heap<SHolder>(new SHolder(ΔEquals: [new()], Δslice: [new(), new()]), out var Ꮡs);
    var ps = Ꮡs;
    ps.ΔEquals = append(ps.ΔEquals, new SNode(h: new SHolder(Δslice: [new()])));
    ps.Δslice = append(ps.Δslice, new SNode());
    fmt.Println("reserved:", len(s.ΔEquals), len(s.Δslice), len(s.ΔEquals[1].h.Δslice),
        reflect.TypeOf(s).Field(0).Name, reflect.TypeOf(s).Field(1).Name);
    fmt.Printf("reserved print: %+v\n"u8, new SHolder(ΔEquals: [new()], Δslice: []));
}

internal static partial void foreign() {
    ref var k = ref heap(new twinlib.Kids(), out var Ꮡk);
    var p = Ꮡk;
    p.ΔKids = append(p.ΔKids, new twinlib.Node(Tag: 1));
    k.ΔKids = append(k.ΔKids, new twinlib.Node(Tag: 2));
    var @ref = p.ᏑΔKids;
    @ref.ValueSlot = append(@ref.ValueSlot, new twinlib.Node(Tag: 3));
    var f = reflect.TypeOf(k).Field(0);
    fmt.Println("foreign:", len(k.ΔKids), k.ΔKids[2].Tag, f.Name, f.Type);

    ref var e = ref heap<E>(new E(Kids: k, n: 1), out var Ꮡe);
    var pe = Ꮡe;
    pe.Kids.ΔKids = append(pe.Kids.ΔKids, new twinlib.Node(Tag: 4));
    pe.N = 8;
    fmt.Println("foreign embed:", len(e.Kids.ΔKids), e.Kids.ΔKids[3].Tag, e.N, len(k.ΔKids));
    fmt.Printf("foreign print: %+v\n"u8, new twinlib.Kids(ΔKids: [new(Tag: 5)], N: 6));
}

internal static void main() {
    fmt.Println("tree:", count(tree()));
    writes();
    reflection();
    printing();
    schemas();
    arraysAndChans();
    renamed();
    dims();
    mapdims();
    reserved();
    foreign();
}

} // end main_package
