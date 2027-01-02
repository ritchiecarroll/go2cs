global using Any = object;

namespace go.TypesOfGenericCode;

using fmt = fmt_package;
using reflect = reflect_package;
using sync = sync_package;

partial class relatives_package {

partial interface Rd {
    void Read();
}
partial struct Box<T> {
    public T V;
}

internal static reflect.Type of<T>(T v) {
    v = v.ΔCopy();

    return reflect.TypeOf((v).OrTypedNilOf());
}

internal static reflect.Type f<T, Tᴺ>() { return reflect.TypeFor<Tᴺ>(); }
internal static reflect.Type via<T>() { return f<T, T>(); }

internal static any toAny<T>(T v) {
    v = v.ΔCopy();

    return (v).OrTypedNilOf();
}

partial struct key {
    internal reflect.Type t;
    internal nint n;
}

internal static void same<T>(@string n, T v) {
    v = v.ΔCopy();

    var w = reflect.TypeOf((v.ΔCopy()).OrTypedNilOf());
    _ = w;
    fmt.Println(n, AreEqual(of(v), via<T>()));
}

public static partial void Run() {
    ref var r = ref heap(/*<-*/channel<nint>.RecvOnly, out var Ꮡr);

    r = new channel<nint>(0).AsRecvOnly();
    channel/*<-*/<nint> s = new channel<nint>(0).AsSendOnly();
    fmt.Println("chan", AreEqual(of(r), reflect.TypeOf(r.AsRecvOnly())));
    fmt.Println("func", AreEqual(of([GoFunc("Run.func1")] (/*<-*/channel<nint> _Δp0) => {
    }), reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>([GoFunc("Run.func2")] (/*<-*/channel<nint> _Δp0) => {
    }, typeof(Action<global::go.golib.RecvChanᴅ<nint>>)))), AreEqual(via<Action</*<-*/channel<nint>>>(), reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>([GoFunc("Run.func3")] (/*<-*/channel<nint> _Δp0) => {
    }, typeof(Action<global::go.golib.RecvChanᴅ<nint>>)))), AreEqual(of<Action</*<-*/channel<nint>>>(default), reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>([GoFunc("Run.func4")] (/*<-*/channel<nint> _Δp0) => {
    }, typeof(Action<global::go.golib.RecvChanᴅ<nint>>)))));
    fmt.Println("funcs", AreEqual(of(slice<Action</*<-*/channel<nint>>>([])), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Action</*<-*/channel<nint>>>([]), typeof(slice<Action<global::go.golib.RecvChanᴅ<nint>>>)))), AreEqual(via<Func<slice<Any>, slice<Any>>>(), reflect.TypeFor<Func<slice<Anyᴅ>, slice<Anyᴅ>>>()));
    fmt.Println("ptr", AreEqual(of(Ꮡr), reflect.TypeOf(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>)))), AreEqual(of(Ꮡ(slice<Any>([]))), reflect.TypeOf(global::go.golib.DeclaredType.Of(Ꮡ(slice<Any>([])), typeof(ж<slice<Anyᴅ>>)))));
    fmt.Println("arr", AreEqual(of(new Any[]{}.array(2)), reflect.TypeOf(global::go.golib.DeclaredType.Of(new Any[]{}.array(2), typeof(array<Anyᴅ>)))), AreEqual(of(new /*<-*/channel<nint>[]{}.array(2)), reflect.TypeOf(global::go.golib.DeclaredType.Of(new /*<-*/channel<nint>[]{}.array(2), typeof(array<global::go.golib.RecvChanᴅ<nint>>)))), AreEqual(of(new Any[]{}.array(3)), reflect.TypeOf(global::go.golib.DeclaredType.Of(new Any[]{}.array(2), typeof(array<Anyᴅ>)))));
    fmt.Println("map", AreEqual(of(new map<@string, slice<Any>>{}), reflect.TypeOf(global::go.golib.DeclaredType.Of(new map<@string, slice<Any>>{}, typeof(map<@string, slice<Anyᴅ>>)))), AreEqual(of(new map</*<-*/channel<nint>, Any>{}), reflect.TypeOf(global::go.golib.DeclaredType.Of(new map</*<-*/channel<nint>, Any>{}, typeof(map<global::go.golib.RecvChanᴅ<nint>, Anyᴅ>)))));
    fmt.Println("cc", AreEqual(of(new channel<slice<Any>>(0)), reflect.TypeOf(global::go.golib.DeclaredType.Of(new channel<slice<Any>>(0), typeof(channel<slice<Anyᴅ>>)))), AreEqual(of(new channel</*<-*/channel<nint>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))), reflect.TypeOf(new channel</*<-*/channel<nint>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null)))));
    fmt.Println("box", AreEqual(of(new Box<slice<Any>>()), reflect.TypeOf(new Box<slice<Any>>())), AreEqual(of(new Box</*<-*/channel<nint>>()), reflect.TypeOf(new Box</*<-*/channel<nint>>())), AreEqual(via<Box<slice<Any>>>(), reflect.TypeFor<Box<slice<Any>>>()));
    fmt.Println("rd", AreEqual(of(slice<Rd>([])), reflect.TypeOf(slice<Rd>([]))), AreEqual(of(slice<error>([])), reflect.TypeOf(slice<error>([]))));
    fmt.Println("any", AreEqual(reflect.TypeOf(toAny(slice<Any>([]))), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))), AreEqual(reflect.TypeOf(toAny(slice<channel/*<-*/<nint>>([s]))), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([]), typeof(slice<global::go.golib.SendChanᴅ<nint>>)))));
    fmt.Println("elem", AreEqual(via<slice<Any>>().Elem(), reflect.TypeFor<slice<Anyᴅ>>().Elem()), AreEqual(of(slice<slice<Any>>([])).Elem(), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))));
    fmt.Println("sliceof", AreEqual(reflect.SliceOf(of(slice<Any>([]))), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<slice<Any>>([]), typeof(slice<slice<Anyᴅ>>)))), AreEqual(reflect.PointerTo(of(slice<Any>([]))), reflect.TypeOf(global::go.golib.DeclaredType.Of(Ꮡ(slice<Any>([])), typeof(ж<slice<Anyᴅ>>)))));
    var (t, g) = (reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))), of(slice<Any>([])));
    fmt.Println("key", new key(t, 1) == new key(g, 1), AreEqual(((any)t), ((any)g)), array<reflect.Type>([t]) == array<reflect.Type>([g]));
    var m = new map<reflect.Type, nint>{[t] = 1};
    var mk = new map<key, nint>{[new(t, 1)] = 2};
    var ma = new map<any, nint>{[t] = 3};
    fmt.Println("maps", m[g], mk[new key(g, 1)], ma[g]);
    var m2 = new map<reflect.Type, nint>{[g] = 1};
    m2[t] += 5;
    fmt.Println("add", m2[g], m2[t], len(m2));
    delete(m2, t);
    delete(m2, g);
    fmt.Println("del", len(m2));
    ref var sm = ref heap(new sync.Map(), out var Ꮡsm);
    Ꮡsm.Store(t, "x");
    var (v, ok) = Ꮡsm.Load(g);
    fmt.Println("sync", v, ok);
    var (_, loaded) = Ꮡsm.LoadOrStore(g, "y");
    fmt.Println("los", loaded);
    switch (g) {
    case var ᴛ when AreEqual(ᴛ, t): {
        fmt.Println("switch t");
        break;
    }
    default: {
        fmt.Println("default");
        break;
    }}

    fmt.Println("assign", g.AssignableTo(t), t.AssignableTo(g), g.ConvertibleTo(t));
    var x = reflect.New(t).Elem();
    x.Set(reflect.ValueOf(toAny(slice<Any>([(nint)1]))));
    fmt.Println("set", x.Len(), reflect.DeepEqual(toAny(slice<Any>([(nint)1])), global::go.golib.DeclaredType.Of(slice<Any>([(nint)1]), typeof(slice<Anyᴅ>))));
}

} // end relatives_package
