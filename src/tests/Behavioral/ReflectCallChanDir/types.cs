namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct SendOnly /*chan<- nint*/;

partial struct RecvOnly /*<-chan nint*/;

partial struct TwoWay /*chan nint*/;

partial struct holder {
    public channel<nint> B;
    public channel/*<-*/<nint> S = channel/*<-*/<nint>.SendOnly;
    public /*<-*/channel<nint> R = /*<-*/channel<nint>.RecvOnly;
}

internal static @string fs(channel/*<-*/<nint> c) { return fmt.Sprintf("%T"u8, c.AsSendOnly()); }
internal static @string fr(/*<-*/channel<nint> c) { return fmt.Sprintf("%T"u8, c.AsRecvOnly()); }
internal static /*<-*/channel<nint> ret(channel<nint> c) { return c.AsRecvOnly(); }

internal partial struct types_vals /*dyn*/ {
    internal @string n;
    internal reflect.Value v;
    internal @string dir;
}

internal static partial void types() {
    var c = new channel<nint>(1);
    var h = new holder(c, c.AsSendOnly(), c.AsRecvOnly());
    var (st, rt, bt) = (reflect.TypeOf(global::go.golib.DeclaredType.Of(ж<channel/*<-*/<nint>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Send)), typeof(ж<global::go.golib.SendChanᴅ<nint>>))).Elem(), reflect.TypeOf(global::go.golib.DeclaredType.Of(ж</*<-*/channel<nint>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Recv)), typeof(ж<global::go.golib.RecvChanᴅ<nint>>))).Elem(), reflect.TypeOf((ж<channel<nint>>)nil).Elem());
    fmt.Println(st, rt, bt, st.ChanDir(), rt.ChanDir(), AreEqual(st, rt), AreEqual(st, bt), reflect.TypeOf(ж<channel/*<-*/<nint>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Send))).Elem(), reflect.TypeOf(global::go.golib.DeclaredType.Of(Ꮡ(/*<-*/channel<nint>.RecvOnly), typeof(ж<global::go.golib.RecvChanᴅ<nint>>))));
    var rc = new channel</*<-*/channel<nint>>(2, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    rc.ᐸꟷ(c.AsRecvOnly());
    var (got, _) = reflect.ValueOf(rc.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))).Recv();
    var vals = slice<types_vals>([
        new("chan", reflect.ValueOf(c), "b"), new("send", reflect.ValueOf(c.AsSendOnly()), "s"), new("recv", reflect.ValueOf(c.AsRecvOnly()), "r"),
        new("field B", reflect.ValueOf(h).Field(0), "b"), new("field S", reflect.ValueOf(h).Field(1), "s"), new("field R", reflect.ValueOf(h).Field(2), "r"),
        new("map S", reflect.ValueOf(global::go.golib.DeclaredType.Of(new map<nint, channel/*<-*/<nint>>{[1] = c.AsSendOnly()}, typeof(map<nint, global::go.golib.SendChanᴅ<nint>>))).MapIndex(reflect.ValueOf((nint)1)), "s"), new("elem R", reflect.ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([c.AsRecvOnly()]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))).Index(0), "r"),
        new("Recv R", got, "r"), new("SendOnly", reflect.ValueOf((SendOnly)c), "s"), new("RecvOnly", reflect.ValueOf((RecvOnly)c), "r"), new("TwoWay", reflect.ValueOf((TwoWay)c), "b"),
        new("nil S", reflect.ValueOf(channel/*<-*/<nint>.SendOnly), "s"), new("nil R", reflect.ValueOf(/*<-*/channel<nint>.RecvOnly), "r"),
        new("made S", reflect.ValueOf(c).Convert(reflect.TypeOf(c.AsSendOnly())), "s"), new("Call R", reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<channel<nint>, /*<-*/channel<nint>>>(ret, typeof(Func<channel<nint>, global::go.golib.RecvChanᴅ<nint>>))).Call(slice<reflect.Value>([reflect.ValueOf(c)]))[0], "r")
    ]);
    var ptr = new map<@string, reflect.Type>{["s"] = st, ["r"] = rt};
    var val = new map<@string, reflect.Type>{["s"] = reflect.TypeOf(c.AsSendOnly()), ["r"] = reflect.TypeOf(c.AsRecvOnly())};
    foreach (var (_, vᴛ1) in range(vals)) {
        ref var x = ref heap(new types_vals(), out var Ꮡx);
        x = vᴛ1;

        foreach (var (_, dΔ1) in range(slice<@string>(["s", "r"]))) {
            if (x.dir != "b"u8 && x.dir != dΔ1) {
                continue;
            }
            foreach (var (k, ts) in range(slice<map<@string, reflect.Type>>([ptr, val]))) {
                var t = ts[dΔ1];
                @string n = fmt.Sprint(x.n, "->", dΔ1, k, ":");
                var tʗ1 = t;
                var xʗ1 = x;
                @try("New "u8 + n, [GoFunc("types.func1")] () => {
                    var pΔ1 = reflect.New(tʗ1);
                    pΔ1.Elem().Set(xʗ1.v);
                    return fmt.Sprint(pΔ1.Elem().Cap(), pΔ1.Elem().Type(), pΔ1.Type());
                });
                var tʗ2 = t;
                var xʗ2 = x;
                @try("New Interface "u8 + n, [GoFunc("types.func2")] () => {
                    var pΔ2 = reflect.New(tʗ2);
                    pΔ2.Elem().Set(xʗ2.v);
                    return fmt.Sprintf("%T"u8, pΔ2.Elem().Interface());
                });
                var tʗ3 = t;
                var xʗ3 = x;
                @try("Convert "u8 + n, [GoFunc("types.func3")] () => {
                    var w = xʗ3.v.Convert(tʗ3);
                    if (dΔ1 == "s"u8) {
                        return cap(w.Interface()._ᶜʰ<channel/*<-*/<nint>>(GoChanDir.Send));
                    }
                    return cap(w.Interface()._ᶜʰ</*<-*/channel<nint>>(GoChanDir.Recv));
                });
                var tʗ4 = t;
                var xʗ4 = x;
                @try("ConvertibleTo "u8 + n, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("types.func4")] () => fmt.Sprint(xʗ4.v.Type().ConvertibleTo(tʗ4), xʗ4.v.Type().AssignableTo(tʗ4), xʗ4.v.CanConvert(tʗ4)));
                var tʗ5 = t;
                @try("Zero "u8 + n, [GoFunc("types.func5")] () => reflect.Zero(tʗ5).Type());
            }
            ref var f = ref heap<any>(((any)global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>, @string>>(fs, typeof(Func<global::go.golib.SendChanᴅ<nint>, @string>))), out var Ꮡf);
            if (dΔ1 == "r"u8) {
                f = global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>, @string>>(fr, typeof(Func<global::go.golib.RecvChanᴅ<nint>, @string>));
            }
            var body = [GoFunc("types.func6")] (slice<reflect.Value> args) => {
                var a = args[0];
                if (dΔ1 == "s"u8) {
                    return slice<reflect.Value>([reflect.ValueOf(fmt.Sprint(a.Type(), cap(a.Interface()._ᶜʰ<channel/*<-*/<nint>>(GoChanDir.Send))))]);
                }
                return slice<reflect.Value>([reflect.ValueOf(fmt.Sprint(a.Type(), cap(a.Interface()._ᶜʰ</*<-*/channel<nint>>(GoChanDir.Recv))))]);
            };
            var bodyʗ1 = body;
            var xʗ5 = x;
            @try("MakeFunc "u8 + x.n + "->"u8 + dΔ1 + ":"u8, [GoFunc("types.func7")] () => reflect.MakeFunc(reflect.TypeOf(Ꮡf.ValueSlot), bodyʗ1).Call([xʗ5.v])[0]);
        }
    }
    var g = reflect.MakeFunc(reflect.TypeOf(global::go.golib.DeclaredType.Of<Func<channel/*<-*/<nint>, @string>>(fs, typeof(Func<global::go.golib.SendChanᴅ<nint>, @string>))), [GoFunc("types.func8")] (slice<reflect.Value> a) => slice<reflect.Value>([reflect.ValueOf(fmt.Sprintf("%T %v"u8, a[0].Interface(), a[0].Type()))])).Interface().AsGoType(typeof(Func<global::go.golib.SendChanᴅ<nint>, @string>))._ᶠ<Func<channel/*<-*/<nint>, @string>>();
    fmt.Println(g(c.AsSendOnly()), g(default));

    var r = new channel<nint>(2);
    ref var p = ref heap</*<-*/channel<nint>>(r.AsRecvOnly(), out var Ꮡp);
    var d = new deep(R: r.AsRecvOnly(), W: r.AsSendOnly(), B: r, Rs: [r.AsRecvOnly(), default], Ws: [r.AsSendOnly()], A: array</*<-*/channel<nint>>([r.AsRecvOnly()]), M: new map<@string, channel/*<-*/<nint>>{["a"] = r.AsSendOnly()},
        MR: new map<@string, /*<-*/channel<nint>>{["b"] = r.AsRecvOnly()}, P: Ꮡp, F: fr, I: r.AsRecvOnly());
    var e = clone(reflect.ValueOf(d.ΔClone())).Interface()._<deep>();
    r.ᐸꟷ(7);
    fmt.Println(cap(e.R), cap(e.W), cap(e.B), len(e.Rs), cap(e.Rs[0]), e.Rs[1] == nil, cap(e.Ws[0]), cap(e.A[0]), cap(e.M["a"]), cap(e.MR["b"]));
    fmt.Println(e.P != d.P, e.P.ValueSlot == d.P.ValueSlot, ᐸꟷ(e.Rs[0]), e.F(r.AsRecvOnly()), AreEqual(e.I, d.I), fmt.Sprintf("%T %T %T"u8, e.R.AsRecvOnly(), e.W.AsSendOnly(), e.I));
}

