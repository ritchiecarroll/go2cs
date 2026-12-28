global using Any = object;

namespace go.ChannelDirectionInTypes;

using fmt = fmt_package;
using reflect = reflect_package;
using static reflect_package;

partial class typefor_package {

[GoType("[]/*<-*/channel<nint>")] partial struct DS;
[GoType("map[@string, channel/*<-*/<nint>]")] partial struct DM;
[GoType("[2]/*<-*/channel<nint>")] partial struct DA;
[GoDescriptorType(Self = typeof(Func<global::go.golib.RecvChanᴅ<nint>, global::go.golib.SendChanᴅ<nint>>))] public delegate channel/*<-*/<nint> DF(/*<-*/channel<nint> _);
[GoType("ж<slice</*<-*/channel<nint>>>")] partial struct DP;
partial struct DAny /*[]Any*/;
partial struct Box<T> {
    public T V;
}
partial struct Pair<K, V> {
    public K ΔK;
    public V ΔV;
}
partial struct LS<T> /*[]T*/;

internal static reflect.Type f<T, Tᴺ>() { return reflect.TypeFor<Tᴺ>(); }
internal static @string g<T, Tᴺ>(T v) { return fmt.Sprint(reflect.TypeFor<Tᴺ>(), reflect.TypeFor<slice<Tᴺ>>()); }

internal static T /*t*/ zero<T>() {
    T t = builtin.GoZero<T>();

    return t;
}

internal static T id<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static nint size<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return len(s); }

partial struct fields {
    public Box<slice</*<-*/channel<nint>>> A;
    public Box<slice<Any>> B;
    public ж<Box<map<@string, channel/*<-*/<nint>>>> C;
    public Pair<@string, slice</*<-*/channel<nint>>> D;
}

internal partial struct Run_type /*dyn*/ {
    public slice</*<-*/channel<nint>> C;
}

[GoType("[]/*<-*/channel<nint>")] internal partial struct Run_local;

