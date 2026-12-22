namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

internal static partial reflect.ChanDir dirOf(any v) {
    return reflect.TypeOf(v).ChanDir();
}

internal static partial reflect.ChanDir takesRecv(/*<-*/channel<nint> c) {
    return dirOf(c.AsRecvOnly());
}

internal static partial reflect.ChanDir takesSend(channel/*<-*/<nint> c) {
    return dirOf(c.AsSendOnly());
}

internal static /*<-*/channel<nint> returnsRecv() {
    return new channel<nint>(0).AsRecvOnly();
}

internal static channel/*<-*/<nint> returnsSend() {
    return new channel<nint>(0).AsSendOnly();
}

internal static channel<nint> returnsBoth() {
    return new channel<nint>(0);
}

internal static partial void main() {
    /*<-*/channel<nint> vr = new channel<nint>(0).AsRecvOnly();
    channel/*<-*/<nint> vs = new channel<nint>(0).AsSendOnly();
    fmt.Println("var-init recv:", dirOf(vr.AsRecvOnly()), "| send:", dirOf(vs.AsSendOnly()));

    /*<-*/channel<nint> ar = /*<-*/channel<nint>.RecvOnly;
    channel/*<-*/<nint> @as = channel/*<-*/<nint>.SendOnly;
    var bidi = new channel<nint>(0);
    ar = bidi.AsRecvOnly();
    @as = bidi.AsSendOnly();
    fmt.Println("assign recv:", dirOf(ar.AsRecvOnly()), "| send:", dirOf(@as.AsSendOnly()));

    fmt.Println("arg recv:", takesRecv(new channel<nint>(0).AsRecvOnly()), "| send:", takesSend(new channel<nint>(0).AsSendOnly()));

    fmt.Println("return recv:", dirOf((returnsRecv()).AsRecvOnly()), "| send:", dirOf((returnsSend()).AsSendOnly()));

    channel<nint> cb = new channel<nint>(0);
    fmt.Println("control bidi var:", dirOf(cb), "| bidi return:", dirOf(returnsBoth()));

    /*<-*/channel<nint> again = vr;
    fmt.Println("control recv<-recv:", dirOf(again.AsRecvOnly()));

    var src = new channel<nint>(1);
    /*<-*/channel<nint> narrowed = src.AsRecvOnly();
    src.ᐸꟷ(99);
    var (got, ok) = reflect.ValueOf(narrowed.AsRecvOnly()).Recv();
    fmt.Println("identity: same channel ->", got.Int(), ok, "| len now:", reflect.ValueOf(src).Len());

    var recvT = reflect.TypeOf(vr.AsRecvOnly());
    var bidiT = reflect.TypeOf(cb);
    fmt.Println("recv->chan assignable:", recvT.AssignableTo(bidiT), "| chan->recv assignable:", bidiT.AssignableTo(recvT));
}

} // end main_package
