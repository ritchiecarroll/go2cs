namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct RC /*<-chan nint*/;

partial struct holder {
    public /*<-*/channel<nint> R = /*<-*/channel<nint>.RecvOnly;
}

internal static @string @is(any v) {
    var (_, bidi) = v._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both);
    var (_, recv) = v._ᶜʰ</*<-*/channel<nint>>(ᐧ, GoChanDir.Recv);
    var (_, send) = v._ᶜʰ<channel/*<-*/<nint>>(ᐧ, GoChanDir.Send);
    return fmt.Sprintf("%T %v %v %v"u8, v, bidi, recv, send);
}

internal static void variadic(params variadic</*<-*/channel<nint>> csʗp) {
    var cs = csʗp.sslice();

    foreach (var (_, c) in range(cs)) {
        fmt.Println("variadic:", @is(c.AsRecvOnly()));
    }
}

internal static (/*<-*/channel<nint>, error) zeroResult() { return (default, default); }

internal static void values() {
    var ch = new channel<nint>(1);
    var rc = (RC)ch;
    array</*<-*/channel<nint>> arr = new(2);
    var sl = new slice</*<-*/channel<nint>>(2);
    var m = new map<@string, /*<-*/channel<nint>>{};
    holder st = default;
    var closed = new channel</*<-*/channel<nint>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    close(closed);
    fmt.Println("array element:", @is((arr[1]).AsRecvOnly()));
    fmt.Println("slice element:", @is((sl[0]).AsRecvOnly()));
    fmt.Println("map miss:", @is((m["x"]).AsRecvOnly()));
    fmt.Println("field:", @is(st.R.AsRecvOnly()));
    fmt.Println("closed receive:", @is((ᐸꟷ(closed)).AsRecvOnly()));
    var (zero, _) = zeroResult();
    fmt.Println("result:", @is(zero.AsRecvOnly()));
    var list = slice<any>([(sl[0]).AsRecvOnly(), ch, st.R.AsRecvOnly()]);
    fmt.Println("[]any:", @is(list[0]), @is(list[1]), @is(list[2]));

    fmt.Println("pointer elements:", @is((slice<ж<holder>>([Ꮡ(new holder(R: ch.AsRecvOnly()))])[0].R).AsRecvOnly()), @is((new map<@string, ж<holder>>{["a"] = Ꮡ(new holder(ch.AsRecvOnly()))}["a"].R).AsRecvOnly()));
    fmt.Println("defined source:", @is((slice</*<-*/channel<nint>>([((/*<-*/channel<nint>)(rc)).AsRecvOnly()])[0]).AsRecvOnly()), @is((new holder(R: ((/*<-*/channel<nint>)(rc)).AsRecvOnly()).R).AsRecvOnly()), @is(rc));

    variadic(ch.AsRecvOnly(), ch.AsRecvOnly(), ((/*<-*/channel<nint>)(rc)).AsRecvOnly(), (/*<-*/channel<nint>)(default));
    sl = append(sl, ch.AsRecvOnly(), ch.AsRecvOnly(), ((/*<-*/channel<nint>)(rc)).AsRecvOnly(), (/*<-*/channel<nint>)(default));
    foreach (var (_, c) in range(sl)) {
        fmt.Println("append:", @is(c.AsRecvOnly()));
    }

    var nested = new channel</*<-*/channel<nint>>(1, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null));
    /*<-*/channel</*<-*/channel<nint>> rn = nested.AsRecvOnly();
    fmt.Printf("nested: %T %T\n"u8, rn.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv, GoChanDir.Recv }, null)), (slice</*<-*/channel</*<-*/channel<nint>>>([nested.AsRecvOnly()])[0]).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv, GoChanDir.Recv }, null)));
    var (_, ofRecv) = ((any)rn.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv, GoChanDir.Recv }, null)))._ᶜʰ</*<-*/channel</*<-*/channel<nint>>>(ᐧ, GoChanDir.Recv, GoChanDir.Recv);
    var (_, ofBidi) = ((any)rn.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv, GoChanDir.Recv }, null)))._ᶜʰ</*<-*/channel<channel<nint>>>(ᐧ, GoChanDir.Recv, GoChanDir.Both);
    fmt.Println("nested:", ofRecv, ofBidi);

    any a = (sl[0]).AsRecvOnly();
    fmt.Println("==:", AreEqual(a, ((any)(sl[0]).AsRecvOnly())), AreEqual(a, (sl[0]).AsRecvOnly()), AreEqual((sl[1]).AsRecvOnly(), a), AreEqual(a, ((any)(channel<nint>)(default))));
}

} // end main_package