public static void Run() { GoFrame ᒐ = default; try {
    var t = reflect.TypeOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>)));
    fmt.Println(AreEqual(t, reflect.TypeFor<slice<global::go.golib.RecvChanᴅ<nint>>>()));
    var tr = reflect.TypeFor<slice<global::go.golib.RecvChanᴅ<nint>>>();
    fmt.Println(tr, TypeFor<slice<global::go.golib.SendChanᴅ<nint>>>(), reflect.TypeFor<slice<channel<nint>>>());
    fmt.Println(reflect.TypeOf(ж</*<-*/channel<nint>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Recv))).Elem(), reflect.TypeOf(ж<channel/*<-*/</*<-*/channel<nint>>>.NilBoxOfChan(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send, GoChanDir.Recv }, null))).Elem(), reflect.TypeFor<channel<slice<global::go.golib.RecvChanᴅ<nint>>>>());
    fmt.Println(reflect.TypeFor<map<@string, global::go.golib.RecvChanᴅ<nint>>>(), reflect.TypeFor<map<global::go.golib.RecvChanᴅ<nint>, slice<global::go.golib.SendChanᴅ<nint>>>>(), reflect.TypeFor<map<@string, map<@string, global::go.golib.RecvChanᴅ<@string>>>>());
    fmt.Println(reflect.TypeOf(ж<array<global::go.golib.RecvChanᴅ<nint>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(ж<array<array<global::go.golib.SendChanᴅ<nint>>>>.NilBoxOfDims(2L, 3L)).Elem(), reflect.TypeOf(ж<array<slice<global::go.golib.RecvChanᴅ<nint>>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(ж<slice<array<global::go.golib.RecvChanᴅ<nint>>>>.NilBoxOfDims(2L)).Elem());
    fmt.Println(reflect.TypeFor<slice<slice<global::go.golib.RecvChanᴅ<nint>>>>(), reflect.TypeFor<slice<slice<slice<Anyᴅ>>>>(), reflect.TypeFor<slice<map<@string, slice<global::go.golib.RecvChanᴅ<nint>>>>>());
    fmt.Println(reflect.TypeOf(ж<ж</*<-*/channel<nint>>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Recv))).Elem(), reflect.TypeFor<ж<slice<global::go.golib.RecvChanᴅ<nint>>>>(), reflect.TypeFor<ж<ж<slice<Anyᴅ>>>>(), reflect.TypeOf(ж<ж<array<global::go.golib.RecvChanᴅ<nint>>>>.NilBoxOfDims(2L)).Elem());
    fmt.Println(reflect.TypeFor<Action<global::go.golib.RecvChanᴅ<nint>>>(), reflect.TypeFor<Func<slice<global::go.golib.RecvChanᴅ<nint>>>>(), reflect.TypeFor<Funcꓸꓸꓸ<global::go.golib.RecvChanᴅ<nint>, (global::go.golib.SendChanᴅ<nint>, error)>>(), reflect.TypeFor<Funcꓸꓸꓸ<slice<Anyᴅ>, Anyᴅ, map<@string, Anyᴅ>>>(), reflect.TypeFor<Func<Action<global::go.golib.RecvChanᴅ<nint>>, Func<slice<Anyᴅ>>>>());
    fmt.Println(reflect.TypeFor<slice<Anyᴅ>>(), reflect.TypeFor<map<@string, Anyᴅ>>(), reflect.TypeOf(ж<array<Anyᴅ>>.NilBoxOfDims(2L)).Elem(), reflect.TypeFor<ж<Anyᴅ>>(), reflect.TypeFor<channel<Anyᴅ>>(), reflect.TypeFor<Anyᴅ>());
    fmt.Println(reflect.TypeFor<DS>(), reflect.TypeFor<DM>(), reflect.TypeFor<DA>(), reflect.TypeFor<DF>(), reflect.TypeFor<DP>(), reflect.TypeFor<DAny>(), reflect.TypeFor<slice<DS>>(), reflect.TypeFor<map<@string, DF>>(), reflect.TypeFor<ж<DA>>());
    fmt.Println(reflect.TypeFor<DS>().Elem(), reflect.TypeFor<DM>().Elem(), reflect.TypeFor<DA>().Elem(), reflect.TypeFor<DF>().In(0), reflect.TypeFor<DP>().Elem(), reflect.TypeFor<DAny>().Elem());
    fmt.Println(f<slice</*<-*/channel<nint>>, slice<global::go.golib.RecvChanᴅ<nint>>>(), f<map<@string, channel/*<-*/<nint>>, map<@string, global::go.golib.SendChanᴅ<nint>>>(), f<slice<slice</*<-*/channel<nint>>>, slice<slice<global::go.golib.RecvChanᴅ<nint>>>>(), f<ж<slice</*<-*/channel<nint>>>, ж<slice<global::go.golib.RecvChanᴅ<nint>>>>(), f<Func</*<-*/channel<nint>, slice<Any>>, Func<global::go.golib.RecvChanᴅ<nint>, slice<Anyᴅ>>>(), f<slice<Any>, slice<Anyᴅ>>(), f<DS, DS>(), f</*<-*/channel<nint>, global::go.golib.RecvChanᴅ<nint>>(), f<slice<DS>, slice<DS>>());
    fmt.Println(g<slice</*<-*/channel<nint>>, slice<global::go.golib.RecvChanᴅ<nint>>>(slice</*<-*/channel<nint>>([])), g<slice<Any>, slice<Anyᴅ>>(slice<Any>([])), g<map<@string, channel/*<-*/<nint>>, map<@string, global::go.golib.SendChanᴅ<nint>>>(new map<@string, channel/*<-*/<nint>>{}));
    var b = new Box<slice</*<-*/channel<nint>>>();
    fmt.Println(b.V == nil, len(b.V), global::go.golib.DeclaredType.Of(new Box<slice<Any>>([(nint)1]).V, typeof(slice<Anyᴅ>)), new Pair<@string, slice</*<-*/channel<nint>>>("k", default).ΔK);
    var p = Ꮡ(new Box<map<@string, channel/*<-*/<nint>>>(new map<@string, channel/*<-*/<nint>>{}));
    p.V["a"] = default;
    fmt.Println(len(p.V), len(zero<slice</*<-*/channel<nint>>>()), len(id(slice</*<-*/channel<nint>>([default]))), len(id<slice<Any>>(default)), size<slice</*<-*/channel<nint>>, /*<-*/channel<nint>>(slice</*<-*/channel<nint>>([default])), size<slice<Any>, Any>(slice<Any>([(nint)1, (nint)2])), size<DS, /*<-*/channel<nint>>(new DS(new /*<-*/channel<nint>[]{default}.slice())));
    fmt.Println(len(new LS</*<-*/channel<nint>>(new /*<-*/channel<nint>[]{default}.slice())), len(new LS<slice</*<-*/channel<nint>>>(new slice</*<-*/channel<nint>>[]{default, default}.slice())), len(new LS<Any>(new Any[]{(nint)1}.slice())));
    fields fs = default;
    fmt.Println(fs.A.V == nil, fs.B.V == nil, fs.C == nil, fs.D.ΔV == nil);
    var (_, ok) = ((any)b)._<Box<slice</*<-*/channel<nint>>>>(ᐧ);
    fmt.Println(ok, reflect.TypeFor<Box<slice</*<-*/channel<nint>>>>().Kind(), reflect.TypeFor<error>(), reflect.TypeFor<Run_type>());
    fmt.Println(reflect.TypeFor<Run_local>(), reflect.TypeFor<slice<Run_local>>(), reflect.TypeFor<Run_local>().Elem());
    var ts = new slice<reflect.Type>(2){[0] = reflect.TypeFor<slice<global::go.golib.RecvChanᴅ<nint>>>(), [1] = reflect.TypeFor<map<@string, slice<Anyᴅ>>>()};
    fmt.Println(ts, new map<reflect.Type, nint>{[reflect.TypeFor<slice<global::go.golib.RecvChanᴅ<nint>>>()] = 1}[t]);
    var fn = reflect.TypeFor<slice<global::go.golib.RecvChanᴅ<nint>>>;
    fmt.Println(AreEqual(fn(), t));
    switch (t) {
    case var ᴛ when AreEqual(ᴛ, reflect.TypeFor<slice<channel<nint>>>()): {
        fmt.Println("both");
        break;
    }
    case var ᴛ when AreEqual(ᴛ, reflect.TypeFor<slice<global::go.golib.RecvChanᴅ<nint>>>()): {
        fmt.Println("recv");
        break;
    }}

    fmt.Println("same", AreEqual(f<slice</*<-*/channel<nint>>, slice<global::go.golib.RecvChanᴅ<nint>>>(), t), AreEqual(f<slice<Any>, slice<Anyᴅ>>(), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))), AreEqual(f<slice<channel<nint>>, slice<channel<nint>>>(), t), AreEqual(f<slice<any>, slice<any>>(), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))));
    foreach (var (_, o) in range(slice<Func<reflect.Type>>([f<slice</*<-*/channel<nint>>, slice<global::go.golib.RecvChanᴅ<nint>>>, reflect.TypeFor<slice<global::go.golib.RecvChanᴅ<nint>>>, f<slice<Any>, slice<Anyᴅ>>, reflect.TypeFor<slice<Anyᴅ>>, reflect.TypeFor<slice<channel<nint>>>]))) {
        fmt.Println(AreEqual(o(), t), AreEqual(o(), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)))), o());
    }
    var c = reflect.TypeFor<global::go.golib.RecvChanᴅ<nint>>;
    var d = f</*<-*/channel<nint>, global::go.golib.RecvChanᴅ<nint>>;
    fmt.Println(AreEqual(c(), reflect.TypeOf(/*<-*/channel<nint>.RecvOnly)), AreEqual(d(), reflect.TypeOf(/*<-*/channel<nint>.RecvOnly)));
    defer(ᴛ1 => fmt.Println(ᴛ1), reflect.TypeFor<slice<global::go.golib.RecvChanᴅ<nint>>>(), ref ᒐ);
    defer(() => reflect.TypeFor<slice<global::go.golib.RecvChanᴅ<nint>>>(), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end typefor_package
