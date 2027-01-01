namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using lib = ChannelDirectionInTypes.lib_package;
using ChannelDirectionInTypes;
using encoding;

partial class main_package {

partial struct hub {
    public channel<lib.Msg> C; /*`json:"-"`*/
    public /*<-*/channel<lib.Msg> R = /*<-*/channel<lib.Msg>.RecvOnly; /*`json:"-"`*/
    public channel/*<-*/<lib.Msg> S = channel/*<-*/<lib.Msg>.SendOnly; /*`json:"-"`*/
    public any V;
    public nint N;
}

internal static void @is(@string name, any v) {
    var (_, b) = v._ᶜʰ<channel<lib.Msg>>(ᐧ, GoChanDir.Both);
    var (_, r) = v._ᶜʰ</*<-*/channel<lib.Msg>>(ᐧ, GoChanDir.Recv);
    var (_, s) = v._ᶜʰ<channel/*<-*/<lib.Msg>>(ᐧ, GoChanDir.Send);
    @string k = "none";
    switch (v.type()) {
    case channel/*<-*/<lib.Msg> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Send): {
        k = "send";
        break;
    }
    case /*<-*/channel<lib.Msg> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Recv): {
        k = "recv";
        break;
    }
    case channel<lib.Msg> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Both): {
        k = "both";
        break;
    }}

    var (o, ok) = lib.Is(v);
    fmt.Printf("%-22s %t %t %t %s %s %s %T\n"u8, name, b, r, s, k, o, ok, v);
}

internal static (channel<lib.Msg>, /*<-*/channel<lib.Msg>, channel/*<-*/<lib.Msg>) threeOf() {
    var c = new channel<lib.Msg>(0);
    return (c, c.AsRecvOnly(), c.AsSendOnly());
}

internal static (channel<T>, /*<-*/channel<T>, channel/*<-*/<T>) of<T>() {
    var c = new channel<T>(0);
    return (c, c.AsRecvOnly(), c.AsSendOnly());
}

internal static any anyOf<T>(T v) {
    v = v.ΔCopy();

    return (v).OrTypedNilOf();
}

