namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = ChannelDirectionInTypes.lib_package;
using typefor = ChannelDirectionInTypes.typefor_package;
using ChannelDirectionInTypes;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct S {
    public slice</*<-*/channel<nint>> A;
    public map<@string, channel/*<-*/<nint>> B;
    public ж</*<-*/channel<nint>> P;
    public Func</*<-*/channel<nint>, channel/*<-*/<nint>> F;
    public array<slice</*<-*/channel<nint>>> N = new(2);
}
[GoType("[]/*<-*/channel<nint>")] partial struct Named;
partial struct NC /*<-chan nint*/;

internal static partial void @try(@string n, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(n, "panic", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static reflect.Type typ<T, Tᴺ>() { return reflect.TypeFor<Tᴺ>(); }
internal static /*<-*/channel<nint> none() { return default; }
internal static void recv(/*<-*/channel<nint> c) { }

internal partial struct main_type /*dyn*/ {
    public slice</*<-*/channel<nint>> X;
}

internal static partial void main() {
    var c = new channel<nint>(4);
    c.ᐸꟷ(1);
    c.ᐸꟷ(2);
    ref var r = ref heap(/*<-*/channel<nint>.RecvOnly, out var Ꮡr);

    r = c.AsRecvOnly();
    channel/*<-*/<nint> s = c.AsSendOnly();
    fmt.Println("== types");
    foreach (var (_, v) in range(new any[]{r.AsRecvOnly(), s.AsSendOnly(), c, global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([r]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>)), global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([s]), typeof(slice<global::go.golib.SendChanᴅ<nint>>)), slice<channel<nint>>([c]), global::go.golib.DeclaredType.Of(array</*<-*/channel<nint>>([r]), typeof(array<global::go.golib.RecvChanᴅ<nint>>)), global::go.golib.DeclaredType.Of(new map<@string, /*<-*/channel<nint>>{["a"] = r}, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>)), global::go.golib.DeclaredType.Of(new map</*<-*/channel<nint>, nint>{[r] = 1}, typeof(map<global::go.golib.RecvChanᴅ<nint>, nint>)),
        global::go.golib.DeclaredType.Of(Ꮡr, typeof(ж<global::go.golib.RecvChanᴅ<nint>>)), global::go.golib.DeclaredType.Of(slice<ж</*<-*/channel<nint>>>([Ꮡr]), typeof(slice<ж<global::go.golib.RecvChanᴅ<nint>>>)), global::go.golib.DeclaredType.Of(slice<slice</*<-*/channel<nint>>>([[r]]), typeof(slice<slice<global::go.golib.RecvChanᴅ<nint>>>)), global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>([GoFunc("main.func1")] (/*<-*/channel<nint> _Δp0) => {
    }, typeof(Action<global::go.golib.RecvChanᴅ<nint>>)), global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>>>([GoFunc("main.func2")] /*<-*/channel<nint> () => Ꮡr.ValueSlot, typeof(Func<global::go.golib.RecvChanᴅ<nint>>)), global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(recv, typeof(Action<global::go.golib.RecvChanᴅ<nint>>)), new S(), new Named(new /*<-*/channel<nint>[]{r}.slice()), slice<NC>([r]), new main_type(),
        new channel</*<-*/channel<nint>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null)), new channel/*<-*/</*<-*/channel<nint>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Send, GoChanDir.Recv }, null)), global::go.golib.DeclaredType.Of(slice<Action</*<-*/channel<nint>>>([]), typeof(slice<Action<global::go.golib.RecvChanᴅ<nint>>>)), global::go.golib.DeclaredType.Of(new map<@string, slice<channel/*<-*/<nint>>>{}, typeof(map<@string, slice<global::go.golib.SendChanᴅ<nint>>>))}.slice())) {
        fmt.Printf("%T | %v\n"u8, v, reflect.TypeOf(v));
    }
    fmt.Println("== TypeFor");
    fmt.Println(typ<slice</*<-*/channel<nint>>, slice<global::go.golib.RecvChanᴅ<nint>>>(), typ<map<@string, channel/*<-*/<nint>>, map<@string, global::go.golib.SendChanᴅ<nint>>>(), typ<ж<slice</*<-*/channel<nint>>>, ж<slice<global::go.golib.RecvChanᴅ<nint>>>>(), typ<Actionꓸꓸꓸ</*<-*/channel<nint>>, Actionꓸꓸꓸ<global::go.golib.RecvChanᴅ<nint>>>());
    var st = reflect.TypeOf(new S());
    foreach (var i in range(st.NumField())) {
        var f = st.Field(i);
        fmt.Println(f.Name, f.Type, f.Type.Kind());
    }
    fmt.Println(st.Field(0).Type.Elem().ChanDir(), st.Field(1).Type.Elem().ChanDir(), st.Field(4).Type.Elem().Elem());
    fmt.Println("== equal");
    var (a, b, d) = (reflect.TypeOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), reflect.TypeOf(slice<channel<nint>>([])), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([]), typeof(slice<global::go.golib.SendChanᴅ<nint>>))));
    fmt.Println(b != nil, AreEqual(a, d), AreEqual(a, typ<slice</*<-*/channel<nint>>, slice<global::go.golib.RecvChanᴅ<nint>>>()), a.AssignableTo(d), a.ConvertibleTo(d), a.Elem().AssignableTo(b.Elem()), b.Elem().AssignableTo(a.Elem()));
    fmt.Println(reflect.SliceOf(reflect.TypeOf(r.AsRecvOnly())), AreEqual(reflect.SliceOf(reflect.TypeOf(r.AsRecvOnly())), a), reflect.MapOf(reflect.TypeOf(""), reflect.TypeOf(s.AsSendOnly())), reflect.ArrayOf(2, a.Elem()));
    fmt.Println("== any");
    any x = global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([r]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>));
    var (_, ok1) = x.AsGoType(typeof(slice<global::go.golib.RecvChanᴅ<nint>>))._<slice</*<-*/channel<nint>>>(ᐧ);
    var (_, ok2) = x._<slice<channel<nint>>>(ᐧ);
    var (_, ok3) = x.AsGoType(typeof(slice<global::go.golib.SendChanᴅ<nint>>))._<slice<channel/*<-*/<nint>>>(ᐧ);
    fmt.Println(ok1, ok2, ok3);
    switch (x.type()) {
    case slice<channel<nint>>: {
        fmt.Println("both");
        break;
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(slice<global::go.golib.SendChanᴅ<nint>>))._<slice<channel/*<-*/<nint>>>(out var _): {
        fmt.Println("send");
        break;
    }
    case {} ᴛ0 when ᴛ0.AsGoType(typeof(slice<global::go.golib.RecvChanᴅ<nint>>))._<slice</*<-*/channel<nint>>>(out var _): {
        fmt.Println("recv");
        break;
    }}

    any y = global::go.golib.DeclaredType.Of(new map<@string, /*<-*/channel<nint>>{["k"] = r}, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>));
    (_, ok1) = y.AsGoType(typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>))._<map<@string, /*<-*/channel<nint>>>(ᐧ);
    (_, ok2) = y._<map<@string, channel<nint>>>(ᐧ);
    fmt.Println(ok1, ok2);
    fmt.Println(AreEqual(((any)global::go.golib.DeclaredType.Of(array</*<-*/channel<nint>>([r]), typeof(array<global::go.golib.RecvChanᴅ<nint>>))), ((any)global::go.golib.DeclaredType.Of(array</*<-*/channel<nint>>([r]), typeof(array<global::go.golib.RecvChanᴅ<nint>>)))));
    fmt.Println("== read");
    var mv = reflect.ValueOf(global::go.golib.DeclaredType.Of(new map<@string, /*<-*/channel<nint>>{["a"] = r}, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>)));
    ref var e = ref heap<reflect.Value>(mv.MapIndex(reflect.ValueOf("a")), out var Ꮡe);
    var evalᴛ1 = e.Type();
    var evalᴛ2 = reflect.TypeOf(c);
    fmt.Println(evalᴛ1, e.CanConvert(evalᴛ2), e.Type().ChanDir());
    e = reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([r]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).Index(0);
    fmt.Println(e.Type());
    var eʗ1 = e;
    @try("send", [GoFunc("main.func3")] () => {
        var evalᴛ3 = reflect.ValueOf((nint)3);
        eʗ1.Send(evalᴛ3);
        fmt.Println("sent");
    });
    fmt.Println(reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>>>([GoFunc("main.func4")] /*<-*/channel<nint> () => Ꮡr.ValueSlot, typeof(Func<global::go.golib.RecvChanᴅ<nint>>))).Call(default)[0].Type());
    fmt.Println("== write");
    var m2 = new map<@string, /*<-*/channel<nint>>{};
    var m2ʗ1 = m2;
    var sʗ1 = s;
    @try("setmap", [GoFunc("main.func5")] () => {
        reflect.ValueOf(global::go.golib.DeclaredType.Of(m2ʗ1, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>))).SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(sʗ1.AsSendOnly()));
        fmt.Println("stored");
    });
    var sʗ2 = s;
    @try("append", [GoFunc("main.func6")] () => {
        reflect.Append(reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), reflect.ValueOf(sʗ2.AsSendOnly()));
        fmt.Println("stored");
    });
    var cʗ1 = c;
    @try("append both", [GoFunc("main.func7")] () => {
        fmt.Println(reflect.Append(reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), reflect.ValueOf(cʗ1)).Index(0).Type());
    });
    var sʗ3 = s;
    @try("index", [GoFunc("main.func8")] () => {
        var q = slice</*<-*/channel<nint>>([default]);
        reflect.ValueOf(global::go.golib.DeclaredType.Of(q, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).Index(0).Set(reflect.ValueOf(sʗ3.AsSendOnly()));
        fmt.Println("stored");
    });
    var sʗ4 = s;
    @try("call", [GoFunc("main.func9")] () => {
        reflect.ValueOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>([GoFunc("main.func9.1")] (/*<-*/channel<nint> _Δp0) => {
        }, typeof(Action<global::go.golib.RecvChanᴅ<nint>>))).Call(slice<reflect.Value>([reflect.ValueOf(sʗ4.AsSendOnly())]));
        fmt.Println("called");
    });
    @try("makefunc", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => {

        var f = reflect.MakeFunc(reflect.TypeOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>>>([GoFunc("main.func10.1")] /*<-*/channel<nint> () => default, typeof(Func<global::go.golib.RecvChanᴅ<nint>>))), [GoFunc("main.func10.2")] (slice<reflect.Value> _Δp0) => slice<reflect.Value>([reflect.ValueOf(Ꮡr.ValueSlot.AsRecvOnly())]));
        fmt.Println(f.Interface().AsGoType(typeof(Func<global::go.golib.RecvChanᴅ<nint>>))._ᶠ<Func</*<-*/channel<nint>>>()() == Ꮡr.ValueSlot);
    });
    fmt.Println("== nil");
    fmt.Println(reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([default]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).Index(0).Type(), reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>>>(none, typeof(Func<global::go.golib.RecvChanᴅ<nint>>))).Call(default)[0].Type());
    fmt.Println("== a package's switch and defined types");
    fmt.Println(lib.Kind(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([r]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), lib.Kind(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([s]), typeof(slice<global::go.golib.SendChanᴅ<nint>>))), lib.Kind(slice<channel<nint>>([c])), lib.Kind(new lib.Done(new /*<-*/channel<nint>[]{r}.slice())), lib.Kind(global::go.golib.DeclaredType.Of(new map<@string, /*<-*/channel<nint>>{}, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>))));
    fmt.Println(reflect.TypeOf(new lib.Done(new /*<-*/channel<nint>[]{}.slice())).Elem(), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).AssignableTo(reflect.TypeOf(new lib.Done(new /*<-*/channel<nint>[]{}.slice()))), reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([]), typeof(slice<global::go.golib.SendChanᴅ<nint>>))).AssignableTo(reflect.TypeOf(new lib.Done(new /*<-*/channel<nint>[]{}.slice()))));
    ref var vr = ref heap<reflect.Value>(out var Ꮡvr);
    vr = reflect.ValueOf(r.AsRecvOnly());
    ref var vs = ref heap<reflect.Value>(out var Ꮡvs);
    vs = reflect.ValueOf(s.AsSendOnly());
    fmt.Println("== variadic");
    ref var sum = ref heap<reflect.Value>(reflect.ValueOf(global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ<nint, /*<-*/channel<nint>, nint>>([GoFunc("main.func11")] nint (nint n, params variadic</*<-*/channel<nint>> csʗp) => {
        var cs = csʗp.sslice();
        return n + len(cs);
    }, typeof(Funcꓸꓸꓸ<nint, global::go.golib.RecvChanᴅ<nint>, nint>))), out var Ꮡsum);
    var evalᴛ4 = reflect.ValueOf((nint)1);
    var evalᴛ5 = reflect.ValueOf(r.AsRecvOnly());
    var evalᴛ6 = reflect.ValueOf(c);
    var evalᴛ7 = sum.Call(slice<reflect.Value>([evalᴛ4, evalᴛ5, evalᴛ6]));
    var evalᴛ8 = sum.Type();
    fmt.Println(evalᴛ7[0], evalᴛ8);
    fmt.Println(sum.CallSlice(slice<reflect.Value>([reflect.ValueOf((nint)1), reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([r]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>)))]))[0]);
    var sʗ5 = s;
    var sumʗ1 = sum;
    @try("variadic", [GoFunc("main.func12")] () => {
        sumʗ1.Call(slice<reflect.Value>([reflect.ValueOf((nint)1), reflect.ValueOf(sʗ5.AsSendOnly())]));
    });
    var cʗ2 = c;
    var sumʗ2 = sum;
    @try("slice", [GoFunc("main.func13")] () => {
        sumʗ2.CallSlice(slice<reflect.Value>([reflect.ValueOf((nint)1), reflect.ValueOf(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([cʗ2.AsSendOnly()]), typeof(slice<global::go.golib.SendChanᴅ<nint>>)))]));
    });
    fmt.Println("== slots");
    ref var mk = ref heap<reflect.Value>(reflect.ValueOf(global::go.golib.DeclaredType.Of(new map</*<-*/channel<nint>, channel/*<-*/<nint>>{}, typeof(map<global::go.golib.RecvChanᴅ<nint>, global::go.golib.SendChanᴅ<nint>>))), out var Ꮡmk);
    mk.SetMapIndex(vr, vs);
    mk.SetMapIndex(vr, reflect.ValueOf(c));
    fmt.Println(mk.Len(), mk.MapIndex(vr).Type(), mk.MapIndex(vr).Pointer() == vs.Pointer(), mk.MapKeys()[0].Type());
    mk.SetMapIndex(vr, new reflect.Value());
    fmt.Println(mk.Len());
    var mkʗ1 = mk;
    var vsʗ1 = vs;
    @try("key", [GoFunc("main.func14")] () => {
        mkʗ1.SetMapIndex(vsʗ1, vsʗ1);
        fmt.Println("stored");
    });
    var mkʗ2 = mk;
    var vsʗ2 = vs;
    @try("key get", [GoFunc("main.func15")] () => {
        fmt.Println(mkʗ2.MapIndex(vsʗ2));
    });
    var mkʗ3 = mk;
    var vrʗ1 = vr;
    @try("elem", [GoFunc("main.func16")] () => {
        mkʗ3.SetMapIndex(vrʗ1, vrʗ1);
    });
    var cc = new channel</*<-*/channel<nint>>(4, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    reflect.ValueOf(cc.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).Send(vr);
    reflect.ValueOf(cc.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).Send(reflect.ValueOf(c));
    var ccʗ1 = cc;
    var vsʗ3 = vs;
    @try("send", [GoFunc("main.func17")] () => {
        reflect.ValueOf(ccʗ1.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).Send(vsʗ3);
    });
    var (got, _) = reflect.ValueOf(cc.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).Recv();
    fmt.Println(got.Type(), len(cc));
    var noneΔ1 = new channel</*<-*/channel<nint>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    close(noneΔ1);
    (got, _) = reflect.ValueOf(noneΔ1.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).Recv();
    var (_, sel, _) = reflect.Select(slice<reflect.SelectCase>([new(Dir: reflect.SelectRecv, Chan: reflect.ValueOf(noneΔ1.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))))]));
    fmt.Println(got.Type(), got.IsNil(), sel.Type());
    var ccʗ2 = cc;
    var vsʗ4 = vs;
    @try("select", [GoFunc("main.func18")] () => {
        reflect.Select(slice<reflect.SelectCase>([new(Dir: reflect.SelectSend, Chan: reflect.ValueOf(ccʗ2.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))), Send: vsʗ4)]));
    });
    reflect.Select(slice<reflect.SelectCase>([new(Dir: reflect.SelectSend, Chan: reflect.ValueOf(cc.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))), Send: vr)]));
    fmt.Println(len(cc), reflect.AppendSlice(reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([r]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([r]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>)))).Len());
    var cʗ3 = c;
    @try("append slice", [GoFunc("main.func19")] () => {
        reflect.AppendSlice(reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([Ꮡr.ValueSlot]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), reflect.ValueOf(global::go.golib.DeclaredType.Of(slice<channel/*<-*/<nint>>([cʗ3.AsSendOnly()]), typeof(slice<global::go.golib.SendChanᴅ<nint>>))));
    });
    fmt.Println(reflect.Copy(reflect.ValueOf(global::go.golib.DeclaredType.Of(new slice</*<-*/channel<nint>>(2), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([r]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>)))));
    fmt.Println("== defined types");
    defined();
    fmt.Println("== plain channels");
    plain();
    fmt.Println("== pointers and funcs");
    pointers();
    fmt.Println("== type arguments");
    typefor.Run();
    fmt.Println("== foreign");
    foreign();
}

} // end main_package
