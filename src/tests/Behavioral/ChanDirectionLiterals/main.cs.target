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
    fmt.Println(reflect.ValueOf(m["a"]).Type());
    fmt.Println(reflect.ValueOf(s[0]).Type());
    fmt.Println(reflect.ValueOf(a[0]).Type());
    fmt.Println(reflect.ValueOf(got).Type());

    ref var dst = ref heap<channel<nint>>(out var Ꮡdst);
    var vʗ1 = v;
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("set field into bidi panics:", recover() != nil);
        }, ref ᒐ);
        reflect.ValueOf(Ꮡdst).Elem().Set(reflect.ValueOf(vʗ1).Field(0));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    fmt.Println(cap(v.R), cap(got), v.R == got, m["a"] == got);
}

} // end main_package
