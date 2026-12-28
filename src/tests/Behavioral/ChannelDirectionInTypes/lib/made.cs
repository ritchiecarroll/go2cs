global using IntBox = go.ChannelDirectionInTypes.lib_package.Box<nint>;

namespace go.ChannelDirectionInTypes;

partial class lib_package {

partial struct Msg {
    public nint N;
}

public static readonly ж<channel<Msg>> ᏑBoth = new StaticBox<channel<Msg>>(new channel<Msg>(1));
public static ref channel<Msg> Both => ref ((StaticBox<channel<Msg>>)ᏑBoth).ValueSlot;

public static channel<Msg> MakeBoth() { return new channel<Msg>(0); }
public static /*<-*/channel<Msg> MakeRecv() { return new channel<Msg>(0).AsRecvOnly(); }
public static channel/*<-*/<Msg> MakeSend() { return new channel<Msg>(0).AsSendOnly(); }

public static (channel<Msg>, /*<-*/channel<Msg>, channel/*<-*/<Msg>) Three() {
    var c = new channel<Msg>(0);
    return (c, c.AsRecvOnly(), c.AsSendOnly());
}

public static slice<any> Anys() {
    var (a, b, c) = Three();
    return [a, b.AsRecvOnly(), c.AsSendOnly()];
}

public static (channel<T>, /*<-*/channel<T>, channel/*<-*/<T>) Of<T>() {
    var c = new channel<T>(0);
    return (c, c.AsRecvOnly(), c.AsSendOnly());
}

public static slice<any> AnyOf<T>() {
    var (a, b, c) = Of<T>();
    return [a, b.AsRecvOnly(), c.AsSendOnly()];
}

partial struct Hub {
    public channel<Msg> C;
    public /*<-*/channel<Msg> R = /*<-*/channel<Msg>.RecvOnly;
    public channel/*<-*/<Msg> S = channel/*<-*/<Msg>.SendOnly;
}

public static ж<Hub> NewHub() {
    var (a, b, c) = Three();
    return Ꮡ(new Hub(a, b, c));
}

public static (@string, @string) Is(any v) {
    var (_, b) = v._ᶜʰ<channel<Msg>>(ᐧ, GoChanDir.Both);
    var (_, r) = v._ᶜʰ</*<-*/channel<Msg>>(ᐧ, GoChanDir.Recv);
    var (_, s) = v._ᶜʰ<channel/*<-*/<Msg>>(ᐧ, GoChanDir.Send);
    @string k = "none";
    switch (v.type()) {
    case channel<Msg> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Both): {
        k = "both";
        break;
    }
    case /*<-*/channel<Msg> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Recv): {
        k = "recv";
        break;
    }
    case channel/*<-*/<Msg> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Send): {
        k = "send";
        break;
    }}

    return (three(b, r, s), k);
}

internal static @string three(bool b, bool r, bool s) {
    @string @out = "";
    foreach (var (i, x) in range(slice<bool>([b, r, s]))) {
        if (x) {
            @out += "brs"u8.slice(i, i + 1);
        } else {
            @out += "-"u8;
        }
    }
    return @out;
}

internal static /*<-*/channel<Msg> Recv⁔(/*this*/ ref Hub h) { return h.C.AsRecvOnly(); }

partial struct Box<T> {
    public T V;
}

} // end lib_package
