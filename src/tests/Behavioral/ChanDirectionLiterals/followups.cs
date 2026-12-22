namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct RC /*<-chan nint*/;

[GoType("[]/*<-*/channel<nint>")] partial struct recvSlice;

[GoType("map[@string, /*<-*/channel<nint>]")] partial struct recvMap;

[GoType("[1]/*<-*/channel<nint>")] partial struct recvArray;

[GoType("chan /*<-*/channel<nint>")] [GoChanDir(GoChanDir.Both, GoChanDir.Recv)] partial struct recvChan;

internal static partial @string dir(/*<-*/channel<nint> c) { return reflect.TypeOf(c.AsRecvOnly()).String(); }

internal static void variadic(params variadic</*<-*/channel<nint>> csʗp) {
    var cs = csʗp.sslice();

    foreach (var (i, c) in range(cs)) {
        fmt.Println("variadic", i, reflect.TypeOf(c.AsRecvOnly()));
    }
}

internal static void followups() {
    var ch = new channel<nint>(1);
    var rc = (RC)ch;
    channel<nint> none = default;

    fmt.Println("pointer slice:", dir(slice<ж<h>>([Ꮡ(new h(R: ch.AsRecvOnly()))])[0].R), dir(slice<ж<h>>([Ꮡ(new h(ch.AsRecvOnly()))])[0].R));
    fmt.Println("pointer map:", dir(new map<@string, ж<h>>{["a"] = Ꮡ(new h(ch.AsRecvOnly()))}["a"].R));
    fmt.Println("nested:", dir(slice<slice</*<-*/channel<nint>>>([[ch.AsRecvOnly()]])[0][0]), dir(new map<@string, h>{["a"] = new(R: ch.AsRecvOnly())}["a"].R));

    fmt.Println("defined source:", dir(slice</*<-*/channel<nint>>([((/*<-*/channel<nint>)(rc)).AsRecvOnly()])[0]), dir(new h(R: ((/*<-*/channel<nint>)(rc)).AsRecvOnly()).R), dir(new map<@string, /*<-*/channel<nint>>{["a"] = ((/*<-*/channel<nint>)(rc)).AsRecvOnly()}["a"]));
    var sent = new channel</*<-*/channel<nint>>(1, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    sent.ᐸꟷ(((/*<-*/channel<nint>)(rc)).AsRecvOnly());
    fmt.Println("defined sent:", dir(ᐸꟷ(sent)));

    fmt.Println("nil source:", dir(slice</*<-*/channel<nint>>([none.AsRecvOnly()])[0]), dir(new h(R: none.AsRecvOnly()).R), slice</*<-*/channel<nint>>([none.AsRecvOnly()])[0] == nil);

    fmt.Println("defined container:", dir(new recvSlice(new /*<-*/channel<nint>[]{ch.AsRecvOnly()}.slice())[0]), dir(new recvMap(new map<@string, /*<-*/channel<nint>>{["a"] = ch.AsRecvOnly()})["a"]), dir(new recvArray(new /*<-*/channel<nint>[]{ch.AsRecvOnly()}.array())[0]));
    var rcc = new recvChan(1);
    rcc.ᐸꟷ(ch.AsRecvOnly());
    fmt.Println("defined channel:", dir(ᐸꟷ</*<-*/channel<nint>>(rcc)));

    variadic(ch.AsRecvOnly(), ch.AsRecvOnly(), ((/*<-*/channel<nint>)(rc)).AsRecvOnly(), none.AsRecvOnly());
    foreach (var (i, c) in range(append(slice</*<-*/channel<nint>>([]), ch.AsRecvOnly(), ch.AsRecvOnly(), ((/*<-*/channel<nint>)(rc)).AsRecvOnly(), none.AsRecvOnly()))) {
        fmt.Println("append", i, reflect.TypeOf(c.AsRecvOnly()));
    }
}

} // end main_package
