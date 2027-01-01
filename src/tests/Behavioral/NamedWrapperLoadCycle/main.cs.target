namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using encoding;

partial class main_package {

partial struct Node {
    public @string Name; /*`json:"name"`*/
    public Nodes Kids; /*`json:"kids,omitempty"`*/
}

[global::go.golib.GoTwinValue] partial struct Nodes /*[]Node*/;

public static nint Count(this Nodes n) {
    nint total = len(n);
    foreach (var (_, c) in range<Node>(n)) {
        total += c.Kids.Count();
    }
    return total;
}

public static void Add(this ref Nodes n, Node x) { n = append(n, x); }

partial struct Job {
    internal nint id;
    internal Queue next;
}

[global::go.golib.GoTwinValue] partial struct Queue /*chan Job*/;

partial struct Tree<T> {
    internal T v;
    internal Forest<T> kids;
}

[global::go.golib.GoTwinValue] partial struct Forest<T> /*[]Tree<T>*/;

public static void Plant<T>(this ref Forest<T> f, T v) { f = append(f, new Tree<T>(v: v.ΔCopy())); }

partial struct Branch {
    internal @string label;
    internal Twigs kids;
}

[global::go.golib.GoTwinValue] partial struct Twigs /*Branches*/;

partial struct Branches /*[]Branch*/;

partial struct GA<T> {
    internal T v;
    internal GB<T> b;
}

partial struct GB<T> {
    [global::go.golib.GoTwinField(typeof(slice<>), "list")] internal global::go.golib.GoSliceCell ᵂlist;
    internal slice<GA<T>> list { readonly get => global::go.golib.GoTwin.Slice<GA<T>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂlist)); set => global::go.golib.GoTwin.Slice<GA<T>>(ref ᵂlist) = value; }
}

partial struct AnonA_s /*dyn*/ {
    internal @string tag;
    [global::go.golib.GoTwinField(typeof(slice<AnonB>), "list")] internal global::go.golib.GoSliceCell ᵂlist;
    internal slice<AnonB> list { readonly get => global::go.golib.GoTwin.Slice<AnonB>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂlist)); set => global::go.golib.GoTwin.Slice<AnonB>(ref ᵂlist) = value; }
}

partial struct AnonA {
    internal AnonA_s s;
}

partial struct AnonB {
    internal AnonA a;
}

partial struct ArrA {
    internal nint tag;
    internal Arr b;
}

partial struct Arr /*[2]slice<ArrA>*/;

internal static Node tree() {
    var leaf = new Node(Name: "leaf");
    var mid = new Node(Name: "mid", Kids: new Nodes(new Node[]{leaf, leaf}.slice()));
    return new Node(Name: "root", Kids: new Nodes(new Node[]{mid}.slice()));
}

internal static Nodes kidsOf(ref Node n) { return n.Kids; }

internal static void writes() {
    ref var root = ref heap<Node>(tree(), out var Ꮡroot);
    fmt.Println("tree:", root.Kids.Count(), len(root.Kids), cap(root.Kids) >= 1);
    var p = Ꮡroot;
    p.Kids = append(p.Kids, new Node(Name: "added"));
    (p.Value).Kids[0].Name = "mid2";
    p.ᏑKids.Add(new Node(Name: "viaMethod"));
    var ks = p.ᏑKids;
    ks.ValueSlot = append(ks.ValueSlot, new Node(Name: "viaPtr"));
    ks.Add(new Node(Name: "viaPtrMethod"));
    kidsOf(ref (p).DerefOrNull())[0].Name = "mid3";
    var names = slice<@string>([]);
    foreach (var (_, k) in range<Node>(root.Kids)) {
        names = append(names, k.Name);
    }
    fmt.Println("writes:", root.Kids.Count(), len(root.Kids), names);

    var cp = root;
    cp.Kids = cp.Kids[..1];
    cp.Kids[0].Name = "shared";
    fmt.Println("copy:", len(root.Kids), len(cp.Kids), root.Kids[0].Name);

    var plain = (slice<Node>)(root.Kids[1..3]);
    var back = (Nodes)plain;
    back[0].Name = "converted";
    sort.Slice(root.Kids, [GoFunc("writes.func1")] (nint i, nint j) => Ꮡroot.Value.Kids[i].Name < Ꮡroot.Value.Kids[j].Name);
    fmt.Println("convert:", len(plain), len(back), root.Kids[0].Name, root.Kids[len(root.Kids) - 1].Name);

    Nodes empty = default;
    fmt.Println("nil:", empty == nil, len(empty), empty.Count());
    empty.Add(new Node(Name: "first"));
    fmt.Println("grown:", empty == nil, len(empty), empty[0].Name);
}

