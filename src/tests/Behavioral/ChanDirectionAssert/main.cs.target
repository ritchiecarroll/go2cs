namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct C /*chan nint*/;

internal static @string kind(any v) {
    switch (v.type()) {
    case /*<-*/channel<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Recv): {
        return "recv";
    }
    case channel/*<-*/<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Send): {
        return "send";
    }
    case channel<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Both): {
        return "bidi";
    }
    case channel</*<-*/channel<nint>> ᴛ0 when ᴛ0.HasDirections(GoChanDir.Both, GoChanDir.Recv): {
        return "bidi of recv";
    }
    case channel<channel<nint>> ᴛ0 when ᴛ0.HasDirections(GoChanDir.Both, GoChanDir.Both): {
        return "bidi of bidi";
    }}

    return "other";
}

internal static @string either(any v) {
    switch (v.type()) {
    case channel<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Both):
    case /*<-*/channel<nint> ᴛ1 when ᴛ1.HasDirection(GoChanDir.Recv): {
        var x = v;
        return fmt.Sprintf("bidi or recv: %T"u8, x);
    }}
    return "neither";
}

internal static @string arrays(any v) {
    switch (v.type()) {
    case channel<array<nint>> ᴛ0 when ᴛ0.HasDirections([GoChanDir.Both], dims: [2]): {
        return "bidi";
    }
    case /*<-*/channel<array<nint>> ᴛ0 when ᴛ0.HasDirections([GoChanDir.Recv], dims: [2]): {
        return "recv";
    }
    case channel/*<-*/<array<nint>> ᴛ0 when ᴛ0.HasDirections([GoChanDir.Send], dims: [2]): {
        return "send";
    }}

    return "other";
}

internal static @string /*msg*/ assertPanic(Action f) { @string msg = default; GoFrame ᒐ = default; try {
    defer([GoFunc("assertPanic.func1")] () => {
        msg = fmt.Sprint(recover());
    }, ref ᒐ);
    f();
    msg = "no panic";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return msg; }

internal static void main() {
    var c = new channel<nint>(1);
    any ri = c.AsRecvOnly();
    any si = c.AsSendOnly();
    any bi = c;

    var (_, isBidi) = ri._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both);
    var (_, isRecv) = ri._ᶜʰ</*<-*/channel<nint>>(ᐧ, GoChanDir.Recv);
    var (_, isSend) = ri._ᶜʰ<channel/*<-*/<nint>>(ᐧ, GoChanDir.Send);
    fmt.Println("recv value:", isBidi, isRecv, isSend);

    (_, isBidi) = bi._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both);
    (_, isRecv) = bi._ᶜʰ</*<-*/channel<nint>>(ᐧ, GoChanDir.Recv);
    (_, isSend) = bi._ᶜʰ<channel/*<-*/<nint>>(ᐧ, GoChanDir.Send);
    fmt.Println("bidi value:", isBidi, isRecv, isSend);

    var r = ri._ᶜʰ</*<-*/channel<nint>>(GoChanDir.Recv);
    var s = si._ᶜʰ<channel/*<-*/<nint>>(GoChanDir.Send);
    s.ᐸꟷ(7);
    fmt.Println("asserted:", cap(r), ᐸꟷ(r));

    var riʗ1 = ri;
    fmt.Println(assertPanic([GoFunc("main.func1")] () => {
        _ = riʗ1._ᶜʰ<channel<nint>>(GoChanDir.Both);
    }));
    var biʗ1 = bi;
    fmt.Println(assertPanic([GoFunc("main.func2")] () => {
        _ = biʗ1._ᶜʰ<channel/*<-*/<nint>>(GoChanDir.Send);
    }));

    fmt.Println(kind(c), kind(ri), kind(si), kind(new channel</*<-*/channel<nint>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))), kind(new channel<channel<nint>>(0)), kind((C)c));
    fmt.Println(either(c), "|", either(ri), "|", either(si));

    var ac = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 2 }));
    any ari = (ac.AsRecvOnly()).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, new nint[] { 2 }));
    var (_, isArr) = ari._ᶜʰ<channel<array<nint>>>(ᐧ, [GoChanDir.Both], dims: [2]);
    fmt.Println("array element:", arrays(ac.WithCargo(ChanCargo.Of(null, new nint[] { 2 }))), arrays(ari), arrays((ac.AsSendOnly()).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Send }, new nint[] { 2 }))), isArr);

    var (_, sameBoth) = ari._ᶜʰ</*<-*/channel<array<nint>>>(ᐧ, [GoChanDir.Recv], dims: [2]);
    var (_, otherLen) = ari._ᶜʰ</*<-*/channel<array<nint>>>(ᐧ, [GoChanDir.Recv], dims: [3]);
    fmt.Println("array lengths:", sameBoth, otherLen, arrays(new channel<array<nint>>(0, ChanCargo.Of(null, new nint[] { 3 }))));
    var ariʗ1 = ari;
    fmt.Println(assertPanic([GoFunc("main.func3")] () => {
        _ = ariʗ1._ᶜʰ<channel<array<nint>>>([GoChanDir.Both], dims: [2]);
    }));
    var ariʗ2 = ari;
    fmt.Println(assertPanic([GoFunc("main.func4")] () => {
        _ = ariʗ2._ᶜʰ</*<-*/channel<array<nint>>>([GoChanDir.Recv], dims: [3]);
    }));

    any mk = (new channel<map<array<nint>, @string>>(0, ChanCargo.Of(null, null, new nint[] { 2 })).AsRecvOnly()).WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 2 }));
    var (_, keyBoth) = mk._ᶜʰ</*<-*/channel<map<array<nint>, @string>>>(ᐧ, [GoChanDir.Recv], keyDims: [2]);
    var (_, keyDir) = mk._ᶜʰ<channel<map<array<nint>, @string>>>(ᐧ, [GoChanDir.Both], keyDims: [2]);
    var (_, keyLen) = mk._ᶜʰ</*<-*/channel<map<array<nint>, @string>>>(ᐧ, [GoChanDir.Recv], keyDims: [3]);
    any nest = new channel</*<-*/channel<array<nint>>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, new nint[] { 2 }));
    var (_, nestBoth) = nest._ᶜʰ<channel</*<-*/channel<array<nint>>>>(ᐧ, [GoChanDir.Both, GoChanDir.Recv], dims: [2]);
    var (_, nestDir) = nest._ᶜʰ<channel<channel<array<nint>>>>(ᐧ, [GoChanDir.Both, GoChanDir.Both], dims: [2]);
    fmt.Println("key and chain:", keyBoth, keyDir, keyLen, nestBoth, nestDir);

    any di = ((C)c);
    var (_, defToBidi) = di._ᶜʰ<channel<nint>>(ᐧ, GoChanDir.Both);
    var (_, bidiToDef) = bi._<C>(ᐧ);
    fmt.Println("defined:", defToBidi, bidiToDef);

    fmt.Println("==:", AreEqual(ri, bi), AreEqual(ri, si), AreEqual(ri, ((any)c.AsRecvOnly())), AreEqual(bi, ((any)c)));
    var keys = new map<any, nint>{};
    keys[ri]++;
    keys[si]++;
    keys[bi]++;
    keys[((any)c.AsRecvOnly())]++;
    fmt.Println("keys:", len(keys), keys[ri]);

    fmt.Println(reflect.TypeOf(r.AsRecvOnly()), reflect.TypeOf(s.AsSendOnly()));

    values();
    generic();
}

} // end main_package