partial struct deep {
    public /*<-*/channel<nint> R = /*<-*/channel<nint>.RecvOnly;
    public channel/*<-*/<nint> W = channel/*<-*/<nint>.SendOnly;
    public channel<nint> B;
    public slice</*<-*/channel<nint>> Rs;
    public slice<channel/*<-*/<nint>> Ws;
    public array</*<-*/channel<nint>> A = new(1);
    public map<@string, channel/*<-*/<nint>> M;
    public map<@string, /*<-*/channel<nint>> MR;
    public ж</*<-*/channel<nint>> P;
    public Func</*<-*/channel<nint>, @string> F;
    public any I;
}

internal static partial reflect.Value clone(reflect.Value v) {
    switch (v.Kind()) {
    case var ᴛ when ᴛ == reflect.Slice: {
        var @out = reflect.MakeSlice(v.Type(), v.Len(), v.Len());
        foreach (var i in range(v.Len())) {
            @out.Index(i).Set(clone(v.Index(i)));
        }
        return @out;
    }
    case var ᴛ when ᴛ == reflect.Array: {
        var @out = reflect.New(v.Type()).Elem();
        foreach (var i in range(v.Len())) {
            @out.Index(i).Set(clone(v.Index(i)));
        }
        return @out;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        var @out = reflect.MakeMapWithSize(v.Type(), v.Len());
        for (var it = v.MapRange(); it.Next(); ) {
            @out.SetMapIndex(it.Key(), clone(it.Value()));
        }
        return @out;
    }
    case var ᴛ when ᴛ == reflect.Pointer: {
        var @out = reflect.New(v.Type().Elem());
        @out.Elem().Set(clone(v.Elem()));
        return @out;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        var @out = reflect.New(v.Type()).Elem();
        foreach (var i in range(v.NumField())) {
            @out.Field(i).Set(clone(v.Field(i)));
        }
        return @out;
    }
    default: {
        var @out = reflect.New(v.Type()).Elem();
        @out.Set(v);
        return @out;
    }}

}

} // end main_package
