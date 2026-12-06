namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using encoding;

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

internal static void reflection() {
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

internal static void main() {
    fmt.Println("tree:", count(tree()));
    writes();
    reflection();
    printing();
    schemas();
    arraysAndChans();
}

} // end main_package
