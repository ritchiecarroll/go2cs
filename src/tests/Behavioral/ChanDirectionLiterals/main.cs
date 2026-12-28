namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct h {
    public /*<-*/channel<nint> R = /*<-*/channel<nint>.RecvOnly;
}

partial struct hs {
    public channel/*<-*/<nint> S = channel/*<-*/<nint>.SendOnly;
}

partial struct C /*chan nint*/;

internal static partial @string recvDir(/*<-*/channel<nint> r) { return reflect.TypeOf(r.AsRecvOnly()).String(); }

internal static void main() {
    var ch = new channel<nint>(1);

    ref var v = ref heap<h>(new h(R: ch.AsRecvOnly()), out var Ꮡv);
    var w = new hs(ch.AsSendOnly());
    var p = Ꮡ(new h(R: ch.AsRecvOnly()));
    var m = new map<@string, /*<-*/channel<nint>>{["a"] = ch.AsRecvOnly()};
    var s = slice<channel/*<-*/<nint>>([ch.AsSendOnly()]);
    var a = array</*<-*/channel<nint>>([ch.AsRecvOnly()]);
    var cc = new channel</*<-*/channel<nint>>(1, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    cc.ᐸꟷ(ch.AsRecvOnly());
    var got = ᐸꟷ(cc);

    fmt.Println(reflect.ValueOf(v).Field(0).Type());
    fmt.Println(reflect.ValueOf(w).Field(0).Type());
    fmt.Println(reflect.ValueOf(p.Value).Field(0).Type());
    fmt.Println(reflect.ValueOf((m["a"]).AsRecvOnly()).Type());
    fmt.Println(reflect.ValueOf((s[0]).AsSendOnly()).Type());
    fmt.Println(reflect.ValueOf((a[0]).AsRecvOnly()).Type());
    fmt.Println(reflect.ValueOf(got.AsRecvOnly()).Type());

    ref var dst = ref heap<channel<nint>>(out var Ꮡdst);
    var vʗ1 = v;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("set field into bidi panics:", recover() != nil);
        }, ref ᒐ);
        reflect.ValueOf(Ꮡdst).Elem().Set(reflect.ValueOf(vʗ1).Field(0));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    ref var rdst = ref heap(/*<-*/channel<nint>.RecvOnly, out var Ꮡrdst);
    reflect.ValueOf(global::go.golib.DeclaredType.Of(Ꮡrdst, typeof(ж<global::go.golib.RecvChanᴅ<nint>>))).Elem().Set(reflect.ValueOf(v.R.AsRecvOnly()));
    fmt.Println("set into directional local:", rdst == v.R, reflect.TypeOf(rdst.AsRecvOnly()));

    var dc = (C)ch;
    /*<-*/channel<nint> dr = ((channel<nint>)(dc)).AsRecvOnly();
    fmt.Println(reflect.TypeOf(((channel<nint>)(dc)).AsRecvOnly()), reflect.TypeOf(((channel<nint>)(dc)).AsSendOnly()), reflect.TypeOf(dr.AsRecvOnly()));
    fmt.Println(recvDir(((channel<nint>)(dc)).AsRecvOnly()), reflect.TypeOf((any)(new h(R: ((channel<nint>)(dc)).AsRecvOnly()).R).AsRecvOnly()), reflect.TypeOf((slice</*<-*/channel<nint>>([((channel<nint>)(dc)).AsRecvOnly()])[0]).AsRecvOnly()));

    var selᴛ1 = ch.AsSendOnly().ᐸꟷ(6, ꓸꓸꓸ);
    switch (select(selᴛ1)) {
    case 0: {
        break;
    }}
    var selᴛ2 = ch.AsRecvOnly();
    switch (select(ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when selᴛ2.ꟷᐳ(out var x): {
        fmt.Println("select received", x);
        break;
    }}

    fmt.Println(cap(v.R), cap(got), v.R == got, m["a"] == got);

    followups();
}

} // end main_package
