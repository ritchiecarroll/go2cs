namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

public partial struct watcher {
    public /*<-*/channel<EmptyStruct> Done = /*<-*/channel<EmptyStruct>.RecvOnly;
    public @string Name;
}
partial struct sender {
    public channel/*<-*/<nint> Out = channel/*<-*/<nint>.SendOnly;
}
public partial struct closer /*<-chan EmptyStruct*/;
partial struct ofNamed {
    public closer C;
}
partial struct nested {
    public channel</*<-*/channel<nint>> In = channel</*<-*/channel<nint>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    public /*<-*/channel<channel/*<-*/<@string>> Out = /*<-*/channel<channel/*<-*/<@string>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv, GoChanDir.Send }, null));
}
partial struct hidden {
    internal /*<-*/channel<EmptyStruct> done = /*<-*/channel<EmptyStruct>.RecvOnly;
}
partial struct group {
    public watcher One;
    public slice<watcher> All;
    public map<@string, watcher> By;
    public ж<watcher> Ptr;
    public array</*<-*/channel<nint>> Pair = new(2);
    public any Any;
    public channel<nint> Plain;
}

internal static group makeGroup() {
    ref var w = ref heap(new watcher(), out var Ꮡw);
    return new group(One: w, All: [w], By: new map<@string, watcher>{["a"] = w}, Ptr: Ꮡw, Any: w);
}

internal static void equalChannels() {
    watcher w = default;
    sender s = default;
    nested n = default;
    hidden h = default;
    ofNamed o = default;
    var made = reflect.New(reflect.TypeOf(w)).Elem();

    fmt.Println("deep, declared and literal:", reflect.DeepEqual(w, new watcher()), reflect.DeepEqual(new watcher(), w), reflect.DeepEqual(s, new sender()));
    fmt.Println("deep, made by reflect:", reflect.DeepEqual(w, made.Interface()), reflect.DeepEqual(made.Interface(), new watcher()));
    fmt.Println("deep, nested, hidden, named:", reflect.DeepEqual(n, new nested()), reflect.DeepEqual(h, new hidden()), reflect.DeepEqual(o, new ofNamed()));
    ref var literal = ref heap<group>(new group(All: [new()], By: new map<@string, watcher>{["a"] = new()}, Ptr: Ꮡ(new watcher()), Any: new watcher()), out var Ꮡliteral);
    fmt.Println("deep, a group:", reflect.DeepEqual(makeGroup(), literal.ΔClone()), reflect.DeepEqual(Ꮡliteral, Ꮡliteral));

    var (c, d) = (new channel<EmptyStruct>(0), new channel<EmptyStruct>(0));
    fmt.Println("deep, set:", reflect.DeepEqual(new watcher(Done: c.AsRecvOnly()), new watcher(Done: c.AsRecvOnly())), reflect.DeepEqual(new watcher(Done: c.AsRecvOnly()), new watcher(Done: d.AsRecvOnly())),
        reflect.DeepEqual(new watcher(Done: c.AsRecvOnly()), w));
    fmt.Println("deep, other types:", reflect.DeepEqual(/*<-*/channel<nint>.RecvOnly, (channel<nint>)(default)), reflect.DeepEqual(/*<-*/channel<nint>.RecvOnly, /*<-*/channel<nint>.RecvOnly));

    foreach (var (_, v) in range(slice<reflect.Value>([reflect.ValueOf(w).Field(0), reflect.ValueOf(new watcher()).Field(0), made.Field(0), reflect.Zero(reflect.TypeOf(w)).Field(0)]))) {
        var (_, one) = v.Interface()._ᶜʰ</*<-*/channel<EmptyStruct>>(ᐧ, GoChanDir.Recv);
        var (_, two) = v.Interface()._ᶜʰ<channel<EmptyStruct>>(ᐧ, GoChanDir.Both);
        fmt.Printf("field: %T %v %v %v %v\n"u8, v.Interface(), AreEqual(v.Interface(), ((any)/*<-*/channel<EmptyStruct>.RecvOnly)), AreEqual(v.Interface(), ((any)(channel<EmptyStruct>)(default))), one, two);
    }
    var nv = reflect.ValueOf(n);
    fmt.Printf("nested: %T %v | %T %v\n"u8, nv.Field(0).Interface(), AreEqual(nv.Field(0).Interface(), ((any)(channel</*<-*/channel<nint>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null)))),
        nv.Field(1).Interface(), AreEqual(nv.Field(1).Interface(), ((any)/*<-*/channel<channel/*<-*/<@string>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv, GoChanDir.Send }, null)))));
    var named = reflect.ValueOf(o).Field(0).Interface();
    fmt.Printf("named: %T %v %v\n"u8, named, AreEqual(named, ((any)((closer)default))), AreEqual(named, ((any)/*<-*/channel<EmptyStruct>.RecvOnly)));
    var set = reflect.ValueOf(new watcher(Done: c.AsRecvOnly())).Field(0).Interface();
    fmt.Println("set:", AreEqual(set, ((any)c.AsRecvOnly())), AreEqual(set, ((any)c)));

    var keys = new map<any, nint>{[/*<-*/channel<EmptyStruct>.RecvOnly] = 1, [(channel<EmptyStruct>)(default)] = 2};
    keys[reflect.ValueOf(w).Field(0).Interface()] += 10;
    keys[reflect.ValueOf(new watcher()).Field(0).Interface()] += 100;
    fmt.Println("as a key:", len(keys), keys[/*<-*/channel<EmptyStruct>.RecvOnly], keys[(channel<EmptyStruct>)(default)]);
}

} // end main_package
