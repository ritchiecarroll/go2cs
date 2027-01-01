namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct ptrs {
    public ж</*<-*/channel<nint>> P;
    public ж<ж<channel/*<-*/<nint>>> Q;
}

internal static partial void ptr(@string n, any v) {
    var (_, b) = v._<ж<channel<nint>>>(ᐧ);
    var (_, r) = v.AsGoType(typeof(ж<global::go.golib.RecvChanᴅ<nint>>))._<ж</*<-*/channel<nint>>>(ᐧ);
    var (_, s) = v.AsGoType(typeof(ж<global::go.golib.SendChanᴅ<nint>>))._<ж<channel/*<-*/<nint>>>(ᐧ);
    @string k = "none";
    switch (v.type()) {
    case ж<channel<nint>>: {
        k = "both";
        break;
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(ж<global::go.golib.RecvChanᴅ<nint>>))._<ж</*<-*/channel<nint>>>(out var _): {
        k = "recv";
        break;
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(ж<global::go.golib.SendChanᴅ<nint>>))._<ж<channel/*<-*/<nint>>>(out var _): {
        k = "send";
        break;
    }}

    fmt.Printf("%s %t %t %t %s %T %v\n"u8, n, b, r, s, k, v, reflect.TypeOf(v).Elem());
}