internal static T pass<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static partial void plain() {
    var c = new channel<lib.Msg>(0);
    ref var r = ref heap(/*<-*/channel<lib.Msg>.RecvOnly, out var Ꮡr);

    r = c.AsRecvOnly();
    channel/*<-*/<lib.Msg> s = c.AsSendOnly();
    @is("local both", c);
    @is("local recv", r.AsRecvOnly());
    @is("local send", s.AsSendOnly());
    var (a, b, d) = threeOf();
    @is("result both", a);
    @is("result recv", b.AsRecvOnly());
    @is("result send", d.AsSendOnly());
    (a, b, d) = lib.Three();
    @is("lib both", a);
    @is("lib recv", b.AsRecvOnly());
    @is("lib send", d.AsSendOnly());
    @is("lib make both", lib.MakeBoth());
    @is("lib make recv", (lib.MakeRecv()).AsRecvOnly());
    @is("lib make send", (lib.MakeSend()).AsSendOnly());
    @is("lib var", lib.Both);
    foreach (var (i, vΔ1) in range(lib.Anys())) {
        @is(fmt.Sprint("lib any ", i), vΔ1);
    }
    (a, b, d) = lib.Of<lib.Msg>();
    @is("lib generic both", a);
    @is("lib generic recv", b.AsRecvOnly());
    @is("lib generic send", d.AsSendOnly());
    foreach (var (i, vΔ2) in range(lib.AnyOf<lib.Msg>())) {
        @is(fmt.Sprint("lib generic any ", i), vΔ2);
    }
    (a, b, d) = of<lib.Msg>();
    @is("generic both", a);
    @is("generic recv", b.AsRecvOnly());
    @is("generic send", d.AsSendOnly());
    @is("generic to any both", anyOf(c));
    @is("generic to any recv", anyOf(r));
    @is("generic to any send", anyOf(s));
    @is("generic lib recv", anyOf(lib.MakeRecv()));
    @is("generic pass", (pass(lib.MakeSend())).AsSendOnly());
    var h = lib.NewHub();
    @is("field both", h.C);
    @is("field recv", h.R.AsRecvOnly());
    @is("field send", h.S.AsSendOnly());
    var hv = reflect.ValueOf(h.OrTypedNil()).Elem();
    foreach (var i in range(3)) {
        @is("reflect field "u8 + hv.Type().Field(i).Name, hv.Field(i).Interface());
    }
    foreach (var (_, dir) in range(slice<reflect.ChanDir>([reflect.BothDir, reflect.RecvDir, reflect.SendDir]))) {
        var t = reflect.ChanOf(dir, reflect.TypeOf(new lib.Msg()));
        if (dir == reflect.BothDir) {
            @is("reflect.MakeChan", reflect.MakeChan(t, 1).Interface());
        }
        @is("reflect convert "u8 + dir.String(), reflect.ValueOf(c).Convert(t).Interface());
        @is("reflect zero "u8 + dir.String(), reflect.Zero(t).Interface());
        var p = reflect.New(t);
        p.Elem().Set(reflect.ValueOf(c));
        @is("reflect new "u8 + dir.String(), p.Elem().Interface());
    }
    @is("reflect MakeChan type", reflect.MakeChan(reflect.TypeOf(c), 0).Interface());
    @is("reflect call", reflect.ValueOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<lib.Msg>>>(lib.MakeRecv, typeof(Func<global::go.golib.RecvChanᴅ<lib.Msg>>))).Call(default)[0].Interface());
    var @out = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<(channel<lib.Msg>, /*<-*/channel<lib.Msg>, channel/*<-*/<lib.Msg>)>>(lib.Three, typeof(Func<(channel<lib.Msg>, global::go.golib.RecvChanᴅ<lib.Msg>, global::go.golib.SendChanᴅ<lib.Msg>)>))).Call(default);
    foreach (var i in range(len(@out))) {
        @is(fmt.Sprint("reflect call ", i), @out[i].Interface());
    }
    ref var j = ref heap<hub>(new hub(C: c, R: c.AsRecvOnly(), S: c.AsSendOnly(), V: r.AsRecvOnly()), out var Ꮡj);
    var err = json.Unmarshal(slice<byte>(@"{""N"":3}"u8), Ꮡj); if (err != nil) {
        fmt.Println(err);
    }
    @is("json both", j.C);
    @is("json recv", j.R.AsRecvOnly());
    @is("json send", j.S.AsSendOnly());
    @is("json any", j.V);
    foreach (var (i, vΔ3) in range(slice<any>([(lib.MakeRecv()).AsRecvOnly(), (lib.MakeSend()).AsSendOnly(), lib.MakeBoth()]))) {
        @is(fmt.Sprint("element ", i), vΔ3);
    }
    var m = new map<@string, /*<-*/channel<lib.Msg>>{["a"] = c.AsRecvOnly()};
    @is("map value", (m["a"]).AsRecvOnly());
    @is("map miss", (m["b"]).AsRecvOnly());
    var rs = slice</*<-*/channel<lib.Msg>>([lib.MakeBoth().AsRecvOnly(), default]);
    @is("slice elem", (rs[0]).AsRecvOnly());
    @is("slice nil", (rs[1]).AsRecvOnly());
    var cc = new channel</*<-*/channel<lib.Msg>>(1, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    cc.ᐸꟷ(c.AsRecvOnly());
    @is("received", (ᐸꟷ(cc)).AsRecvOnly());
    @is("deref", Ꮡr.ValueSlot.AsRecvOnly());
    @is("nil both", (channel<lib.Msg>)(default));
    @is("nil recv", /*<-*/channel<lib.Msg>.RecvOnly);
    [GoFunc("plain.func1")] any f() => (lib.MakeRecv()).AsRecvOnly();
    @is("returned as any", f());
    [GoFunc("plain.func2")] (any, error) g() => ((lib.MakeSend()).AsSendOnly(), default);
    var (v, _) = g();
    @is("returned of two", v);
    @is("method value", (h.Recv()).AsRecvOnly());
    var (x, y) = (lib.MakeRecv(), (any)(lib.MakeSend()).AsSendOnly());
    @is("define", x.AsRecvOnly());
    @is("define any", y);
    any z = default;
    (z, _) = ((lib.MakeRecv()).AsRecvOnly(), 1);
    @is("assign", z);
}

} // end main_package