internal static partial void reflection() {
    var t = reflect.TypeOf(new Nodes(new Node[]{}.slice()));
    fmt.Println("reflect type:", t.Name(), t.Kind(), t.Elem().Name(), t.Elem().NumField(), t.Elem().Field(1).Type);
    var v = reflect.ValueOf(tree());
    var k = v.FieldByName("Kids");
    fmt.Println("reflect value:", k.Kind(), k.Type(), k.Len(), k.Index(0).FieldByName("Name"));
    fmt.Println("comparable:", reflect.TypeOf(new Node()).Comparable(), reflect.TypeOf(new Job()).Comparable(),
        reflect.TypeOf(new ArrA()).Comparable());
    ref var a = ref heap<Node>(out var Ꮡa);
    a = tree();
    var b = tree();
    fmt.Println("deepequal same:", reflect.DeepEqual(a, b), reflect.DeepEqual(a.Kids, b.Kids));
    b.Kids[0].Kids[1].Name = "other";
    fmt.Println("deepequal differ:", reflect.DeepEqual(a, b), reflect.DeepEqual(a.Kids, b.Kids));
    var (x, y) = (new Nodes(new Node[]{new(Name: "x")}.slice()), new Nodes(new Node[]{new(Name: "y")}.slice()));
    fmt.Println("deepequal lists:", reflect.DeepEqual(x, y), reflect.DeepEqual(x, x));
    var settable = reflect.ValueOf(Ꮡa).Elem().FieldByName("Kids");
    settable.Set(reflect.Append(settable, reflect.ValueOf(new Node(Name: "reflected"))));
    fmt.Println("reflect set:", len(a.Kids), a.Kids[len(a.Kids) - 1].Name);
    var nv = reflect.ValueOf(new Nodes(new Node[]{new(Name: "one"), new(Name: "two")}.slice()));
    fmt.Println("reflect slice:", nv.Len(), nv.Slice(1, 2).Index(0).Field(0), nv.Interface()._<Nodes>().Count());
}

internal static void printing() {
    var n = new Node(Name: "p", Kids: new Nodes(new Node[]{new(Name: "c")}.slice()));
    fmt.Printf("print: %v\n"u8, n);
    fmt.Printf("print+: %+v\n"u8, n);
    fmt.Printf("print kids: %v %d\n"u8, n.Kids, len(n.Kids));

    var (data, err) = json.Marshal(tree());
    fmt.Println("json:", (@string)data, err);
    ref var back = ref heap(new Node(), out var Ꮡback);
    err = json.Unmarshal(data, Ꮡback);
    var evalᴛ1 = back.Kids.Count();
    var evalᴛ2 = tree();
    var evalᴛ3 = reflect.DeepEqual(evalᴛ2, back);
    fmt.Println("json back:", back.Name, evalᴛ1, back.Kids[0].Kids[1].Name, err, evalᴛ3);
}

internal static partial void channels() {
    ref var j = ref heap<Job>(new Job(id: 1, next: new Queue(2)), out var Ꮡj);
    j.next.ᐸꟷ(new Job(id: 2));
    j.next.ᐸꟷ(j);
    var got = ᐸꟷ<Job>(j.next);
    fmt.Println("chan:", len(j.next), cap(j.next), got.id, got.next == nil, (ᐸꟷ<Job>(j.next)).next == j.next);
    var pj = Ꮡj;
    pj.next = new Queue(1);
    pj.next.ᐸꟷ(new Job(id: 3));
    close<Job>(pj.next);
    var ids = slice<nint>([]);
    foreach (var x in j.next) {
        ids = append(ids, x.id);
    }
    fmt.Println("chan range:", ids, reflect.TypeOf(j.next).Kind(), reflect.TypeOf(j.next).Elem().Name());
}