internal static partial void pointers() {
    var c = new channel<nint>(1);
    ref var r = ref heap(/*<-*/channel<nint>.RecvOnly, out var Ꮡr);

    r = c.AsRecvOnly();
    ref var s = ref heap(channel/*<-*/<nint>.SendOnly, out var Ꮡs);

    s = c.AsSendOnly();
    ptr("recv", global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>)));
    ptr("send", global::go.golib.DeclaredType.Of(Ꮡs, typeof(ж<global::go.golib.SendChanᴅ<nint>>)));
    ptr("new", global::go.golib.DeclaredType.Of(Ꮡ(/*<-*/channel<nint>.RecvOnly), typeof(ж<global::go.golib.RecvChanᴅ<nint>>)));
    ptr("nil", global::go.golib.DeclaredType.Of(ж</*<-*/channel<nint>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Recv)), typeof(ж<global::go.golib.RecvChanᴅ<nint>>)));
    ref var p = ref heap<ж<channel/*<-*/<nint>>>(out var Ꮡp);
    ptr("nil var", global::go.golib.DeclaredType.Of(p.OrTypedNil(), typeof(ж<global::go.golib.SendChanᴅ<nint>>)));
    ptr("reflect new", reflect.New(reflect.TypeOf(r.AsRecvOnly())).Interface());
    ptr("reflect addr", reflect.ValueOf(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>))).Elem().Addr().Interface());
    ptr("ptr to", reflect.Zero(reflect.PointerTo(reflect.TypeOf(s.AsSendOnly()))).Interface());
    var x = new ptrs(P: Ꮡr);
    ptr("field", global::go.golib.DeclaredType.Of(x.P.OrTypedNil(), typeof(ж<global::go.golib.RecvChanᴅ<nint>>)));
    ptr("reflect field", reflect.ValueOf(x).Field(0).Interface());
    fmt.Println(reflect.TypeOf(x).Field(0).Type, reflect.TypeOf(x).Field(1).Type, reflect.TypeOf(global::go.golib.DeclaredType.Of(Ꮡp, typeof(ж<ж<global::go.golib.SendChanᴅ<nint>>>))), AreEqual(((any)(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>)))), ((any)(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>))))), AreEqual(((any)(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>)))), ((any)(global::go.golib.DeclaredType.Of(Ꮡs, typeof(ж<global::go.golib.SendChanᴅ<nint>>))))));
    _ = ((any)(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>)))).AsGoType(typeof(ж<global::go.golib.RecvChanᴅ<nint>>))._<ж</*<-*/channel<nint>>>();
    c.ᐸꟷ(3);
    fmt.Println(ᐸꟷ(((any)(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>)))).AsGoType(typeof(ж<global::go.golib.RecvChanᴅ<nint>>))._<ж</*<-*/channel<nint>>>().ValueSlot));
    ref var q = ref heap<ж<channel/*<-*/<nint>>>(Ꮡs, out var Ꮡq);
    var pp = Ꮡq;
    var (_, ok) = ((any)global::go.golib.DeclaredType.Of(pp.OrTypedNil(), typeof(ж<ж<global::go.golib.SendChanᴅ<nint>>>))).AsGoType(typeof(ж<ж<global::go.golib.SendChanᴅ<nint>>>))._<ж<ж<channel/*<-*/<nint>>>>(ᐧ);
    var (_, ok2) = ((any)global::go.golib.DeclaredType.Of(pp.OrTypedNil(), typeof(ж<ж<global::go.golib.SendChanᴅ<nint>>>))).AsGoType(typeof(ж<ж<global::go.golib.RecvChanᴅ<nint>>>))._<ж<ж</*<-*/channel<nint>>>>(ᐧ);
    fmt.Printf("%T %t %t\n"u8, global::go.golib.DeclaredType.Of(pp.OrTypedNil(), typeof(ж<ж<global::go.golib.SendChanᴅ<nint>>>)), ok, ok2);
    reflect.ValueOf(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>))).Interface().AsGoType(typeof(ж<global::go.golib.RecvChanᴅ<nint>>))._<ж</*<-*/channel<nint>>>().ValueSlot = default;
    fmt.Println(r == nil, reflect.TypeOf(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>))), reflect.TypeOf(ж<ж</*<-*/channel<nint>>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Recv))).Elem(), AreEqual(reflect.TypeOf(ж<ж</*<-*/channel<nint>>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Recv))).Elem(), reflect.TypeOf(global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>)))));
    var m = new map<any, nint>{[global::go.golib.DeclaredType.Of(Ꮡs, typeof(ж<global::go.golib.SendChanᴅ<nint>>))] = 1};
    fmt.Println(m[global::go.golib.DeclaredType.Of(Ꮡs, typeof(ж<global::go.golib.SendChanᴅ<nint>>))]);
    var mk = reflect.MakeFunc(reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>([GoFunc("pointers.func1")] (/*<-*/channel<nint> _Δp0) => {
    }, typeof(Action<global::go.golib.RecvChanᴅ<nint>>))), [GoFunc("pointers.func2")] (slice<reflect.Value> _Δp0) => default).Interface();
    var (_, a) = mk.AsGoType(typeof(Action<global::go.golib.RecvChanᴅ<nint>>))._ᶠ<Action</*<-*/channel<nint>>>(ᐧ);
    var (_, b) = mk._ᶠ<Action<channel<nint>>>(ᐧ);
    var (_, d) = mk.AsGoType(typeof(Action<global::go.golib.SendChanᴅ<nint>>))._ᶠ<Action<channel/*<-*/<nint>>>(ᐧ);
    fmt.Printf("%T %t %t %t\n"u8, mk, a, b, d);
    var nf = reflect.Zero(reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>([GoFunc("pointers.func3")] (/*<-*/channel<nint> _Δp0) => {
    }, typeof(Action<global::go.golib.RecvChanᴅ<nint>>)))).Interface();
    (_, a) = nf.AsGoType(typeof(Action<global::go.golib.RecvChanᴅ<nint>>))._ᶠ<Action</*<-*/channel<nint>>>(ᐧ);
    (_, b) = nf._ᶠ<Action<channel<nint>>>(ᐧ);
    fmt.Printf("%T %t %t\n"u8, nf, a, b);
    var fo = reflect.New(reflect.FuncOf(slice<reflect.Type>([reflect.TypeOf(s.AsSendOnly())]), default, false)).Elem().Interface();
    (_, a) = fo.AsGoType(typeof(Action<global::go.golib.SendChanᴅ<nint>>))._ᶠ<Action<channel/*<-*/<nint>>>(ᐧ);
    (_, b) = fo.AsGoType(typeof(Action<global::go.golib.RecvChanᴅ<nint>>))._ᶠ<Action</*<-*/channel<nint>>>(ᐧ);
    fmt.Printf("%T %t %t\n"u8, fo, a, b);
    ref var fl = ref heap<Func</*<-*/channel<nint>, (channel/*<-*/<nint>, error)>>([GoFunc("pointers.func4")] (channel/*<-*/<nint>, error) (/*<-*/channel<nint> _Δp0) => (default, default), out var Ꮡfl);
    var fv = reflect.ValueOf(global::go.golib.DeclaredType.Of(Ꮡfl, typeof(ж<Func<global::go.golib.RecvChanᴅ<nint>, (global::go.golib.SendChanᴅ<nint>, error)>>))).Elem().Interface();
    (_, a) = fv.AsGoType(typeof(Func<global::go.golib.RecvChanᴅ<nint>, (global::go.golib.SendChanᴅ<nint>, error)>))._ᶠ<Func</*<-*/channel<nint>, (channel/*<-*/<nint>, error)>>(ᐧ);
    (_, b) = fv._ᶠ<Func<channel<nint>, (channel<nint>, error)>>(ᐧ);
    fmt.Printf("%T %t %t\n"u8, fv, a, b);
}

} // end main_package
