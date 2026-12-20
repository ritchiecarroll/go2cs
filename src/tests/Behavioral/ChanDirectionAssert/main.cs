namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct C /*chan nint*/;

internal static @string kind(any v) {
    switch (v.type()) {
    case /*<-*/channel<nint>: {
        return "recv";
    }
    case channel/*<-*/<nint>: {
        return "send";
    }
    case channel<nint>: {
        return "bidi";
    }
    case channel</*<-*/channel<nint>>: {
        return "bidi of recv";
    }
    case channel<channel<nint>>: {
        return "bidi of bidi";
    }}

    return "other";
}

internal static @string either(any v) {
    switch (v.type()) {
    case channel<nint> _:
    case /*<-*/channel<nint> _: {
        var x = v;
        return fmt.Sprintf("bidi or recv: %T"u8, x);
    }}
    return "neither";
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

    var (_, isBidi) = ri._<channel<nint>>(ᐧ);
    var (_, isRecv) = ri._</*<-*/channel<nint>>(ᐧ);
    var (_, isSend) = ri._<channel/*<-*/<nint>>(ᐧ);
    fmt.Println("recv value:", isBidi, isRecv, isSend);

    (_, isBidi) = bi._<channel<nint>>(ᐧ);
    (_, isRecv) = bi._</*<-*/channel<nint>>(ᐧ);
    (_, isSend) = bi._<channel/*<-*/<nint>>(ᐧ);
    fmt.Println("bidi value:", isBidi, isRecv, isSend);

    var r = ri._</*<-*/channel<nint>>();
    var s = si._<channel/*<-*/<nint>>();
    s.ᐸꟷ(7);
    fmt.Println("asserted:", cap(r), ᐸꟷ(r));

    var riʗ1 = ri;
    fmt.Println(assertPanic([GoFunc("main.func1")] () => {
        _ = riʗ1._<channel<nint>>();
    }));
    var biʗ1 = bi;
    fmt.Println(assertPanic([GoFunc("main.func2")] () => {
        _ = biʗ1._<channel/*<-*/<nint>>();
    }));

    fmt.Println(kind(c), kind(ri), kind(si), kind(new channel</*<-*/channel<nint>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Both, GoChanDir.Recv }, null))), kind(new channel<channel<nint>>(0)), kind((C)c));
    fmt.Println(either(c), "|", either(ri), "|", either(si));

    any di = ((C)c);
    var (_, defToBidi) = di._<channel<nint>>(ᐧ);
    var (_, bidiToDef) = bi._<C>(ᐧ);
    fmt.Println("defined:", defToBidi, bidiToDef);

    fmt.Println("==:", AreEqual(ri, bi), AreEqual(ri, si), AreEqual(ri, ((any)c.AsRecvOnly())), AreEqual(bi, ((any)c)));
    var keys = new map<any, nint>{};
    keys[ri]++;
    keys[si]++;
    keys[bi]++;
    keys[((any)c.AsRecvOnly())]++;
    fmt.Println("keys:", len(keys), keys[ri]);

    fmt.Println(reflect.TypeOf(r), reflect.TypeOf(s));
}

} // end main_package