internal static partial void generics() {
    ref var g = ref heap<GA<nint>>(new GA<nint>(v: 1), out var Ꮡg);
    g.b.list = append(g.b.list, new GA<nint>(v: 2), new GA<nint>(v: 3));
    var pg = Ꮡg;
    pg.b.list[0].v = 20;
    pg.b.list[1].b.list = append(pg.b.list[1].b.list, new GA<nint>(v: 4));
    fmt.Println("generic:", len(g.b.list), g.b.list[0].v, g.b.list[1].b.list[0].v);
    var h = g;
    h.b.list[0].v = 21;
    var evalᴛ1 = reflect.DeepEqual(g, h);
    var evalᴛ2 = reflect.TypeOf(g.b);
    var evalᴛ3 = evalᴛ2.Field(0);
    fmt.Println("generic copy:", g.b.list[0].v, evalᴛ1, evalᴛ3.Type);
    fmt.Printf("generic print: %v\n"u8, g);
}

internal static partial void genericWrappers() {
    ref var t = ref heap<Tree<@string>>(new Tree<@string>(v: "root"), out var Ꮡt);
    t.kids.Plant((@string)"a");
    t.kids.Plant((@string)"b");
    t.kids[1].kids.Plant((@string)"b1");
    var pt = Ꮡt;
    pt.kids[0].v = "a2";
    var c = t;
    c.kids = c.kids[..1];
    var evalᴛ1 = len(t.kids);
    var evalᴛ2 = len(c.kids);
    var evalᴛ3 = reflect.DeepEqual(t, c);
    fmt.Println("generic wrapper:", evalᴛ1, t.kids[0].v, t.kids[1].kids[0].v, evalᴛ2, evalᴛ3);
    var k = reflect.ValueOf(t).FieldByName("kids");
    fmt.Println("generic wrapper reflect:", k.Type(), k.Len(), k.Index(1).FieldByName("kids").Len());
    fmt.Printf("generic wrapper print: %v\n"u8, t);

    var b = new Branch(label: "top");
    b.kids = append(b.kids, new Branch(label: "x"), new Branch(label: "y"));
    b.kids[0].kids = (Twigs)new Branches(new Branch[]{new(label: "x1")}.slice());
    var bs = (Branches)b.kids;
    bs[1].label = "y2";
    var evalᴛ4 = len(b.kids);
    var evalᴛ5 = reflect.TypeOf(b.kids);
    var evalᴛ6 = evalᴛ5.Name();
    var evalᴛ7 = reflect.DeepEqual(b.kids, (Twigs)bs);
    fmt.Println("named of named:", evalᴛ4, b.kids[1].label, b.kids[0].kids[0].label, evalᴛ6,
        evalᴛ7);
    fmt.Printf("named of named print: %+v\n"u8, b);
}

internal static void anonymous() {
    ref var a = ref heap(new AnonA(), out var Ꮡa);
    a.s.tag = "t";
    a.s.list = append(a.s.list, new AnonB(), new AnonB());
    a.s.list[1].a.s.tag = "inner";
    var pa = Ꮡa;
    pa.s.list[0].a.s.list = append(pa.s.list[0].a.s.list, new AnonB());
    fmt.Println("anonymous:", a.s.tag, len(a.s.list), a.s.list[1].a.s.tag, len(a.s.list[0].a.s.list));
    fmt.Printf("anonymous print: %+v\n"u8, a);
}

internal static partial void arrays() {
    ref var a = ref heap<ArrA>(new ArrA(tag: 1), out var Ꮡa);
    a.b[1] = append(a.b[1], new ArrA(tag: 2), new ArrA(tag: 3));
    var pa = Ꮡa;
    pa.b[1][0].tag = 20;
    var c = a.ΔClone();
    c.b[0] = append(c.b[0], new ArrA(tag: 9));
    fmt.Println("array:", len(a.b[0]), len(a.b[1]), a.b[1][0].tag, a.b[1][1].tag, len(c.b[0]));
    fmt.Println("array reflect:", reflect.TypeOf(a.b.Clone()).Kind(), reflect.TypeOf(a.b.Clone()).Len(), reflect.DeepEqual(a.ΔClone(), c.ΔClone()));
}

internal static void main() {
    writes();
    reflection();
    printing();
    channels();
    generics();
    genericWrappers();
    anonymous();
    arrays();
}

} // end main_package
